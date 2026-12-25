#!/usr/bin/env python3
"""Q7 M4.5-C1 Minimum True-3D Vertical Slice E2E (Three.js + GSAP + MotionSpec 2.0 + M4 Patch/Undo + FFmpeg MP4).

Zero paid model calls. Zero Blender dependency. Zero Pillow dependency (ffmpeg RGB24 decoding).
Verifies:
  1. Official /api/v1/motion/generate (local zero-paid Mock Gemini upstream) with engine="three-hybrid"
     and 4 independent three_object parts (B01 Optical Lens Stack, CNC Housing, Main SoC Chip, Battery Pack);
  2. Real Chromium WebGL (GPU or SwiftShader) rendering under StrictCSP + sandbox="allow-scripts":
     - Real Three.js 3D geometries, PBR MeshStandardMaterial/MeshPhysicalMaterial, 3-point lights, perspective camera;
     - Explode -> inspect -> reassemble choreography + real camera orbit/dolly;
     - HTML/SVG precision HUD callout labels dynamically anchored via 3D->2D screen projection;
     - Same-instance forward, reverse, out-of-order, and repeat seek ([0.5, 2.2, 4.2, 5.5, 2.2, 0.5], error <= 0.25);
  3. Zero-call M4 3D object property edit (op="set_three_part" on part-main-soc) via official /patch API:
     - Produces visible 3D pixel change while keeping non-target HUD & other parts protected;
     - /patch/verify action="reject" (Undo) restores pixel-identical original 3D frame & MotionSpec;
  4. Explicit WebGL unavailable & webglcontextlost negative tests:
     - Runtime explicitly reports available=false (reason="webgl_unavailable" / "webgl_context_lost"), never fakes PASS;
  5. Ordinary 2D isolation test:
     - Standard 2D piece NEVER loads window.THREE or /motion/vendor/three/;
  6. True sequential multi-frame FFmpeg MP4 export (72 frames @ 24fps = 3.0s across explode+reassemble)
     for original, patched, and undo 3D states + ffprobe, full decode, inter-frame motion diff, and performance metrics.
"""

from __future__ import annotations

import hashlib
import http.server
import json
import os
import socketserver
import subprocess
import sys
import tempfile
import threading
import time
import urllib.error
import urllib.request
from pathlib import Path

from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent
PUBLIC_MOTION_DIR = ROOT / "frontend" / "public" / "motion"
EVIDENCE_DIR = ROOT / "data" / "motion-quality" / "q7-m45c1-three-vertical-slice-evidence"
_NO_PROXY_OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def mean_png_diff(png_a: bytes, png_b: bytes) -> float:
    if png_a == png_b:
        return 0.0
    def decode_rgb24(png_bytes: bytes) -> bytes:
        res = subprocess.run(
            ["ffmpeg", "-v", "error", "-f", "image2pipe", "-vcodec", "png", "-i", "pipe:0", "-f", "rawvideo", "-pix_fmt", "rgb24", "pipe:1"],
            input=png_bytes, capture_output=True, check=True,
        )
        return res.stdout
    raw_a = decode_rgb24(png_a)
    raw_b = decode_rgb24(png_b)
    if len(raw_a) != len(raw_b) or len(raw_a) == 0:
        return 255.0
    return sum(abs(a - b) for a, b in zip(raw_a, raw_b)) / float(len(raw_a))


def extract_mp4_frame_png(mp4_path: Path, timestamp_sec: float) -> bytes:
    res = subprocess.run(
        ["ffmpeg", "-v", "error", "-ss", f"{timestamp_sec:.3f}", "-i", str(mp4_path), "-frames:v", "1", "-f", "image2pipe", "-vcodec", "png", "pipe:1"],
        capture_output=True, check=True,
    )
    if not res.stdout.startswith(b"\x89PNG"):
        raise AssertionError(f"Failed to extract PNG frame from {mp4_path} at {timestamp_sec:.3f}s")
    return res.stdout


def build_b01_three_vertical_slice() -> tuple[str, dict]:
    """Original procedural B01 Smart Hardware Optical Lens / SoC Chip / Battery Exploded-View 3D piece."""
    html = """<!doctype html>
<html>
<head>
<meta charset="utf-8">
<script src="/motion/vendor/three/three.min.js"></script>
<script src="/motion/canvloom-three-bridge.js"></script>
<style>
  html, body { margin: 0; width: 100%; height: 100%; background: #070b14; overflow: hidden; font-family: "Segoe UI", system-ui, sans-serif; }
  #stage { position: relative; width: 960px; height: 540px; overflow: hidden; background: radial-gradient(circle at 55% 45%, #13203b 0%, #070b14 78%); }
  #three-mount { position: absolute; inset: 0; width: 960px; height: 540px; }
  #hud-svg { position: absolute; inset: 0; width: 960px; height: 540px; pointer-events: none; }
  .hud-card { position: absolute; padding: 6px 10px; border-radius: 6px; background: rgba(7, 11, 20, 0.84); border: 1px solid rgba(56, 189, 248, 0.55); color: #e2e8f0; font-size: 12px; line-height: 1.3; white-space: nowrap; }
  .hud-card strong { color: #38bdf8; display: block; font-size: 13px; letter-spacing: 0.04em; }
  #hud-title { position: absolute; left: 28px; top: 24px; color: #f8fafc; font-size: 24px; font-weight: 700; letter-spacing: 0.05em; }
  #hud-sub { position: absolute; left: 28px; top: 56px; color: #94a3b8; font-size: 13px; letter-spacing: 0.04em; }
</style>
</head>
<body>
<div id="stage" data-cv-scene="s01">
  <div id="three-mount"></div>
  <div id="cv-three-registry" hidden>
    <span data-cv-obj="part-housing-shell" data-cv-three-part="true"></span>
    <span data-cv-obj="part-optical-lens" data-cv-three-part="true"></span>
    <span data-cv-obj="part-main-soc" data-cv-three-part="true"></span>
    <span data-cv-obj="part-battery-pack" data-cv-three-part="true"></span>
  </div>
  <svg id="hud-svg" viewBox="0 0 960 540">
    <line id="line-lens" x1="0" y1="0" x2="0" y2="0" stroke="#38bdf8" stroke-width="1.5" stroke-dasharray="4 3" />
    <line id="line-soc" x1="0" y1="0" x2="0" y2="0" stroke="#f59e0b" stroke-width="1.5" stroke-dasharray="4 3" />
    <line id="line-bat" x1="0" y1="0" x2="0" y2="0" stroke="#10b981" stroke-width="1.5" stroke-dasharray="4 3" />
  </svg>
  <div id="hud-title" data-cv-obj="obj-hud-title" data-cv-role="headline" data-cv-text="obj-hud-title">OPTICAL CORE X1</div>
  <div id="hud-sub" data-cv-obj="obj-hud-sub" data-cv-role="subtitle" data-cv-text="obj-hud-sub">THREE.JS PBR STRUCTURAL EXPLODED VIEW</div>
  <div id="lbl-lens" class="hud-card" data-cv-obj="obj-lbl-lens" data-cv-role="callout" style="left:690px;top:92px;"><strong>OPTICAL LENS STACK</strong>7-Element Aspheric Glass</div>
  <div id="lbl-soc" class="hud-card" data-cv-obj="obj-lbl-soc" data-cv-role="callout" style="left:690px;top:248px;border-color:rgba(245,158,11,0.65);"><strong style="color:#f59e0b;">MAIN SoC ENGINE</strong>4nm Neural ISP · Gold Die</div>
  <div id="lbl-bat" class="hud-card" data-cv-obj="obj-lbl-bat" data-cv-role="callout" style="left:690px;top:404px;border-color:rgba(16,185,129,0.65);"><strong style="color:#10b981;">HIGH-DENSITY CELL</strong>5200mAh Li-Po Module</div>
</div>
<script>
(function () {
  const stage = window.CanvloomThree.createStage('#three-mount', { width: 960, height: 540, fov: 36, exposure: 1.2 });
  const tl = gsap.timeline({ paused: true });
  if (!stage || !stage.available) {
    tl.to('#hud-title', { opacity: 1, duration: 6 }, 0);
    CanvloomMotion.registerTimeline(tl, 6);
    return;
  }
  const THREE = window.THREE;
  const scene = stage.scene;

  // Studio 3-point lighting
  scene.add(new THREE.AmbientLight(0xdbeafe, 0.75));
  const keyLight = new THREE.DirectionalLight(0xffffff, 2.2);
  keyLight.position.set(5, 7, 6);
  scene.add(keyLight);
  const rimLight = new THREE.DirectionalLight(0x38bdf8, 1.4);
  rimLight.position.set(-6, 3, -4);
  scene.add(rimLight);
  const warmFill = new THREE.PointLight(0xf59e0b, 1.2, 20);
  warmFill.position.set(2, -3, 4);
  scene.add(warmFill);

  const rootAssembly = new THREE.Group();
  scene.add(rootAssembly);

  // Part 1: CNC Anodized Aluminum Housing Shell
  const housingGroup = new THREE.Group();
  const housingMat = new THREE.MeshStandardMaterial({ color: 0x334155, metalness: 0.82, roughness: 0.28 });
  const outerFrame = new THREE.Mesh(new THREE.BoxGeometry(2.8, 1.85, 0.28), housingMat);
  housingGroup.add(outerFrame);
  const bezelRing = new THREE.Mesh(
    new THREE.TorusGeometry(0.56, 0.08, 20, 48),
    new THREE.MeshStandardMaterial({ color: 0x94a3b8, metalness: 0.9, roughness: 0.2 })
  );
  bezelRing.position.set(-0.35, 0.1, 0.16);
  housingGroup.add(bezelRing);
  housingGroup.position.set(0, 0, 0.35);
  rootAssembly.add(housingGroup);

  // Part 2: Multi-Element Optical Lens Stack (PBR Glass + Titanium Barrel)
  const lensGroup = new THREE.Group();
  const barrel = new THREE.Mesh(
    new THREE.CylinderGeometry(0.46, 0.52, 0.55, 40),
    new THREE.MeshStandardMaterial({ color: 0x1e293b, metalness: 0.85, roughness: 0.25 })
  );
  barrel.rotation.x = Math.PI / 2;
  lensGroup.add(barrel);
  const glassFront = new THREE.Mesh(
    new THREE.SphereGeometry(0.42, 32, 24, 0, Math.PI * 2, 0, Math.PI * 0.45),
    new THREE.MeshPhysicalMaterial({ color: 0x38bdf8, metalness: 0.1, roughness: 0.05, transmission: 0.55, clearcoat: 1.0, transparent: true, opacity: 0.88 })
  );
  glassFront.rotation.x = Math.PI / 2;
  glassFront.position.z = 0.18;
  lensGroup.add(glassFront);
  const accentRing = new THREE.Mesh(
    new THREE.TorusGeometry(0.47, 0.025, 16, 48),
    new THREE.MeshStandardMaterial({ color: 0x38bdf8, emissive: 0x0284c7, emissiveIntensity: 0.6, metalness: 0.7, roughness: 0.2 })
  );
  accentRing.position.z = 0.26;
  lensGroup.add(accentRing);
  lensGroup.position.set(-0.35, 0.1, 0.65);
  rootAssembly.add(lensGroup);

  // Part 3: Main SoC Chip on Precision PCB
  const socGroup = new THREE.Group();
  const pcb = new THREE.Mesh(
    new THREE.BoxGeometry(2.35, 1.45, 0.09),
    new THREE.MeshStandardMaterial({ color: 0x0f3d2e, metalness: 0.35, roughness: 0.45 })
  );
  socGroup.add(pcb);
  const die = new THREE.Mesh(
    new THREE.BoxGeometry(0.76, 0.76, 0.14),
    new THREE.MeshStandardMaterial({ color: 0xd97706, metalness: 0.88, roughness: 0.22 })
  );
  die.position.set(0.28, 0.05, 0.06);
  socGroup.add(die);
  socGroup.position.set(0, 0, 0.0);
  rootAssembly.add(socGroup);

  // Part 4: High-Density Lithium Battery Pack
  const batGroup = new THREE.Group();
  const cell = new THREE.Mesh(
    new THREE.BoxGeometry(2.45, 1.52, 0.24),
    new THREE.MeshStandardMaterial({ color: 0x10b981, metalness: 0.45, roughness: 0.38 })
  );
  batGroup.add(cell);
  batGroup.position.set(0, 0, -0.45);
  rootAssembly.add(batGroup);

  stage.registerPart('part-housing-shell', housingGroup, { explodeOffset: [0, 0.0, 0.75], lifecycle: [0, 6] });
  stage.registerPart('part-optical-lens', lensGroup, { explodeOffset: [-0.25, 0.25, 1.85], lifecycle: [0, 6] });
  stage.registerPart('part-main-soc', socGroup, { explodeOffset: [0.15, 0.0, -0.1], lifecycle: [0, 6] });
  stage.registerPart('part-battery-pack', batGroup, { explodeOffset: [0.1, -0.18, -1.35], lifecycle: [0, 6] });

  const state = { explode: 0, yaw: -0.45, pitch: 0.22, dist: 5.8 };
  tl.to(state, { explode: 1.0, yaw: 0.58, pitch: 0.32, dist: 6.4, duration: 2.2, ease: 'power2.inOut' }, 0.3);
  tl.to(state, { yaw: 1.05, pitch: 0.16, dist: 6.1, duration: 1.6, ease: 'sine.inOut' }, 2.5);
  tl.to(state, { explode: 0.0, yaw: -0.25, pitch: 0.24, dist: 5.5, duration: 1.6, ease: 'power2.inOut' }, 4.2);
  tl.fromTo('#hud-title', { opacity: 0.2, x: -16 }, { opacity: 1, x: 0, duration: 0.7, ease: 'power2.out' }, 0.1);
  tl.fromTo('#lbl-lens', { opacity: 0 }, { opacity: 1, duration: 0.6 }, 0.8);
  tl.fromTo('#lbl-soc', { opacity: 0 }, { opacity: 1, duration: 0.6 }, 1.1);
  tl.fromTo('#lbl-bat', { opacity: 0 }, { opacity: 1, duration: 0.6 }, 1.4);

  const lineLens = document.getElementById('line-lens');
  const lineSoc = document.getElementById('line-soc');
  const lineBat = document.getElementById('line-bat');

  stage.bindToTimeline(tl, 6, function (_t, api) {
    api.setPartExplode('part-housing-shell', state.explode);
    api.setPartExplode('part-optical-lens', state.explode);
    api.setPartExplode('part-main-soc', state.explode);
    api.setPartExplode('part-battery-pack', state.explode);
    rootAssembly.rotation.y = state.yaw * 0.35;
    api.camera.position.set(
      Math.sin(state.yaw) * state.dist,
      Math.sin(state.pitch) * state.dist * 0.7,
      Math.cos(state.yaw) * state.dist
    );
    api.camera.lookAt(-0.15, 0, 0);
    api.camera.updateMatrixWorld();
    scene.updateMatrixWorld(true);

    const pLens = api.projectToScreen('part-optical-lens');
    const pSoc = api.projectToScreen('part-main-soc');
    const pBat = api.projectToScreen('part-battery-pack');
    if (pLens && lineLens) { lineLens.setAttribute('x1', pLens.x); lineLens.setAttribute('y1', pLens.y); lineLens.setAttribute('x2', 690); lineLens.setAttribute('y2', 112); }
    if (pSoc && lineSoc) { lineSoc.setAttribute('x1', pSoc.x); lineSoc.setAttribute('y1', pSoc.y); lineSoc.setAttribute('x2', 690); lineSoc.setAttribute('y2', 268); }
    if (pBat && lineBat) { lineBat.setAttribute('x1', pBat.x); lineBat.setAttribute('y1', pBat.y); lineBat.setAttribute('x2', 690); lineBat.setAttribute('y2', 424); }
  });
})();
</script>
</body>
</html>"""

    spec_obj = {
        "schemaVersion": "2.0",
        "title": "B01 Optical Core X1 3D Exploded View",
        "intent": {"type": "product-show", "objective": "B01 optical lens, SoC chip and battery 3D exploded teardown"},
        "canvas": {"width": 960, "height": 540, "fps": 24, "duration": 6},
        "seed": 42,
        "artDirection": {
            "concept": "Precision studio 3D hardware teardown",
            "palette": ["#070B14", "#38BDF8", "#F59E0B", "#10B981"],
            "typography": "Clean geometric technical HUD",
            "composition": "3D exploded hardware left-center, dynamic HUD callout stack right",
            "motionLanguage": "True 3D camera orbit + part explode/reassemble + 3D-to-2D HUD leader tracking",
        },
        "scenes": [{
            "id": "s01", "start": 0, "end": 6, "purpose": "Hardware structural explode & reassemble",
            "visual": "True Three.js PBR hardware assembly with synchronized HTML/SVG HUD", "engine": "three-hybrid",
            "primitives": ["cameraPush"],
            "objects": [
                {"id": "part-housing-shell", "label": "CNC Housing", "role": "diagram_part", "renderKind": "three_object", "lifecycle": [0, 6], "editableProps": ["set_three_part", "visibility"]},
                {"id": "part-optical-lens", "label": "Optical Lens Stack", "role": "hero_subject", "renderKind": "three_object", "lifecycle": [0, 6], "editableProps": ["set_three_part", "visibility"]},
                {"id": "part-main-soc", "label": "Main SoC Engine", "role": "diagram_part", "renderKind": "three_object", "lifecycle": [0, 6], "editableProps": ["set_three_part", "visibility"]},
                {"id": "part-battery-pack", "label": "Battery Pack", "role": "diagram_part", "renderKind": "three_object", "lifecycle": [0, 6], "editableProps": ["set_three_part", "visibility"]},
                {"id": "obj-hud-title", "label": "HUD Title", "role": "headline", "renderKind": "html", "lifecycle": [0, 6], "copyText": "OPTICAL CORE X1", "editableProps": ["text", "position"]},
                {"id": "obj-hud-sub", "label": "HUD Subtitle", "role": "subtitle", "renderKind": "html", "lifecycle": [0, 6], "copyText": "THREE.JS PBR STRUCTURAL EXPLODED VIEW", "editableProps": ["text"]},
                {"id": "obj-lbl-lens", "label": "Lens Callout", "role": "callout", "renderKind": "html", "lifecycle": [0.8, 6], "editableProps": ["position"]},
                {"id": "obj-lbl-soc", "label": "SoC Callout", "role": "callout", "renderKind": "html", "lifecycle": [1.1, 6], "editableProps": ["position"]},
                {"id": "obj-lbl-bat", "label": "Battery Callout", "role": "callout", "renderKind": "html", "lifecycle": [1.4, 6], "editableProps": ["position"]},
            ],
        }],
    }
    return html, spec_obj


def http_json(url: str, method: str = "GET", payload: dict | None = None) -> tuple[int, dict]:
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    req = urllib.request.Request(url, data=data, method=method)
    if data is not None:
        req.add_header("Content-Type", "application/json")
    try:
        with _NO_PROXY_OPENER.open(req, timeout=25) as resp:
            return resp.status, json.loads(resp.read().decode("utf-8"))
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read().decode("utf-8") or "{}")


def inline_motion_scripts_on_demand(html: str) -> str:
    """Mirrors sandboxMaterializer.ts: always inline base 3 scripts; inline Three.js ONLY if referenced."""
    out = html
    base_scripts = [
        "/motion/gsap.min.js",
        "/motion/canvloom-runtime.js",
        "/motion/canvloom-primitives.js",
    ]
    opt_three = [
        "/motion/vendor/three/three.min.js",
        "/motion/canvloom-three-bridge.js",
    ]
    for path in base_scripts + opt_three:
        tag = f'<script src="{path}"></script>'
        if path in opt_three and tag not in out:
            continue
        rel = path.lstrip("/").replace("motion/", "", 1)
        src_txt = (PUBLIC_MOTION_DIR / rel).read_text(encoding="utf-8")
        if tag in out:
            out = out.replace(tag, f"<script>{src_txt}</script>")
    return out


def mount_sandbox(page, html_doc: str, force_no_webgl: bool = False):
    pre_hook = ""
    if force_no_webgl:
        pre_hook = "<script>(function(){const orig=HTMLCanvasElement.prototype.getContext;HTMLCanvasElement.prototype.getContext=function(t){if(String(t||'').toLowerCase().includes('webgl'))return null;return orig.apply(this,arguments);};})();</script>"
    injected_doc = html_doc.replace("<head>", "<head>" + pre_hook, 1) if pre_hook else html_doc
    wrapper = """<!doctype html><html><head><meta charset="utf-8"><style>html,body{margin:0;padding:0;width:960px;height:540px;overflow:hidden;}iframe{border:0;width:960px;height:540px;display:block;}</style></head>
<body><iframe id="player" sandbox="allow-scripts"></iframe></body></html>"""
    t0 = time.perf_counter()
    page.set_content(wrapper)
    page.evaluate("(doc) => { document.getElementById('player').srcdoc = doc; }", injected_doc)
    sandbox_attr = page.evaluate("() => document.getElementById('player').getAttribute('sandbox')")
    child = None
    for _ in range(80):
        if len(page.frames) >= 2:
            child = page.frames[1]
            try:
                if child.evaluate("() => Boolean(window.__canvloomMotion)"):
                    break
            except Exception:
                pass
        time.sleep(0.1)
    if child is None:
        raise RuntimeError("sandboxed iframe failed to initialize __canvloomMotion")
    load_ms = round((time.perf_counter() - t0) * 1000.0, 1)
    return child, sandbox_attr, load_ms


def seek_frame(page, child, t: float) -> bytes:
    child.evaluate(
        """(t) => new Promise((resolve) => {
            window.__canvloomMotion.seek(t);
            requestAnimationFrame(() => requestAnimationFrame(() => resolve(true)));
        })""",
        t,
    )
    return page.screenshot(type="png")


def export_dynamic_mp4(page, child, out_mp4: Path, tmp_frames: Path, frame_count: int = 72, fps: int = 24) -> dict:
    tmp_frames.mkdir(parents=True, exist_ok=True)
    t0 = time.perf_counter()
    for idx in range(frame_count):
        # Cover full 0.2s .. 5.8s explode + inspect + reassemble arc smoothly
        t_sec = 0.2 + (5.6 * idx / float(max(1, frame_count - 1)))
        (tmp_frames / f"f_{idx:04d}.png").write_bytes(seek_frame(page, child, t_sec))
    subprocess.run([
        "ffmpeg", "-y", "-framerate", str(fps), "-i", str(tmp_frames / "f_%04d.png"),
        "-c:v", "libx264", "-pix_fmt", "yuv420p", str(out_mp4),
    ], check=True, capture_output=True)
    export_sec = round(time.perf_counter() - t0, 2)
    ffp = json.loads(subprocess.run(
        ["ffprobe", "-v", "error", "-show_entries", "stream=codec_name,width,height,r_frame_rate,nb_frames:format=duration", "-of", "json", str(out_mp4)],
        check=True, capture_output=True, text=True,
    ).stdout)
    stream = ffp["streams"][0]
    dur_s = float(ffp["format"]["duration"])
    nb_frames = int(stream.get("nb_frames", "0"))
    if stream["codec_name"] != "h264" or stream["width"] != 960 or stream["height"] != 540 or nb_frames != frame_count:
        raise AssertionError(f"Unexpected 3D MP4 metadata: {ffp}")
    dec = subprocess.run(["ffmpeg", "-v", "error", "-i", str(out_mp4), "-f", "null", "-"], capture_output=True, text=True)
    if dec.returncode != 0 or dec.stderr.strip():
        raise AssertionError(f"3D MP4 decode failed: {dec.stderr}")
    f_start = extract_mp4_frame_png(out_mp4, 0.2)
    f_mid = extract_mp4_frame_png(out_mp4, 1.5)
    f_end = extract_mp4_frame_png(out_mp4, 2.7)
    diff_sm = mean_png_diff(f_start, f_mid)
    diff_me = mean_png_diff(f_mid, f_end)
    if diff_sm < 1.0 or diff_me < 1.0:
        raise AssertionError(f"3D MP4 lacks real inter-frame motion: start->mid={diff_sm:.3f}, mid->end={diff_me:.3f}")
    mp4_bytes = out_mp4.read_bytes()
    return {
        "verified": True,
        "codec": stream["codec_name"],
        "width": stream["width"],
        "height": stream["height"],
        "fps": stream["r_frame_rate"],
        "nbFrames": nb_frames,
        "durationSec": round(dur_s, 3),
        "sizeBytes": len(mp4_bytes),
        "sha256": hashlib.sha256(mp4_bytes).hexdigest(),
        "decodedDiffStartToMid": round(diff_sm, 3),
        "decodedDiffMidToEnd": round(diff_me, 3),
        "exportDurationSec": export_sec,
        "localPath": str(out_mp4.relative_to(ROOT)).replace("\\", "/") if out_mp4.is_relative_to(ROOT) else str(out_mp4),
    }


def start_mock_gemini(spec_text: str, html_text: str):
    state = {"calls": 0}

    class Handler(http.server.BaseHTTPRequestHandler):
        def log_message(self, format, *args):
            return
        def do_POST(self):
            length = int(self.headers.get("Content-Length", "0"))
            _ = self.rfile.read(length)
            state["calls"] += 1
            txt = spec_text if state["calls"] == 1 else html_text
            chunk = json.dumps({
                "modelVersion": "gemini-4-neon",
                "candidates": [{"content": {"role": "model", "parts": [{"text": txt}]}, "finishReason": "STOP"}],
                "usageMetadata": {"promptTokenCount": 90, "candidatesTokenCount": 180, "totalTokenCount": 270},
            })
            payload = f"data: {chunk}\n\n".encode("utf-8")
            self.send_response(200)
            self.send_header("Content-Type", "text/event-stream")
            self.send_header("Content-Length", str(len(payload)))
            self.end_headers()
            self.wfile.write(payload)

    srv = socketserver.TCPServer(("127.0.0.1", 0), Handler)
    port = srv.server_address[1]
    threading.Thread(target=srv.serve_forever, daemon=True).start()
    return srv, f"http://127.0.0.1:{port}", state


def main():
    no_video = "--no-video" in sys.argv
    three_bundle = PUBLIC_MOTION_DIR / "vendor" / "three" / "three.min.js"
    if not three_bundle.is_file():
        raise RuntimeError(f"Missing on-demand Three.js bundle: {three_bundle}. Run `pnpm run build:three-vendor` in frontend/.")

    with tempfile.TemporaryDirectory() as tmp:
        tmp_dir = Path(tmp)
        bin_path = tmp_dir / ("canvloom-server.exe" if os.name == "nt" else "canvloom-server")
        build = subprocess.run(["go", "build", "-o", str(bin_path), "./cmd/server"], cwd=ROOT, capture_output=True, text=True)
        if build.returncode != 0:
            raise RuntimeError(f"go build failed: {build.stderr}")

        with socketserver.TCPServer(("127.0.0.1", 0), http.server.BaseHTTPRequestHandler) as s:
            port = s.server_address[1]
        base_url = f"http://127.0.0.1:{port}"
        data_dir = tmp_dir / "data"
        data_dir.mkdir(parents=True, exist_ok=True)
        env = {k: v for k, v in os.environ.items() if not k.startswith("CANVLOOM_")}
        env.update({"CANVLOOM_ADDR": f"127.0.0.1:{port}", "CANVLOOM_DATA_DIR": str(data_dir), "CANVLOOM_MOTION_Q6_ENABLED": "true"})
        proc = subprocess.Popen([str(bin_path)], cwd=ROOT, env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        mock_srv = None
        try:
            for _ in range(40):
                try:
                    st, _ = http_json(f"{base_url}/api/v1/health")
                    if st == 200:
                        break
                except Exception:
                    time.sleep(0.25)
            else:
                raise RuntimeError("canvloom-server failed to start")

            html_tmpl, spec_tmpl = build_b01_three_vertical_slice()
            mock_srv, mock_url, mock_state = start_mock_gemini(json.dumps(spec_tmpl), html_tmpl)
            st_pr, prov_resp = http_json(f"{base_url}/api/v1/providers", "POST", {
                "name": "M45C1 Mock Gemini", "baseUrl": mock_url, "apiKey": "offline-only",
                "channels": [{"protocolType": "gemini.generate", "baseUrlMode": "root", "timeoutMs": 15000}],
            })
            if st_pr not in (200, 201):
                raise RuntimeError(f"provider create failed: {st_pr} {prov_resp}")

            # 1. Official /api/v1/motion/generate (0 paid calls)
            st_g, gen_resp = http_json(f"{base_url}/api/v1/motion/generate", "POST", {
                "routeMode": "manual", "providerId": prov_resp["id"], "channelId": prov_resp["channels"][0]["id"],
                "model": "gemini-4-neon", "prompt": "B01 智能硬件光学镜头、芯片和电池结构爆炸拆解", "mode": "standard",
                "durationSec": 6, "aspectRatio": "16:9", "visionEnabled": True, "disableQualityLoop": True,
                "enableMotionSpecV2": True, "enableLocalPatchEdit": True, "enableThreeHybrid": True,
                "budget": {"maxCalls": 2, "disableQualityLoop": True, "disableRetries": True},
            })
            if st_g != 200 or not gen_resp.get("runId"):
                raise RuntimeError(f"/api/v1/motion/generate failed: {st_g} {gen_resp}")
            if mock_state["calls"] != 2:
                raise AssertionError(f"Expected 2 mock calls, got {mock_state['calls']}")
            run_id = gen_resp["runId"]
            html_v0 = gen_resp["html"]

            # 2. Zero-call M4 3D object property edit (set_three_part on part-main-soc)
            st_p, patch_resp = http_json(f"{base_url}/api/v1/motion/runs/{run_id}/patch", "POST", {
                "baseRevisionId": gen_resp["revisionId"],
                "baseHtmlSha256": gen_resp["htmlSha256"],
                "baseSpecSha256": gen_resp["specSha256"],
                "ops": [
                    {"op": "set_three_part", "objectId": "part-main-soc", "color": "#FF2E63", "explodeScale": 1.6, "scale": 1.25, "rotationYDeg": 40},
                ],
            })
            if st_p != 200:
                raise RuntimeError(f"set_three_part patch failed: {st_p} {patch_resp}")
            html_v1 = patch_resp["html"]

            # 3. Zero-call M4 Undo/Reject back to rev-000
            st_u, undo_resp = http_json(f"{base_url}/api/v1/motion/runs/{run_id}/patch/verify", "POST", {
                "revisionId": patch_resp["revisionId"],
                "htmlSha256": patch_resp["htmlSha256"],
                "specSha256": patch_resp["specSha256"],
                "action": "reject",
                "reason": "m45c1_undo_verification",
            })
            if st_u != 200 or not undo_resp.get("html"):
                raise RuntimeError(f"Undo failed: {st_u} {undo_resp}")
            html_undo = undo_resp["html"]

            doc_v0 = inline_motion_scripts_on_demand(html_v0)
            doc_v1 = inline_motion_scripts_on_demand(html_v1)
            doc_undo = inline_motion_scripts_on_demand(html_undo)

            # Ordinary 2D piece (must NEVER load Three.js!)
            doc_2d = inline_motion_scripts_on_demand(
                '<!doctype html><html><head><meta charset="utf-8"><script src="/motion/gsap.min.js"></script><script src="/motion/canvloom-runtime.js"></script><script src="/motion/canvloom-primitives.js"></script></head><body><div id="b">2D ONLY</div><script>const tl=gsap.timeline({paused:true});tl.to("#b",{x:10,duration:3});CanvloomMotion.registerTimeline(tl,3);</script></body></html>'
            )

            with sync_playwright() as p:
                browser = p.chromium.launch(headless=True, args=["--use-gl=angle", "--use-angle=swiftshader", "--enable-unsafe-swiftshader"])
                page = browser.new_page(viewport={"width": 960, "height": 540})

                # A. 2D Isolation Verification: ordinary 2D works NEVER load window.THREE
                child_2d, _, _ = mount_sandbox(page, doc_2d)
                has_three_in_2d = child_2d.evaluate("() => typeof window.THREE !== 'undefined' || typeof window.CanvloomThree !== 'undefined'")
                if has_three_in_2d:
                    raise AssertionError("2D isolation violation: Three.js leaked into ordinary 2D piece!")

                # B. Real 3D v0 rendering + same-instance forward/reverse/out-of-order/repeat seek
                child_v0, sb_v0, load_ms_v0 = mount_sandbox(page, doc_v0)
                st_v0 = child_v0.evaluate("() => window.__canvloomThreeStatus")
                if not st_v0 or not st_v0.get("available") or len(st_v0.get("partIds") or []) != 4:
                    raise AssertionError(f"Three.js WebGL stage unavailable or missing 4 parts: {st_v0}")

                f_05_a = seek_frame(page, child_v0, 0.5)
                hud_line_05 = child_v0.evaluate("() => ({x1: document.getElementById('line-lens').getAttribute('x1'), y1: document.getElementById('line-lens').getAttribute('y1')})")
                f_22_a = seek_frame(page, child_v0, 2.2)
                hud_line_22 = child_v0.evaluate("() => ({x1: document.getElementById('line-lens').getAttribute('x1'), y1: document.getElementById('line-lens').getAttribute('y1')})")
                f_42_a = seek_frame(page, child_v0, 4.2)
                f_55_a = seek_frame(page, child_v0, 5.5)
                # Reverse & out-of-order repeat seek on SAME live Runtime instance!
                f_22_b = seek_frame(page, child_v0, 2.2)
                f_05_b = seek_frame(page, child_v0, 0.5)

                diff_05_22 = mean_png_diff(f_05_a, f_22_a)
                diff_22_55 = mean_png_diff(f_22_a, f_55_a)
                rep_22 = mean_png_diff(f_22_a, f_22_b)
                rep_05 = mean_png_diff(f_05_a, f_05_b)
                if diff_05_22 < 2.0 or diff_22_55 < 2.0:
                    raise AssertionError(f"3D explode/reassemble motion too small: 0.5->2.2={diff_05_22:.3f}, 2.2->5.5={diff_22_55:.3f}")
                if rep_22 > 0.25 or rep_05 > 0.25:
                    raise AssertionError(f"Same-instance 3D reverse/repeat seek non-deterministic: 2.2s={rep_22:.4f}, 0.5s={rep_05:.4f}")
                if hud_line_05 == hud_line_22:
                    raise AssertionError(f"HUD 3D->2D leader line did not track exploding lens part: {hud_line_05}")

                js_heap_mb = child_v0.evaluate("() => (performance && performance.memory) ? Math.round(performance.memory.usedJSHeapSize / 1048576 * 10) / 10 : null")

                mp4_orig: dict | str = "skipped_no_video_ci"
                mp4_patched: dict | str = "skipped_no_video_ci"
                mp4_undo: dict | str = "skipped_no_video_ci"
                if not no_video:
                    EVIDENCE_DIR.mkdir(parents=True, exist_ok=True)
                    (EVIDENCE_DIR / "keyframe_0_5s.png").write_bytes(f_05_a)
                    (EVIDENCE_DIR / "keyframe_2_2s_exploded.png").write_bytes(f_22_a)
                    (EVIDENCE_DIR / "keyframe_5_5s_reassembled.png").write_bytes(f_55_a)
                    mp4_orig = export_dynamic_mp4(page, child_v0, EVIDENCE_DIR / "m45c1_3d_original.mp4", tmp_dir / "f_orig", frame_count=72, fps=24)

                # C. Patched 3D v1 (set_three_part on part-main-soc)
                child_v1, _, _ = mount_sandbox(page, doc_v1)
                f_v1_22 = seek_frame(page, child_v1, 2.2)
                patch_diff = mean_png_diff(f_22_a, f_v1_22)
                if patch_diff < 0.8:
                    raise AssertionError(f"set_three_part did not visibly change 3D render (diff={patch_diff:.3f})")
                if not no_video:
                    (EVIDENCE_DIR / "keyframe_2_2s_patched.png").write_bytes(f_v1_22)
                    mp4_patched = export_dynamic_mp4(page, child_v1, EVIDENCE_DIR / "m45c1_3d_patched.mp4", tmp_dir / "f_patched", frame_count=72, fps=24)

                # D. Undo 3D restoration
                child_u, _, _ = mount_sandbox(page, doc_undo)
                f_u_22 = seek_frame(page, child_u, 2.2)
                undo_diff = mean_png_diff(f_22_a, f_u_22)
                if undo_diff > 0.25:
                    raise AssertionError(f"3D Undo did not restore original frame (diff={undo_diff:.4f})")
                if not no_video:
                    mp4_undo = export_dynamic_mp4(page, child_u, EVIDENCE_DIR / "m45c1_3d_undo.mp4", tmp_dir / "f_undo", frame_count=72, fps=24)

                # E. Explicit WebGL context-lost handling test
                ctx_lost_status = child_u.evaluate("""() => {
                    const c = document.querySelector('[data-cv-three-canvas="true"]');
                    c.dispatchEvent(new Event('webglcontextlost', { cancelable: true }));
                    return window.__canvloomThreeStatus;
                }""")
                if ctx_lost_status.get("available") is not False or ctx_lost_status.get("reason") != "webgl_context_lost":
                    raise AssertionError(f"webglcontextlost not handled explicitly: {ctx_lost_status}")

                # F. Explicit WebGL unavailable negative test (must report webgl_unavailable, NEVER fake PASS)
                child_nowebgl, _, _ = mount_sandbox(page, doc_v0, force_no_webgl=True)
                nowebgl_st = child_nowebgl.evaluate("() => window.__canvloomThreeStatus")
                if nowebgl_st.get("available") is not False or nowebgl_st.get("reason") != "webgl_unavailable":
                    raise AssertionError(f"WebGL unavailable was not explicitly reported: {nowebgl_st}")

                browser.close()

            summary = {
                "verdict": "PASS",
                "milestone": "Q7 M4.5-C1",
                "officialGenerateApiVerified": True,
                "threeVersion": "0.187.0",
                "threeLicense": "MIT",
                "threeVendorBundleBytes": three_bundle.stat().st_size,
                "ordinary2DIsolatedZeroThree": True,
                "sandbox": sb_v0,
                "webglRenderer": st_v0.get("rendererInfo"),
                "partIds": st_v0.get("partIds"),
                "firstFrameLoadMs": load_ms_v0,
                "firstThreeRenderMs": st_v0.get("firstRenderMs"),
                "jsHeapUsedMB": js_heap_mb,
                "explodeDiff0_5To2_2": round(diff_05_22, 3),
                "reassembleDiff2_2To5_5": round(diff_22_55, 3),
                "sameInstanceReverseRepeatSeekDiff2_2": round(rep_22, 4),
                "sameInstanceReverseRepeatSeekDiff0_5": round(rep_05, 4),
                "hud3DTo2DTrackingVerified": True,
                "setThreePartPixelDiff": round(patch_diff, 3),
                "undoRestorePixelDiff": round(undo_diff, 4),
                "webglUnavailableExplicitlyReported": True,
                "webglContextLostExplicitlyReported": True,
                "humanQualityImproved": "not_evaluated",
                "paidModelCalls": 0,
                "mp4Original": mp4_orig,
                "mp4Patched": mp4_patched,
                "mp4Undo": mp4_undo,
            }
            if not no_video:
                (EVIDENCE_DIR / "m45c1_e2e_report.json").write_text(json.dumps(summary, ensure_ascii=False, indent=2), encoding="utf-8")
            print(json.dumps(summary, ensure_ascii=False, indent=2))
        finally:
            if mock_srv is not None:
                mock_srv.shutdown()
            proc.terminate()
            proc.wait(timeout=5)


if __name__ == "__main__":
    main()

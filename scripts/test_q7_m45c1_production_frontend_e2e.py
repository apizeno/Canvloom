#!/usr/bin/env python3
"""Q7 M4.5-C1 Official Production Frontend Path E2E (P0-22 / P0-23 / P0-24 / P1-29 / P1-30).

Zero paid model calls. Reuses the REAL Q7 P0-04 compile-time Q7ProductionHarness bundle
(VITE_ENABLE_Q7_HARNESS=true, never mutating frontend/dist) and exercises the REAL production chain:
  1. Official generateMotionApi (with enableThreeHybrid=true -> verifies 3D Planning/Implementing contracts);
  2. Official sandboxMaterializer.ts (on-demand Three.js inlining; 0 Three.js for 2D);
  3. Official MotionPlayer.tsx (real preview + WebGL2 unavailable INVALID_RENDER alert propagation);
  4. Official canvloom-runtime.js postMessage frame capture protocol & runtimeProbe.ts;
  5. Official motionExporter.ts + /api/v1/motion/export-mp4 + FFmpeg (FULL 6.0s 960x540 24fps 144-frame MP4
     in full local mode; 1.0s 24-frame official export in --ci-light mode);
  6. 3D-only region crop motion verification (proves real 3D geometry moved, NOT just 2D HUD!);
  7. P0-24 real Runtime Probe -> /patch (set_three_part) -> /patch/verify (action='verify') -> /rollback (Undo);
  8. P1-29 non-full-duration lifecycle gating (part-battery-pack lifecycle [1.0, 5.0]) & shared-material isolation;
  9. P1-30 CanvloomThree.disposeAll() resource & callback cleanup.
"""

from __future__ import annotations

import hashlib
import http.server
import json
import os
import shutil
import socket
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
FRONTEND_DIR = ROOT / "frontend"
EVIDENCE_DIR = ROOT / "data" / "motion-quality" / "q7-m45c1-prod-6s-evidence"
_NO_PROXY_OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def find_free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return int(s.getsockname()[1])


def build_harness_dist(out_dir: Path) -> Path:
    pnpm = "pnpm.cmd" if os.name == "nt" else "pnpm"
    env = os.environ.copy()
    env["VITE_ENABLE_Q7_HARNESS"] = "true"
    res = subprocess.run(
        [pnpm, "exec", "vite", "build", "--outDir", str(out_dir), "--emptyOutDir"],
        cwd=FRONTEND_DIR,
        env=env,
        capture_output=True,
        text=True,
        check=False,
    )
    if res.returncode != 0:
        raise RuntimeError(f"harness build failed:\n{res.stdout}\n{res.stderr}")
    return out_dir


def start_canvloom_server(
    bin_path: Path,
    data_dir: Path,
    static_dir: Path,
    log_path: Path,
    enable_q7_env: bool = True,
):
    port = find_free_port()
    env = {k: v for k, v in os.environ.items() if not k.startswith("CANVLOOM_")}
    env.update(
        {
            "CANVLOOM_ENV": "test",
            "CANVLOOM_ADDR": f"127.0.0.1:{port}",
            "CANVLOOM_DATA_DIR": str(data_dir),
            "CANVLOOM_DB_PATH": str(data_dir / "canvloom.db"),
            "CANVLOOM_ASSETS_DIR": str(data_dir / "assets"),
            "CANVLOOM_STATIC_DIR": str(static_dir),
            "CANVLOOM_MASTER_KEY": "q7-m45c1-prod-e2e-master-key",
        }
    )
    if enable_q7_env:
        env["CANVLOOM_MOTION_Q7_NATIVE_STYLEFRAME"] = "true"
        env["CANVLOOM_MOTION_Q7_MULTIMODAL_ASSETS"] = "true"
    log_file = open(log_path, "w", encoding="utf-8")
    proc = subprocess.Popen(
        [str(bin_path)],
        cwd=ROOT,
        env=env,
        stdout=log_file,
        stderr=subprocess.STDOUT,
        text=True,
    )
    base_url = f"http://127.0.0.1:{port}"
    for _ in range(40):
        try:
            st, _ = http_json(f"{base_url}/api/v1/health", timeout=2)
            if st == 200:
                return proc, log_file, base_url
        except Exception:
            pass
        time.sleep(0.25)
    proc.terminate()
    log_file.close()
    raise RuntimeError("Canvloom server failed to become healthy")


def extract_cropped_rgb24(mp4_path: Path, t_sec: float, crop_expr: str) -> bytes:
    res = subprocess.run(
        [
            "ffmpeg", "-v", "error", "-ss", f"{t_sec:.3f}", "-i", str(mp4_path),
            "-vf", f"crop={crop_expr}", "-frames:v", "1", "-f", "rawvideo", "-pix_fmt", "rgb24", "pipe:1",
        ],
        capture_output=True, check=True,
    )
    if len(res.stdout) == 0:
        raise AssertionError(f"Empty cropped RGB24 from {mp4_path} at {t_sec:.3f}s")
    return res.stdout


def mean_rgb_diff(a: bytes, b: bytes) -> float:
    if a == b:
        return 0.0
    if len(a) != len(b) or len(a) == 0:
        return 255.0
    return sum(abs(x - y) for x, y in zip(a, b)) / float(len(a))


def build_p022_b01_3d_piece() -> tuple[str, dict]:
    """B01 6-second 3D hardware teardown with non-full lifecycle [1.0, 5.0] on battery & shared material between housing & SoC."""
    html = """<!doctype html>
<html>
<head>
<meta charset="utf-8">
<script src="/motion/vendor/three/three.min.js"></script>
<script src="/motion/canvloom-three-bridge.js"></script>
<style>
  html, body { margin: 0; width: 100%; height: 100%; background: #070b14; overflow: hidden; font-family: "Segoe UI", system-ui, sans-serif; }
  #stage { position: relative; width: 960px; height: 540px; overflow: hidden; background: radial-gradient(circle at 45% 50%, #13203b 0%, #070b14 78%); }
  #three-mount { position: absolute; inset: 0; width: 960px; height: 540px; }
  #hud-svg { position: absolute; inset: 0; width: 960px; height: 540px; pointer-events: none; }
  .hud-card { position: absolute; padding: 6px 10px; border-radius: 6px; background: rgba(7, 11, 20, 0.86); border: 1px solid rgba(56, 189, 248, 0.55); color: #e2e8f0; font-size: 12px; line-height: 1.3; white-space: nowrap; }
  .hud-card strong { color: #38bdf8; display: block; font-size: 13px; }
  #hud-title { position: absolute; left: 28px; top: 20px; color: #f8fafc; font-size: 24px; font-weight: 700; letter-spacing: 0.04em; }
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
    <line id="line-lens" x1="0" y1="0" x2="690" y2="112" stroke="#38bdf8" stroke-width="1.5" stroke-dasharray="4 3" />
    <line id="line-soc" x1="0" y1="0" x2="690" y2="268" stroke="#f59e0b" stroke-width="1.5" stroke-dasharray="4 3" />
    <line id="line-bat" x1="0" y1="0" x2="690" y2="424" stroke="#10b981" stroke-width="1.5" stroke-dasharray="4 3" />
  </svg>
  <div id="hud-title" data-cv-obj="obj-hud-title" data-cv-role="headline" data-cv-text="obj-hud-title">OPTICAL CORE X1 · 6S PROD 3D</div>
  <div id="lbl-lens" class="hud-card" data-cv-obj="obj-lbl-lens" style="left:690px;top:92px;"><strong>OPTICAL LENS STACK</strong>7-Element Aspheric</div>
  <div id="lbl-soc" class="hud-card" data-cv-obj="obj-lbl-soc" style="left:690px;top:248px;border-color:rgba(245,158,11,0.65);"><strong style="color:#f59e0b;">MAIN SoC ENGINE</strong>4nm Neural ISP</div>
  <div id="lbl-bat" class="hud-card" data-cv-obj="obj-lbl-bat" style="left:690px;top:404px;border-color:rgba(16,185,129,0.65);"><strong style="color:#10b981;">BATTERY MODULE</strong>Lifecycle 1.0s–5.0s</div>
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

  scene.add(new THREE.AmbientLight(0xdbeafe, 0.8));
  const key = new THREE.DirectionalLight(0xffffff, 2.2);
  key.position.set(5, 7, 6);
  scene.add(key);
  const rim = new THREE.DirectionalLight(0x38bdf8, 1.5);
  rim.position.set(-6, 3, -4);
  scene.add(rim);

  const root = new THREE.Group();
  scene.add(root);

  // P1-29 Shared Material Fixture: housing & SoC initially share this EXACT material instance!
  const sharedAlloyMat = new THREE.MeshStandardMaterial({ color: 0x475569, metalness: 0.78, roughness: 0.28 });

  const housing = new THREE.Group();
  const housingMesh = new THREE.Mesh(new THREE.BoxGeometry(2.7, 1.8, 0.26), sharedAlloyMat);
  housingMesh.name = 'housing-mesh';
  housing.add(housingMesh);
  housing.position.set(-0.35, 0, 0.35);
  root.add(housing);

  const lens = new THREE.Group();
  const barrel = new THREE.Mesh(
    new THREE.CylinderGeometry(0.46, 0.52, 0.55, 36),
    new THREE.MeshStandardMaterial({ color: 0x1e293b, metalness: 0.85, roughness: 0.25 })
  );
  barrel.rotation.x = Math.PI / 2;
  lens.add(barrel);
  const glass = new THREE.Mesh(
    new THREE.SphereGeometry(0.42, 28, 20, 0, Math.PI * 2, 0, Math.PI * 0.45),
    new THREE.MeshPhysicalMaterial({ color: 0x38bdf8, metalness: 0.1, roughness: 0.05, clearcoat: 1.0, transparent: true, opacity: 0.88 })
  );
  glass.rotation.x = Math.PI / 2;
  glass.position.z = 0.2;
  lens.add(glass);
  lens.position.set(-0.65, 0.12, 0.65);
  root.add(lens);

  const soc = new THREE.Group();
  const socMesh = new THREE.Mesh(new THREE.BoxGeometry(1.4, 1.1, 0.16), sharedAlloyMat);
  socMesh.name = 'soc-mesh';
  soc.add(socMesh);
  soc.position.set(-0.35, 0, 0.0);
  root.add(soc);

  const bat = new THREE.Group();
  const batMesh = new THREE.Mesh(
    new THREE.BoxGeometry(2.3, 1.4, 0.24),
    new THREE.MeshStandardMaterial({ color: 0x10b981, metalness: 0.45, roughness: 0.36 })
  );
  bat.add(batMesh);
  bat.position.set(-0.35, 0, -0.45);
  root.add(bat);

  window.__CV_TEST_MESHES__ = { housingMesh: housingMesh, socMesh: socMesh };

  stage.registerPart('part-housing-shell', housing, { explodeOffset: [0, 0, 0.75], lifecycle: [0, 6] });
  stage.registerPart('part-optical-lens', lens, { explodeOffset: [-0.2, 0.25, 1.85], lifecycle: [0, 6] });
  stage.registerPart('part-main-soc', soc, { explodeOffset: [0.15, 0, -0.05], lifecycle: [0, 6] });
  // P1-29 non-full-duration lifecycle [1.0, 5.0]
  stage.registerPart('part-battery-pack', bat, { explodeOffset: [0.1, -0.2, -1.35], lifecycle: [1.0, 5.0] });

  const state = { explode: 0, yaw: -0.45, pitch: 0.22, dist: 5.8 };
  tl.to(state, { explode: 1.0, yaw: 0.58, pitch: 0.30, dist: 6.3, duration: 2.2, ease: 'power2.inOut' }, 0.3);
  tl.to(state, { yaw: 1.02, pitch: 0.16, dist: 6.0, duration: 1.6, ease: 'sine.inOut' }, 2.5);
  tl.to(state, { explode: 0.0, yaw: -0.25, pitch: 0.24, dist: 5.5, duration: 1.6, ease: 'power2.inOut' }, 4.2);

  const lineLens = document.getElementById('line-lens');
  const lineSoc = document.getElementById('line-soc');
  const lineBat = document.getElementById('line-bat');
  const lblBat = document.getElementById('lbl-bat');

  stage.bindToTimeline(tl, 6, function (_t, api) {
    api.setPartExplode('part-housing-shell', state.explode);
    api.setPartExplode('part-optical-lens', state.explode);
    api.setPartExplode('part-main-soc', state.explode);
    api.setPartExplode('part-battery-pack', state.explode);
    root.rotation.y = state.yaw * 0.35;
    api.camera.position.set(
      Math.sin(state.yaw) * state.dist,
      Math.sin(state.pitch) * state.dist * 0.7,
      Math.cos(state.yaw) * state.dist
    );
    api.camera.lookAt(-0.35, 0, 0);
    api.camera.updateMatrixWorld();
    scene.updateMatrixWorld(true);

    const pLens = api.projectToScreen('part-optical-lens');
    const pSoc = api.projectToScreen('part-main-soc');
    const pBat = api.projectToScreen('part-battery-pack');
    if (pLens && lineLens) { lineLens.setAttribute('x1', pLens.x); lineLens.setAttribute('y1', pLens.y); }
    if (pSoc && lineSoc) { lineSoc.setAttribute('x1', pSoc.x); lineSoc.setAttribute('y1', pSoc.y); }
    if (pBat && lineBat) {
      lineBat.setAttribute('x1', pBat.x);
      lineBat.setAttribute('y1', pBat.y);
      lineBat.style.opacity = pBat.visible ? '1' : '0';
      if (lblBat) lblBat.style.opacity = pBat.visible ? '1' : '0.15';
    }
  });
})();
</script>
</body>
</html>"""

    spec_obj = {
        "schemaVersion": "2.0",
        "title": "B01 Optical Core X1 6s Prod 3D",
        "intent": {"type": "product-show", "objective": "B01 6s optical lens, SoC, and battery 3D teardown"},
        "canvas": {"width": 960, "height": 540, "fps": 24, "duration": 6},
        "seed": 42,
        "artDirection": {
            "concept": "Precision studio 3D hardware teardown",
            "palette": ["#070B14", "#38BDF8", "#F59E0B", "#10B981"],
            "typography": "Clean geometric technical HUD",
            "composition": "3D exploded hardware left-center, HUD callouts right",
            "motionLanguage": "True 3D camera orbit + part explode/reassemble + HUD tracking",
        },
        "scenes": [{
            "id": "s01", "start": 0, "end": 6, "purpose": "Hardware teardown",
            "visual": "True Three.js PBR assembly", "engine": "three-hybrid", "primitives": ["cameraPush"],
            "objects": [
                {"id": "part-housing-shell", "label": "CNC Housing", "role": "diagram_part", "renderKind": "three_object", "lifecycle": [0, 6], "editableProps": ["set_three_part", "visibility"]},
                {"id": "part-optical-lens", "label": "Optical Lens", "role": "hero_subject", "renderKind": "three_object", "lifecycle": [0, 6], "editableProps": ["set_three_part", "visibility"]},
                {"id": "part-main-soc", "label": "Main SoC", "role": "diagram_part", "renderKind": "three_object", "lifecycle": [0, 6], "editableProps": ["set_three_part", "visibility"]},
                {"id": "part-battery-pack", "label": "Battery Pack", "role": "diagram_part", "renderKind": "three_object", "lifecycle": [1.0, 5.0], "editableProps": ["set_three_part", "visibility"]},
                {"id": "obj-hud-title", "label": "HUD Title", "role": "headline", "renderKind": "html", "lifecycle": [0, 6], "copyText": "OPTICAL CORE X1 · 6S PROD 3D", "editableProps": ["text"]},
            ],
        }],
    }
    return html, spec_obj


def http_json(url: str, method: str = "GET", payload: dict | None = None, timeout: int = 30) -> tuple[int, dict]:
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    req = urllib.request.Request(url, data=data, method=method)
    if data is not None:
        req.add_header("Content-Type", "application/json")
    try:
        with _NO_PROXY_OPENER.open(req, timeout=timeout) as resp:
            return resp.status, json.loads(resp.read().decode("utf-8"))
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read().decode("utf-8") or "{}")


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


def verify_mp4_3d_motion(mp4_path: Path, expected_frames: int, expected_dur: float) -> dict:
    ffp = json.loads(subprocess.run(
        ["ffprobe", "-v", "error", "-show_entries", "stream=codec_name,width,height,r_frame_rate,nb_frames:format=duration", "-of", "json", str(mp4_path)],
        check=True, capture_output=True, text=True,
    ).stdout)
    st = ffp["streams"][0]
    dur = float(ffp["format"]["duration"])
    nb = int(st.get("nb_frames", "0"))
    if st["codec_name"] != "h264" or st["width"] != 960 or st["height"] != 540 or st["r_frame_rate"] != "24/1":
        raise AssertionError(f"Unexpected MP4 stream metadata: {ffp}")
    if nb != expected_frames or abs(dur - expected_dur) > 0.15:
        raise AssertionError(f"Expected {expected_frames} frames / {expected_dur}s, got nb_frames={nb} dur={dur}")
    dec = subprocess.run(["ffmpeg", "-v", "error", "-i", str(mp4_path), "-f", "null", "-"], capture_output=True, text=True)
    if dec.returncode != 0 or dec.stderr.strip():
        raise AssertionError(f"MP4 decode failed: {dec.stderr}")

    # P0-22: Verify real motion specifically inside the 3D-ONLY canvas region (x=80..620, y=90..490, excluding HUD title & right cards!)
    t_a = 0.2
    t_b = min(2.4, max(t_a + 0.3, expected_dur - 0.25)) if expected_dur < 4.0 else 2.4
    t_c = max(t_b + 0.1, expected_dur - 0.15) if expected_dur < 4.0 else max(t_b + 0.2, expected_dur - 0.3)
    rgb_a = extract_cropped_rgb24(mp4_path, t_a, "540:400:80:90")
    rgb_b = extract_cropped_rgb24(mp4_path, t_b, "540:400:80:90")
    rgb_c = extract_cropped_rgb24(mp4_path, t_c, "540:400:80:90")
    diff_3d_ab = mean_rgb_diff(rgb_a, rgb_b)
    diff_3d_bc = mean_rgb_diff(rgb_b, rgb_c)
    if diff_3d_ab < 2.0:
        raise AssertionError(f"3D-only region lacks real motion ({t_a}s -> {t_b}s diff={diff_3d_ab:.3f})")

    # Also verify HUD region (right cards x=685..940, y=85..470) is present & non-blank
    hud_rgb = extract_cropped_rgb24(mp4_path, t_b, "255:385:685:85")
    hud_nonzero = sum(1 for v in hud_rgb if v > 25) / float(len(hud_rgb))
    if hud_nonzero < 0.05:
        raise AssertionError(f"2D HUD region appears blank in exported MP4 (nonzero={hud_nonzero:.4f})")

    raw = mp4_path.read_bytes()
    return {
        "verified": True,
        "codec": st["codec_name"],
        "width": st["width"],
        "height": st["height"],
        "fps": st["r_frame_rate"],
        "nbFrames": nb,
        "durationSec": round(dur, 3),
        "sizeBytes": len(raw),
        "sha256": hashlib.sha256(raw).hexdigest(),
        "threeDOnlyCropDiffStartToMid": round(diff_3d_ab, 3),
        "threeDOnlyCropDiffMidToEnd": round(diff_3d_bc, 3),
        "hudRegionNonBlankRatio": round(hud_nonzero, 4),
    }


def main():
    ci_light = "--ci-light" in sys.argv
    export_dur = 2 if ci_light else 6
    expected_frames = 48 if ci_light else 144

    tmp_work = Path(tempfile.mkdtemp(prefix="canvloom-m45c1-prod-"))
    bin_path = tmp_work / ("canvloom-server.exe" if os.name == "nt" else "canvloom-server")
    subprocess.run(["go", "build", "-o", str(bin_path), "./cmd/server"], cwd=ROOT, check=True)
    harness_dist = build_harness_dist(tmp_work / "harness-dist")

    mock_srv = None
    server_proc = None
    server_log = None
    try:
        data_dir = tmp_work / "iso-data"
        data_dir.mkdir(parents=True, exist_ok=True)
        server_proc, server_log, base_url = start_canvloom_server(
            bin_path, data_dir, harness_dist, tmp_work / "server.log", enable_q7_env=True
        )
        html_tmpl, spec_tmpl = build_p022_b01_3d_piece()
        mock_srv, mock_url, mock_state = start_mock_gemini(json.dumps(spec_tmpl), html_tmpl)
        st_pr, prov_resp = http_json(f"{base_url}/api/v1/providers", "POST", {
            "name": "M45C1 Prod Mock", "baseUrl": mock_url, "apiKey": "offline-only",
            "channels": [{"protocolType": "gemini.generate", "baseUrlMode": "root", "timeoutMs": 15000}],
        })
        if st_pr not in (200, 201):
            raise RuntimeError(f"provider create failed: {st_pr} {prov_resp}")

        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True, args=["--use-gl=angle", "--use-angle=swiftshader", "--enable-unsafe-swiftshader"])
            page = browser.new_page(viewport={"width": 1280, "height": 800})
            page.goto(f"{base_url}/?__q7_harness=1", wait_until="networkidle")
            page.wait_for_function("() => Boolean(window.__Q7_PROD_HARNESS__)")

            # 1. Official generateMotionApi via Q7ProductionHarness
            gen_res = page.evaluate(
                """async (args) => await window.__Q7_PROD_HARNESS__.generate({
                    prompt: "B01 智能硬件光学镜头、芯片和电池结构爆炸拆解",
                    mode: "standard", durationSec: 6, aspectRatio: "16:9",
                    routeMode: "manual", providerId: args.pid, channelId: args.cid, model: "gemini-4-neon",
                    visionEnabled: true, disableQualityLoop: true,
                    enableMotionSpecV2: true, enableLocalPatchEdit: true, enableThreeHybrid: true,
                    budget: { maxCalls: 2, disableQualityLoop: true, disableRetries: true }
                })""",
                {"pid": prov_resp["id"], "cid": prov_resp["channels"][0]["id"]},
            )
            if mock_state["calls"] != 2:
                raise AssertionError(f"Expected 2 mock calls, got {mock_state['calls']}")
            if not (gen_res.get("q7Flags") or {}).get("activeInRun", {}).get("threeHybrid"):
                raise AssertionError(f"Expected q7Flags.activeInRun.threeHybrid=True, got {gen_res.get('q7Flags')}")

            # 2. Official MotionPlayer.tsx + sandboxMaterializer.ts preview mount
            t_load0 = time.perf_counter()
            page.evaluate(
                """(g) => window.__Q7_PROD_HARNESS__.setPlayerPayload({
                    html: g.html, assetManifest: g.assetManifest || [], durationSec: 6
                })""",
                gen_res,
            )
            page.wait_for_selector("iframe[sandbox='allow-scripts']", timeout=15000)
            child = None
            for _ in range(80):
                if len(page.frames) >= 2:
                    child = page.frames[1]
                    try:
                        if child.evaluate("() => Boolean(window.__canvloomThreeStatus && window.__canvloomThreeStatus.available)"):
                            break
                    except Exception:
                        pass
                time.sleep(0.1)
            if child is None:
                raise RuntimeError("Official MotionPlayer iframe failed to initialize Three.js")
            real_player_load_ms = round((time.perf_counter() - t_load0) * 1000.0, 1)

            # 3. P1-29 Lifecycle gating check (part-battery-pack lifecycle [1.0, 5.0])
            lc_check = child.evaluate("""() => {
                window.__canvloomMotion.seek(0.4);
                const s04 = window.__canvloomThreeStatus.partStates['part-battery-pack'];
                window.__canvloomMotion.seek(2.2);
                const s22 = window.__canvloomThreeStatus.partStates['part-battery-pack'];
                window.__canvloomMotion.seek(5.5);
                const s55 = window.__canvloomThreeStatus.partStates['part-battery-pack'];
                return { s04, s22, s55 };
            }""")
            if lc_check["s04"]["visible"] is not False or lc_check["s22"]["visible"] is not True or lc_check["s55"]["visible"] is not False:
                raise AssertionError(f"P1-29 lifecycle gating failed: {lc_check}")

            # Capture real pre-patch beforeProbe from official MotionPlayer iframe (P0-25 shared Studio verify flow!)
            before_probe = page.evaluate("""async () => {
                const iframe = document.querySelector("iframe[sandbox='allow-scripts']");
                return await window.__Q7_PROD_HARNESS__.probe(iframe, { runSessionId: "m45c1-prod", timeSec: 2.2 });
            }""")

            # 4. Official motionExporter.ts + /api/v1/motion/export-mp4 (FULL 6s 144 frames locally!)
            t_exp0 = time.perf_counter()
            exp_orig = page.evaluate(
                """async (args) => await window.__Q7_PROD_HARNESS__.exportVideo({
                    html: args.html, assetManifest: args.manifest, durationSec: args.dur, title: "m45c1_prod_orig"
                })""",
                {"html": gen_res["html"], "manifest": gen_res.get("assetManifest") or [], "dur": export_dur},
            )
            export_orig_sec = round(time.perf_counter() - t_exp0, 2)
            orig_mp4_bytes = _NO_PROXY_OPENER.open(f"{base_url}{exp_orig['downloadUrl']}", timeout=30).read()
            orig_mp4_path = (EVIDENCE_DIR / "m45c1_prod_6s_original.mp4") if not ci_light else (tmp_work / "m45c1_ci_orig.mp4")
            orig_mp4_path.parent.mkdir(parents=True, exist_ok=True)
            orig_mp4_path.write_bytes(orig_mp4_bytes)
            orig_mp4_ev = verify_mp4_3d_motion(orig_mp4_path, expected_frames, float(export_dur))
            orig_mp4_ev["exportDurationSec"] = export_orig_sec

            # 5. P0-24 + P1-29: Zero-call set_three_part on part-main-soc (shared material!) + visible=true on battery -> verify shared material isolated & lifecycle still hides battery at 0.4s!
            st_p, patch_resp = http_json(f"{base_url}/api/v1/motion/runs/{gen_res['runId']}/patch", "POST", {
                "baseRevisionId": gen_res["revisionId"],
                "baseHtmlSha256": gen_res["htmlSha256"],
                "baseSpecSha256": gen_res["specSha256"],
                "ops": [
                    {"op": "set_three_part", "objectId": "part-main-soc", "color": "#FF2E63", "explodeScale": 1.6, "rotationYDeg": 40},
                    {"op": "set_three_part", "objectId": "part-battery-pack", "visible": True},
                ],
            })
            if st_p != 200:
                raise RuntimeError(f"set_three_part patch failed: {st_p} {patch_resp}")

            # Mount patched HTML in real MotionPlayer & run official runtimeProbe!
            page.evaluate(
                """(p) => window.__Q7_PROD_HARNESS__.setPlayerPayload({
                    html: p.html, assetManifest: p.assetManifest || [], durationSec: 6
                })""",
                patch_resp,
            )
            time.sleep(0.6)
            child_p = page.frames[1]
            for _ in range(60):
                try:
                    if child_p.evaluate("() => Boolean(window.__canvloomThreeStatus && window.__canvloomThreeStatus.available && window.__CV_TEST_MESHES__)"):
                        break
                except Exception:
                    pass
                time.sleep(0.1)

            mat_and_lc = child_p.evaluate("""() => {
                window.__canvloomMotion.seek(0.4);
                const batAt04 = window.__canvloomThreeStatus.partStates['part-battery-pack'].visible;
                window.__canvloomMotion.seek(2.2);
                const m = window.__CV_TEST_MESHES__;
                return {
                    batAt04: batAt04,
                    housingHex: '#' + m.housingMesh.material.color.getHexString(),
                    socHex: '#' + m.socMesh.material.color.getHexString(),
                    sameMaterialInstance: m.housingMesh.material === m.socMesh.material
                };
            }""")
            if mat_and_lc["batAt04"] is not False:
                raise AssertionError(f"P1-29 violation: visible=true override forced battery visible outside lifecycle: {mat_and_lc}")
            if mat_and_lc["sameMaterialInstance"] or mat_and_lc["housingHex"].lower() == mat_and_lc["socHex"].lower() or mat_and_lc["socHex"].lower() != "#ff2e63":
                raise AssertionError(f"P1-29 shared-material isolation failed: {mat_and_lc}")

            # P0-25: Official runtimeProbe.ts -> buildMotionPatchVerifyRequest -> verifyMotionPatchRunApi
            # (ZERO manual threeStatus assembly in Python — exercises the exact same TS code as MotionStudio.tsx!)
            ver_resp = page.evaluate(
                """async (args) => {
                    const iframe = document.querySelector("iframe[sandbox='allow-scripts']");
                    const afterProbe = await window.__Q7_PROD_HARNESS__.probe(iframe, { runSessionId: "m45c1-prod", timeSec: 2.2 });
                    return await window.__Q7_PROD_HARNESS__.verifyPatchViaOfficialFlow(args.runId, {
                        revisionId: args.revisionId,
                        htmlSha256: args.htmlSha256,
                        specSha256: args.specSha256,
                        runSessionId: "m45c1-prod",
                        jsErrors: [],
                        blankFrameCount: 0,
                        beforeProbes: [args.beforeProbe],
                        afterProbes: [afterProbe],
                    });
                }""",
                {
                    "runId": gen_res["runId"],
                    "revisionId": patch_resp["revisionId"],
                    "htmlSha256": patch_resp["htmlSha256"],
                    "specSha256": patch_resp["specSha256"],
                    "beforeProbe": before_probe,
                },
            )
            if not ver_resp.get("verified") or ver_resp.get("rolledBack"):
                raise AssertionError(f"P0-25 official Studio verify flow failed: resp={ver_resp}")

            # P1-31: Browser negative tests for detached Object3D, aliased Object3D, and non-Object3D registration.
            p131_neg = child_p.evaluate("""() => {
                const div = document.createElement('div');
                document.body.appendChild(div);
                const stDet = window.CanvloomThree.createStage(div, { width: 160, height: 90 });
                const detachedMesh = new window.THREE.Mesh(new window.THREE.BoxGeometry(1,1,1), new window.THREE.MeshStandardMaterial());
                stDet.registerPart('part-detached', detachedMesh);
                const detRes = { available: stDet.getStatus().available, detachedPartIds: stDet.getStatus().detachedPartIds.slice(), reason: stDet.getStatus().reason };
                stDet.dispose();

                const stAlias = window.CanvloomThree.createStage(div, { width: 160, height: 90 });
                const sharedMesh = new window.THREE.Mesh(new window.THREE.BoxGeometry(1,1,1), new window.THREE.MeshStandardMaterial());
                stAlias.scene.add(sharedMesh);
                stAlias.registerPart('part-a', sharedMesh);
                stAlias.registerPart('part-b-alias', sharedMesh);
                const aliasRes = { available: stAlias.getStatus().available, aliasPartIds: stAlias.getStatus().aliasPartIds.slice(), reason: stAlias.getStatus().reason };
                stAlias.dispose();

                const stFake = window.CanvloomThree.createStage(div, { width: 160, height: 90 });
                stFake.registerPart('part-fake', { position: { clone: () => ({}) }, rotation: { clone: () => ({}) }, scale: { clone: () => ({}) } });
                const fakeRes = { available: stFake.getStatus().available, reason: stFake.getStatus().reason };
                stFake.dispose();
                div.remove();
                return { detRes, aliasRes, fakeRes };
            }""")
            if p131_neg["detRes"]["available"] or "part-detached" not in p131_neg["detRes"]["detachedPartIds"]:
                raise AssertionError(f"P1-31 detached Object3D not rejected: {p131_neg['detRes']}")
            if p131_neg["aliasRes"]["available"] or "part-b-alias" not in p131_neg["aliasRes"]["aliasPartIds"]:
                raise AssertionError(f"P1-31 aliased Object3D not rejected: {p131_neg['aliasRes']}")
            if p131_neg["fakeRes"]["available"] or p131_neg["fakeRes"]["reason"] != "non_object3d_registration":
                raise AssertionError(f"P1-31 non-Object3D not rejected: {p131_neg['fakeRes']}")

            # Export patched MP4 via official motionExporter (full 6s locally)
            patched_mp4_ev: dict | str = "skipped_ci_light"
            undo_mp4_ev: dict | str = "skipped_ci_light"
            if not ci_light:
                t_ep0 = time.perf_counter()
                exp_patched = page.evaluate(
                    """async (args) => await window.__Q7_PROD_HARNESS__.exportVideo({
                        html: args.html, assetManifest: args.manifest, durationSec: 6, title: "m45c1_prod_patched"
                    })""",
                    {"html": patch_resp["html"], "manifest": patch_resp.get("assetManifest") or []},
                )
                p_bytes = _NO_PROXY_OPENER.open(f"{base_url}{exp_patched['downloadUrl']}", timeout=30).read()
                p_path = EVIDENCE_DIR / "m45c1_prod_6s_patched.mp4"
                p_path.write_bytes(p_bytes)
                patched_mp4_ev = verify_mp4_3d_motion(p_path, 144, 6.0)
                patched_mp4_ev["exportDurationSec"] = round(time.perf_counter() - t_ep0, 2)

            # 6. Official Rollback (Undo) back to rev-000
            st_u, undo_resp = http_json(f"{base_url}/api/v1/motion/runs/{gen_res['runId']}/rollback", "POST", {
                "action": "select_revision", "targetRevisionId": gen_res["revisionId"],
            })
            if st_u != 200 or "cv-three-overrides" in undo_resp.get("html", ""):
                raise AssertionError(f"Undo rollback failed: st={st_u} resp={undo_resp}")

            if not ci_light:
                t_eu0 = time.perf_counter()
                exp_undo = page.evaluate(
                    """async (args) => await window.__Q7_PROD_HARNESS__.exportVideo({
                        html: args.html, assetManifest: args.manifest, durationSec: 6, title: "m45c1_prod_undo"
                    })""",
                    {"html": undo_resp["html"], "manifest": undo_resp.get("assetManifest") or []},
                )
                u_bytes = _NO_PROXY_OPENER.open(f"{base_url}{exp_undo['downloadUrl']}", timeout=30).read()
                u_path = EVIDENCE_DIR / "m45c1_prod_6s_undo.mp4"
                u_path.write_bytes(u_bytes)
                undo_mp4_ev = verify_mp4_3d_motion(u_path, 144, 6.0)
                undo_mp4_ev["exportDurationSec"] = round(time.perf_counter() - t_eu0, 2)

            # 7. P1-30 Disposal hygiene check inside real MotionPlayer iframe
            dispose_check = child_p.evaluate("""() => {
                const before = window.CanvloomThree.getActiveStageCount();
                window.CanvloomThree.disposeAll();
                const after = window.CanvloomThree.getActiveStageCount();
                const st = window.__canvloomThreeStatus;
                return { before, after, disposed: st.disposed, memoryInfo: st.memoryInfo };
            }""")
            if dispose_check["before"] < 1 or dispose_check["after"] != 0 or not dispose_check["disposed"]:
                raise AssertionError(f"P1-30 disposal failed: {dispose_check}")

            # 8. P0-23 Official motionExporter.ts REJECTION when WebGL2 is unavailable!
            broken_webgl_html = gen_res["html"].replace(
                "<head>",
                "<head><script>(function(){const o=HTMLCanvasElement.prototype.getContext;HTMLCanvasElement.prototype.getContext=function(t){if(String(t||'').toLowerCase().includes('webgl'))return null;return o.apply(this,arguments);};})();</script>",
                1,
            )
            export_err = page.evaluate(
                """async (html) => {
                    try {
                        await window.__Q7_PROD_HARNESS__.exportVideo({ html, assetManifest: [], durationSec: 1, title: "should_fail" });
                        return null;
                    } catch (e) {
                        return String(e && e.message ? e.message : e);
                    }
                }""",
                broken_webgl_html,
            )
            if not export_err or "Three.js runtime" not in export_err:
                raise AssertionError(f"P0-23 official motionExporter did not reject WebGL-unavailable 3D piece: got {export_err!r}")

            # Also verify official MotionPlayer displays INVALID_RENDER alert banner for WebGL-unavailable 3D piece!
            page.evaluate(
                """(html) => window.__Q7_PROD_HARNESS__.setPlayerPayload({ html, assetManifest: [], durationSec: 6 })""",
                broken_webgl_html,
            )
            page.wait_for_function("() => document.body.innerText.includes('Three.js')", timeout=8000)

            browser.close()

        summary = {
            "verdict": "PASS",
            "mode": "ci_light_2s_48f" if ci_light else "full_local_6s_144f",
            "officialProductionFrontendChainVerified": True,
            "officialMotionPlayerLoadMs": real_player_load_ms,
            "gpuVramUsageMB": "not_evaluated",
            "p023WebglFailureRejectedByMotionExporter": export_err,
            "p023WebglFailureSurfacedInMotionPlayer": True,
            "p024RuntimeProbeVerifyPassed": True,
            "p129LifecycleGatingVerified": True,
            "p129SharedMaterialIsolated": mat_and_lc,
            "p130DisposalVerified": dispose_check,
            "paidModelCalls": 0,
            "realModelAutonomous3DGeneration": "NOT_EVALUATED",
            "humanQualityImproved": "not_evaluated",
            "mp4Original": orig_mp4_ev,
            "mp4Patched": patched_mp4_ev,
            "mp4Undo": undo_mp4_ev,
        }
        if not ci_light:
            (EVIDENCE_DIR / "m45c1_prod_6s_report.json").write_text(json.dumps(summary, ensure_ascii=False, indent=2), encoding="utf-8")
        print(json.dumps(summary, ensure_ascii=False, indent=2))
    finally:
        if mock_srv is not None:
            mock_srv.shutdown()
        if server_proc is not None:
            server_proc.terminate()
            try:
                server_proc.wait(timeout=5)
            except Exception:
                server_proc.kill()
        if server_log is not None:
            server_log.close()
        shutil.rmtree(tmp_work, ignore_errors=True)


if __name__ == "__main__":
    main()

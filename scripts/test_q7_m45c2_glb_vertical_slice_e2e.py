#!/usr/bin/env python3
"""Q7 M4.5-C2 Official GLB Production Chain & Real Blender CLI E2E (P0-26 / P0-27 / P0-28).

Zero paid model calls. Zero PIL dependency (CI-safe).
Modes:
  - `--require-real-blender --blender-exe <path>`:
      STRICT real Blender CLI verification. Fails hard if Blender is missing, CLI fails,
      or GLB governance fails (NEVER falls back to Python GLB fixture!).
      Saves 6.0s 960x540 24fps 144-frame x3 MP4s + raw Blender GLB to:
      data/motion-quality/q7-m45c2-real-blender-6s-evidence/
  - `--ci-light` (GitHub Actions CI without Blender installed):
      Uses deterministic 4-part GLB fixture uploaded through POST /api/v1/assets/glb
      and exercises the EXACT same real server-returned AssetManifest flow (2s 48f MP4).

P0-27 Invariant:
  - ZERO hand-crafted glb_manifest_entry!
  - Preview, Patch, Undo, and Export ALL strictly consume the real server-returned
    `assetManifest` from `/api/v1/motion/generate`, `/patch`, and `/rollback`.
  - Includes negative unauthorized GLB materialization check & GLB reuse verification.
"""

from __future__ import annotations

import argparse
import hashlib
import http.server
import json
import math
import os
import shutil
import socket
import socketserver
import struct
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
FIXTURE_EVIDENCE_DIR = ROOT / "data" / "motion-quality" / "q7-m45c2-glb-6s-evidence"
REAL_BLENDER_EVIDENCE_DIR = ROOT / "data" / "motion-quality" / "q7-m45c2-real-blender-6s-evidence"
_NO_PROXY_OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def find_free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return int(s.getsockname()[1])


def http_req(
    url: str,
    method: str = "GET",
    body: bytes | None = None,
    content_type: str = "application/json",
    timeout: int = 30,
) -> tuple[int, dict]:
    req = urllib.request.Request(url, data=body, method=method)
    if body is not None:
        req.add_header("Content-Type", content_type)
    try:
        with _NO_PROXY_OPENER.open(req, timeout=timeout) as resp:
            raw = resp.read().decode("utf-8", errors="replace")
            return resp.status, json.loads(raw) if raw.strip() else {}
    except urllib.error.HTTPError as e:
        raw = e.read().decode("utf-8", errors="replace")
        try:
            return e.code, json.loads(raw) if raw.strip() else {}
        except Exception:
            return e.code, {"raw": raw}


def http_json(url: str, method: str = "GET", payload: dict | None = None, timeout: int = 30) -> tuple[int, dict]:
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    return http_req(url, method=method, body=data, content_type="application/json", timeout=timeout)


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
    enable_blender: bool = False,
    blender_exe: str = "",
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
            "CANVLOOM_MASTER_KEY": "q7-m45c2-glb-e2e-master-key",
            "CANVLOOM_MOTION_Q7_NATIVE_STYLEFRAME": "true",
            "CANVLOOM_MOTION_Q7_MULTIMODAL_ASSETS": "true",
        }
    )
    if enable_blender:
        env["CANVLOOM_ENABLE_BLENDER_EXTENSION"] = "true"
        if blender_exe:
            env["CANVLOOM_BLENDER_EXECUTABLE"] = blender_exe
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


def make_box_mesh(dx: float, dy: float, dz: float) -> tuple[list[float], list[float], list[int]]:
    hx, hy, hz = dx * 0.5, dy * 0.5, dz * 0.5
    faces = [
        ((0, 0, 1), [(-hx, -hy, hz), (hx, -hy, hz), (hx, hy, hz), (-hx, hy, hz)]),
        ((0, 0, -1), [(hx, -hy, -hz), (-hx, -hy, -hz), (-hx, hy, -hz), (hx, hy, -hz)]),
        ((1, 0, 0), [(hx, -hy, hz), (hx, -hy, -hz), (hx, hy, -hz), (hx, hy, hz)]),
        ((-1, 0, 0), [(-hx, -hy, -hz), (-hx, -hy, hz), (-hx, hy, hz), (-hx, hy, -hz)]),
        ((0, 1, 0), [(-hx, hy, hz), (hx, hy, hz), (hx, hy, -hz), (-hx, hy, -hz)]),
        ((0, -1, 0), [(-hx, -hy, -hz), (hx, -hy, -hz), (hx, -hy, hz), (-hx, -hy, hz)]),
    ]
    pos, nrm, idx = [], [], []
    vbase = 0
    for n, verts in faces:
        for v in verts:
            pos.extend(v)
            nrm.extend(n)
        idx.extend([vbase, vbase + 1, vbase + 2, vbase, vbase + 2, vbase + 3])
        vbase += 4
    return pos, nrm, idx


def make_cylinder_mesh(radius: float, depth: float, segs: int = 24) -> tuple[list[float], list[float], list[int]]:
    hz = depth * 0.5
    pos, nrm, idx = [], [], []
    vbase = 0
    for i in range(segs):
        a0, a1 = 2.0 * math.pi * i / segs, 2.0 * math.pi * (i + 1) / segs
        c0, s0, c1, s1 = math.cos(a0), math.sin(a0), math.cos(a1), math.sin(a1)
        pos.extend([c0 * radius, s0 * radius, -hz, c1 * radius, s1 * radius, -hz, c1 * radius, s1 * radius, hz, c0 * radius, s0 * radius, hz])
        nrm.extend([c0, s0, 0.0, c1, s1, 0.0, c1, s1, 0.0, c0, s0, 0.0])
        idx.extend([vbase, vbase + 1, vbase + 2, vbase, vbase + 2, vbase + 3])
        vbase += 4
    for zsign in (1.0, -1.0):
        center = vbase
        pos.extend([0.0, 0.0, zsign * hz])
        nrm.extend([0.0, 0.0, zsign])
        vbase += 1
        for i in range(segs):
            a = 2.0 * math.pi * i / segs
            pos.extend([math.cos(a) * radius, math.sin(a) * radius, zsign * hz])
            nrm.extend([0.0, 0.0, zsign])
        for i in range(segs):
            v1, v2 = center + 1 + i, center + 1 + ((i + 1) % segs)
            idx.extend([center, v1, v2] if zsign > 0 else [center, v2, v1])
        vbase += segs
    return pos, nrm, idx


def build_b01_fixture_glb() -> bytes:
    """CI-only fallback fixture GLB (NEVER used in --require-real-blender mode!)."""
    parts_def = [
        ("part-housing-shell", "box", (2.4, 1.45, 0.36), (0.0, 0.0, -0.25), (0.28, 0.34, 0.44, 1.0), 0.78, 0.28),
        ("part-optical-lens", "cyl", (0.58, 0.58, 0.62), (0.0, 0.12, 0.28), (0.18, 0.72, 0.96, 1.0), 0.22, 0.12),
        ("part-main-soc", "box", (0.95, 0.75, 0.18), (0.0, -0.05, 0.0), (0.08, 0.65, 0.42, 1.0), 0.65, 0.25),
        ("part-battery-pack", "box", (1.65, 0.85, 0.24), (0.0, -0.22, -0.08), (0.92, 0.62, 0.14, 1.0), 0.35, 0.42),
    ]
    bin_buf = bytearray()
    buffer_views, accessors, materials, meshes, nodes = [], [], [], [], []

    def append_bytes(raw: bytes, target: int) -> int:
        while len(bin_buf) % 4 != 0:
            bin_buf.append(0)
        off = len(bin_buf)
        bin_buf.extend(raw)
        bv_idx = len(buffer_views)
        buffer_views.append({"buffer": 0, "byteOffset": off, "byteLength": len(raw), "target": target})
        return bv_idx

    for idx_p, (pid, kind, dims, base_pos, rgba, met, rough) in enumerate(parts_def):
        pos, nrm, indices = make_cylinder_mesh(dims[0], dims[2]) if kind == "cyl" else make_box_mesh(dims[0], dims[1], dims[2])
        bv_pos = append_bytes(struct.pack(f"<{len(pos)}f", *pos), 34962)
        bv_nrm = append_bytes(struct.pack(f"<{len(nrm)}f", *nrm), 34962)
        bv_idx = append_bytes(struct.pack(f"<{len(indices)}H", *indices), 34963)
        xs, ys, zs = pos[0::3], pos[1::3], pos[2::3]
        acc_pos = len(accessors)
        accessors.append({"bufferView": bv_pos, "componentType": 5126, "count": len(pos) // 3, "type": "VEC3", "min": [min(xs), min(ys), min(zs)], "max": [max(xs), max(ys), max(zs)]})
        acc_nrm = len(accessors)
        accessors.append({"bufferView": bv_nrm, "componentType": 5126, "count": len(nrm) // 3, "type": "VEC3"})
        acc_idx = len(accessors)
        accessors.append({"bufferView": bv_idx, "componentType": 5123, "count": len(indices), "type": "SCALAR"})
        materials.append({"name": f"mat_{pid}", "pbrMetallicRoughness": {"baseColorFactor": list(rgba), "metallicFactor": met, "roughnessFactor": rough}})
        meshes.append({"name": f"mesh_{pid}", "primitives": [{"attributes": {"POSITION": acc_pos, "NORMAL": acc_nrm}, "indices": acc_idx, "material": idx_p}]})
        nodes.append({"name": pid, "mesh": idx_p, "translation": list(base_pos)})

    gltf = {
        "asset": {"version": "2.0", "generator": "Canvloom-M45C2-CI-Fixture"},
        "scene": 0,
        "scenes": [{"name": "B01_Hardware_Assembly", "nodes": list(range(len(nodes)))}],
        "nodes": nodes, "meshes": meshes, "materials": materials,
        "accessors": accessors, "bufferViews": buffer_views, "buffers": [{"byteLength": len(bin_buf)}],
    }
    json_bytes = json.dumps(gltf, separators=(",", ":")).encode("utf-8")
    while len(json_bytes) % 4 != 0:
        json_bytes += b" "
    while len(bin_buf) % 4 != 0:
        bin_buf.append(0)
    total_len = 12 + 8 + len(json_bytes) + 8 + len(bin_buf)
    return (
        struct.pack("<III", 0x46546C67, 2, total_len)
        + struct.pack("<II", len(json_bytes), 0x4E4F534A) + json_bytes
        + struct.pack("<II", len(bin_buf), 0x004E4942) + bytes(bin_buf)
    )


def build_c2_glb_piece(glb_asset_id: str, title_badge: str) -> tuple[str, dict]:
    html = f"""<!doctype html>
<html>
<head>
<meta charset="utf-8">
<script src="/motion/vendor/three/three.min.js"></script>
<script src="/motion/vendor/three/gltf-loader.min.js"></script>
<script src="/motion/canvloom-three-bridge.js"></script>
<style>
  html, body {{ margin: 0; width: 100%; height: 100%; background: #070b14; overflow: hidden; font-family: "Segoe UI", system-ui, sans-serif; }}
  #stage {{ position: relative; width: 960px; height: 540px; overflow: hidden; background: radial-gradient(circle at 44% 50%, #162442 0%, #070b14 78%); }}
  #three-mount {{ position: absolute; inset: 0; width: 960px; height: 540px; }}
  #hud-svg {{ position: absolute; inset: 0; width: 960px; height: 540px; pointer-events: none; }}
  .hud-card {{ position: absolute; padding: 6px 10px; border-radius: 6px; background: rgba(7, 11, 20, 0.86); border: 1px solid rgba(56, 189, 248, 0.55); color: #e2e8f0; font-size: 12px; line-height: 1.3; white-space: nowrap; }}
  .hud-card strong {{ color: #38bdf8; display: block; font-size: 13px; }}
  #hud-title {{ position: absolute; left: 28px; top: 20px; color: #f8fafc; font-size: 24px; font-weight: 700; letter-spacing: 0.04em; }}
</style>
</head>
<body>
<div id="stage" data-cv-scene="s01">
  <div id="three-mount"></div>
  <div id="cv-three-registry" hidden>
    <span data-cv-obj="part-housing-shell"></span>
    <span data-cv-obj="part-optical-lens"></span>
    <span data-cv-obj="part-main-soc"></span>
    <span data-cv-obj="part-battery-pack"></span>
  </div>
  <svg id="hud-svg" viewBox="0 0 960 540">
    <line id="lead-lens" x1="480" y1="270" x2="700" y2="120" stroke="#38bdf8" stroke-width="1.5" stroke-dasharray="4 3"/>
    <circle id="dot-lens" cx="480" cy="270" r="4" fill="#38bdf8"/>
    <line id="lead-soc" x1="480" y1="270" x2="700" y2="255" stroke="#10b981" stroke-width="1.5" stroke-dasharray="4 3"/>
    <circle id="dot-soc" cx="480" cy="270" r="4" fill="#10b981"/>
    <line id="lead-bat" x1="480" y1="270" x2="700" y2="395" stroke="#f59e0b" stroke-width="1.5" stroke-dasharray="4 3"/>
    <circle id="dot-bat" cx="480" cy="270" r="4" fill="#f59e0b"/>
  </svg>
  <div id="hud-title" data-cv-obj="obj-hud-title" data-cv-text="obj-hud-title">{title_badge}</div>
  <div id="card-lens" class="hud-card" style="left:700px;top:96px"><strong>OPTICAL LENS (GLB)</strong>6-Element Aspheric Barrel</div>
  <div id="card-soc" class="hud-card" style="left:700px;top:232px"><strong>NEURAL ISP SOC (GLB)</strong>4nm Real-Time Signal Core</div>
  <div id="card-bat" class="hud-card" style="left:700px;top:372px"><strong>SOLID BATTERY (GLB)</strong>4800mAh High-Density Cell</div>
</div>
<script>
(function() {{
  const THREE = window.THREE;
  const stage = window.CanvloomThree.createStage('#three-mount', {{ width: 960, height: 540, fov: 36 }});
  if (!stage.available) return;
  window.__CV_STAGE__ = stage;

  const scene = stage.scene;
  scene.add(new THREE.AmbientLight(0xdbeafe, 0.95));
  const key = new THREE.DirectionalLight(0xffffff, 2.4); key.position.set(4.5, 5.5, 6.0); scene.add(key);
  const rim = new THREE.DirectionalLight(0x38bdf8, 1.5); rim.position.set(-5.0, 2.5, -4.0); scene.add(rim);

  const glbUrl = "/api/v1/assets/{glb_asset_id}/content";
  const tl = gsap.timeline({{ paused: true }});
  const anim = {{ explode: 0, camAngle: -0.32, camDist: 5.5 }};
  tl.to(anim, {{ explode: 1.0, camAngle: 0.56, camDist: 6.2, duration: 2.2, ease: 'power2.inOut' }}, 0.8)
    .to(anim, {{ camAngle: 1.08, duration: 1.4, ease: 'sine.inOut' }}, 3.0)
    .to(anim, {{ explode: 0.0, camAngle: -0.22, camDist: 5.5, duration: 1.4, ease: 'power2.inOut' }}, 4.4);

  function frameFn(t, api) {{
    api.camera.position.set(Math.sin(anim.camAngle) * anim.camDist - 0.55, 1.3 + Math.sin(t * 0.65) * 0.22, Math.cos(anim.camAngle) * anim.camDist);
    api.camera.lookAt(-0.4, 0.0, 0.0);
    ['part-housing-shell', 'part-optical-lens', 'part-main-soc', 'part-battery-pack'].forEach((id) => api.setPartExplode(id, anim.explode));
    [['part-optical-lens','lead-lens','dot-lens'], ['part-main-soc','lead-soc','dot-soc'], ['part-battery-pack','lead-bat','dot-bat']].forEach(([pid, lid, did]) => {{
      const p = api.projectToScreen(pid);
      if (p) {{
        const line = document.getElementById(lid), dot = document.getElementById(did);
        if (line) {{ line.setAttribute('x1', String(p.x)); line.setAttribute('y1', String(p.y)); }}
        if (dot) {{ dot.setAttribute('cx', String(p.x)); dot.setAttribute('cy', String(p.y)); }}
      }}
    }});
  }}

  stage.loadGLBFromDataUrl(glbUrl, {{
    'part-housing-shell': {{ explodeOffset: [0, 0, -1.2], lifecycle: [0, 6] }},
    'part-optical-lens': {{ explodeOffset: [0, 0.15, 1.5], lifecycle: [0, 6] }},
    'part-main-soc': {{ explodeOffset: [-1.1, 0.2, 0.25], lifecycle: [0, 6] }},
    'part-battery-pack': {{ explodeOffset: [0.0, -1.15, -0.35], lifecycle: [0, 6] }}
  }}).then(function() {{
    stage.bindToTimeline(tl, 6, frameFn);
  }});
}})();
</script>
</body>
</html>"""

    spec_obj = {
        "schemaVersion": "2.0",
        "title": title_badge,
        "canvas": {"width": 960, "height": 540, "fps": 24, "duration": 6},
        "intent": {"type": "product-show", "objective": "Governed GLB 3D assembly loaded via Three.js GLTFLoader"},
        "artDirection": {"concept": "Dark studio precision 3D GLB teardown", "palette": ["#070B14", "#38BDF8", "#10B981", "#F59E0B"]},
        "scenes": [{
            "id": "s01", "start": 0, "end": 6, "purpose": "GLB Hardware Teardown",
            "visual": "Governed GLB 2.0 4-part PBR assembly via Three.js GLTFLoader", "engine": "three-hybrid", "primitives": ["cameraPush"],
            "objects": [
                {"id": "part-housing-shell", "label": "CNC Housing (GLB)", "role": "diagram_part", "renderKind": "three_object", "lifecycle": [0, 6], "editableProps": ["set_three_part", "visibility"]},
                {"id": "part-optical-lens", "label": "Optical Lens (GLB)", "role": "hero_subject", "renderKind": "three_object", "lifecycle": [0, 6], "editableProps": ["set_three_part", "visibility"]},
                {"id": "part-main-soc", "label": "Main SoC (GLB)", "role": "diagram_part", "renderKind": "three_object", "lifecycle": [0, 6], "editableProps": ["set_three_part", "visibility"]},
                {"id": "part-battery-pack", "label": "Battery Pack (GLB)", "role": "diagram_part", "renderKind": "three_object", "lifecycle": [0, 6], "editableProps": ["set_three_part", "visibility"]},
                {"id": "obj-hud-title", "label": "HUD Title", "role": "headline", "renderKind": "html", "lifecycle": [0, 6], "copyText": title_badge, "editableProps": ["text"]},
            ],
        }],
    }
    return html, spec_obj


def start_mock_gemini(spec_text: str, html_text: str):
    state = {"calls": 0}

    class Handler(http.server.BaseHTTPRequestHandler):
        def log_message(self, format, *args):
            return

        def do_POST(self):
            length = int(self.headers.get("Content-Length", "0"))
            _ = self.rfile.read(length)
            state["calls"] += 1
            text = spec_text if (state["calls"] % 2 == 1) else html_text
            evt = {"candidates": [{"content": {"parts": [{"text": text}]}, "finishReason": "STOP"}], "usageMetadata": {"promptTokenCount": 50, "candidatesTokenCount": 100, "totalTokenCount": 150}}
            payload = f"data: {json.dumps(evt)}\n\n".encode("utf-8")
            self.send_response(200)
            self.send_header("Content-Type", "text/event-stream")
            self.send_header("Content-Length", str(len(payload)))
            self.end_headers()
            self.wfile.write(payload)

    srv = socketserver.TCPServer(("127.0.0.1", 0), Handler)
    port = srv.server_address[1]
    threading.Thread(target=srv.serve_forever, daemon=True).start()
    return srv, f"http://127.0.0.1:{port}", state


def extract_cropped_rgb24(mp4_path: Path, t_sec: float, crop_expr: str) -> bytes:
    res = subprocess.run(
        ["ffmpeg", "-v", "error", "-ss", f"{t_sec:.3f}", "-i", str(mp4_path), "-vf", f"crop={crop_expr}", "-frames:v", "1", "-f", "rawvideo", "-pix_fmt", "rgb24", "pipe:1"],
        capture_output=True, check=True,
    )
    if not res.stdout:
        raise AssertionError(f"Empty cropped RGB24 from {mp4_path} at {t_sec:.3f}s")
    return res.stdout


def mean_rgb_diff(a: bytes, b: bytes) -> float:
    if a == b:
        return 0.0
    if len(a) != len(b) or not a:
        return 255.0
    return sum(abs(x - y) for x, y in zip(a, b)) / float(len(a))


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

    t_a = 0.2
    t_b = min(2.4, max(t_a + 0.3, expected_dur - 0.25)) if expected_dur < 4.0 else 2.4
    t_c = max(t_b + 0.1, expected_dur - 0.15) if expected_dur < 4.0 else max(t_b + 0.2, expected_dur - 0.3)
    rgb_a = extract_cropped_rgb24(mp4_path, t_a, "540:400:80:90")
    rgb_b = extract_cropped_rgb24(mp4_path, t_b, "540:400:80:90")
    rgb_c = extract_cropped_rgb24(mp4_path, t_c, "540:400:80:90")
    diff_ab = mean_rgb_diff(rgb_a, rgb_b)
    diff_bc = mean_rgb_diff(rgb_b, rgb_c)
    if diff_ab < 2.0:
        raise AssertionError(f"GLB 3D-only region lacks real motion ({t_a}s -> {t_b}s diff={diff_ab:.3f})")

    hud_rgb = extract_cropped_rgb24(mp4_path, t_b, "255:385:685:85")
    hud_nonzero = sum(1 for v in hud_rgb if v > 25) / float(len(hud_rgb))
    if hud_nonzero < 0.05:
        raise AssertionError(f"2D HUD region appears blank (nonzero={hud_nonzero:.4f})")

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
        "threeDOnlyCropDiffStartToMid": round(diff_ab, 3),
        "threeDOnlyCropDiffMidToEnd": round(diff_bc, 3),
        "hudRegionNonBlankRatio": round(hud_nonzero, 4),
    }


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--ci-light", action="store_true", help="Fast 2s 48f CI mode using fixture GLB (no Blender required)")
    parser.add_argument("--require-real-blender", action="store_true", help="STRICT real Blender CLI verification (fails hard if Blender missing or fails)")
    parser.add_argument("--blender-exe", default="", help="Host-admin authorized Blender executable path")
    args = parser.parse_args()

    ci_light = args.ci_light
    require_real_blender = args.require_real_blender
    export_dur = 2 if ci_light else 6
    expected_frames = 48 if ci_light else 144
    evidence_dir = REAL_BLENDER_EVIDENCE_DIR if require_real_blender else FIXTURE_EVIDENCE_DIR

    tmp_work = Path(tempfile.mkdtemp(prefix="canvloom-m45c2-glb-"))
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
            bin_path, data_dir, harness_dist, tmp_work / "server.log",
            enable_blender=require_real_blender,
            blender_exe=args.blender_exe,
        )

        st_ext, ext_status = http_json(f"{base_url}/api/v1/extensions/blender", "GET")
        if st_ext != 200 or ext_status.get("id") != "blender":
            raise RuntimeError(f"GET /api/v1/extensions/blender failed: {st_ext} {ext_status}")

        blender_cli_status = "SKIPPED_CI_FIXTURE"
        blender_cold_start_ms: int | str = "not_evaluated_ci_fixture"
        blender_invocations = 0
        glb_asset = None
        glb_insp = None

        b01_spec_req = {
            "fileName": "b01_optical_core_x1_blender.glb",
            "spec": {
                "templateId": "b01_smart_hardware_assembly",
                "parts": [
                    {"id": "part-housing-shell", "name": "CNC Housing", "role": "diagram_part", "shape": "rounded_box", "dimensions": [2.4, 1.45, 0.36], "basePosition": [0.0, 0.0, -0.25], "colorHex": "#475569", "metallic": 0.78, "roughness": 0.28},
                    {"id": "part-optical-lens", "name": "Optical Lens", "role": "hero_subject", "shape": "lens_stack", "dimensions": [1.16, 1.16, 0.62], "basePosition": [0.0, 0.12, 0.28], "colorHex": "#38BDF8", "metallic": 0.22, "roughness": 0.12},
                    {"id": "part-main-soc", "name": "Main SoC", "role": "diagram_part", "shape": "chip_package", "dimensions": [0.95, 0.75, 0.18], "basePosition": [0.0, -0.05, 0.0], "colorHex": "#10B981", "metallic": 0.65, "roughness": 0.25},
                    {"id": "part-battery-pack", "name": "Battery Pack", "role": "diagram_part", "shape": "battery_pack", "dimensions": [1.65, 0.85, 0.24], "basePosition": [0.0, -0.22, -0.08], "colorHex": "#F59E0B", "metallic": 0.35, "roughness": 0.42},
                ],
            },
        }
        if require_real_blender:
            if not ext_status.get("available"):
                raise RuntimeError(f"--require-real-blender FAILED: Blender is not available: {ext_status}")
            st_be, be_resp = http_json(f"{base_url}/api/v1/extensions/blender/export-assembly", "POST", b01_spec_req, timeout=120)
            if st_be != 201:
                raise RuntimeError(f"--require-real-blender FAILED: real Blender CLI export returned {st_be}: {be_resp}")
            blender_invocations = 1
            glb_asset = be_resp["asset"]
            glb_insp = be_resp["inspection"]
            blender_cli_status = "PASS"
            blender_cold_start_ms = be_resp["coldStartAndExportMs"]
            # Save copy of the real Blender-exported GLB into evidence directory for independent audit!
            evidence_dir.mkdir(parents=True, exist_ok=True)
            real_glb_bytes = _NO_PROXY_OPENER.open(f"{base_url}{glb_asset['url']}", timeout=30).read()
            (evidence_dir / "b01_real_blender.glb").write_bytes(real_glb_bytes)
        else:
            # Verify P0-26 default-off returns 403 when host admin gate is disabled
            st_be, be_resp = http_json(f"{base_url}/api/v1/extensions/blender/export-assembly", "POST", b01_spec_req)
            if st_be != 403:
                raise AssertionError(f"P0-26 expected 403 when Blender host-admin gate is disabled, got {st_be} {be_resp}")
            glb_raw = build_b01_fixture_glb()
            st_up, up_resp = http_req(
                f"{base_url}/api/v1/assets/glb?fileName=b01_ci_fixture.glb&source=m45c2_ci_fixture",
                method="POST", body=glb_raw, content_type="model/gltf-binary",
            )
            if st_up != 201:
                raise RuntimeError(f"GLB governance upload failed: {st_up} {up_resp}")
            glb_asset = up_resp["asset"]
            glb_insp = up_resp["inspection"]

        title_badge = "OPTICAL CORE X1 · BLENDER 4.2 LTS GLB" if require_real_blender else "OPTICAL CORE X1 · GLB 3D ASSEMBLY"
        html_tmpl, spec_tmpl = build_c2_glb_piece(glb_asset["id"], title_badge)
        mock_srv, mock_url, _ = start_mock_gemini(json.dumps(spec_tmpl), html_tmpl)
        st_pr, prov_resp = http_json(f"{base_url}/api/v1/providers", "POST", {
            "name": "M45C2 GLB Mock", "baseUrl": mock_url, "apiKey": "offline-only",
            "channels": [{"protocolType": "gemini.generate", "baseUrlMode": "root", "timeoutMs": 15000}],
        })
        if st_pr not in (200, 201):
            raise RuntimeError(f"create provider failed: {st_pr} {prov_resp}")
        prov_id, chan_id = prov_resp["id"], prov_resp["channels"][0]["id"]

        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True, args=["--use-gl=angle", "--use-angle=swiftshader", "--enable-unsafe-swiftshader"])
            ctx = browser.new_context(viewport={"width": 1280, "height": 800})
            page = ctx.new_page()
            page.goto(f"{base_url}/?__q7_harness=1", wait_until="networkidle")

            # Negative check 1: Ordinary 2D work loads ZERO Three.js and ZERO GLTFLoader.
            mat_2d = page.evaluate("""async () => {
                const res = await window.__Q7_PROD_HARNESS__.materialize(
                    '<!doctype html><html><head><meta charset="utf-8"></head><body><div id="stage">2D</div></body></html>',
                    { assetManifest: [] }
                );
                return { hasThree: res.html.includes('three.min.js'), hasGltf: res.html.includes('gltf-loader.min.js') };
            }""")
            if mat_2d["hasThree"] or mat_2d["hasGltf"]:
                raise AssertionError(f"Ordinary 2D work leaked Three.js/GLTFLoader: {mat_2d}")

            # Negative check 2 (P0-27): Unauthorized GLB asset ID MUST be rejected by sandboxMaterializer!
            mat_unauth = page.evaluate("""async () => {
                const res = await window.__Q7_PROD_HARNESS__.materialize(
                    '<!doctype html><html><head><meta charset="utf-8"></head><body><script>stage.loadGLBFromDataUrl("/api/v1/assets/ast_forged_unauth/content", {});</script></body></html>',
                    { assetManifest: [] }
                );
                return res.errors;
            }""")
            if not any(e.get("code") == "unauthorized_asset_reference" for e in mat_unauth):
                raise AssertionError(f"P0-27 unauthorized GLB reference was not blocked: {mat_unauth}")

            # P0-27 Positive: Official generateMotionApi with authorizedAssetIds=[glb_asset["id"]]
            # MUST return real server-authoritative AssetManifest (NO hand-crafted glb_manifest_entry!).
            gen_res = page.evaluate(
                """async (args) => await window.__Q7_PROD_HARNESS__.generate({
                    routeMode: 'manual', providerId: args.provId, channelId: args.chanId, model: 'gemini-4-neon',
                    prompt: 'B01 智能硬件 GLB 爆炸拆解', mode: 'standard', durationSec: 6, aspectRatio: '16:9',
                    visionEnabled: true, disableQualityLoop: true, enableMotionSpecV2: true, enableLocalPatchEdit: true,
                    enableThreeHybrid: true,
                    authorizedAssetIds: [args.glbId],
                    budget: { maxCalls: 2, disableQualityLoop: true, disableRetries: true }
                })""",
                {"provId": prov_id, "chanId": chan_id, "glbId": glb_asset["id"]},
            )
            server_manifest = gen_res.get("assetManifest") or []
            if not any(e.get("assetId") == glb_asset["id"] and e.get("authorizedForProduction") and e.get("mimeType") == "model/gltf-binary" for e in server_manifest):
                raise AssertionError(f"P0-27 /motion/generate did not return real server GLB AssetManifest: {server_manifest}")

            # Verify active-ref delete protection bound by /motion/generate -> 409 Conflict!
            st_del, _ = http_json(f"{base_url}/api/v1/assets/{glb_asset['id']}", "DELETE")
            if st_del != 409:
                raise AssertionError(f"P0-27 expected 409 active-ref protection after generate bound GLB, got {st_del}")

            # Mount in real MotionPlayer consuming ONLY real server_manifest!
            t_load0 = time.perf_counter()
            page.evaluate(
                """(args) => window.__Q7_PROD_HARNESS__.setPlayerPayload({
                    html: args.html, assetManifest: args.manifest, durationSec: 6
                })""",
                {"html": gen_res["html"], "manifest": server_manifest},
            )
            page.wait_for_selector("iframe[sandbox='allow-scripts']", timeout=15000)
            child = None
            for _ in range(100):
                if len(page.frames) > 1:
                    child = page.frames[1]
                    try:
                        ready = child.evaluate("() => Boolean(window.__canvloomThreeStatus && window.__canvloomThreeStatus.available && window.__canvloomThreeStatus.glbLoadInfo && window.__canvloomThreeStatus.glbLoadInfo.loaded && window.__canvloomThreeStatus.renderCount >= 1)")
                        if ready:
                            break
                    except Exception:
                        pass
                time.sleep(0.1)
            if not child:
                raise RuntimeError("MotionPlayer sandbox iframe did not load GLB 3D scene")
            glb_status = child.evaluate("() => window.__canvloomThreeStatus")
            player_load_ms = round((time.perf_counter() - t_load0) * 1000.0, 1)
            if sorted(glb_status.get("partIds") or []) != ["part-battery-pack", "part-housing-shell", "part-main-soc", "part-optical-lens"]:
                raise AssertionError(f"Expected 4 bound GLB parts, got {glb_status}")

            seek_hashes = child.evaluate("""() => {
                const canvas = document.querySelector('canvas[data-cv-three-canvas="true"]');
                const snap = (t) => { window.__canvloomMotion.seek(t); return canvas.toDataURL('image/png'); };
                const f05 = snap(0.5), f24 = snap(2.4), f54 = snap(5.4), r24 = snap(2.4), r05 = snap(0.5);
                return { f05EqR05: f05 === r05, f24EqR24: f24 === r24, f05NeqF24: f05 !== f24 };
            }""")
            if not (seek_hashes["f05EqR05"] and seek_hashes["f24EqR24"] and seek_hashes["f05NeqF24"]):
                raise AssertionError(f"GLB deterministic seek check failed: {seek_hashes}")

            before_probe = page.evaluate("""async () => {
                const iframe = document.querySelector("iframe[sandbox='allow-scripts']");
                return await window.__Q7_PROD_HARNESS__.probe(iframe, { runSessionId: "m45c2-glb", timeSec: 2.2 });
            }""")

            # Export original MP4 consuming ONLY real server_manifest!
            t_exp0 = time.perf_counter()
            exp_orig = page.evaluate(
                """async (args) => await window.__Q7_PROD_HARNESS__.exportVideo({
                    html: args.html, assetManifest: args.manifest, durationSec: args.dur, title: "m45c2_glb_orig"
                })""",
                {"html": gen_res["html"], "manifest": server_manifest, "dur": export_dur},
            )
            orig_bytes = _NO_PROXY_OPENER.open(f"{base_url}{exp_orig['downloadUrl']}", timeout=30).read()
            orig_name = "m45c2_real_blender_6s_original.mp4" if require_real_blender else "m45c2_glb_6s_original.mp4"
            orig_path = (evidence_dir / orig_name) if not ci_light else (tmp_work / "m45c2_ci_orig.mp4")
            orig_path.parent.mkdir(parents=True, exist_ok=True)
            orig_path.write_bytes(orig_bytes)
            orig_ev = verify_mp4_3d_motion(orig_path, expected_frames, float(export_dur))
            orig_ev["exportDurationSec"] = round(time.perf_counter() - t_exp0, 2)

            # Zero-call set_three_part -> MUST inherit real server patch_resp["assetManifest"]!
            st_p, patch_resp = http_json(f"{base_url}/api/v1/motion/runs/{gen_res['runId']}/patch", "POST", {
                "baseRevisionId": gen_res["revisionId"],
                "baseHtmlSha256": gen_res["htmlSha256"],
                "baseSpecSha256": gen_res["specSha256"],
                "ops": [{"op": "set_three_part", "objectId": "part-main-soc", "color": "#FF2E63", "explodeScale": 1.65, "rotationYDeg": 45}],
            })
            if st_p != 200 or not patch_resp.get("assetManifest"):
                raise RuntimeError(f"M4.5-C2 set_three_part failed or missing server assetManifest: {st_p} {patch_resp}")
            patch_manifest = patch_resp["assetManifest"]

            page.evaluate(
                """(args) => window.__Q7_PROD_HARNESS__.setPlayerPayload({
                    html: args.html, assetManifest: args.manifest, durationSec: 6
                })""",
                {"html": patch_resp["html"], "manifest": patch_manifest},
            )
            time.sleep(0.5)
            child_p = page.frames[1]
            for _ in range(80):
                try:
                    if child_p.evaluate("() => Boolean(window.__canvloomThreeStatus && window.__canvloomThreeStatus.available && window.__canvloomThreeStatus.glbLoadInfo && window.__canvloomThreeStatus.glbLoadInfo.loaded)"):
                        break
                except Exception:
                    pass
                time.sleep(0.1)

            ver_resp = page.evaluate(
                """async (args) => {
                    const iframe = document.querySelector("iframe[sandbox='allow-scripts']");
                    const afterProbe = await window.__Q7_PROD_HARNESS__.probe(iframe, { runSessionId: "m45c2-glb", timeSec: 2.2 });
                    return await window.__Q7_PROD_HARNESS__.verifyPatchViaOfficialFlow(args.runId, {
                        revisionId: args.revisionId, htmlSha256: args.htmlSha256, specSha256: args.specSha256,
                        runSessionId: "m45c2-glb", jsErrors: [], blankFrameCount: 0,
                        beforeProbes: [args.beforeProbe], afterProbes: [afterProbe],
                    });
                }""",
                {
                    "runId": gen_res["runId"], "revisionId": patch_resp["revisionId"],
                    "htmlSha256": patch_resp["htmlSha256"], "specSha256": patch_resp["specSha256"],
                    "beforeProbe": before_probe,
                },
            )
            if not ver_resp.get("verified") or ver_resp.get("rolledBack"):
                raise AssertionError(f"M4.5-C2 official Studio verify failed: {ver_resp}")

            patched_ev: dict | str = "skipped_ci_light"
            undo_ev: dict | str = "skipped_ci_light"
            if not ci_light:
                t_ep0 = time.perf_counter()
                exp_p = page.evaluate(
                    """async (args) => await window.__Q7_PROD_HARNESS__.exportVideo({
                        html: args.html, assetManifest: args.manifest, durationSec: 6, title: "m45c2_glb_patched"
                    })""",
                    {"html": patch_resp["html"], "manifest": patch_manifest},
                )
                p_name = "m45c2_real_blender_6s_patched.mp4" if require_real_blender else "m45c2_glb_6s_patched.mp4"
                p_path = evidence_dir / p_name
                p_path.write_bytes(_NO_PROXY_OPENER.open(f"{base_url}{exp_p['downloadUrl']}", timeout=30).read())
                patched_ev = verify_mp4_3d_motion(p_path, 144, 6.0)
                patched_ev["exportDurationSec"] = round(time.perf_counter() - t_ep0, 2)

            # Undo rollback back to rev-000 -> MUST return real server undo_resp["assetManifest"]!
            st_u, undo_resp = http_json(f"{base_url}/api/v1/motion/runs/{gen_res['runId']}/rollback", "POST", {
                "action": "select_revision", "targetRevisionId": gen_res["revisionId"],
            })
            if st_u != 200 or "cv-three-overrides" in undo_resp.get("html", "") or not undo_resp.get("assetManifest"):
                raise AssertionError(f"M4.5-C2 undo failed or missing server assetManifest: {st_u} {undo_resp}")
            undo_manifest = undo_resp["assetManifest"]

            if not ci_light:
                t_eu0 = time.perf_counter()
                exp_u = page.evaluate(
                    """async (args) => await window.__Q7_PROD_HARNESS__.exportVideo({
                        html: args.html, assetManifest: args.manifest, durationSec: 6, title: "m45c2_glb_undo"
                    })""",
                    {"html": undo_resp["html"], "manifest": undo_manifest},
                )
                u_name = "m45c2_real_blender_6s_undo.mp4" if require_real_blender else "m45c2_glb_6s_undo.mp4"
                u_path = evidence_dir / u_name
                u_path.write_bytes(_NO_PROXY_OPENER.open(f"{base_url}{exp_u['downloadUrl']}", timeout=30).read())
                undo_ev = verify_mp4_3d_motion(u_path, 144, 6.0)
                undo_ev["exportDurationSec"] = round(time.perf_counter() - t_eu0, 2)
                if undo_ev["sha256"] != orig_ev["sha256"]:
                    raise AssertionError("M4.5-C2 Undo MP4 SHA-256 differs from Original GLB MP4!")

            # Section VII: Reuse the exact same persisted GLB in a second run with ZERO extra Blender invocations!
            gen_reuse = page.evaluate(
                """async (args) => await window.__Q7_PROD_HARNESS__.generate({
                    routeMode: 'manual', providerId: args.provId, channelId: args.chanId, model: 'gemini-4-neon',
                    prompt: 'B01 GLB 复用验证', mode: 'standard', durationSec: 6, aspectRatio: '16:9',
                    visionEnabled: true, disableQualityLoop: true, enableMotionSpecV2: true, enableLocalPatchEdit: true,
                    enableThreeHybrid: true,
                    authorizedAssetIds: [args.glbId],
                    budget: { maxCalls: 2, disableQualityLoop: true, disableRetries: true }
                })""",
                {"provId": prov_id, "chanId": chan_id, "glbId": glb_asset["id"]},
            )
            reuse_manifest = gen_reuse.get("assetManifest") or []
            glb_reuse_verified = any(e.get("assetId") == glb_asset["id"] and e.get("sha256") == glb_asset["sha256"] for e in reuse_manifest)
            if not glb_reuse_verified:
                raise AssertionError(f"GLB reuse check failed: {reuse_manifest}")

            browser.close()

        summary = {
            "verdict": "PASS",
            "milestone": "Q7 M4.5-C2",
            "mode": "real_blender_6s_144f" if require_real_blender else ("ci_light_2s_48f" if ci_light else "fixture_6s_144f"),
            "blenderDetection": ext_status,
            "blenderCliRealExport": blender_cli_status,
            "blenderInvocationsTotal": blender_invocations,
            "blenderColdStartAndExportMs": blender_cold_start_ms,
            "glbAssetId": glb_asset["id"],
            "glbSizeBytes": glb_asset["sizeBytes"],
            "glbSha256": glb_asset["sha256"],
            "glbInspection": glb_insp,
            "glbLoadInfo": glb_status.get("glbLoadInfo"),
            "glbReuseVerifiedZeroExtraBlenderCalls": glb_reuse_verified,
            "serverAuthoritativeManifestUsedEndToEnd": True,
            "unauthorizedGLBBlocked": True,
            "officialMotionPlayerLoadMs": player_load_ms,
            "firstThreeRenderMs": glb_status.get("firstRenderMs"),
            "deterministicSeekVerified": True,
            "officialStudioVerifyPassed": True,
            "ordinary2DZeroThreeAndZeroGLTFLoader": True,
            "gpuVramUsageMB": "not_evaluated",
            "paidModelCalls": 0,
            "realModelAutonomous3DGeneration": "NOT_EVALUATED",
            "humanQualityImproved": "not_evaluated",
            "mp4Original": orig_ev,
            "mp4Patched": patched_ev,
            "mp4Undo": undo_ev,
        }
        if not ci_light:
            rep_name = "m45c2_real_blender_6s_report.json" if require_real_blender else "m45c2_glb_6s_report.json"
            (evidence_dir / rep_name).write_text(json.dumps(summary, indent=2, ensure_ascii=False), encoding="utf-8")
        print(json.dumps(summary, indent=2, ensure_ascii=False))
    finally:
        if mock_srv:
            mock_srv.shutdown()
            mock_srv.server_close()
        if server_proc:
            server_proc.terminate()
            try:
                server_proc.wait(timeout=5)
            except Exception:
                server_proc.kill()
        if server_log:
            server_log.close()
        shutil.rmtree(tmp_work, ignore_errors=True)


if __name__ == "__main__":
    main()

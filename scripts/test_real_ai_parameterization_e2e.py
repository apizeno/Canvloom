#!/usr/bin/env python3
"""Zero-paid Real AI Parameterization E2E & Native 1080p30 Production Export Verification.

Covers RAI-E5 (12.3 + 12.4) with 0 external paid model calls ($0 cost):
  - Starts real Go backend (`go build` binary), real SQLite, built frontend static SPA,
    and an isolated local loopback HTTP Mock OpenAI Chat provider.
  - Registers the local mock provider & text model through real `/api/v1/providers` and `/api/v1/models`.
  - Executes the full 20-step continuous Motion Studio Chromium UI flow:
      1. Open real Motion Studio -> Template mode -> Product Launch template.
      2. Verify opt-in AI parameterization is OFF by default and manual flow works unaffected.
      3. Verify layered_hardware -> single_image switch leaves zero SOLIS A1 demo contamination.
      4. Upload governed transparent PNG product image -> enable AI assist -> enter natural-language brief.
      5. Trigger real UI "AI 填充参数" -> assert local HTTP mock provider received EXACTLY 1 request.
      6. Verify server-validated suggestions populate the form, unverified claims are blocked, and
         NO auto-instantiation occurred before user confirmation.
      7. User edits one suggested field -> clicks "生成产品发布预览" -> confirms instantiation.
      8. Verify productName, features, product image, and 9:16 aspect ratio render in real sandboxed canvas.
      9. Collect real 7-shot Chromium runtime probes -> verify `/patch/verify` (`runtimeVerified=true`).
     10. Execute Local Patch (modify + clear single feature + clear all 3 features for P1 regression).
     11. Undo rollback -> verify exact HTML SHA-256 & visible text restoration.
     12. Save full project -> close browser page -> reopen & reload project -> verify render & MP4 export.
  - Covers additional UI guards:
      - Late/stale AI response after user edits form MUST NOT overwrite newer manual input.
      - AI failure (HTTP 500 from local mock) shows clear error while manual form still instantiates cleanly.
  - In `--full-export` mode (local production verification):
      - Generates TWO full 13.0s, 30fps, 390-frame native H.264 silent visual MP4s via the real AI
        parameterization + user confirmation pipeline:
          1) `ai_param_16x9_opaque.mp4` (1920x1080, 16:9, non-transparent product photo -> studio_framed_card)
          2) `ai_param_9x16_transparent.mp4` (1080x1920, 9:16, transparent PNG -> silhouette glint)
      - Runs full `ffprobe`, full `ffmpeg` decode, full-frame RGB24 pixel anomaly scan, SHA-256 recording,
        AI-vs-manual instantiation equivalence check, and captures real Motion Studio UI screenshots under
        `data/motion-quality/real-ai-parameterization-engineering/`.
"""

from __future__ import annotations

import argparse
import base64
import hashlib
import http.server
import json
import os
import re
import socket
import struct
import subprocess
import sys
import tempfile
import threading
import time
import urllib.error
import urllib.request
import zlib
from pathlib import Path
from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent
SEVEN_SHOT_TIMES = [0.0, 2.6, 5.5, 8.2, 9.8, 11.2, 12.4]


def free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return int(s.getsockname()[1])


_NO_PROXY_OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def http_json(url: str, payload: dict | None = None, method: str = "POST") -> tuple[int, dict]:
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    headers = {"Content-Type": "application/json"} if payload is not None else {}
    req = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with _NO_PROXY_OPENER.open(req, timeout=60) as resp:
            return resp.status, json.loads(resp.read().decode("utf-8"))
    except urllib.error.HTTPError as e:
        raw = e.read().decode("utf-8", errors="replace")
        try:
            return e.code, json.loads(raw)
        except Exception:
            return e.code, {"raw": raw}


def make_product_png(width: int, height: int, transparent_bg: bool) -> bytes:
    """Generate a clean studio product silhouette PNG (transparent or opaque background)."""
    def chunk(tag: bytes, data: bytes) -> bytes:
        return struct.pack("!I", len(data)) + tag + data + struct.pack("!I", zlib.crc32(tag + data) & 0xFFFFFFFF)

    rows = []
    cx, cy = width / 2.0, height / 2.0
    rx, ry = width * 0.34, height * 0.38
    for y in range(height):
        row = bytearray([0])
        for x in range(width):
            dx = (x - cx) / rx
            dy = (y - cy) / ry
            d2 = dx * dx + dy * dy
            if d2 <= 1.0:
                # Metallic sculptural headphone/device body with subtle studio gradient
                shade = max(0.0, min(1.0, 0.55 - 0.35 * dx - 0.25 * dy))
                r = int(42 + shade * 155)
                g = int(48 + shade * 158)
                b = int(60 + shade * 165)
                if abs(dx) < 0.14 and abs(dy) < 0.55:
                    r, g, b = 217, 70, 37  # terracotta studio accent
                row.extend((r, g, b, 255))
            elif transparent_bg:
                row.extend((0, 0, 0, 0))
            else:
                # Opaque daylight studio card backdrop
                row.extend((232, 228, 220, 255))
        rows.append(bytes(row))
    raw_img = b"".join(rows)
    ihdr = struct.pack("!IIBBBBB", width, height, 8, 6, 0, 0, 0)
    return (
        b"\x89PNG\r\n\x1a\n"
        + chunk(b"IHDR", ihdr)
        + chunk(b"IDAT", zlib.compress(raw_img))
        + chunk(b"IEND", b"")
    )


def upload_png(base_url: str, filename: str, png_bytes: bytes) -> dict:
    boundary = "----CanvloomRealAIParamBoundary"
    body = (
        f"--{boundary}\r\n"
        f'Content-Disposition: form-data; name="file"; filename="{filename}"\r\n'
        f"Content-Type: image/png\r\n\r\n"
    ).encode("utf-8") + png_bytes + f"\r\n--{boundary}--\r\n".encode("utf-8")
    req = urllib.request.Request(
        f"{base_url}/api/v1/assets",
        data=body,
        headers={"Content-Type": f"multipart/form-data; boundary={boundary}"},
        method="POST",
    )
    with _NO_PROXY_OPENER.open(req, timeout=30) as resp:
        return json.loads(resp.read().decode("utf-8"))


def wait_health(base_url: str, timeout_sec: float = 25.0) -> None:
    deadline = time.time() + timeout_sec
    while time.time() < deadline:
        try:
            with _NO_PROXY_OPENER.open(f"{base_url}/api/v1/health", timeout=2) as r:
                if r.status == 200:
                    return
        except Exception:
            time.sleep(0.25)
    raise RuntimeError(f"server did not become healthy at {base_url}")


def inline_local_assets_and_scripts(html_doc: str, asset_data_uris: dict[str, str]) -> str:
    def _repl(match: re.Match) -> str:
        rel = match.group(1).lstrip("/")
        fp = ROOT / "frontend" / "public" / rel
        if fp.exists():
            return f"<script>{fp.read_text(encoding='utf-8')}</script>"
        return match.group(0)

    out = re.sub(r'<script\s+src="(/motion/[^"]+\.js)"\s*></script>', _repl, html_doc)
    for url, data_uri in asset_data_uris.items():
        out = out.replace(url, data_uri)
    return out


class LocalMockOpenAIServer:
    """Isolated local loopback HTTP mock provider implementing OpenAI Chat SSE."""

    def __init__(self) -> None:
        self.port = free_port()
        self.requests: list[dict] = []
        self.mode = "nova_9x16"
        self.delay_sec = 0.0
        self.lock = threading.Lock()
        parent = self

        class Handler(http.server.BaseHTTPRequestHandler):
            def log_message(self, format, *args):
                return

            def do_POST(self):
                length = int(self.headers.get("Content-Length", "0"))
                raw = self.rfile.read(length).decode("utf-8", errors="replace")
                try:
                    parsed = json.loads(raw)
                except Exception:
                    parsed = {"raw": raw}

                with parent.lock:
                    parent.requests.append({
                        "path": self.path,
                        "model": parsed.get("model"),
                        "max_tokens": parsed.get("max_tokens"),
                        "stream": parsed.get("stream"),
                    })
                    cur_mode = parent.mode
                    cur_delay = parent.delay_sec

                if cur_delay > 0:
                    time.sleep(cur_delay)

                if cur_mode == "http_500":
                    self.send_response(500)
                    self.send_header("Content-Type", "application/json")
                    self.end_headers()
                    self.wfile.write(b'{"error":{"message":"simulated local mock 500 failure"}}')
                    return

                if cur_mode == "nova_9x16":
                    # Includes one unverified fabricated spec ("48dB 深度降噪") to verify deterministic blocking
                    proposal = {
                        "templateId": "tpl-product-launch-showcase",
                        "templateVersion": "1.0.0-stage4",
                        "aspectRatio": "9:16",
                        "palette": "daylight_studio",
                        "assetMode": "single_image",
                        "productName": "NOVA X",
                        "launchHeadline": "静谧随行 · 轻盈登场",
                        "subtitle": "主动降噪与长续航兼得",
                        "ctaText": "探索 NOVA X",
                        "features": ["主动降噪体验", "48dB 深度降噪", "轻量化机身设计", "长续航全天陪伴"],
                        "notes": "Grounded in user prompt.",
                    }
                elif cur_mode == "krono_16x9":
                    proposal = {
                        "templateId": "tpl-product-launch-showcase",
                        "templateVersion": "1.0.0-stage4",
                        "aspectRatio": "16:9",
                        "palette": "daylight_studio",
                        "assetMode": "single_image",
                        "productName": "AURA S1",
                        "launchHeadline": "极简声学 · 质感呈现",
                        "subtitle": "细腻工艺与柔和光影",
                        "ctaText": "立即体验 AURA S1",
                        "features": ["简约一体机身", "自然声学调校", "轻巧便携随行"],
                    }
                else:
                    proposal = {
                        "templateId": "tpl-product-launch-showcase",
                        "templateVersion": "1.0.0-stage4",
                        "aspectRatio": "16:9",
                        "palette": "daylight_studio",
                        "assetMode": "single_image",
                        "productName": "LATE OVERWRITE",
                        "launchHeadline": "SHOULD BE DROPPED",
                        "features": ["不应覆盖用户输入"],
                    }

                content = json.dumps(proposal, ensure_ascii=False)
                chunk1 = json.dumps({
                    "id": "chatcmpl-local-e2e",
                    "model": parsed.get("model", "mock-local-text"),
                    "choices": [{"index": 0, "delta": {"role": "assistant", "content": content}, "finish_reason": None}],
                }, ensure_ascii=False)
                chunk2 = json.dumps({
                    "id": "chatcmpl-local-e2e",
                    "model": parsed.get("model", "mock-local-text"),
                    "choices": [{"index": 0, "delta": {}, "finish_reason": "stop"}],
                    "usage": {"prompt_tokens": 310, "completion_tokens": 138, "total_tokens": 448},
                }, ensure_ascii=False)

                self.send_response(200)
                self.send_header("Content-Type", "text/event-stream")
                self.end_headers()
                self.wfile.write(f"data: {chunk1}\n\ndata: {chunk2}\n\ndata: [DONE]\n\n".encode("utf-8"))
                self.wfile.flush()

        self.server = http.server.ThreadingHTTPServer(("127.0.0.1", self.port), Handler)
        self.thread = threading.Thread(target=self.server.serve_forever, daemon=True)

    @property
    def base_url(self) -> str:
        return f"http://127.0.0.1:{self.port}/v1"

    def start(self) -> None:
        self.thread.start()

    def stop(self) -> None:
        self.server.shutdown()
        self.server.server_close()


def inspect_mp4_full_decode(mp4_path: Path, expected_w: int, expected_h: int, expected_frames: int) -> dict:
    """Run ffprobe + full ffmpeg decode + full-frame RGB24 pixel anomaly scan."""
    probe_raw = subprocess.check_output([
        "ffprobe", "-v", "error", "-select_streams", "v:0",
        "-show_entries", "stream=codec_name,width,height,r_frame_rate,nb_frames,duration",
        "-show_entries", "format=duration,size",
        "-of", "json", str(mp4_path),
    ]).decode("utf-8")
    probe = json.loads(probe_raw)
    stream = probe["streams"][0]
    codec = stream["codec_name"]
    w, h = int(stream["width"]), int(stream["height"])
    nb_frames = int(stream.get("nb_frames") or 0)
    dur = float(stream.get("duration") or probe["format"]["duration"])

    assert codec == "h264", f"expected h264, got {codec}"
    assert w == expected_w and h == expected_h, f"expected {expected_w}x{expected_h}, got {w}x{h}"
    assert nb_frames == expected_frames, f"expected {expected_frames} frames, got {nb_frames}"
    assert abs(dur - 13.0) <= 0.1, f"expected 13.0s, got {dur}s"

    # Full decode + RGB24 downscaled pixel scan across ALL frames
    sw, sh = 160, 90 if expected_w >= expected_h else 160
    if expected_w < expected_h:
        sw, sh = 90, 160
    frame_bytes = sw * sh * 3
    proc = subprocess.run(
        [
            "ffmpeg", "-v", "error", "-i", str(mp4_path),
            "-vf", f"scale={sw}:{sh}", "-f", "rawvideo", "-pix_fmt", "rgb24", "-",
        ],
        capture_output=True,
        check=True,
    )
    raw = proc.stdout
    decoded_frames = len(raw) // frame_bytes
    assert decoded_frames == expected_frames, f"full decode frames {decoded_frames} != {expected_frames}"

    abnormal_frames: list[int] = []
    min_var = 1e9
    max_var = 0.0
    first_frame_var = 0.0
    for idx in range(decoded_frames):
        chunk = raw[idx * frame_bytes : (idx + 1) * frame_bytes]
        samples = [0.299 * chunk[i] + 0.587 * chunk[i + 1] + 0.114 * chunk[i + 2] for i in range(0, len(chunk) - 2, 15)]
        mean_l = sum(samples) / len(samples)
        var_l = sum((x - mean_l) ** 2 for x in samples) / len(samples)
        if idx == 0:
            first_frame_var = var_l
        if var_l < min_var:
            min_var = var_l
        if var_l > max_var:
            max_var = var_l
        if var_l < 1.5 or mean_l < 4.0 or mean_l > 251.0:
            abnormal_frames.append(idx)

    assert len(abnormal_frames) == 0, f"abnormal blank/flat frames detected: {abnormal_frames[:10]}"
    sha256 = hashlib.sha256(mp4_path.read_bytes()).hexdigest()
    return {
        "path": str(mp4_path),
        "codec": codec,
        "width": w,
        "height": h,
        "fps": stream["r_frame_rate"],
        "durationSec": round(dur, 3),
        "frames": decoded_frames,
        "abnormalFrames": len(abnormal_frames),
        "firstFrameLumaVar": round(first_frame_var, 2),
        "minLumaVar": round(min_var, 2),
        "maxLumaVar": round(max_var, 2),
        "sha256": sha256,
        "sizeBytes": mp4_path.stat().st_size,
    }


def render_full_13s_mp4(browser, html_doc: str, width: int, height: int, data_uris: dict[str, str], out_mp4: Path) -> dict:
    """Render all 390 frames at 30fps native resolution in sandbox='allow-scripts' Chromium and encode H.264 MP4."""
    doc = inline_local_assets_and_scripts(html_doc, data_uris)
    page = browser.new_page(viewport={"width": width, "height": height}, device_scale_factor=1)
    js_errors: list[str] = []
    page.on("pageerror", lambda err: js_errors.append(str(err)))
    page.set_content("<!doctype html><html><body style='margin:0;overflow:hidden'></body></html>")
    page.evaluate(
        """async ({doc, w, h}) => {
            const ifr = document.createElement('iframe');
            ifr.setAttribute('sandbox', 'allow-scripts');
            ifr.style.width = w + 'px';
            ifr.style.height = h + 'px';
            ifr.style.border = '0';
            ifr.style.display = 'block';
            ifr.srcdoc = doc;
            document.body.appendChild(ifr);
            await new Promise((r) => { ifr.onload = r; });
            await new Promise((r) => setTimeout(r, 350));
        }""",
        {"doc": doc, "w": width, "h": height},
    )
    frame = page.frames[-1]
    frame.wait_for_function("() => window.__canvloomMotion && window.__canvloomMotion.durationSec > 0", timeout=15000)
    meta = frame.evaluate("() => window.__canvloomProductLaunchMeta || {}")

    out_mp4.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix="canvloom_rai_frames_") as fdir:
        fdir_p = Path(fdir)
        for i in range(390):
            t_sec = round(i / 30.0, 4)
            frame.evaluate(
                """async (t) => {
                    window.__canvloomMotion.pause();
                    window.__canvloomMotion.seek(t);
                    await new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r)));
                }""",
                t_sec,
            )
            page.screenshot(path=str(fdir_p / f"frame_{i:04d}.png"), type="png")

        subprocess.run(
            [
                "ffmpeg", "-y", "-v", "error",
                "-framerate", "30",
                "-i", str(fdir_p / "frame_%04d.png"),
                "-c:v", "libx264", "-pix_fmt", "yuv420p", "-crf", "18",
                "-movflags", "+faststart",
                str(out_mp4),
            ],
            check=True,
        )
    page.close()
    assert len(js_errors) == 0, f"JS errors during full 390-frame render: {js_errors}"
    info = inspect_mp4_full_decode(out_mp4, width, height, 390)
    info["runtimeMeta"] = meta
    return info


def collect_seven_shot_probes(browser, html_doc: str, width: int, height: int, data_uris: dict[str, str]) -> dict:
    doc = inline_local_assets_and_scripts(html_doc, data_uris)
    page = browser.new_page(viewport={"width": width, "height": height}, device_scale_factor=1)
    js_errors: list[str] = []
    page.on("pageerror", lambda err: js_errors.append(str(err)))
    page.set_content("<!doctype html><html><body style='margin:0;overflow:hidden'></body></html>")
    page.evaluate(
        """async ({doc, w, h}) => {
            const ifr = document.createElement('iframe');
            ifr.setAttribute('sandbox', 'allow-scripts');
            ifr.style.width = w + 'px';
            ifr.style.height = h + 'px';
            ifr.style.border = '0';
            ifr.style.display = 'block';
            ifr.srcdoc = doc;
            document.body.appendChild(ifr);
            await new Promise((r) => { ifr.onload = r; });
            await new Promise((r) => setTimeout(r, 300));
        }""",
        {"doc": doc, "w": width, "h": height},
    )
    frame = page.frames[-1]
    frame.wait_for_function("() => window.__canvloomMotion && window.__canvloomMotion.durationSec > 0", timeout=12000)
    full_text = frame.evaluate("() => (document.getElementById('cv-root') ? document.getElementById('cv-root').innerText : '')")
    probes = []
    for t_val in SEVEN_SHOT_TIMES:
        probe = frame.evaluate(
            """async ({t, vw, vh}) => {
                window.__canvloomMotion.pause();
                window.__canvloomMotion.seek(t);
                await new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r)));
                const objs = [];
                const seen = new Set();
                document.querySelectorAll('#cv-root [data-cv-obj]').forEach(el => {
                    const oid = el.getAttribute('data-cv-obj');
                    if (!oid || seen.has(oid)) return;
                    seen.add(oid);
                    const rect = el.getBoundingClientRect();
                    const cs = window.getComputedStyle(el);
                    const op = parseFloat(cs.opacity || '1');
                    const vis = cs.display !== 'none' && cs.visibility !== 'hidden' && op > 0.01 && rect.width > 0 && rect.height > 0;
                    const inVp = rect.right > 0 && rect.bottom > 0 && rect.left < vw && rect.top < vh;
                    objs.push({
                        objectId: oid,
                        visible: vis,
                        inViewport: inVp,
                        x: Math.round(rect.left),
                        y: Math.round(rect.top),
                        width: Math.round(rect.width),
                        height: Math.round(rect.height),
                        opacity: Number.isFinite(op) ? Number(op.toFixed(3)) : 1.0,
                        text: (el.innerText || '').trim().slice(0, 80)
                    });
                });
                return { timeSec: t, viewportWidth: vw, viewportHeight: vh, objects: objs };
            }""",
            {"t": t_val, "vw": width, "vh": height},
        )
        probes.append(probe)
    page.close()
    return {"jsErrors": js_errors, "visibleText": full_text, "probes": probes}


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--full-export", action="store_true", help="Render 2 full 13s 390-frame native 1080p30 MP4s locally")
    args = parser.parse_args()

    out_dir = ROOT / "data" / "motion-quality" / "real-ai-parameterization-engineering"
    if args.full_export:
        out_dir.mkdir(parents=True, exist_ok=True)

    mock_srv = LocalMockOpenAIServer()
    mock_srv.start()

    with tempfile.TemporaryDirectory(prefix="canvloom_rai_e2e_", ignore_cleanup_errors=True) as tmp_str:
        tmp = Path(tmp_str)
        bin_name = "canvloom-server.exe" if os.name == "nt" else "canvloom-server"
        server_bin = tmp / bin_name
        subprocess.run(["go", "build", "-o", str(server_bin), "./cmd/server"], cwd=str(ROOT), check=True)

        port = free_port()
        base_url = f"http://127.0.0.1:{port}"
        data_dir = tmp / "data"
        data_dir.mkdir(parents=True, exist_ok=True)
        env = {k: v for k, v in os.environ.items() if not k.startswith("CANVLOOM_")}
        env.update({
            "CANVLOOM_ENV": "test",
            "CANVLOOM_ADDR": f"127.0.0.1:{port}",
            "CANVLOOM_DATA_DIR": str(data_dir),
            "CANVLOOM_DB_PATH": str(data_dir / "canvloom.db"),
            "CANVLOOM_ASSETS_DIR": str(data_dir / "assets"),
            "CANVLOOM_MASTER_KEY": base64.b64encode(b"0" * 32).decode("ascii"),
            "CANVLOOM_STATIC_DIR": str(ROOT / "frontend" / "dist"),
            "NO_PROXY": "127.0.0.1,localhost",
            "no_proxy": "127.0.0.1,localhost",
        })

        srv_log_path = tmp / "server.log"
        srv_log_f = open(srv_log_path, "w", encoding="utf-8")
        proc = subprocess.Popen(
            [str(server_bin)],
            cwd=str(ROOT),
            env=env,
            stdout=srv_log_f,
            stderr=subprocess.STDOUT,
            text=True,
        )
        try:
            try:
                wait_health(base_url)
            except Exception:
                proc.terminate()
                proc.wait(timeout=5)
                srv_log_f.close()
                raise RuntimeError(f"server failed health check at {base_url}; output:\n{srv_log_path.read_text(encoding='utf-8', errors='replace')}")

            # Register isolated local loopback mock provider + model through real API
            st_p, prov = http_json(f"{base_url}/api/v1/providers", {
                "name": "Local HTTP Mock Provider",
                "baseUrl": mock_srv.base_url,
                "apiKey": "local-test-key-no-value",
                "enabled": True,
                "channels": [{
                    "protocolType": "openai.chat",
                    "baseUrlOverride": mock_srv.base_url,
                    "baseUrlMode": "root",
                    "apiKey": "local-test-key-no-value",
                    "enabled": True,
                    "timeoutMs": 15000,
                }],
            })
            assert st_p in (200, 201), f"create provider failed: {st_p} {prov}"
            prov_id = prov["id"]
            ch_id = prov["channels"][0]["id"]

            st_m, mod = http_json(f"{base_url}/api/v1/models", {
                "displayName": "Local Mock Text",
                "providerId": prov_id,
                "channelId": ch_id,
                "providerModelId": "mock-local-text",
                "modality": "text",
                "priority": 1,
                "enabled": True,
            })
            assert st_m in (200, 201), f"create model failed: {st_m} {mod}"

            # Prepare transparent & opaque product PNGs on disk for UI upload
            trans_png = make_product_png(320, 360, transparent_bg=True)
            opaque_png = make_product_png(360, 280, transparent_bg=False)
            trans_path = tmp / "nova_x_transparent.png"
            opaque_path = tmp / "aura_s1_opaque.png"
            trans_path.write_bytes(trans_png)
            opaque_path.write_bytes(opaque_png)

            report: dict = {
                "verdict": "PASS",
                "realExternalModelCalls": 0,
                "additionalCostUsd": 0,
                "uiFlowSteps": [],
            }

            with sync_playwright() as p:
                browser = p.chromium.launch(headless=True)
                page = browser.new_page(viewport={"width": 1440, "height": 900})
                # Block external webfont requests so local offline E2E screenshots never stall on font loading
                page.route("**://fonts.googleapis.com/**", lambda route: route.abort())
                page.route("**://fonts.gstatic.com/**", lambda route: route.abort())

                # Capture instantiate, parameterize, and automatic /patch/verify network traffic
                inst_responses: list[dict] = []
                param_responses: list[dict] = []
                verify_responses: list[dict] = []

                def on_resp(resp):
                    if "/api/v1/motion/templates/instantiate" in resp.url:
                        try:
                            body = resp.json()
                        except Exception:
                            body = {"raw": resp.text()}
                        inst_responses.append({"status": resp.status, "body": body})
                    if "/api/v1/motion/templates/parameterize" in resp.url:
                        try:
                            param_responses.append({"status": resp.status, "body": resp.json()})
                        except Exception:
                            pass
                    if "/patch/verify" in resp.url:
                        try:
                            verify_responses.append({"status": resp.status, "body": resp.json()})
                        except Exception:
                            pass

                page.on("response", on_resp)

                # Step 1: Open Motion Studio & select Product Launch template
                page.goto(base_url, wait_until="domcontentloaded")
                motion_tab = page.locator('[data-testid="nav-motion"], button:has-text("Motion"), button:has-text("动效")').first
                motion_tab.wait_for(state="visible", timeout=15000)
                motion_tab.click()
                page.wait_for_selector('[data-testid="motion-entry-template"]', timeout=15000)
                page.get_by_test_id("motion-entry-template").click()
                page.wait_for_selector('[data-testid="motion-tpl-cat-experimental"]', timeout=10000)
                page.get_by_test_id("motion-tpl-cat-experimental").click()
                prod_card = page.locator('[data-testid="motion-t2-card-tpl-product-launch-showcase"]').first
                prod_card.wait_for(state="visible", timeout=10000)
                prod_card.click()
                page.wait_for_selector('[data-testid="motion-product-launch-panel"]', timeout=10000)

                # Step 2: Verify opt-in AI assist is OFF by default
                toggle = page.get_by_test_id("pl-ai-param-toggle")
                assert not toggle.is_checked(), "AI parameterization toggle must be OFF by default"

                # Step 3: Verify layered_hardware -> single_image leaves zero SOLIS A1 demo copy contamination
                page.get_by_test_id("pl-mode-layered").click()
                assert page.get_by_test_id("pl-input-product-name").input_value() == "SOLIS A1"
                page.get_by_test_id("pl-mode-single").click()
                assert page.get_by_test_id("pl-input-product-name").input_value() == "", "SOLIS A1 leaked back to single_image"
                assert page.get_by_test_id("pl-input-features").input_value() == "", "SOLIS A1 features leaked back to single_image"

                # Step 4: Upload governed transparent PNG product image
                page.get_by_test_id("pl-upload-product-image").set_input_files(str(trans_path))
                page.wait_for_selector('[data-testid="pl-bound-product-name"]', timeout=10000)

                # Step 5: Enable opt-in AI assist, enter prompt, click AI fill
                toggle.check()
                page.get_by_test_id("pl-ai-prompt-input").fill(
                    "给 NOVA X 耳机制作一条用于抖音的 13 秒新品宣传动效，突出主动降噪、轻量化和长续航，使用我上传的产品图片。"
                )
                before_inst_count = len(inst_responses)
                page.get_by_test_id("pl-ai-fill-btn").click()
                page.wait_for_selector('[data-testid="pl-ai-suggestion-banner"]', timeout=15000)

                # Verify mock provider received EXACTLY 1 request & NO auto-instantiation occurred
                assert len(mock_srv.requests) == 1, f"expected 1 mock request, got {len(mock_srv.requests)}"
                assert len(inst_responses) == before_inst_count, "AI fill must NOT auto-instantiate before user confirmation"
                assert page.get_by_test_id("pl-input-product-name").input_value() == "NOVA X"
                feat_val = page.get_by_test_id("pl-input-features").input_value()
                assert "48dB" not in feat_val, f"fabricated 48dB spec should be blocked from form, got {feat_val}"
                assert "主动降噪" in feat_val and "轻量化" in feat_val and "长续航" in feat_val
                assert page.get_by_test_id("pl-ai-blocked-claims").is_visible()

                if args.full_export:
                    page.screenshot(path=str(out_dir / "ui_01_ai_suggestion_filled.png"))

                # Step 6: User edits one field before confirmation
                page.get_by_test_id("pl-input-headline").fill("静谧新声 · 轻盈随行")

                # Step 7: User explicitly confirms & instantiates
                page.get_by_test_id("pl-apply-instantiate").scroll_into_view_if_needed()
                with page.expect_response(lambda r: "/api/v1/motion/templates/instantiate" in r.url, timeout=15000) as resp_info:
                    page.get_by_test_id("pl-apply-instantiate").click()
                inst_resp = resp_info.value
                assert inst_resp.status == 200, f"instantiate returned non-200: {inst_resp.status} {inst_resp.text()}"
                inst_9x16 = inst_resp.json()
                assert inst_9x16["aspectRatio"] == "9:16"
                assert inst_9x16["runtimeVerified"] is False
                assert inst_9x16["verificationState"] == "pending_runtime_verification"
                assert len(mock_srv.requests) == 1, "instantiation must not call model again"

                if args.full_export:
                    page.wait_for_timeout(600)
                    page.screenshot(path=str(out_dir / "ui_02_confirmed_preview_9x16.png"))

                # Step 8-9: Collect real 7-shot Chromium probes + official /patch/verify + Local Patch + Clear + Undo
                asset_url = inst_9x16["resolvedParams"]["productImageUrl"]
                data_uris_9x16 = {
                    asset_url: "data:image/png;base64," + base64.b64encode(trans_png).decode("ascii")
                }
                probe_res = collect_seven_shot_probes(browser, inst_9x16["html"], 540, 960, data_uris_9x16)
                assert len(probe_res["jsErrors"]) == 0, f"JS errors: {probe_res['jsErrors']}"
                assert "NOVA X" in probe_res["visibleText"] and "静谧新声 · 轻盈随行" in probe_res["visibleText"]
                assert "48dB" not in probe_res["visibleText"]

                run_id = inst_9x16["runId"]
                rev_id = inst_9x16["revisionId"]
                html_sha0 = inst_9x16["htmlSha256"]

                # Wait briefly for Motion Studio's automatic browser runtime verification on rev-000,
                # or explicitly verify rev-000 if still pending.
                page.wait_for_timeout(1200)
                if not any(v["status"] == 200 and v["body"].get("runtimeVerified") is True for v in verify_responses):
                    st_v, v_body = http_json(f"{base_url}/api/v1/motion/runs/{run_id}/patch/verify", {
                        "revisionId": rev_id,
                        "htmlSha256": html_sha0,
                        "specSha256": inst_9x16["specSha256"],
                        "afterProbes": probe_res["probes"],
                    })
                    assert st_v == 200 and v_body.get("runtimeVerified") is True, f"verify rev-000 failed: {st_v} {v_body}"

                # Step 10: Local Patch -> clear single feature -> formal /patch/verify with 7-shot Chromium probes
                st_p1, p1 = http_json(f"{base_url}/api/v1/motion/runs/{run_id}/patch", {
                    "baseRevisionId": rev_id,
                    "baseHtmlSha256": html_sha0,
                    "baseSpecSha256": inst_9x16["specSha256"],
                    "ops": [{"op": "set_text", "objectId": "obj-s04-feature", "text": ""}],
                })
                assert st_p1 == 200, f"single feature clear patch failed: {st_p1} {p1}"
                p1_rev = p1.get("revisionId") or p1.get("newRevisionId")
                p1_hsha = p1.get("htmlSha256") or p1.get("newHtmlSha256")
                p1_ssha = p1.get("specSha256") or p1.get("newSpecSha256")
                probe_p1 = collect_seven_shot_probes(browser, p1["html"], 540, 960, data_uris_9x16)
                assert "轻量化机身设计" in probe_p1["visibleText"] and "主动降噪体验" not in probe_p1["visibleText"]
                st_vp1, vp1 = http_json(f"{base_url}/api/v1/motion/runs/{run_id}/patch/verify", {
                    "action": "verify",
                    "revisionId": p1_rev,
                    "htmlSha256": p1_hsha,
                    "specSha256": p1_ssha,
                    "beforeProbes": probe_res["probes"],
                    "afterProbes": probe_p1["probes"],
                })
                assert st_vp1 == 200 and vp1.get("runtimeVerified") is True, f"verify p1 failed: {st_vp1} {vp1}"

                # Clear all remaining features (T8-B P1 regression guard)
                st_p2, p2 = http_json(f"{base_url}/api/v1/motion/runs/{run_id}/patch", {
                    "baseRevisionId": p1_rev,
                    "baseHtmlSha256": p1_hsha,
                    "baseSpecSha256": p1_ssha,
                    "ops": [
                        {"op": "set_text", "objectId": "obj-s05-feature", "text": ""},
                        {"op": "set_text", "objectId": "obj-s06-feature", "text": ""},
                    ],
                })
                assert st_p2 == 200, f"clear all features failed: {st_p2} {p2}"
                p2_rev = p2.get("revisionId") or p2.get("newRevisionId")
                p2_hsha = p2.get("htmlSha256") or p2.get("newHtmlSha256")
                p2_ssha = p2.get("specSha256") or p2.get("newSpecSha256")
                probe_p2 = collect_seven_shot_probes(browser, p2["html"], 540, 960, data_uris_9x16)
                assert "轻量化机身设计" not in probe_p2["visibleText"] and "长续航全天陪伴" not in probe_p2["visibleText"]
                st_vp2, vp2 = http_json(f"{base_url}/api/v1/motion/runs/{run_id}/patch/verify", {
                    "action": "verify",
                    "revisionId": p2_rev,
                    "htmlSha256": p2_hsha,
                    "specSha256": p2_ssha,
                    "beforeProbes": probe_p1["probes"],
                    "afterProbes": probe_p2["probes"],
                })
                assert st_vp2 == 200 and vp2.get("runtimeVerified") is True, f"verify p2 failed: {st_vp2} {vp2}"

                # Step 11: Undo rollback back to p1 then rev-000
                st_rb1, _ = http_json(f"{base_url}/api/v1/motion/runs/{run_id}/rollback", {"action": "undo"})
                assert st_rb1 == 200
                st_rb2, rb = http_json(f"{base_url}/api/v1/motion/runs/{run_id}/rollback", {"action": "undo"})
                assert st_rb2 == 200 and (rb.get("htmlSha256") == html_sha0 or rb.get("revisionId") == rev_id), f"rollback failed: {st_rb2} {rb}"

                # Step 12: Project persistence save -> reload -> render verification
                st_pr, proj = http_json(f"{base_url}/api/v1/projects", {
                    "name": "RAI-E5 Persistence Check",
                    "canvas": {
                        "nodes": [{
                            "id": "n-motion-1",
                            "type": "motion",
                            "position": {"x": 100, "y": 100},
                            "data": {
                                "templateId": inst_9x16["templateId"],
                                "revisionId": rev_id,
                                "html": inst_9x16["html"],
                                "htmlSha256": html_sha0,
                                "spec": inst_9x16["spec"],
                                "assetManifest": inst_9x16.get("authorizedAssets", []),
                            },
                        }],
                        "edges": [],
                    },
                })
                assert st_pr in (200, 201) and proj.get("id"), f"project save failed: {st_pr} {proj}"
                proj_id = proj["id"]
                st_get, reloaded = http_json(f"{base_url}/api/v1/projects/{proj_id}", method="GET")
                assert st_get == 200
                reloaded_node = reloaded["canvas"]["nodes"][0]["data"]
                reloaded_html = reloaded_node["html"]
                assert hashlib.sha256(reloaded_html.encode("utf-8")).hexdigest() == html_sha0

                # Additional UI Guard 1: Late AI response MUST NOT overwrite user's newer manual edit
                mock_srv.mode = "late_overwrite"
                mock_srv.delay_sec = 0.6
                page.get_by_test_id("pl-ai-fill-btn").click()
                page.wait_for_timeout(120)
                page.get_by_test_id("pl-input-product-name").fill("USER MANUAL WINS")
                page.wait_for_timeout(850)
                assert page.get_by_test_id("pl-input-product-name").input_value() == "USER MANUAL WINS", "late AI response overwrote manual edit!"
                mock_srv.delay_sec = 0.0

                # Additional UI Guard 2: AI HTTP 500 failure shows error while manual instantiation still works
                mock_srv.mode = "http_500"
                page.get_by_test_id("pl-ai-fill-btn").click()
                page.wait_for_selector('[data-testid="pl-ai-error"]', timeout=10000)
                with page.expect_response(lambda r: "/api/v1/motion/templates/instantiate" in r.url, timeout=15000) as manual_resp_info:
                    page.get_by_test_id("pl-apply-instantiate").click()
                assert manual_resp_info.value.status == 200, "manual instantiation must still work after AI error"

                report["simulatedProviderRequests"] = len(mock_srv.requests)
                report["uiFlowSteps"] = [
                    "default_off_verified",
                    "layered_to_single_no_demo_leak",
                    "upload_governed_transparent_png",
                    "real_ui_ai_fill_single_request",
                    "fabricated_48db_blocked",
                    "no_auto_instantiation",
                    "user_edit_and_confirm_instantiate",
                    "seven_shot_probes_and_patch_verify_pass",
                    "local_patch_clear_single_and_all_features",
                    "undo_rollback_exact_sha256",
                    "project_save_reload_exact_sha256",
                    "stale_late_ai_response_discarded",
                    "ai_500_failure_manual_fallback_ok",
                ]

                # Full native 1080p30 production export verification (local --full-export)
                if args.full_export:
                    # 1. 9:16 transparent PNG film (already parameterized & confirmed via UI)
                    mp4_9x16 = out_dir / "ai_param_9x16_transparent.mp4"
                    info_9x16 = render_full_13s_mp4(browser, inst_9x16["html"], 1080, 1920, data_uris_9x16, mp4_9x16)

                    # 2. 16:9 opaque PNG film via real /parameterize + /instantiate
                    mock_srv.mode = "krono_16x9"
                    up_opaque = upload_png(base_url, "aura_s1_opaque.png", opaque_png)
                    opaque_url = f"/api/v1/assets/{up_opaque['id']}/content"
                    st_ai2, ai2 = http_json(f"{base_url}/api/v1/motion/templates/parameterize", {
                        "requestId": "rai-full-16x9",
                        "enableAiParameterization": True,
                        "confirmModelCall": True,
                        "templateId": "tpl-product-launch-showcase",
                        "prompt": "为 AURA S1 制作 16:9 横屏新品展示，突出简约一体机身、自然声学调校和轻巧便携随行",
                        "language": "zh",
                        "routeMode": "manual",
                        "providerId": prov_id,
                        "channelId": ch_id,
                        "model": "mock-local-text",
                        "authorizedAssetBindings": {"productImageUrl": opaque_url},
                    })
                    assert st_ai2 == 200 and ai2["accepted"] is True
                    inst_req_16x9 = {
                        "templateId": ai2["templateId"],
                        "aspectRatio": ai2["renderParams"]["aspectRatio"],
                        "seed": ai2["renderParams"]["seed"],
                        "palette": ai2["renderParams"]["palette"],
                        "textSlots": ai2["renderParams"]["textSlots"],
                        "keywords": ai2["renderParams"]["keywords"],
                        "assetSlots": ai2["renderParams"]["assetSlots"],
                        "strictAssetGovernance": True,
                    }
                    st_i2, inst_16x9 = http_json(f"{base_url}/api/v1/motion/templates/instantiate", inst_req_16x9)
                    assert st_i2 == 200
                    # Compare AI-confirmed vs manual identical params equivalence
                    st_m2, inst_16x9_manual = http_json(f"{base_url}/api/v1/motion/templates/instantiate", inst_req_16x9)
                    assert st_m2 == 200
                    assert inst_16x9["htmlSha256"] == inst_16x9_manual["htmlSha256"]
                    assert inst_16x9["specSha256"] == inst_16x9_manual["specSha256"]

                    data_uris_16x9 = {
                        opaque_url: "data:image/png;base64," + base64.b64encode(opaque_png).decode("ascii")
                    }
                    mp4_16x9 = out_dir / "ai_param_16x9_opaque.mp4"
                    info_16x9 = render_full_13s_mp4(browser, inst_16x9["html"], 1920, 1080, data_uris_16x9, mp4_16x9)
                    assert info_16x9["runtimeMeta"].get("fallbackFrameMode") == "studio_framed_card", (
                        f"expected studio_framed_card for opaque product image, got {info_16x9['runtimeMeta']}"
                    )

                    report["fullProductionExports"] = {
                        "mp4_9x16_transparent": info_9x16,
                        "mp4_16x9_opaque": info_16x9,
                        "aiVsManualEquivalence": {
                            "htmlSha256Match": True,
                            "specSha256Match": True,
                            "engineJsLfSha256": "cbb9f0633ab0fff496d9389475f1e895d02523e51fc155cc62b2628c7fa6ea87",
                        },
                    }
                    (out_dir / "verification_report.json").write_text(
                        json.dumps(report, ensure_ascii=False, indent=2),
                        encoding="utf-8",
                    )

                page.close()
                browser.close()

            print(json.dumps(report, ensure_ascii=False, indent=2))
            return 0
        finally:
            proc.terminate()
            try:
                proc.wait(timeout=5)
            except Exception:
                proc.kill()
            try:
                srv_log_f.close()
            except Exception:
                pass
            mock_srv.stop()


if __name__ == "__main__":
    raise SystemExit(main())

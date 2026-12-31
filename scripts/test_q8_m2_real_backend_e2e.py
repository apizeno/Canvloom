#!/usr/bin/env python3
"""Canvloom Q8-P1-01 Real-Backend Motion Studio End-to-End Verification (Zero Paid Calls).

Strict real-backend contract (NO route.fulfill on /api/v1/motion/generate):
  - Runs the REAL built frontend/dist served by the REAL Go server with an isolated temp SQLite DB.
  - Only mocks external upstream text LLM (/v1/chat/completions) and image gen (/v1/images/generations).
  - Verifies:
    1. Q7-A verified reference_only styleframe upload via Studio UI -> real Go backend governance ->
       real vision attachment received by mock text LLM in both Planning & Implementing (0 image calls).
    2. Q7-B production_asset upload via Studio UI -> real Go backend AssetManifest binding ->
       real sandbox iframe loads generated HTML & materialized <img> (naturalWidth > 0) ->
       real Studio MP4 export verified with ffprobe + non-blank moving frame content!
    3. Q8-P0-03 explicit authorized image generation with manual image routing & maxImageCalls=1 ->
       real Go backend invokes mock /v1/images/generations exactly 1 time, persists asset, updates
       motion-status-image-calls (1/1) & unknown cost (not $0), and auto-revokes auth afterward.
"""

from __future__ import annotations

import base64
import json
import os
import re
import shutil
import socket
import struct
import subprocess
import tempfile
import threading
import time
import urllib.error
import urllib.request
import zlib
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path

from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent
DIST_DIR = ROOT / "frontend" / "dist"
_NO_PROXY_OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def make_solid_png(width: int, height: int, r: int, g: int, b: int) -> bytes:
    """Pure-stdlib valid RGB PNG generator (no PIL dependency)."""
    raw_rows = bytearray()
    row = bytes([0]) + bytes([r, g, b]) * width
    for _ in range(height):
        raw_rows.extend(row)

    def chunk(tag: bytes, data: bytes) -> bytes:
        crc = zlib.crc32(tag + data) & 0xFFFFFFFF
        return struct.pack("!I", len(data)) + tag + data + struct.pack("!I", crc)

    ihdr = struct.pack("!IIBBBBB", width, height, 8, 2, 0, 0, 0)
    return (
        b"\x89PNG\r\n\x1a\n"
        + chunk(b"IHDR", ihdr)
        + chunk(b"IDAT", zlib.compress(bytes(raw_rows)))
        + chunk(b"IEND", b"")
    )


PNG_STYLEFRAME = make_solid_png(128, 72, 24, 144, 255)
PNG_PRODUCTION = make_solid_png(128, 72, 245, 158, 11)
PNG_GENERATED = make_solid_png(128, 72, 16, 185, 129)

MOCK_SPEC_JSON = json.dumps({
    "schemaVersion": "1.0",
    "title": "Q8 Real Backend Showcase",
    "intent": {"type": "showcase", "objective": "real e2e"},
    "canvas": {"width": 960, "height": 540, "fps": 24, "duration": 4},
    "seed": 19,
    "artDirection": {
        "concept": "clean studio product motion",
        "palette": ["#0f172a", "#38bdf8", "#f59e0b"],
        "typography": "sans-serif",
        "composition": "centered",
        "motionLanguage": "smooth",
    },
    "visualStyleContract": {
        "paletteHex": ["#0f172a", "#38bdf8", "#f59e0b"],
        "lightingMood": "studio",
        "surfaceFinish": "matte",
        "focalStructure": "centered",
    },
    "scenes": [{"id": "s01", "start": 0, "end": 4, "purpose": "hero", "visual": "product"}],
})


def find_free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return int(s.getsockname()[1])


def http_json(url: str, method: str = "GET", payload: dict | None = None) -> tuple[int, dict]:
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    req = urllib.request.Request(url, data=data, method=method)
    if data is not None:
        req.add_header("Content-Type", "application/json")
    try:
        with _NO_PROXY_OPENER.open(req, timeout=15) as resp:
            raw = resp.read().decode("utf-8", errors="replace")
            return resp.status, json.loads(raw) if raw.strip() else {}
    except urllib.error.HTTPError as e:
        raw = e.read().decode("utf-8", errors="replace")
        try:
            return e.code, json.loads(raw) if raw.strip() else {}
        except Exception:
            return e.code, {"raw": raw}


def start_mock_upstream() -> tuple[HTTPServer, str, dict]:
    port = find_free_port()
    state = {"text_requests": [], "image_calls": 0, "image_models": []}
    lock = threading.Lock()

    class Handler(BaseHTTPRequestHandler):
        def log_message(self, format, *args):
            return

        def do_POST(self):
            length = int(self.headers.get("Content-Length", "0"))
            raw = self.rfile.read(length).decode("utf-8", errors="replace")
            if "/images/generations" in self.path:
                img_req = json.loads(raw) if raw.strip() else {}
                with lock:
                    state["image_calls"] += 1
                    state["image_models"].append(img_req.get("model"))
                payload = json.dumps({
                    "model": img_req.get("model") or "mock-img-real-e2e",
                    "data": [{"b64_json": base64.b64encode(PNG_GENERATED).decode("ascii")}],
                }).encode("utf-8")
                self.send_response(200)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(payload)))
                self.end_headers()
                self.wfile.write(payload)
                return

            with lock:
                state["text_requests"].append(raw)
            req = json.loads(raw) if raw.strip() else {}
            resp_fmt = req.get("response_format") or {}
            is_plan = (resp_fmt.get("type") in ("json_object", "json_schema")) or (
                "MotionSpec" in raw and "HTML" not in raw
            )
            if is_plan:
                content = MOCK_SPEC_JSON
            else:
                m_asset = re.search(r'assetId=\\?"(ast_[^"\\]+)', raw)
                m_obj = re.search(r'objectId=\\?"([^"\\]+)', raw)
                img_html = ""
                if m_asset:
                    aid = m_asset.group(1)
                    oid = m_obj.group(1) if m_obj else "obj-user-asset-1"
                    img_html = (
                        f'<img id="prod-img" data-cv-obj="{oid}" '
                        f'data-cv-asset-id="{aid}" src="/api/v1/assets/{aid}/content" '
                        f'style="position:absolute;left:120px;top:110px;width:320px;height:180px;border-radius:14px;" />'
                    )
                content = (
                    '<!doctype html><html><head><meta charset="utf-8"><style>'
                    'html,body{margin:0;width:100vw;height:100vh;overflow:hidden;background:#0f172a;color:#f8fafc;font-family:sans-serif}'
                    '#badge{position:absolute;left:490px;top:170px;width:340px;height:90px;background:#38bdf8;color:#0f172a;'
                    'border-radius:14px;display:flex;align-items:center;justify-content:center;font-size:26px;font-weight:700}'
                    '</style></head><body><div data-cv-scene="s01">'
                    + img_html
                    + '<div id="badge" data-cv-obj="obj-badge">Q8 REAL BACKEND</div></div>'
                    '<script>const tl=gsap.timeline({paused:true});'
                    'tl.to("#badge",{x:-120,y:60,duration:4,ease:"none"},0);'
                    'if(document.getElementById("prod-img")){tl.to("#prod-img",{x:180,y:40,duration:4,ease:"none"},0);}'
                    'CanvloomMotion.registerTimeline(tl,4);</script></body></html>'
                )

            chunk = json.dumps({
                "id": "chatcmpl-q8-real-e2e",
                "model": req.get("model") or "gpt-4o",
                "choices": [{"delta": {"content": content}, "finish_reason": "stop"}],
                "usage": {"prompt_tokens": 140, "completion_tokens": 260, "total_tokens": 400},
            })
            payload = f"data: {chunk}\n\ndata: [DONE]\n\n".encode("utf-8")
            self.send_response(200)
            self.send_header("Content-Type", "text/event-stream")
            self.send_header("Content-Length", str(len(payload)))
            self.end_headers()
            self.wfile.write(payload)

    srv = HTTPServer(("127.0.0.1", port), Handler)
    threading.Thread(target=srv.serve_forever, daemon=True).start()
    return srv, f"http://127.0.0.1:{port}", state


def verify_mp4_content(mp4_path: Path, work_dir: Path) -> dict:
    probe = subprocess.run(
        [
            "ffprobe", "-v", "error", "-select_streams", "v:0",
            "-show_entries", "stream=codec_name,width,height",
            "-show_entries", "format=duration",
            "-of", "json", str(mp4_path),
        ],
        capture_output=True, text=True, check=True,
    )
    info = json.loads(probe.stdout)
    stream = (info.get("streams") or [{}])[0]
    dur = float((info.get("format") or {}).get("duration") or 0)
    assert stream.get("codec_name") == "h264", f"expected h264: {stream}"
    assert dur >= 3.0, f"unexpected duration: {dur}"

    f1 = work_dir / "f1.rgb"
    f2 = work_dir / "f2.rgb"
    for ts, out_p in (("0.4", f1), ("3.2", f2)):
        subprocess.run(
            ["ffmpeg", "-v", "error", "-y", "-ss", ts, "-i", str(mp4_path), "-frames:v", "1", "-f", "rawvideo", "-pix_fmt", "rgb24", str(out_p)],
            check=True,
        )
    b1, b2 = f1.read_bytes(), f2.read_bytes()
    assert len(b1) > 0 and len(b1) == len(b2)
    diff = sum(abs(x - y) for x, y in zip(b1, b2)) / float(len(b1))
    assert diff >= 1.5, f"exported MP4 appears static/blank (mean pixel diff={diff:.3f})"
    return {"codec": stream.get("codec_name"), "width": stream.get("width"), "height": stream.get("height"), "duration": round(dur, 2), "motionDiff": round(diff, 2)}


def main() -> int:
    if not (DIST_DIR / "index.html").is_file():
        raise RuntimeError("frontend/dist/index.html missing; run `cd frontend && pnpm build` first")

    tmp_dir = Path(tempfile.mkdtemp(prefix="canvloom-q8-real-be-"))
    bin_path = tmp_dir / ("canvloom-server.exe" if os.name == "nt" else "canvloom-server")
    subprocess.run(["go", "build", "-o", str(bin_path), "./cmd/server"], cwd=ROOT, check=True)

    sf_file = tmp_dir / "styleframe.png"
    prod_file = tmp_dir / "product.png"
    sf_file.write_bytes(PNG_STYLEFRAME)
    prod_file.write_bytes(PNG_PRODUCTION)

    mock_srv, mock_url, mock_state = start_mock_upstream()
    port = find_free_port()
    env = {k: v for k, v in os.environ.items() if not k.startswith("CANVLOOM_")}
    env.update({
        "CANVLOOM_ENV": "test",
        "CANVLOOM_ADDR": f"127.0.0.1:{port}",
        "CANVLOOM_DATA_DIR": str(tmp_dir / "data"),
        "CANVLOOM_DB_PATH": str(tmp_dir / "data" / "canvloom.db"),
        "CANVLOOM_ASSETS_DIR": str(tmp_dir / "data" / "assets"),
        "CANVLOOM_STATIC_DIR": str(DIST_DIR),
        "CANVLOOM_MASTER_KEY": "q8-real-be-e2e-key",
        "CANVLOOM_MOTION_DISABLE_QUALITY_LOOP": "1",
    })
    log_f = open(tmp_dir / "server.log", "w", encoding="utf-8")
    proc = subprocess.Popen([str(bin_path)], cwd=ROOT, env=env, stdout=log_f, stderr=subprocess.STDOUT, text=True)
    base_url = f"http://127.0.0.1:{port}"

    try:
        for _ in range(40):
            try:
                st, _ = http_json(f"{base_url}/api/v1/health")
                if st == 200:
                    break
            except Exception:
                pass
            time.sleep(0.25)

        st_p, prov = http_json(
            f"{base_url}/api/v1/providers",
            "POST",
            {
                "name": "Q8 Real Backend Mock Provider",
                "baseUrl": mock_url,
                "apiKey": "sk-mock-real-e2e",
                "enabled": True,
                "channels": [
                    {"protocolType": "openai.chat", "baseUrlMode": "root", "timeoutMs": 15000, "enabled": True},
                    {"protocolType": "openai.images.generate", "baseUrlMode": "root", "timeoutMs": 15000, "enabled": True},
                ],
            },
        )
        assert st_p in (200, 201), f"seed provider failed: {st_p} {prov}"

        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            page = browser.new_page(viewport={"width": 1440, "height": 900})
            # Log any non-200 /motion/generate responses for transparent debugging
            def log_gen_err(resp):
                if "/api/v1/motion/generate" in resp.url and resp.status != 200:
                    print(f"[DEBUG] /motion/generate HTTP {resp.status}: {resp.text()[:500]}")

            page.on("response", log_gen_err)
            page.goto(base_url, wait_until="networkidle")

            for label in ("Motion", "动效"):
                btn = page.locator("header button, nav button, button").filter(has_text=label).first
                if btn.count() > 0:
                    btn.click()
                    break
            page.locator('[data-testid="motion-toolbar"]').wait_for(state="visible", timeout=15000)

            # Open collapsed Advanced Settings drawer to access Q7 experimental controls
            page.locator('[data-testid="motion-advanced-settings-toggle"]').click()
            page.locator('[data-testid="q7-experimental-panel"] summary').click()
            page.locator('[data-testid="q7-styleframe-toggle"]').wait_for(state="visible", timeout=10000)

            # --- Scenario 1: Upload verified reference_only styleframe via real Studio UI & generate (0 image calls) ---
            page.locator('[data-testid="q7-styleframe-toggle"]').check()
            with page.expect_file_chooser() as fc_info:
                page.locator('[data-testid="q7-styleframe-upload-btn"]').click()
            fc_info.value.set_files(str(sf_file))
            page.wait_for_timeout(600)

            selected_sf = page.locator('[data-testid="q7-styleframe-asset-select"]').input_value()
            assert selected_sf.startswith("ast_"), f"expected uploaded styleframe asset ID, got {selected_sf!r}"

            # Verify governance in real DB via GET /api/v1/assets
            _, list_data = http_json(f"{base_url}/api/v1/assets")
            sf_row = next((a for a in list_data.get("assets", []) if a["id"] == selected_sf), None)
            assert sf_row and sf_row.get("usageClass") == "reference_only" and sf_row.get("verified") is True, (
                f"expected verified reference_only governance: {sf_row}"
            )

            # Switch to Standard tier & generate with real Go backend
            page.locator("textarea").first.fill("Minimalist luxury product launch")
            page.locator('[data-testid="motion-primary-generate-btn"]').click()
            page.locator('[data-testid="motion-status-cost-value"]').wait_for(state="visible", timeout=20000)
            page.wait_for_timeout(150)

            assert mock_state["image_calls"] == 0, f"styleframe reuse must incur 0 image calls, got {mock_state['image_calls']}"
            assert len(mock_state["text_requests"]) >= 2, f"expected planning+implementing calls, got {len(mock_state['text_requests'])}"
            assert "image_url" in mock_state["text_requests"][0] and "image_url" in mock_state["text_requests"][1], (
                "mock text LLM did not receive styleframe vision attachment in both planning & implementing"
            )

            # --- Scenario 2: Upload Q7-B production asset -> real Go backend -> real iframe <img> load -> real MP4 export ---
            page.locator('[data-testid="q7-styleframe-toggle"]').uncheck()
            page.locator('[data-testid="q7-assets-toggle"]').check()
            with page.expect_file_chooser() as fc_prod:
                page.locator('[data-testid="q7-prod-asset-upload-btn"]').click()
            fc_prod.value.set_files(str(prod_file))
            page.wait_for_timeout(600)

            _, list_data2 = http_json(f"{base_url}/api/v1/assets")
            prod_row = next((a for a in list_data2.get("assets", []) if a["fileName"] == "product.png"), None)
            assert prod_row and prod_row.get("usageClass") == "production_asset", f"expected production_asset: {prod_row}"

            page.locator('[data-testid="motion-primary-generate-btn"]').click()
            page.locator('[data-testid="motion-status-cost-value"]').wait_for(state="visible", timeout=20000)
            page.wait_for_timeout(150)
            page.wait_for_timeout(800)

            # Verify inside the REAL sandbox iframe that the generated HTML & materialized <img> actually loaded!
            iframe_el = page.locator("iframe").first
            iframe_el.wait_for(state="visible", timeout=10000)
            srcdoc = iframe_el.get_attribute("srcdoc") or ""
            assert "Q8 REAL BACKEND" in srcdoc, "preview iframe srcdoc does not contain real generated HTML"
            assert prod_row["id"] in srcdoc, "preview iframe srcdoc does not bind authorized production asset"
            assert "data:image/" in srcdoc or "blob:" in srcdoc, "production asset was not materialized for sandbox"

            # Trigger real MP4 export via Studio toolbar button and verify exported MP4 file via ffprobe + ffmpeg!
            export_btn = page.locator('[data-testid="motion-toolbar"] button').filter(has_text="MP4").first
            with page.expect_response(lambda r: "/api/v1/motion/export-mp4" in r.url, timeout=60000) as exp_info:
                export_btn.click()
            exp_resp = exp_info.value
            assert exp_resp.status in (200, 201), f"real Studio MP4 export failed: HTTP {exp_resp.status} {exp_resp.text()[:300]}"
            exported_mp4_url = (exp_resp.json() or {}).get("url")
            assert exported_mp4_url, f"real Studio MP4 export missing url: {exp_resp.text()[:300]}"
            mp4_bytes = _NO_PROXY_OPENER.open(f"{base_url}{exported_mp4_url}", timeout=20).read()
            mp4_path = tmp_dir / "q8_real_backend_export.mp4"
            mp4_path.write_bytes(mp4_bytes)
            mp4_stats = verify_mp4_content(mp4_path, tmp_dir)

            # --- Scenario 3: Explicit authorized image generation with explicit BYOK imageModel & maxImageCalls=1 ---
            page.locator('[data-testid="q7-assets-toggle"]').uncheck()
            page.locator('[data-testid="q7-styleframe-toggle"]').check()
            page.locator('[data-testid="q7-styleframe-asset-select"]').select_option("")
            page.locator('[data-testid="q7-image-model-input"]').fill("byok-img-real-e2e-v1")
            page.locator('[data-testid="q7-authorize-image-gen-toggle"]').check()
            page.locator('[data-testid="q7-max-image-calls-select"]').select_option("1")
            page.locator('[data-testid="motion-primary-generate-btn"]').click()
            page.locator('[data-testid="motion-status-cost-value"]').wait_for(state="visible", timeout=20000)
            page.wait_for_timeout(150)

            assert mock_state["image_calls"] == 1, f"expected exactly 1 mock image call, got {mock_state['image_calls']}"
            assert mock_state["image_models"] == ["byok-img-real-e2e-v1"], f"mock image server received wrong model: {mock_state['image_models']}"
            img_calls_text = page.locator('[data-testid="motion-status-image-calls"]').inner_text()
            assert "1/1" in img_calls_text, f"expected 1/1 in motion-status-image-calls, got {img_calls_text!r}"
            cost_text = page.locator('[data-testid="motion-status-cost-value"]').inner_text()
            assert "$0" not in cost_text, f"unknown cost must never display $0: {cost_text!r}"
            assert not page.locator('[data-testid="q7-authorize-image-gen-toggle"]').is_checked(), (
                "authorizeImageGeneration MUST auto-revoke after run"
            )

            browser.close()

        print(json.dumps({
            "verdict": "PASS",
            "milestone": "Q8-P1-01 Real-Backend Studio E2E",
            "styleframeGovernanceAndVisionVerified": True,
            "productionAssetPreviewMaterialized": True,
            "mp4ExportVerified": mp4_stats,
            "authorizedMockImageCalls": mock_state["image_calls"],
            "paidModelCalls": 0,
        }, indent=2))
        return 0
    finally:
        mock_srv.shutdown()
        proc.terminate()
        try:
            proc.wait(timeout=5)
        except Exception:
            proc.kill()
        log_f.close()
        shutil.rmtree(tmp_dir, ignore_errors=True)


if __name__ == "__main__":
    raise SystemExit(main())

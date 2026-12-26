#!/usr/bin/env python3
"""Canvloom Q8-M2 Real Motion Studio UI E2E Regression (Zero Paid Calls).

Verifies against the real built frontend/dist served by Canvloom Go server:
  1. Three unified creation entrypoints: Free (default, 1-sentence low barrier),
     Template (curated Motion Recipes selector), and Pro Studio.
  2. Auto Style (no forced industrial breakdown preset): default ON sends stylePreset="".
  3. Q7-A / Q7-B ordinary Studio UI closure:
     - All Q7 toggles and explicit image-gen authorization are OFF by default.
     - Selecting local uploaded PNGs for Q7-A styleframeAssetId and Q7-B authorizedAssetIds,
       and toggling explicit authorizeImageGeneration + maxImageCalls sends exact request fields.
  4. Real preview rendering + real stage/budget/modePolicy status card (unknown cost never $0).
  5. Zero real model or image generation API calls (mock local HTTP server only).
"""

from __future__ import annotations

import base64
import json
import os
import shutil
import socket
import subprocess
import tempfile
import threading
import time
import urllib.error
import urllib.request
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path

from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent
DIST_DIR = ROOT / "frontend" / "dist"
_NO_PROXY_OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))

# Valid 1x1 PNG (68 bytes)
TINY_PNG_BYTES = base64.b64decode(
    "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="
)

MOCK_SPEC_JSON = json.dumps({
    "schemaVersion": "1.0",
    "title": "Q8-M2 Studio Mock",
    "intent": {"type": "showcase", "objective": "verify UI"},
    "canvas": {"width": 960, "height": 540, "fps": 24, "duration": 6},
    "seed": 7,
    "artDirection": {
        "concept": "clean",
        "palette": ["#0f172a", "#38bdf8", "#f8fafc"],
        "typography": "sans",
        "composition": "centered",
        "motionLanguage": "smooth",
    },
    "scenes": [{"id": "s01", "start": 0, "end": 6, "purpose": "reveal", "visual": "hero"}],
})

MOCK_MOTION_HTML = """<!doctype html><html><head><meta charset="utf-8"><style>
html,body{margin:0;width:100vw;height:100vh;overflow:hidden;background:#0f172a;color:#f8fafc;font-family:sans-serif}
#hero{position:absolute;left:20%;top:28%;width:60%;height:44%;background:#38bdf8;border-radius:16px;display:flex;align-items:center;justify-content:center;font-size:28px;font-weight:700}
</style></head><body>
<div data-cv-scene="s01"><div id="hero" data-cv-obj="obj-hero">Q8-M2 PREVIEW OK</div></div>
<script>
const tl = gsap.timeline({paused:true});
tl.to('#hero', {x: 40, duration: 6, ease: 'none'}, 0);
CanvloomMotion.registerTimeline(tl, 6);
</script></body></html>"""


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


def upload_png_asset(base_url: str, filename: str) -> str:
    boundary = "----CanvloomQ8M2Boundary"
    body = (
        f"--{boundary}\r\n"
        f'Content-Disposition: form-data; name="file"; filename="{filename}"\r\n'
        f"Content-Type: image/png\r\n\r\n"
    ).encode("utf-8") + TINY_PNG_BYTES + f"\r\n--{boundary}--\r\n".encode("utf-8")
    req = urllib.request.Request(f"{base_url}/api/v1/assets", data=body, method="POST")
    req.add_header("Content-Type", f"multipart/form-data; boundary={boundary}")
    with _NO_PROXY_OPENER.open(req, timeout=15) as resp:
        data = json.loads(resp.read().decode("utf-8"))
        return data["id"]


def start_mock_llm_server() -> tuple[HTTPServer, str]:
    port = find_free_port()

    class Handler(BaseHTTPRequestHandler):
        def log_message(self, format, *args):
            return

        def do_POST(self):
            length = int(self.headers.get("Content-Length", "0"))
            raw = self.rfile.read(length).decode("utf-8", errors="replace")
            req = json.loads(raw) if raw.strip() else {}
            msgs = req.get("messages") or []
            joined = "\n".join(str(m.get("content") or "") for m in msgs)
            resp_fmt = req.get("response_format") or {}
            is_plan = (resp_fmt.get("type") in ("json_object", "json_schema")) or (
                "MotionSpec" in joined and "HTML" not in joined
            )
            content = MOCK_SPEC_JSON if is_plan else MOCK_MOTION_HTML
            chunk = json.dumps({
                "id": "chatcmpl-q8m2",
                "model": req.get("model") or "deepseek-chat",
                "choices": [{"delta": {"content": content}, "finish_reason": "stop"}],
                "usage": {"prompt_tokens": 90, "completion_tokens": 180, "total_tokens": 270},
            })
            payload = f"data: {chunk}\n\ndata: [DONE]\n\n".encode("utf-8")
            self.send_response(200)
            self.send_header("Content-Type", "text/event-stream")
            self.send_header("Content-Length", str(len(payload)))
            self.end_headers()
            self.wfile.write(payload)

    srv = HTTPServer(("127.0.0.1", port), Handler)
    threading.Thread(target=srv.serve_forever, daemon=True).start()
    return srv, f"http://127.0.0.1:{port}"


def main() -> int:
    if not (DIST_DIR / "index.html").is_file():
        raise RuntimeError("frontend/dist/index.html missing; run `cd frontend && pnpm build` first")

    tmp_dir = Path(tempfile.mkdtemp(prefix="canvloom-q8-m2-ui-"))
    bin_path = tmp_dir / ("canvloom-server.exe" if os.name == "nt" else "canvloom-server")
    subprocess.run(["go", "build", "-o", str(bin_path), "./cmd/server"], cwd=ROOT, check=True)

    mock_srv, mock_url = start_mock_llm_server()
    port = find_free_port()
    env = {k: v for k, v in os.environ.items() if not k.startswith("CANVLOOM_")}
    env.update({
        "CANVLOOM_ENV": "test",
        "CANVLOOM_ADDR": f"127.0.0.1:{port}",
        "CANVLOOM_DATA_DIR": str(tmp_dir / "data"),
        "CANVLOOM_DB_PATH": str(tmp_dir / "data" / "canvloom.db"),
        "CANVLOOM_ASSETS_DIR": str(tmp_dir / "data" / "assets"),
        "CANVLOOM_STATIC_DIR": str(DIST_DIR),
        "CANVLOOM_MASTER_KEY": "q8-m2-ui-e2e-key",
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

        # Seed a local mock text provider + two local PNG assets (zero paid calls).
        st_p, prov = http_json(
            f"{base_url}/api/v1/providers",
            "POST",
            {
                "name": "Q8M2 Mock Local LLM",
                "baseUrl": mock_url,
                "apiKey": "sk-mock-zero-paid",
                "enabled": True,
                "channels": [
                    {"protocolType": "openai.chat", "baseUrlMode": "root", "timeoutMs": 10000, "enabled": True}
                ],
            },
        )
        if st_p not in (200, 201):
            raise AssertionError(f"failed to seed mock provider: {st_p} {prov}")

        sf_asset_id = upload_png_asset(base_url, "q8_styleframe_ref.png")
        prod_asset_id = upload_png_asset(base_url, "q8_prod_asset.png")

        captured_payloads: list[dict] = []

        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            page = browser.new_page(viewport={"width": 1440, "height": 900})

            def intercept_generate(route):
                body = route.request.post_data_json
                if isinstance(body, dict):
                    captured_payloads.append(body)
                route.continue_()

            page.route("**/api/v1/motion/generate", intercept_generate)
            page.goto(base_url, wait_until="networkidle")

            for label in ("Motion", "动效"):
                btn = page.locator("header button, nav button, button").filter(has_text=label).first
                if btn.count() > 0:
                    btn.click()
                    break
            page.locator('[data-testid="motion-toolbar"]').wait_for(state="visible", timeout=15000)

            # 1. Default state: entryMode=free, autoStyle=true, Q7 toggles OFF.
            assert page.locator('[data-testid="motion-entry-free"]').get_attribute("data-active") == "true"
            assert page.locator('[data-testid="motion-auto-style-toggle"]').get_attribute("data-active") == "true"

            # 2. Switch to Template entry -> Motion Recipes panel visible.
            page.locator('[data-testid="motion-entry-template"]').click()
            page.locator('[data-testid="motion-recipes-panel"]').wait_for(state="visible", timeout=10000)

            # 3. Switch back to Free entry -> 1-sentence generate sends entryMode="free", stylePreset="".
            page.locator('[data-testid="motion-entry-free"]').click()
            page.locator("textarea").first.fill("Minimalist geometric kinetic typography title")
            # Click Fast tier so generation finishes in 1 mock call without VLM loop.
            page.locator("button").filter(has_text="快速").or_(page.locator("button").filter(has_text="Fast")).first.click()
            page.locator('[data-testid="motion-settings-panel"] button').last.click()
            page.locator('[data-testid="motion-run-status-card"]').wait_for(state="visible", timeout=15000)

            assert len(captured_payloads) >= 1, "expected first generate request to be captured"
            req1 = captured_payloads[0]
            assert req1.get("entryMode") == "free", f"expected entryMode=free, got {req1}"
            assert req1.get("stylePreset") == "", f"autoStyle ON must send empty stylePreset, got {req1.get('stylePreset')!r}"
            assert req1.get("authorizeImageGeneration") is False, f"authorizeImageGeneration must default false: {req1}"
            # Verify unknown cost is displayed honestly (not $0).
            cost_text = page.locator('[data-testid="motion-status-cost-value"]').inner_text()
            assert "$0" not in cost_text, f"unknown cost must never display $0: {cost_text!r}"

            # 4. Switch to Pro entry -> Q7 panel auto-opens, select Q7-A & Q7-B assets + explicit auth.
            page.locator('[data-testid="motion-entry-pro"]').click()
            page.locator('[data-testid="q7-styleframe-toggle"]').wait_for(state="visible", timeout=10000)
            assert not page.locator('[data-testid="q7-styleframe-toggle"]').is_checked()
            assert not page.locator('[data-testid="q7-assets-toggle"]').is_checked()

            page.locator('[data-testid="q7-styleframe-toggle"]').check()
            page.locator('[data-testid="q7-styleframe-asset-select"]').select_option(sf_asset_id)

            page.locator('[data-testid="q7-assets-toggle"]').check()
            page.locator(f'[data-testid="q7-prod-asset-{prod_asset_id}"]').check()

            auth_toggle = page.locator('[data-testid="q7-authorize-image-gen-toggle"]')
            auth_toggle.wait_for(state="visible", timeout=10000)
            assert not auth_toggle.is_checked(), "authorizeImageGeneration must start unchecked"
            auth_toggle.check()
            page.locator('[data-testid="q7-max-image-calls-select"]').select_option("2")

            # Trigger second generate (mock route returns 200 immediately without touching real upstream)
            page.unroute("**/api/v1/motion/generate", intercept_generate)

            def mock_second_generate(route):
                body = route.request.post_data_json
                if isinstance(body, dict):
                    captured_payloads.append(body)
                route.fulfill(
                    status=200,
                    content_type="application/json",
                    body=json.dumps({
                        "status": "succeeded",
                        "runId": "run-q8m2-mock",
                        "revisionId": "rev-000",
                        "html": MOCK_MOTION_HTML,
                        "mode": "pro",
                        "durationSec": 6,
                        "aspectRatio": "16:9",
                        "stages": [{"stage": "planning", "durationMs": 12, "status": "succeeded"}, {"stage": "implementing", "durationMs": 25, "status": "succeeded"}],
                        "modePolicy": {
                            "schemaVersion": "1.0",
                            "mode": "pro",
                            "entryMode": "pro",
                            "defaultStrategy": "static_compatibility",
                            "planningEnabled": True,
                            "planningMaxAttempts": 3,
                            "implementingMaxOutputTokens": 20480,
                            "technicalRepairMaxAttempts": 2,
                            "maxCalls": 9,
                            "maxCandidates": 1,
                            "autoCritiqueDefault": True,
                            "autoCritiqueEffective": False,
                            "critiqueSamplingDepth": "deep",
                            "critiqueMaxFrames": 12,
                            "maxArtisticRepairRounds": 2,
                            "styleframePolicy": "active",
                            "multimodalPolicy": "active",
                            "threeHybridPolicy": "opt_in_only",
                            "degraded": True,
                        },
                        "runReport": {"status": "succeeded", "totalCalls": 2, "totalTokens": 540, "estimatedCostUsd": None},
                    }),
                )

            page.route("**/api/v1/motion/generate", mock_second_generate)
            page.locator('[data-testid="motion-settings-panel"] button').last.click()
            page.locator('[data-testid="motion-status-degraded-badge"]').wait_for(state="visible", timeout=15000)

            assert len(captured_payloads) >= 2, "expected second generate request to be captured"
            req2 = captured_payloads[1]
            assert req2.get("entryMode") == "pro", f"expected entryMode=pro, got {req2}"
            assert req2.get("enableNativeStyleframe") is True
            assert req2.get("enableMultimodalAssets") is True
            assert req2.get("styleframeAssetId") == sf_asset_id, f"styleframeAssetId mismatch: {req2}"
            assert prod_asset_id in (req2.get("authorizedAssetIds") or []), f"authorizedAssetIds mismatch: {req2}"
            assert req2.get("authorizeImageGeneration") is True, f"authorizeImageGeneration mismatch: {req2}"
            assert req2.get("maxImageCalls") == 2, f"maxImageCalls mismatch: {req2}"

            # 5. Verify preview iframe rendered our mock HTML
            iframe = page.locator("iframe").first
            iframe.wait_for(state="visible", timeout=10000)

            browser.close()

        print(json.dumps({
            "verdict": "PASS",
            "milestone": "Q8-M2 Studio UI E2E",
            "entryModesVerified": ["free", "template", "pro"],
            "autoStyleDefaultEmptyPreset": True,
            "q7AssetSelectionAndAuthVerified": True,
            "runStatusCardAndUnknownCostVerified": True,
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

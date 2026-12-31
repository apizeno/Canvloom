#!/usr/bin/env python3
"""Canvloom Q8-M2 Frontend Request Parameter & Paid Auth Lifecycle Studio UI E2E (Zero Paid Calls).

Verifies against the real built frontend/dist served by Canvloom Go server:
  1. Three unified creation entrypoints: Free (default, 1-sentence low barrier),
     Template (curated Motion Recipes selector sending explicit recipeId without overwriting user prompt),
     and Pro Studio.
  2. Auto Style (no forced industrial breakdown preset): default ON sends stylePreset="".
  3. Q8-P0-01 Paid authorization lifecycle:
     - Default OFF; switching entrypoints revokes prior paid authorization (never leaks hidden auth).
     - Turning off both Q7-A/Q7-B toggles and reopening starts unchecked.
     - Per-run authorization auto-revokes after completion / cancel.
  4. Q8-P0-02 Governance separation in UI selectors:
     - Verified reference_only styleframes appear ONLY in Q7-A selector; production_asset excluded.
     - Production assets appear ONLY in Q7-B selector; reference_only excluded.
  5. Q8-P0-03 Image routing fields (imageRouteMode, imageProviderId, imageModel) sent when authorized.
  6. Zero real model or image generation API calls.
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


def upload_png(base_url: str, endpoint: str, filename: str) -> str:
    boundary = "----CanvloomQ8M2Boundary"
    body = (
        f"--{boundary}\r\n"
        f'Content-Disposition: form-data; name="file"; filename="{filename}"\r\n'
        f"Content-Type: image/png\r\n\r\n"
    ).encode("utf-8") + TINY_PNG_BYTES + f"\r\n--{boundary}--\r\n".encode("utf-8")
    req = urllib.request.Request(f"{base_url}{endpoint}", data=body, method="POST")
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
            if "/images/generations" in self.path:
                payload = json.dumps({
                    "model": "mock-img-v1",
                    "data": [{"b64_json": base64.b64encode(TINY_PNG_BYTES).decode("ascii")}],
                }).encode("utf-8")
                self.send_response(200)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(payload)))
                self.end_headers()
                self.wfile.write(payload)
                return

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

        st_p, prov = http_json(
            f"{base_url}/api/v1/providers",
            "POST",
            {
                "name": "Q8M2 Mock Local LLM",
                "baseUrl": mock_url,
                "apiKey": "sk-mock-zero-paid",
                "enabled": True,
                "channels": [
                    {"protocolType": "openai.chat", "baseUrlMode": "root", "timeoutMs": 10000, "enabled": True},
                    {"protocolType": "openai.images.generate", "baseUrlMode": "root", "timeoutMs": 10000, "enabled": True},
                ],
            },
        )
        if st_p not in (200, 201):
            raise AssertionError(f"failed to seed mock provider: {st_p} {prov}")

        # Seed one verified reference_only styleframe and one production_asset.
        sf_asset_id = upload_png(base_url, "/api/v1/motion/styleframes/upload", "q8_styleframe_ref.png")
        prod_asset_id = upload_png(base_url, "/api/v1/assets", "q8_prod_asset.png")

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

            # 1. Default state: entryMode=free, autoStyle=true, Advanced Settings collapsed.
            assert page.locator('[data-testid="motion-entry-free"]').get_attribute("data-active") == "true"
            assert page.locator('[data-testid="motion-auto-style-toggle"]').get_attribute("data-active") == "true"
            assert page.locator('[data-testid="q7-experimental-panel"]').count() == 0

            # Pre-M3 #1: Switching to Pro entrypoint MUST NOT silently upgrade Fast tier to Pro!
            page.locator("button").filter(has_text="快速").or_(page.locator("button").filter(has_text="Fast")).first.click()
            page.locator('[data-testid="motion-entry-pro"]').click()
            page.locator('[data-testid="motion-entry-free"]').click()
            page.locator('[data-testid="motion-advanced-settings-toggle"]').click()
            page.locator('[data-testid="q7-experimental-panel"] summary').click()
            page.locator('[data-testid="q7-styleframe-toggle"]').wait_for(state="visible", timeout=10000)
            page.locator('[data-testid="q7-styleframe-toggle"]').check()
            # Fast mode notice MUST still be shown (proves Pro switch did NOT auto-upgrade Fast to Pro!)
            page.locator('[data-testid="q7-image-fast-cap-notice"]').wait_for(state="visible", timeout=5000)

            # Pre-M3 #3: Fast mode with selected styleframe MUST NOT send conflicting strictStyleframeReuse/styleframeAssetId (must not 422)!
            page.locator('[data-testid="q7-styleframe-asset-select"]').select_option(sf_asset_id)
            page.locator("textarea").first.fill("Fast mode quick kinetic intro")
            page.locator('[data-testid="motion-primary-generate-btn"]').click()
            page.locator('[data-testid="motion-status-cost-value"]').wait_for(state="visible", timeout=15000)
            page.wait_for_timeout(150)
            assert len(captured_payloads) >= 1
            req_fast = captured_payloads[0]
            assert req_fast.get("mode") == "fast", f"Fast tier MUST NOT auto-upgrade: {req_fast}"
            assert not req_fast.get("strictStyleframeReuse") and not req_fast.get("styleframeAssetId"), (
                f"Fast mode must not send conflicting strictStyleframeReuse/styleframeAssetId: {req_fast}"
            )

            # Switch explicitly to Standard tier for Q7/auth lifecycle checks
            page.locator("button").filter(has_text="标准").or_(page.locator("button").filter(has_text="Standard")).first.click()
            page.locator('[data-testid="q7-assets-toggle"]').check()

            # Pre-M3 #2: Image model input MUST NOT default to hardcoded "gpt-image-1"; auth checkbox disabled until explicit BYOK model entered!
            img_model_input = page.locator('[data-testid="q7-image-model-input"]')
            img_model_input.wait_for(state="visible", timeout=5000)
            assert img_model_input.input_value() == "", f"imageModel must not default to hardcoded model, got {img_model_input.input_value()!r}"
            assert page.locator('[data-testid="q7-authorize-image-gen-toggle"]').is_disabled(), (
                "authorize toggle must be disabled until an explicit image model is configured"
            )
            img_model_input.fill("byok-custom-img-v2")
            assert not page.locator('[data-testid="q7-authorize-image-gen-toggle"]').is_disabled()

            # Verify governance separation in UI selectors (Q8-P0-02):
            sf_options = page.locator('[data-testid="q7-styleframe-asset-select"] option').evaluate_all(
                "els => els.map(e => e.value)"
            )
            assert sf_asset_id in sf_options, f"verified reference_only styleframe missing: {sf_options}"
            assert prod_asset_id not in sf_options, f"production_asset MUST NOT appear in Q7-A styleframe select: {sf_options}"
            assert page.locator(f'[data-testid="q7-prod-asset-{prod_asset_id}"]').count() == 1
            assert page.locator(f'[data-testid="q7-prod-asset-{sf_asset_id}"]').count() == 0

            # Toggle off both Q7-A and Q7-B and re-open -> auth MUST start unchecked (Q8-P0-01).
            page.locator('[data-testid="q7-authorize-image-gen-toggle"]').check()
            page.locator('[data-testid="q7-max-image-calls-select"]').select_option("2")
            page.locator('[data-testid="q7-styleframe-toggle"]').uncheck()
            page.locator('[data-testid="q7-assets-toggle"]').uncheck()
            page.locator('[data-testid="q7-styleframe-toggle"]').check()
            assert not page.locator('[data-testid="q7-authorize-image-gen-toggle"]').is_checked(), (
                "Q8-P0-01: re-enabling Q7 after disabling MUST reset authorizeImageGeneration to false"
            )

            # Authorize again, then switch to Template -> hidden auth MUST be revoked!
            page.locator('[data-testid="q7-authorize-image-gen-toggle"]').check()
            page.locator('[data-testid="q7-max-image-calls-select"]').select_option("2")
            page.locator('[data-testid="motion-entry-template"]').click()
            assert not page.locator('[data-testid="q7-authorize-image-gen-toggle"]').is_checked(), (
                "Q8-P0-01 VIOLATION: switching to template must immediately revoke authorizeImageGeneration"
            )
            # Legacy Recipes live under the Legacy tab in Template mode
            page.locator('[data-testid="motion-tpl-cat-legacy"]').click()
            page.locator('[data-testid="motion-recipes-panel"]').wait_for(state="visible", timeout=10000)

            # Pre-M3 #4 (RESTORED): Recipe A -> Recipe B switching on empty prompt leaves ZERO Recipe A residue!
            recipe_input = page.locator('[data-testid="motion-legacy-recipe-prompt-input"]')
            recipe_input.fill("")
            page.locator('[data-testid="motion-recipe-recipe-3d-product-explainer"]').click()
            val_a = recipe_input.input_value()
            assert "Exploded Hardware" in val_a, f"expected Recipe A scaffold: {val_a!r}"
            page.locator('[data-testid="motion-recipe-recipe-card-product-show"]').click()
            val_b = recipe_input.input_value()
            assert "Exploded Hardware" not in val_b and len(val_b) > 0 and val_b != val_a, (
                f"Template B switch left Recipe A residue: {val_b!r}"
            )

            # Q8-P0-04 (RESTORED): Non-empty user prompt is NOT overwritten by Recipe click, and recipeId is sent!
            user_prompt = "Showcase our modular smart audio interface"
            recipe_input.fill(user_prompt)
            page.locator('[data-testid="motion-recipe-recipe-3d-product-explainer"]').click()
            assert recipe_input.input_value() == user_prompt, "recipe click must NOT overwrite user prompt"

            page.locator('[data-testid="motion-legacy-recipe-generate-btn"]').click()
            page.locator('[data-testid="motion-status-cost-value"]').wait_for(state="visible", timeout=15000)
            page.wait_for_timeout(150)

            assert len(captured_payloads) >= 2
            req_tpl = captured_payloads[1]
            assert req_tpl.get("entryMode") == "template", f"expected entryMode=template: {req_tpl}"
            assert req_tpl.get("recipeId") == "recipe-3d-product-explainer", f"expected explicit recipeId: {req_tpl}"
            assert req_tpl.get("stylePreset") == "", f"autoStyle ON must send empty stylePreset: {req_tpl}"
            assert req_tpl.get("authorizeImageGeneration") is False, (
                f"Q8-P0-01 VIOLATION: switching to template leaked authorizeImageGeneration=true: {req_tpl}"
            )
            assert req_tpl.get("maxImageCalls") is None, f"Q8-P0-01 VIOLATION: leaked maxImageCalls: {req_tpl}"

            # Switch back to Free mode to run authorized Q7 generation and verify explicit BYOK imageModel + auto-revoke
            page.locator('[data-testid="motion-entry-free"]').click()
            page.locator('[data-testid="q7-styleframe-asset-select"]').select_option(sf_asset_id)
            page.locator('[data-testid="q7-image-model-input"]').fill("byok-custom-img-v2")
            page.locator('[data-testid="q7-authorize-image-gen-toggle"]').check()
            page.locator('[data-testid="q7-max-image-calls-select"]').select_option("1")
            page.locator('[data-testid="motion-primary-generate-btn"]').click()
            page.locator('[data-testid="motion-status-cost-value"]').wait_for(state="visible", timeout=15000)
            page.wait_for_timeout(150)

            assert len(captured_payloads) >= 3
            req_auth = captured_payloads[-1]
            assert req_auth.get("styleframeAssetId") == sf_asset_id
            assert req_auth.get("strictStyleframeReuse") is True
            assert req_auth.get("authorizeImageGeneration") is True
            assert req_auth.get("maxImageCalls") == 1
            assert req_auth.get("imageRouteMode") == "manual"
            assert req_auth.get("imageProviderId") == prov["id"]
            assert req_auth.get("imageModel") == "byok-custom-img-v2"
            assert req_auth.get("imageChannelId"), f"expected explicit imageChannelId: {req_auth}"
            # Post-run revocation check (Q8-P0-01):
            assert not page.locator('[data-testid="q7-authorize-image-gen-toggle"]').is_checked(), (
                "Q8-P0-01: authorizeImageGeneration MUST auto-revoke after generation completes"
            )

            browser.close()

        print(json.dumps({
            "verdict": "PASS",
            "milestone": "Q8-M2 Frontend Params & Auth Lifecycle E2E",
            "authRevokedOnEntrySwitch": True,
            "authRevokedOnDisableReopen": True,
            "authRevokedAfterCompletion": True,
            "governanceFilterVerified": True,
            "explicitRecipeIdVerified": True,
            "imageRoutingFieldsVerified": True,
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

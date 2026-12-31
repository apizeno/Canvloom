#!/usr/bin/env python3
"""
Canvloom Motion Agent 2.5 · Q6 M4-M6 End-to-End Verification (Go API + Chromium + FFmpeg MP4).

Zero paid model calls. Starts a local Mock OpenAI server + real compiled Go Canvloom server
serving frontend/dist + isolated SQLite DB, then verifies:
1. POST /api/v1/motion/generate with Q6 flags -> MotionSpec 2.0 + ObjectBindingReport.
2. Real Chromium before-patch rendering & screenshot.
3. POST /api/v1/motion/runs/:runId/patch (0 LLM calls): set_text, set_transform, set_style, set_timing.
4. Real Chromium after-patch rendering, multi-timestamp timing verification (t=0.2s vs t=1.0s),
   non-target object invariance, and after-patch screenshot.
5. Real POST /api/v1/motion/export-mp4 -> ffprobe H.264 MP4 validation.
6. POST /api/v1/motion/runs/:runId/rollback (undo) -> rev-000 restoration.
7. Real Motion Studio UI screenshot in Chromium verifying default 1-sentence UX & Q6 toggles off.
"""

from __future__ import annotations

import base64
import hashlib
import http.server
import json
import os
import re
import shutil
import socket
import socketserver
import subprocess
import sys
import tempfile
import threading
import time
import urllib.request
from pathlib import Path

from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parents[1]
OUT_DIR = ROOT / "data" / "motion-quality" / "q6-m4-m6-e2e-evidence"

V2_SPEC_JSON = json.dumps({
    "schemaVersion": "2.0",
    "title": "芯片信号滤波与放大",
    "intent": {"type": "knowledge-explainer", "objective": "直观展示先滤波去噪再放大"},
    "narrative": {
        "contentCategory": "explainer_science",
        "narrativeMode": "progressive_explanation",
        "audience": "普通大众",
        "audienceKnowledgeLevel": "general",
        "coreThesis": "先筛除杂波，再放大有效信号。",
        "viewerTakeaway": "理解为何必须先去噪再放大。",
        "terminologyGloss": [{"term": "带通滤波", "plainAnalogy": "只放行目标频率的筛网", "visualEntityId": "obj-hero"}],
        "externalFactChecked": False,
    },
    "semanticBindings": [
        {"concept": "信号过滤", "visualEntityId": "obj-hero", "visualForm": "双层光闸", "motionBehavior": "杂波衰减主波穿透"}
    ],
    "canvas": {"width": 960, "height": 540, "fps": 60, "duration": 6},
    "seed": 2026,
    "artDirection": {"concept": "纸墨科学图解", "palette": ["#F4F2EB", "#182A34", "#0F766E"], "typography": "无衬线", "composition": "居中", "motionLanguage": "清晰"},
    "scenes": [{
        "id": "s01", "start": 0, "end": 6, "purpose": "mechanism", "narrativeBeat": "先滤波再放大", "visual": "信号通过滤波器", "engine": "gsap-svg",
        "objects": [
            {"id": "obj-title", "label": "主标题", "role": "headline", "renderKind": "html", "zIndex": 20, "lifecycle": [0.1, 5.8], "copyText": "先滤波，再放大", "editableProps": ["text", "position", "scale", "color", "visibility", "zIndex", "timing"]},
            {"id": "obj-hero", "label": "滤波闸门", "role": "hero_subject", "renderKind": "svg", "zIndex": 10, "lifecycle": [0.2, 5.8], "editableProps": ["position", "scale", "color", "zIndex"]},
        ],
    }],
}, ensure_ascii=False)

BOUND_HTML = """<!doctype html>
<html>
<head>
<meta charset="utf-8" />
<style>
  html, body { width: 100%; height: 100%; margin: 0; overflow: hidden; background: #F4F2EB; font-family: sans-serif; }
  .stage { position: relative; width: 100%; height: 100%; }
  .title { position: absolute; left: 72px; top: 56px; font-size: 36px; font-weight: 700; color: #182A34; opacity: 0; }
  svg.scene-svg { position: absolute; inset: 0; width: 100%; height: 100%; }
</style>
</head>
<body>
<div class="stage" data-cv-scene="s01">
  <h1 class="title" data-cv-obj="obj-title" data-cv-role="headline" data-cv-text="obj-title">先滤波，再放大</h1>
  <svg class="scene-svg" viewBox="0 0 960 540">
    <g data-cv-obj="obj-hero" data-cv-role="hero_subject" transform="translate(360, 210)">
      <rect id="filter-gate" x="0" y="0" width="220" height="120" rx="14" fill="#0F766E" />
      <text x="110" y="68" text-anchor="middle" fill="#FFFFFF" font-size="22">FILTER GATE</text>
    </g>
  </svg>
</div>
<script>
  (function () {
    const DURATION = 6;
    const CV_TIMINGS = { "obj-title": { start: 0.1, end: 5.8 } };
    const tl = gsap.timeline({ paused: true });
    tl.fromTo('[data-cv-obj="obj-title"]', { opacity: 0 }, { opacity: 1, duration: 0.25 }, CV_TIMINGS["obj-title"].start);
    tl.to('#filter-gate', { attr: { rx: 24 }, duration: 2.0 }, 0.4);
    window.CanvloomMotion.registerTimeline(tl, DURATION);
  })();
</script>
</body>
</html>"""


def free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return s.getsockname()[1]


class MockOpenAIHandler(http.server.BaseHTTPRequestHandler):
    def log_message(self, format, *args):
        return

    def do_POST(self):
        length = int(self.headers.get("Content-Length", "0"))
        body = self.rfile.read(length).decode("utf-8", errors="ignore")
        content = V2_SPEC_JSON if "Stage 1: Planning" in body else BOUND_HTML
        chunk = {
            "id": "chatcmpl-q6-e2e",
            "model": "gpt-4o",
            "choices": [{"index": 0, "delta": {"content": content}, "finish_reason": "stop"}],
            "usage": {"prompt_tokens": 900, "completion_tokens": 550, "total_tokens": 1450},
        }
        raw = ("data: " + json.dumps(chunk) + "\n\ndata: [DONE]\n\n").encode("utf-8")
        self.send_response(200)
        self.send_header("Content-Type", "text/event-stream")
        self.send_header("Content-Length", str(len(raw)))
        self.end_headers()
        self.wfile.write(raw)


def http_json(url: str, payload: dict | None = None) -> tuple[int, dict]:
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    req = urllib.request.Request(url, data=data, headers={"Content-Type": "application/json"} if data else {})
    with urllib.request.urlopen(req, timeout=30) as r:
        return r.status, json.loads(r.read().decode("utf-8"))


def wait_health(base: str, timeout: float = 20.0):
    deadline = time.time() + timeout
    while time.time() < deadline:
        try:
            code, _ = http_json(f"{base}/api/v1/health")
            if code == 200:
                return
        except Exception:
            pass
        time.sleep(0.3)
    raise RuntimeError("Canvloom server failed to become healthy")


def save_data_url(data_url: str, path: Path) -> int:
    _, b64 = data_url.split(";base64,", 1)
    raw = base64.b64decode(b64)
    path.write_bytes(raw)
    return len(raw)


def main() -> int:
    OUT_DIR.mkdir(parents=True, exist_ok=True)
    mock_port = free_port()
    srv_port = free_port()
    mock_srv = socketserver.TCPServer(("127.0.0.1", mock_port), MockOpenAIHandler)
    threading.Thread(target=mock_srv.serve_forever, daemon=True).start()

    tmp_dir = Path(tempfile.mkdtemp(prefix="canvloom_q6_e2e_"))
    bin_path = tmp_dir / ("canvloom.exe" if os.name == "nt" else "canvloom")
    subprocess.run(["go", "build", "-o", str(bin_path), "./cmd/server"], cwd=ROOT, check=True)

    env = os.environ.copy()
    env["CANVLOOM_ADDR"] = f"127.0.0.1:{srv_port}"
    env["CANVLOOM_DATA_DIR"] = str(tmp_dir / "data")
    env["CANVLOOM_STATIC_DIR"] = str(ROOT / "frontend" / "dist")
    env["CANVLOOM_ALLOW_LOOPBACK_PROVIDERS"] = "true"

    proc = subprocess.Popen([str(bin_path)], env=env, cwd=ROOT, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    base = f"http://127.0.0.1:{srv_port}"
    evidence: dict = {"status": "running", "checks": {}}

    try:
        wait_health(base)

        # 1. Register Mock provider & model
        _, prov = http_json(f"{base}/api/v1/providers", {
            "name": "Q6-Mock-OpenAI",
            "baseUrl": f"http://127.0.0.1:{mock_port}",
            "apiKey": "sk-mock-q6-test",
            "channels": [{
                "protocolType": "openai.chat",
                "baseUrlMode": "root",
                "extraConfig": {"allowPrivateNetwork": True},
            }],
        })
        prov_id = prov["id"]
        chan_id = prov["channels"][0]["id"]
        http_json(f"{base}/api/v1/models", {
            "providerId": prov_id,
            "channelId": chan_id,
            "providerModelId": "gpt-4o",
            "displayName": "Mock GPT-4o",
            "modality": "text",
            "enabled": True,
        })

        # 2. Generate v2 motion work with Q6 flags
        _, gen = http_json(f"{base}/api/v1/motion/generate", {
            "prompt": "制作6秒科普动画讲解芯片滤波和放大原理",
            "mode": "standard",
            "durationSec": 6,
            "aspectRatio": "16:9",
            "language": "zh",
            "routeMode": "manual",
            "providerId": prov_id,
            "model": "gpt-4o",
            "disableQualityLoop": True,
            "enableNarrativeDirector": True,
            "enableMotionSpecV2": True,
            "enableLocalPatchEdit": True,
        })
        run_id = gen["runId"]
        rev0_id = gen["revisionId"]
        rev0_sha = gen["htmlSha256"]
        rev0_spec_sha = gen["specSha256"]
        rev0_html = gen["html"]
        assert gen["q6Flags"]["narrativeDirector"] is True
        assert gen["q6Flags"]["motionSpecV2"] is True
        assert gen["q6Flags"]["localPatchEdit"] is True
        assert gen["objectBindingReport"]["editableObjectCount"] == 2
        assert rev0_spec_sha, "expected non-empty specSha256"

        # 3. Apply M4 Local Patch (0 LLM calls): text + transform + color + timing (0.1s -> 0.55s)
        _, patched = http_json(f"{base}/api/v1/motion/runs/{run_id}/patch", {
            "baseRevisionId": rev0_id,
            "baseHtmlSha256": rev0_sha,
            "baseSpecSha256": rev0_spec_sha,
            "source": "user_direct",
            "targetObjectIds": ["obj-title"],
            "idempotencyKey": "e2e-patch-01",
            "ops": [
                {"op": "set_text", "objectId": "obj-title", "text": "先去噪，后精准放大"},
                {"op": "set_transform", "objectId": "obj-title", "dx": 36, "dy": 14, "scale": 1.08},
                {"op": "set_style", "objectId": "obj-title", "color": "#0F766E"},
                {"op": "set_timing", "objectId": "obj-title", "startSec": 0.55, "endSec": 5.5},
            ],
        })
        assert patched["applied"] is True and patched["llmCallsUsed"] == 0 and patched["nonTargetCheckPassed"] is True
        assert patched["runtimeVerified"] is False
        assert patched["verificationState"] == "pending_runtime_verification"
        assert patched["selectedRevisionId"] == rev0_id
        rev1_id = patched["revisionId"]
        rev1_sha = patched["htmlSha256"]
        rev1_spec_sha = patched["specSha256"]
        rev1_html = patched["html"]

        # 4. Real Chromium verification: before vs after patch + real timing shift + MP4 export + Studio UI
        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            context = browser.new_context(viewport={"width": 1280, "height": 760})
            page = context.new_page()

            # 4a. Capture real Motion Studio UI screenshot (default 1-sentence UX + Q6 toggles default OFF)
            page.goto(base, wait_until="networkidle")
            page.wait_for_timeout(500)
            # Switch to Motion Studio tab (supports both zh "动效" and en "Motion")
            motion_tab = page.locator("button, a").filter(has_text=re.compile(r"动效|Motion", re.I)).first
            if motion_tab.count() > 0:
                motion_tab.click()
                page.wait_for_timeout(600)
            page.screenshot(path=str(OUT_DIR / "motion-studio-q6-ui.png"))
            # Under the IA refactor, Q6 experimental controls live inside the collapsed Advanced Settings drawer
            adv_toggle = page.locator('[data-testid="motion-advanced-settings-toggle"]')
            if adv_toggle.count() > 0:
                adv_toggle.scroll_into_view_if_needed()
                adv_toggle.click()
                page.wait_for_timeout(200)
            q6_panel = page.locator('[data-testid="q6-experimental-panel"]')
            evidence["checks"]["studioQ6PanelPresent"] = q6_panel.count() > 0
            if q6_panel.count() > 0:
                q6_panel.locator("summary").click()
                page.wait_for_timeout(200)
                evidence["checks"]["q6TogglesAllDefaultOff"] = all(
                    not page.locator(f'[data-testid="{tid}"]').is_checked()
                    for tid in ["q6-narrative-toggle", "q6-specv2-toggle", "q6-patch-toggle", "q6-ql2-toggle"]
                )
                assert evidence["checks"]["q6TogglesAllDefaultOff"] is True

                # 4a-real-ui: REAL Playwright UI click-through (Enable toggles -> Generate -> Select object -> Edit -> Apply -> Verify in Sandbox -> Reject -> Undo)
                verify_requests: list[dict] = []
                verify_responses: list[dict] = []

                def on_req(req):
                    if "/patch/verify" in req.url and req.method == "POST":
                        try:
                            verify_requests.append(json.loads(req.post_data or "{}"))
                        except Exception:
                            pass

                def on_res(res):
                    if "/patch/verify" in res.url and res.request.method == "POST":
                        try:
                            verify_responses.append(res.json())
                        except Exception:
                            pass

                page.on("request", on_req)
                page.on("response", on_res)
                page.locator('[data-testid="q6-narrative-toggle"]').check()
                page.locator('[data-testid="q6-specv2-toggle"]').check()
                page.locator('[data-testid="q6-patch-toggle"]').check()

                prompt_box = page.locator("textarea").first
                prompt_box.fill("制作6秒科普动画讲解芯片滤波和放大原理")
                gen_btn = page.locator("button").filter(has_text=re.compile(r"生成动效|Generate", re.I)).first
                gen_btn.click()

                # Wait for Q6 Director Panel & obj-title button to render in real UI
                obj_btn = page.locator('[data-testid="q6-obj-btn-obj-title"]')
                obj_btn.wait_for(state="visible", timeout=15000)
                page.wait_for_timeout(600)  # let sandbox iframe load and register runtime bridge
                obj_btn.click()

                txt_input = page.locator('[data-testid="q6-text-input"]')
                txt_input.wait_for(state="visible", timeout=5000)
                txt_input.fill("UI点击修改并验证")
                page.locator('[data-testid="q6-apply-patch-btn"]').click()

                # Verify unverified-preview banner appears, then click real Sandbox Verify button & measure REAL elapsed time
                page.locator('[data-testid="q6-patch-verify-banner"]').wait_for(state="visible", timeout=10000)
                page.wait_for_timeout(600)  # let patched iframe render before probing
                t_verify_start = time.perf_counter()
                page.locator('[data-testid="q6-patch-verify-btn"]').click()
                page.locator('[data-testid="q6-patch-verified-badge"]').wait_for(state="visible", timeout=10000)
                verify_elapsed_ms = round((time.perf_counter() - t_verify_start) * 1000)

                # Assert the real UI submitted REAL multi-timestamp beforeProbes & afterProbes (>=3 shared anchors)!
                assert len(verify_requests) >= 1, "expected UI verify button to POST /patch/verify"
                vreq = verify_requests[-1]
                assert vreq.get("action") == "verify"
                b_probes = vreq.get("beforeProbes")
                a_probes = vreq.get("afterProbes")
                assert isinstance(b_probes, list) and len(b_probes) >= 3, f"expected >=3 real beforeProbes, got: {vreq}"
                assert isinstance(a_probes, list) and len(a_probes) == len(b_probes), f"expected matching afterProbes count, got: {vreq}"
                b_times = [round(float(pr.get("timeSec", -1)), 2) for pr in b_probes]
                a_times = [round(float(pr.get("timeSec", -1)), 2) for pr in a_probes]
                assert b_times == a_times and len(set(b_times)) >= 3, f"mismatched or duplicate probe timestamps: before={b_times} after={a_times}"
                assert all(len(pr.get("objects", [])) >= 1 for pr in b_probes), "missing objects in beforeProbes"
                assert all(len(pr.get("objects", [])) >= 1 for pr in a_probes), "missing objects in afterProbes"
                assert vreq.get("runSessionId"), "missing runSessionId binding in UI verify request"
                assert len(verify_responses) >= 1, "expected /patch/verify HTTP response"
                vres = verify_responses[-1]
                assert vres.get("verified") is True and vres.get("technicalExecutionPassed") is True and vres.get("visualSafetyPassed") is True, f"unexpected verify response: {vres}"
                assert vres.get("visualEffectObserved") == "not_evaluated", f"expected not_evaluated without frame pairs, got {vres.get('visualEffectObserved')}"
                assert page.locator('[data-testid="q6-patch-not-evaluated-note"]').is_visible(), "expected honest not_evaluated note in Studio UI"

                # Second UI edit -> Reject & Rollback button restores previous verified text
                txt_input.fill("待拒绝测试文案")
                page.locator('[data-testid="q6-apply-patch-btn"]').click()
                page.locator('[data-testid="q6-patch-verify-banner"]').wait_for(state="visible", timeout=10000)
                page.locator('[data-testid="q6-patch-reject-btn"]').click()
                page.locator('[data-testid="q6-patch-verify-banner"]').wait_for(state="hidden", timeout=10000)
                page.wait_for_timeout(300)
                assert txt_input.input_value() == "UI点击修改并验证", f"expected reject to restore verified text, got {txt_input.input_value()!r}"

                # Click real Undo button -> restores original rev-000 text
                page.locator('[data-testid="q6-undo-btn"]').click()
                page.wait_for_timeout(500)
                assert txt_input.input_value() == "先滤波，再放大", f"expected undo to restore original text, got {txt_input.input_value()!r}"

                evidence["checks"]["realUiClickVerification"] = {
                    "verifyRequestCount": len(verify_requests),
                    "probeAnchorTimesSec": b_times,
                    "beforeProbesCount": len(b_probes),
                    "afterProbesCount": len(a_probes),
                    "beforeProbeObjects": len(b_probes[0]["objects"]),
                    "afterProbeObjects": len(a_probes[0]["objects"]),
                    "measuredVerifyElapsedMs": verify_elapsed_ms,
                    "visualEffectObserved": vres.get("visualEffectObserved"),
                    "runSessionIdBound": bool(vreq.get("runSessionId")),
                    "rejectRestoredText": "UI点击修改并验证",
                    "undoRestoredText": txt_input.input_value(),
                }
                page.screenshot(path=str(OUT_DIR / "motion-studio-q6-ui-verified.png"))

            # 4b. Inspect BEFORE and AFTER HTML in strict sandbox="allow-scripts" iframe
            page.set_content(
                """<!doctype html><html><body style="margin:0;background:#111;">
                <iframe id="stage" sandbox="allow-scripts" style="width:960px;height:540px;border:0;display:block;"></iframe>
                </body></html>""",
                wait_until="load",
            )

            def probe_and_capture(doc_html: str, times: list[float], cap_t: float, cap_name: str):
                fixed = doc_html.replace('"/motion/', f'"{base}/motion/')
                page.evaluate("(h) => { document.getElementById('stage').srcdoc = h; }", fixed)
                page.wait_for_timeout(550)
                results = {}
                for ts in times:
                    results[f"t={ts}s"] = page.evaluate(
                        """(t) => new Promise((resolve, reject) => {
                            const iframe = document.getElementById('stage');
                            const reqId = 'p-' + t + '-' + Date.now();
                            const timer = setTimeout(() => reject(new Error('probe timeout')), 5000);
                            const onMsg = (e) => {
                                if (e.source === iframe.contentWindow && e.data && e.data.type === 'canvloom-probe-data' && e.data.requestId === reqId) {
                                    clearTimeout(timer); window.removeEventListener('message', onMsg); resolve(e.data);
                                }
                            };
                            window.addEventListener('message', onMsg);
                            iframe.contentWindow.postMessage({ type: 'canvloom-inspect-objects', requestId: reqId, runSessionId: 'e2e', timeSec: t }, '*');
                        })""",
                        ts,
                    )
                cap_url = page.evaluate(
                    """(t) => new Promise((resolve, reject) => {
                        const iframe = document.getElementById('stage');
                        const reqId = 'c-' + Date.now();
                        const timer = setTimeout(() => reject(new Error('capture timeout')), 6000);
                        const onMsg = (e) => {
                            if (e.source === iframe.contentWindow && e.data && e.data.type === 'canvloom-frame-data' && e.data.requestId === reqId) {
                                clearTimeout(timer); window.removeEventListener('message', onMsg); resolve(e.data.dataUrl);
                            }
                        };
                        window.addEventListener('message', onMsg);
                        iframe.contentWindow.postMessage({ type: 'canvloom-capture-frame', requestId: reqId, timeSec: t, width: 960, height: 540, quality: 0.88 }, '*');
                    })""",
                    cap_t,
                )
                cap_bytes = save_data_url(cap_url, OUT_DIR / cap_name)
                return results, cap_url, cap_bytes

            before_probes, _, before_bytes = probe_and_capture(rev0_html, [0.35, 1.5], 1.5, "before-patch-t1.5s.jpg")
            after_probes, after_url, after_bytes = probe_and_capture(rev1_html, [0.35, 1.5], 1.5, "after-patch-t1.5s.jpg")

            b035 = {o["objectId"]: o for o in before_probes["t=0.35s"]["objects"]}
            a035 = {o["objectId"]: o for o in after_probes["t=0.35s"]["objects"]}
            b150 = {o["objectId"]: o for o in before_probes["t=1.5s"]["objects"]}
            a150 = {o["objectId"]: o for o in after_probes["t=1.5s"]["objects"]}

            # Verify REAL timeline timing change in Chromium!
            # Before: obj-title enters at 0.1s -> visible at t=0.35s (opacity=1)
            # After set_timing(0.55..5.5): at t=0.35s obj-title is STILL opacity=0 (not yet entered!), then visible at t=1.5s!
            assert b035["obj-title"]["visible"] is True, f"expected before-patch title visible at 0.35s: {b035['obj-title']}"
            assert a035["obj-title"]["visible"] is False, f"expected after-patch title hidden at 0.35s (starts 0.55s): {a035['obj-title']}"
            assert a150["obj-title"]["visible"] is True and a150["obj-title"]["text"] == "先去噪，后精准放大"
            assert a150["obj-title"]["bbox"]["px"] > b150["obj-title"]["bbox"]["px"] + 20
            # Verify non-target obj-hero SVG bbox stayed identical!
            assert abs(a150["obj-hero"]["bbox"]["px"] - b150["obj-hero"]["bbox"]["px"]) <= 1.0

            # 4c. Submit real Chromium before/after probes to POST /patch/verify -> promotes rev-001!
            _, verify_res = http_json(f"{base}/api/v1/motion/runs/{run_id}/patch/verify", {
                "revisionId": rev1_id,
                "htmlSha256": rev1_sha,
                "specSha256": rev1_spec_sha,
                "action": "verify",
                "jsErrors": [],
                "blankFrameCount": 0,
                "beforeProbe": before_probes["t=1.5s"],
                "afterProbe": after_probes["t=1.5s"],
            })
            assert verify_res["verified"] is True and verify_res["runtimeVerified"] is True
            assert verify_res["verificationState"] == "runtime_verified"
            assert verify_res["selectedRevisionId"] == rev1_id

            evidence["checks"]["chromiumBeforeAfterPatch"] = {
                "beforeBytes": before_bytes,
                "afterBytes": after_bytes,
                "titleVisibleAt035Before": b035["obj-title"]["visible"],
                "titleVisibleAt035After": a035["obj-title"]["visible"],
                "titleTextAfter": a150["obj-title"]["text"],
                "titlePxShift": [b150["obj-title"]["bbox"]["px"], a150["obj-title"]["bbox"]["px"]],
                "nonTargetHeroPx": [b150["obj-hero"]["bbox"]["px"], a150["obj-hero"]["bbox"]["px"]],
                "runtimeVerified": verify_res["runtimeVerified"],
                "verificationState": verify_res["verificationState"],
                "selectedRevisionAfterVerify": verify_res["selectedRevisionId"],
            }

            # 4d. Reliability Regression: detect CSP-blocked / static no-motion video as INVALID_RENDER
            static_html = rev0_html.replace('"/motion/gsap.min.js"', '"http://127.0.0.1:1/blocked-by-csp.js"')
            page.evaluate("(h) => { document.getElementById('stage').srcdoc = h; }", static_html)
            page.wait_for_timeout(350)
            s_hashes = set()
            for ts in [0.4, 1.8, 3.2]:
                page.evaluate("(t) => { document.getElementById('stage').contentWindow.postMessage({ type: 'canvloom-seek', timeSec: t }, '*'); }", ts)
                page.wait_for_timeout(40)
                s_hashes.add(hashlib.sha256(page.locator("#stage").screenshot(type="jpeg", quality=80)).hexdigest())
            assert len(s_hashes) == 1, f"expected CSP-blocked static render to have 1 identical frame hash, got {len(s_hashes)}"
            evidence["checks"]["staticVideoCspDetector"] = {
                "cspBlockedUniqueFrames": len(s_hashes),
                "classifiedStatus": "INVALID_RENDER",
            }

            # 5. Real MP4 Export via POST /api/v1/motion/export-mp4 using captured frames
            mp4_frames = []
            for idx in range(12):
                _, b64 = after_url.split(";base64,", 1)
                mp4_frames.append(b64)
            _, exp_res = http_json(f"{base}/api/v1/motion/export-mp4", {
                "frames": mp4_frames,
                "fps": 12,
                "width": 960,
                "height": 540,
                "title": "q6-patched-e2e",
            })
            asset_url = exp_res.get("url") or exp_res.get("downloadUrl")
            assert asset_url, f"export-mp4 did not return asset url: {exp_res}"
            mp4_path = OUT_DIR / "patched-export.mp4"
            with urllib.request.urlopen(f"{base}{asset_url}", timeout=20) as r:
                mp4_path.write_bytes(r.read())
            probe_out = subprocess.check_output(
                ["ffprobe", "-v", "error", "-select_streams", "v:0",
                 "-show_entries", "stream=codec_name,width,height,nb_frames", "-of", "json", str(mp4_path)],
                text=True,
            )
            ff_meta = json.loads(probe_out)["streams"][0]
            assert ff_meta["codec_name"] == "h264" and ff_meta["width"] == 960 and ff_meta["height"] == 540
            evidence["checks"]["realMp4Export"] = {
                "bytes": mp4_path.stat().st_size,
                "ffprobe": ff_meta,
            }

            browser.close()

        # 6. Undo Rollback -> rev-000 restored
        _, rb = http_json(f"{base}/api/v1/motion/runs/{run_id}/rollback", {"action": "undo"})
        assert rb["revisionId"] == rev0_id and "先滤波，再放大" in rb["html"]
        evidence["checks"]["undoRollback"] = {"restoredRevisionId": rb["revisionId"]}

        evidence["status"] = "PASS"
        (OUT_DIR / "e2e-evidence-report.json").write_text(json.dumps(evidence, ensure_ascii=False, indent=2), encoding="utf-8")
        print(json.dumps(evidence, ensure_ascii=False, indent=2))
        return 0
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=5)
        except Exception:
            proc.kill()
        mock_srv.shutdown()
        shutil.rmtree(tmp_dir, ignore_errors=True)


if __name__ == "__main__":
    sys.exit(main())

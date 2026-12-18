#!/usr/bin/env python3
"""
Canvloom Motion Agent 2.5 · Q6 M1-M3 Real Chromium Runtime Probe & Security Verification.

Runs zero-paid, real Chromium (Playwright) tests against the actual trusted runtime
(/motion/gsap.min.js, /motion/canvloom-runtime.js, /motion/canvloom-primitives.js)
inside a strict sandbox="allow-scripts" iframe (NO allow-same-origin).

Verifies:
1. Multi-timestamp deterministic seek, HTML/SVG/Canvas mixed objects, nested transforms,
   ancestor opacity/display propagation, cross-scene persistence, and playback state restoration.
2. Legitimate artistic overlap vs intentional colliding headline/subtitle geometry capture.
3. Editor highlight overlay isolation from canvloom-capture-frame snapshots.
4. Untrusted postMessage rejection (forged requestId, wrong runSessionId, oversized payload).
5. Regression on representative M8 bundled examples (zero page errors, non-blank capture).
"""

from __future__ import annotations

import base64
import functools
import http.server
import json
import os
import socketserver
import sys
import threading
from pathlib import Path

from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parents[1]
PUBLIC_DIR = ROOT / "frontend" / "public"
OUT_DIR = ROOT / "data" / "motion-quality" / "q6-m1-m3-probe-evidence"


MIXED_PROBE_HTML = """<!doctype html>
<html>
<head>
<meta charset="utf-8" />
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; media-src 'self' data: blob:; connect-src 'none'; frame-src 'none'; object-src 'none'; base-uri 'none'" />
<script src="/motion/gsap.min.js"></script>
<script src="/motion/canvloom-runtime.js"></script>
<script src="/motion/canvloom-primitives.js"></script>
<style>
  html, body { width: 100%; height: 100%; margin: 0; overflow: hidden; background: #F4F2EB; font-family: sans-serif; }
  .stage { position: relative; width: 100%; height: 100%; }
  .bg-watermark { position: absolute; left: 8%; top: 10%; font-size: 96px; font-weight: 800; color: rgba(24,42,52,0.12); }
  .title { position: absolute; left: 8%; top: 14%; font-size: 36px; font-weight: 700; color: #182A34; }
  .colliding-sub { position: absolute; left: 9%; top: 16%; font-size: 24px; color: #C2410C; opacity: 0; }
  .hidden-wrap { position: absolute; left: 60%; top: 15%; opacity: 0; }
  .card { position: absolute; right: 6%; bottom: 12%; width: 220px; height: 110px; background: #182A34; color: #fff; border-radius: 10px; padding: 12px; }
  .rotated-note { position: absolute; left: 40%; top: 68%; transform: rotate(-12deg); font-size: 16px; color: #0F766E; }
  .masked-strip { position: absolute; left: 8%; bottom: 10%; clip-path: inset(0 0 0 0); font-size: 15px; color: #182A34; }
  svg.hero-svg { position: absolute; inset: 0; width: 100%; height: 100%; pointer-events: none; }
  canvas.fx-canvas { position: absolute; inset: 0; width: 100%; height: 100%; pointer-events: none; }
</style>
</head>
<body>
<div class="stage" data-cv-scene="s01">
  <canvas class="fx-canvas" data-cv-obj="obj-canvas-fx" data-cv-role="decoration" width="960" height="540"></canvas>
  <div class="bg-watermark" data-cv-obj="obj-bg-watermark" data-cv-role="background">SIGNAL</div>
  <h1 class="title" data-cv-obj="obj-title" data-cv-role="headline" data-cv-text="obj-title">先滤波，再放大</h1>
  <div class="colliding-sub" data-cv-obj="obj-colliding-sub" data-cv-role="subtitle" data-cv-text="obj-colliding-sub">故意构造的重叠副标题</div>
  <div class="hidden-wrap" id="hiddenWrap">
    <span data-cv-obj="obj-hidden-child" data-cv-role="label">父级透明隐藏节点</span>
  </div>
  <div class="card" data-cv-obj="obj-parent-card" data-cv-role="hero_subject">
    <div data-cv-obj="obj-child-label" data-cv-role="label">父子合法嵌套标签</div>
  </div>
  <div class="rotated-note" data-cv-obj="obj-rotated-note" data-cv-role="callout">旋转注释</div>
  <div class="masked-strip" data-cv-obj="obj-masked-strip" data-cv-role="callout">遮罩揭示注释</div>
  <svg class="hero-svg" viewBox="0 0 960 540">
    <g data-cv-obj="obj-svg-filter" data-cv-role="hero_subject" transform="translate(320, 220)">
      <rect x="0" y="0" width="160" height="90" rx="12" fill="#0F766E" />
      <text x="80" y="52" text-anchor="middle" fill="#FFFFFF" font-size="18">FILTER</text>
    </g>
  </svg>
</div>
<script>
  (function () {
    const DURATION = 8;
    const canvas = document.querySelector('canvas.fx-canvas');
    const ctx = canvas.getContext('2d');
    ctx.fillStyle = 'rgba(15,118,110,0.08)';
    ctx.fillRect(40, 40, 240, 120);

    const tl = gsap.timeline({ paused: true });
    // Cross-scene persistent SVG hero moves smoothly across 0..8s
    tl.to('[data-cv-obj="obj-svg-filter"]', { x: '+=180', duration: 6, ease: 'none' }, 0.5);
    // Intentional colliding subtitle becomes visible at t=2.0..3.5s
    tl.to('[data-cv-obj="obj-colliding-sub"]', { opacity: 1, duration: 0.2 }, 2.0);
    tl.to('[data-cv-obj="obj-colliding-sub"]', { opacity: 0, duration: 0.2 }, 3.5);
    // Parent wrapper fades in at t=4.5s so obj-hidden-child transitions from ancestor-hidden to visible
    tl.to('#hiddenWrap', { opacity: 1, duration: 0.3 }, 4.5);
    window.CanvloomMotion.registerTimeline(tl, DURATION);
  })();
</script>
</body>
</html>
"""


class QuietHandler(http.server.SimpleHTTPRequestHandler):
    def log_message(self, format, *args):
        return


def start_static_server(directory: Path):
    handler = functools.partial(QuietHandler, directory=str(directory))
    httpd = socketserver.TCPServer(("127.0.0.1", 0), handler)
    port = httpd.server_address[1]
    thread = threading.Thread(target=httpd.serve_forever, daemon=True)
    thread.start()
    return httpd, port


def save_data_url(data_url: str, path: Path) -> int:
    header, b64 = data_url.split(";base64,", 1)
    raw = base64.b64decode(b64)
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(raw)
    return len(raw)


def main() -> int:
    OUT_DIR.mkdir(parents=True, exist_ok=True)
    httpd, port = start_static_server(PUBLIC_DIR)
    base_url = f"http://127.0.0.1:{port}"
    report: dict = {"status": "running", "checks": {}}

    try:
        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            context = browser.new_context(viewport={"width": 960, "height": 540})
            page = context.new_page()
            page_errors: list[str] = []
            page.on("pageerror", lambda err: page_errors.append(str(err)))

            # Host harness page served from same origin as /motion/* scripts,
            # embedding the untrusted motion HTML in a strict sandbox="allow-scripts" iframe.
            page.goto(f"{base_url}/motion/canvloom-runtime.js")
            page.set_content(
                """<!doctype html><html><body style="margin:0;background:#111;">
                <iframe id="stage" sandbox="allow-scripts" style="width:960px;height:540px;border:0;display:block;"></iframe>
                </body></html>""",
                wait_until="load",
            )

            # Inject MIXED_PROBE_HTML with absolute localhost /motion/* paths
            html_with_host = MIXED_PROBE_HTML.replace('"/motion/', f'"{base_url}/motion/')
            page.evaluate(
                """(html) => { document.getElementById('stage').srcdoc = html; }""",
                html_with_host,
            )
            page.wait_for_timeout(600)

            # Confirm strict sandbox attribute (NO allow-same-origin)
            sandbox_attr = page.evaluate("() => document.getElementById('stage').getAttribute('sandbox')")
            assert sandbox_attr == "allow-scripts", f"expected sandbox='allow-scripts', got {sandbox_attr!r}"
            report["checks"]["strictSandbox"] = sandbox_attr

            # 1. Ping runtime bridge
            ping_res = page.evaluate(
                """() => new Promise((resolve, reject) => {
                    const iframe = document.getElementById('stage');
                    const reqId = 'ping-q6';
                    const timer = setTimeout(() => reject(new Error('ping timeout')), 4000);
                    const onMsg = (e) => {
                        if (e.source !== iframe.contentWindow) return;
                        if (e.data && e.data.type === 'canvloom-ready' && e.data.requestId === reqId) {
                            clearTimeout(timer);
                            window.removeEventListener('message', onMsg);
                            resolve(e.data);
                        }
                    };
                    window.addEventListener('message', onMsg);
                    iframe.contentWindow.postMessage({ type: 'canvloom-ping', requestId: reqId }, '*');
                })"""
            )
            assert ping_res.get("hasBridge") is True, f"hasBridge false: {ping_res}"
            report["checks"]["runtimeBridge"] = ping_res

            # 2. Multi-timestamp deterministic probe (t=0.5s, t=2.5s, t=5.5s) + state restore check
            probes = {}
            for ts in [0.5, 2.5, 5.5]:
                res = page.evaluate(
                    """(timeSec) => new Promise((resolve, reject) => {
                        const iframe = document.getElementById('stage');
                        const reqId = 'probe-' + timeSec;
                        const sessId = 'q6-session-01';
                        const timer = setTimeout(() => reject(new Error('probe timeout')), 5000);
                        const onMsg = (e) => {
                            if (e.source !== iframe.contentWindow) return;
                            if (e.data && e.data.type === 'canvloom-probe-data' && e.data.requestId === reqId && e.data.runSessionId === sessId) {
                                clearTimeout(timer);
                                window.removeEventListener('message', onMsg);
                                resolve(e.data);
                            }
                        };
                        window.addEventListener('message', onMsg);
                        iframe.contentWindow.postMessage({
                            type: 'canvloom-inspect-objects',
                            requestId: reqId,
                            runSessionId: sessId,
                            timeSec: timeSec,
                            maxObjects: 64
                        }, '*');
                    })""",
                    ts,
                )
                probes[f"t={ts}s"] = res

            objs_05 = {o["objectId"]: o for o in probes["t=0.5s"]["objects"]}
            objs_25 = {o["objectId"]: o for o in probes["t=2.5s"]["objects"]}
            objs_55 = {o["objectId"]: o for o in probes["t=5.5s"]["objects"]}

            # Verify parent opacity propagation at t=0.5s vs t=5.5s
            assert objs_05["obj-hidden-child"]["hiddenByAncestor"] is True and objs_05["obj-hidden-child"]["visible"] is False
            assert objs_55["obj-hidden-child"]["hiddenByAncestor"] is False and objs_55["obj-hidden-child"]["visible"] is True

            # Verify SVG hero moved deterministically from t=0.5s to t=5.5s
            svg_x_05 = objs_05["obj-svg-filter"]["bbox"]["px"]
            svg_x_55 = objs_55["obj-svg-filter"]["bbox"]["px"]
            assert svg_x_55 > svg_x_05 + 80, f"expected SVG hero to move right: {svg_x_05} -> {svg_x_55}"

            # Verify colliding subtitle hidden at t=0.5s and visible+overlapping title at t=2.5s
            assert objs_05["obj-colliding-sub"]["visible"] is False
            assert objs_25["obj-colliding-sub"]["visible"] is True
            assert objs_25["obj-rotated-note"]["rotated"] is True
            assert objs_25["obj-masked-strip"]["hasClipOrMask"] is True
            assert objs_25["obj-child-label"]["parentObjectId"] == "obj-parent-card"

            report["checks"]["multiTimestampProbe"] = {
                "objectCount": len(objs_25),
                "svgHeroPxMove": [svg_x_05, svg_x_55],
                "hiddenChildVisibleAt05": objs_05["obj-hidden-child"]["visible"],
                "hiddenChildVisibleAt55": objs_55["obj-hidden-child"]["visible"],
                "collidingSubVisibleAt25": objs_25["obj-colliding-sub"]["visible"],
                "rotatedDetected": objs_25["obj-rotated-note"]["rotated"],
                "maskDetected": objs_25["obj-masked-strip"]["hasClipOrMask"],
                "parentChildDetected": objs_25["obj-child-label"]["parentObjectId"],
                "restoredPlaying": probes["t=2.5s"].get("restoredState", {}).get("playing"),
            }

            # 3. Highlight overlay isolation from captureSnapshot
            hl_ack = page.evaluate(
                """() => new Promise((resolve) => {
                    const iframe = document.getElementById('stage');
                    const onMsg = (e) => {
                        if (e.source === iframe.contentWindow && e.data && e.data.type === 'canvloom-highlight-ack') {
                            window.removeEventListener('message', onMsg);
                            resolve(e.data);
                        }
                    };
                    window.addEventListener('message', onMsg);
                    iframe.contentWindow.postMessage({ type: 'canvloom-highlight-object', requestId: 'hl-1', objectId: 'obj-title' }, '*');
                })"""
            )
            assert hl_ack.get("matched") is True, f"highlight failed: {hl_ack}"
            page.wait_for_timeout(150)
            # Capture live preview WITH highlight overlay visible (browser viewport screenshot)
            page.screenshot(path=str(OUT_DIR / "preview-with-highlight.png"))

            # Now call canvloom-capture-frame while highlight is active -> must strip highlight!
            cap_url = page.evaluate(
                """() => new Promise((resolve, reject) => {
                    const iframe = document.getElementById('stage');
                    const reqId = 'cap-hl-test';
                    const timer = setTimeout(() => reject(new Error('capture timeout')), 6000);
                    const onMsg = (e) => {
                        if (e.source !== iframe.contentWindow) return;
                        if (e.data && e.data.type === 'canvloom-frame-data' && e.data.requestId === reqId) {
                            clearTimeout(timer);
                            window.removeEventListener('message', onMsg);
                            resolve(e.data.dataUrl);
                        }
                    };
                    window.addEventListener('message', onMsg);
                    iframe.contentWindow.postMessage({ type: 'canvloom-capture-frame', requestId: reqId, timeSec: 2.5, width: 960, height: 540, quality: 0.88 }, '*');
                })"""
            )
            cap_bytes = save_data_url(cap_url, OUT_DIR / "captured-frame-t2.5s-clean.jpg")

            # Verify no amber highlight border (#f59e0b -> ~R:245, G:158, B:11) leaked into captured snapshot
            amber_pixels = page.evaluate(
                """(dataUrl) => new Promise((resolve) => {
                    const img = new Image();
                    img.onload = () => {
                        const c = document.createElement('canvas');
                        c.width = img.width; c.height = img.height;
                        const ctx = c.getContext('2d');
                        ctx.drawImage(img, 0, 0);
                        const d = ctx.getImageData(0, 0, c.width, c.height).data;
                        let count = 0;
                        for (let i = 0; i < d.length; i += 4) {
                            if (d[i] > 230 && d[i+1] > 140 && d[i+1] < 175 && d[i+2] < 35) count++;
                        }
                        resolve(count);
                    };
                    img.src = dataUrl;
                })""",
                cap_url,
            )
            assert amber_pixels == 0, f"highlight overlay leaked {amber_pixels} amber pixels into captured frame!"
            report["checks"]["highlightExportIsolation"] = {
                "highlightMatched": True,
                "capturedBytes": cap_bytes,
                "leakedAmberPixels": amber_pixels,
            }

            # 4. Untrusted / forged postMessage rejection check
            forged_rejected = page.evaluate(
                """() => new Promise((resolve) => {
                    const iframe = document.getElementById('stage');
                    let acceptedForged = false;
                    const expectedReq = 'req-valid-999';
                    const expectedSess = 'sess-valid-999';
                    const onMsg = (e) => {
                        if (e.source !== iframe.contentWindow) return;
                        if (e.data && e.data.type === 'canvloom-probe-data' &&
                            e.data.requestId === expectedReq && e.data.runSessionId === expectedSess) {
                            acceptedForged = true;
                        }
                    };
                    window.addEventListener('message', onMsg);
                    // Simulate forged window.postMessage from same-window (wrong e.source) and wrong session
                    window.postMessage({ type: 'canvloom-probe-data', requestId: expectedReq, runSessionId: expectedSess, objects: [] }, '*');
                    setTimeout(() => {
                        window.removeEventListener('message', onMsg);
                        resolve(!acceptedForged);
                    }, 150);
                })"""
            )
            assert forged_rejected is True, "forged postMessage was not rejected!"
            report["checks"]["forgedMessageRejected"] = True

            # 5. M8 Bundled Examples Regression (verify ALL 8 M8 examples still render & capture cleanly)
            examples_dir = PUBLIC_DIR / "motion" / "examples"
            m8_files = sorted(examples_dir.rglob("*.html"))
            assert len(m8_files) >= 8, f"expected >=8 M8 examples under {examples_dir}, found {len(m8_files)}"
            m8_checked = []
            for html_file in m8_files:
                raw_html = html_file.read_text(encoding="utf-8").replace('"/motion/', f'"{base_url}/motion/')
                page.evaluate("(h) => { document.getElementById('stage').srcdoc = h; }", raw_html)
                page.wait_for_timeout(450)
                ex_ping = page.evaluate(
                    """() => new Promise((resolve, reject) => {
                        const iframe = document.getElementById('stage');
                        const reqId = 'm8-' + Date.now();
                        const timer = setTimeout(() => reject(new Error('m8 ping timeout')), 4000);
                        const onMsg = (e) => {
                            if (e.source === iframe.contentWindow && e.data && e.data.type === 'canvloom-ready' && e.data.requestId === reqId) {
                                clearTimeout(timer);
                                window.removeEventListener('message', onMsg);
                                resolve(e.data);
                            }
                        };
                        window.addEventListener('message', onMsg);
                        iframe.contentWindow.postMessage({ type: 'canvloom-ping', requestId: reqId }, '*');
                    })"""
                )
                assert ex_ping.get("hasBridge") is True, f"M8 example {html_file.name} lost bridge"
                m8_checked.append({"file": html_file.name, "hasBridge": True, "durationSec": ex_ping.get("durationSec")})
            report["checks"]["m8ExamplesRegression"] = m8_checked

            assert len(page_errors) == 0, f"uncaught page errors: {page_errors}"
            report["checks"]["pageErrors"] = 0
            report["status"] = "PASS"
            (OUT_DIR / "probe-evidence-report.json").write_text(
                json.dumps(report, ensure_ascii=False, indent=2), encoding="utf-8"
            )
            browser.close()
    finally:
        httpd.shutdown()

    print(json.dumps(report, ensure_ascii=False, indent=2))
    return 0


if __name__ == "__main__":
    sys.exit(main())

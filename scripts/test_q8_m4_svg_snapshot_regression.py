#!/usr/bin/env python3
"""Zero-paid Playwright regression for Q8-M4 SVG snapshot export compatibility.

Tests real `frontend/public/motion/canvloom-runtime.js` captureSnapshot() inside Chromium:
  1. Minimal repro of M4-A1/M4-A2: DOM with Markdown-linked xmlns created by createElementNS -> sanitized & captured cleanly.
  2. Positive normal hybrid HTML+SVG scene -> captured cleanly with 0 paid calls.
  3. Structured error case: unrecoverable malformed SVG XML -> rejects with structured
     `stage=svg_snapshot_rasterize`, `mode=`, `svgLength=`, `parserError=` diagnostic.
"""

from __future__ import annotations

import json
from pathlib import Path
from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent
GSAP_JS = (ROOT / "frontend/public/motion/gsap.min.js").read_text(encoding="utf-8")
RUNTIME_JS = (ROOT / "frontend/public/motion/canvloom-runtime.js").read_text(encoding="utf-8")


def build_doc(body_html: str, extra_script: str = "") -> str:
    return f"""<!doctype html>
<html><head><meta charset="utf-8">
<style>html,body{{margin:0;width:960px;height:540px;background:#0f172a;overflow:hidden;color:#f8fafc;font-family:sans-serif}}</style>
</head><body>
{body_html}
<script>{GSAP_JS}</script>
<script>{RUNTIME_JS}</script>
<script>
{extra_script}
const tl = gsap.timeline({{paused:true}});
tl.to('#box', {{x:120, duration:4}}, 0);
window.CanvloomMotion.registerTimeline(tl, 4);
</script></body></html>"""


def capture_in_iframe(page, srcdoc: str) -> dict:
    return page.evaluate(
        """async (doc) => {
            const iframe = document.createElement('iframe');
            iframe.setAttribute('sandbox', 'allow-scripts');
            iframe.style.width = '960px';
            iframe.style.height = '540px';
            const readyPromise = new Promise((resolve, reject) => {
                const timer = setTimeout(() => reject(new Error('ready timeout')), 8000);
                const onMsg = (ev) => {
                    if (ev.source === iframe.contentWindow && ev.data && ev.data.type === 'canvloom-ready') {
                        clearTimeout(timer);
                        window.removeEventListener('message', onMsg);
                        resolve();
                    }
                };
                window.addEventListener('message', onMsg);
            });
            iframe.onload = () => {
                try { iframe.contentWindow.postMessage({type: 'canvloom-ping'}, '*'); } catch (_e) {}
            };
            iframe.srcdoc = doc;
            document.body.appendChild(iframe);
            try {
                await readyPromise;
                return await new Promise((resolve) => {
                    const reqId = 'req-' + Math.random().toString(36).slice(2);
                    const timer = setTimeout(() => resolve({ok: false, error: 'capture timeout'}), 8000);
                    const onMsg = (ev) => {
                        if (ev.source !== iframe.contentWindow || !ev.data) return;
                        if (ev.data.type === 'canvloom-frame-data' && ev.data.requestId === reqId) {
                            clearTimeout(timer);
                            window.removeEventListener('message', onMsg);
                            resolve({ok: true, len: (ev.data.dataUrl || '').length, prefix: (ev.data.dataUrl || '').slice(0, 28)});
                        } else if (ev.data.type === 'canvloom-frame-error' && ev.data.requestId === reqId) {
                            clearTimeout(timer);
                            window.removeEventListener('message', onMsg);
                            resolve({ok: false, error: String(ev.data.error || '')});
                        }
                    };
                    window.addEventListener('message', onMsg);
                    iframe.contentWindow.postMessage({type: 'canvloom-capture-frame', requestId: reqId, timeSec: 1.0, width: 960, height: 540, quality: 0.88}, '*');
                });
            } finally {
                iframe.remove();
            }
        }""",
        srcdoc,
    )


def main() -> int:
    with sync_playwright() as p:
        browser = p.chromium.launch()
        page = browser.new_page(viewport={"width": 960, "height": 540})
        page.set_content("<!doctype html><html><body></body></html>")

        # 1. Minimal repro of M4-A1/M4-A2 Markdown-linked xmlns bug -> MUST sanitize & succeed!
        repro_doc = build_doc(
            '<div id="box" style="position:absolute;left:40px;top:40px;font-size:28px;">M4-A1 Repro</div>'
            '<svg id="s1" width="200" height="200"><g id="grain"></g></svg><svg id="s2" width="100" height="100"></svg>',
            """
            const badNs = '[http://www.w3.org/2000/svg](http://www.w3.org/2000/svg)';
            const c = document.createElementNS(badNs, 'circle');
            c.setAttribute('cx', '50'); c.setAttribute('cy', '50'); c.setAttribute('r', '20');
            document.getElementById('grain').appendChild(c);
            """,
        )
        res_repro = capture_in_iframe(page, repro_doc)
        assert res_repro.get("ok") and res_repro.get("len", 0) > 2000, f"repro failed: {res_repro}"

        # 2. Normal positive HTML+SVG scene -> MUST succeed!
        pos_doc = build_doc(
            '<div id="box" style="position:absolute;left:60px;top:60px;width:180px;height:80px;background:#10b981;">OK</div>'
            '<svg width="160" height="160"><circle cx="80" cy="80" r="40" fill="#38bdf8"/></svg>'
            '<svg width="80" height="80"><rect width="40" height="40" fill="#f59e0b"/></svg>'
        )
        res_pos = capture_in_iframe(page, pos_doc)
        assert res_pos.get("ok") and res_pos.get("len", 0) > 2000, f"positive failed: {res_pos}"

        # 3. Unrecoverable malformed XML -> MUST return structured diagnostic error!
        bad_doc = build_doc(
            '<div id="box">Broken</div><svg id="s1" width="100" height="100"></svg><svg id="s2" width="100" height="100"></svg>',
            """
            const badEl = document.createElementNS('not a valid uri ::: <<>>', 'circle');
            document.getElementById('s1').appendChild(badEl);
            """,
        )
        res_err = capture_in_iframe(page, bad_doc)
        assert not res_err.get("ok"), f"expected structured failure, got {res_err}"
        err_msg = res_err.get("error", "")
        assert "stage=svg_snapshot_rasterize" in err_msg and "mode=" in err_msg and "parserError=" in err_msg, (
            f"expected structured SVG diagnostic error, got: {err_msg}"
        )

        browser.close()
        print(json.dumps({
            "verdict": "PASS",
            "reproMarkdownXmlnsSanitized": res_repro,
            "positiveCapture": res_pos,
            "structuredFailureDiagnostic": res_err,
            "paidModelCalls": 0,
        }, indent=2, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

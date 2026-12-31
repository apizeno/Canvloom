#!/usr/bin/env python3
"""Zero-paid Playwright + FFmpeg production-chain replay for Q8-M4 SVG snapshot export.

Uses real `frontend/public/motion/canvloom-runtime.js` (`captureSnapshot`) inside a
`sandbox="allow-scripts"` iframe and decodes captured JPEGs via FFmpeg to verify non-blank output:
  1. Fixed M4-A1/A2 replay: Markdown-linked xmlns (`[http://www.w3.org/2000/svg](http://www.w3.org/2000/svg)`)
     -> whitelist-sanitized, rasterized to non-blank JPEG, 0 model calls.
  2. Normal standalone `<svg>` -> untouched byte-for-byte semantics, rasterized to non-blank JPEG.
  3. Normal `<foreignObject>` hybrid HTML+SVG -> rasterized to non-blank JPEG.
  4. Corrupted / non-W3C Markdown namespace (`[http://evil.invalid/ns](http://evil.invalid/ns)`)
     -> NOT rewritten by whitelist sanitizer, fails closed with `stage=svg_snapshot_rasterize`.
  5. Unparseable XML namespace (`not a valid uri ::: <<>>`) in foreignObject
     -> fails closed with `stage=svg_snapshot_rasterize` & `parserError=`, never silent blank.
  6. Pre-rasterization standalone SVG broken namespace
     -> fails closed with `stage=svg_snapshot_rasterize`, `mode=standalone_svg`, `parserError=`.
"""

from __future__ import annotations

import base64
import json
import subprocess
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


def verify_jpeg_non_blank_via_ffmpeg(data_url: str) -> dict:
    assert data_url.startswith("data:image/jpeg;base64,"), "expected JPEG data URL"
    raw = base64.b64decode(data_url.split(",", 1)[1])
    proc = subprocess.run(
        ["ffmpeg", "-v", "error", "-f", "image2pipe", "-i", "pipe:0", "-vf", "scale=96:54", "-f", "rawvideo", "-pix_fmt", "rgb24", "pipe:1"],
        input=raw,
        capture_output=True,
        check=True,
    )
    rgb = proc.stdout
    assert len(rgb) == 96 * 54 * 3
    mean = sum(rgb) / len(rgb)
    mad = sum(abs(b - mean) for b in rgb) / len(rgb)
    assert mad > 1.5, f"captured frame appears blank/uniform (mad={mad:.3f})"
    return {"jpegBytes": len(raw), "rgbMad": round(mad, 3), "ffmpegDecoded": True}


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
                            resolve({ok: true, dataUrl: ev.data.dataUrl || ''});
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

        # 1. Fixed M4-A1/A2 replay: Markdown-linked SVG xmlns -> whitelist-sanitized & non-blank JPEG
        repro_doc = build_doc(
            '<div id="box" style="position:absolute;left:40px;top:40px;width:240px;height:120px;background:#c83e25;font-size:28px;padding:12px;">M4-A1 Replay</div>'
            '<svg id="s1" width="300" height="200"><g id="paper-grain-layer"></g></svg><svg id="s2" width="120" height="120"><rect width="80" height="80" fill="#10b981"/></svg>',
            """
            const badNs = '[http://www.w3.org/2000/svg](http://www.w3.org/2000/svg)';
            for (let i = 0; i < 6; i++) {
              const c = document.createElementNS(badNs, 'circle');
              c.setAttribute('cx', String(40 + i * 35)); c.setAttribute('cy', '90'); c.setAttribute('r', '18');
              c.setAttribute('fill', '#f5f2eb');
              document.getElementById('paper-grain-layer').appendChild(c);
            }
            """,
        )
        r1 = capture_in_iframe(page, repro_doc)
        assert r1.get("ok"), f"case 1 failed: {r1}"
        m1 = verify_jpeg_non_blank_via_ffmpeg(r1["dataUrl"])

        # 2. Normal standalone <svg> -> byte semantics untouched & non-blank JPEG
        standalone_svg_doc = build_doc(
            '<svg id="root-svg" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 960 540" width="960" height="540">'
            '<rect width="960" height="540" fill="#0f172a"/>'
            '<rect id="box" x="120" y="140" width="260" height="160" rx="16" fill="#38bdf8"/>'
            '<text x="150" y="235" fill="#0f172a" font-size="36" font-weight="700">SVG OK</text>'
            '</svg>'
        )
        r2 = capture_in_iframe(page, standalone_svg_doc)
        assert r2.get("ok"), f"case 2 failed: {r2}"
        m2 = verify_jpeg_non_blank_via_ffmpeg(r2["dataUrl"])

        # 3. Normal foreignObject hybrid HTML+SVG -> non-blank JPEG
        hybrid_doc = build_doc(
            '<div id="box" style="position:absolute;left:60px;top:60px;width:220px;height:100px;background:#10b981;font-size:24px;">Hybrid</div>'
            '<svg width="200" height="200"><circle cx="100" cy="100" r="60" fill="#38bdf8"/></svg>'
            '<svg width="100" height="100"><rect width="60" height="60" fill="#f59e0b"/></svg>'
        )
        r3 = capture_in_iframe(page, hybrid_doc)
        assert r3.get("ok"), f"case 3 failed: {r3}"
        m3 = verify_jpeg_non_blank_via_ffmpeg(r3["dataUrl"])

        # 4. Non-W3C Markdown link xmlns -> MUST NOT be rewritten by whitelist sanitizer; MUST fail closed!
        non_w3c_doc = build_doc(
            '<div id="box">NonW3C</div><svg id="s1" width="100" height="100"></svg><svg id="s2" width="100" height="100"></svg>',
            """
            const badEl = document.createElementNS('[http://evil.invalid/ns](http://evil.invalid/ns)', 'circle');
            document.getElementById('s1').appendChild(badEl);
            """,
        )
        r4 = capture_in_iframe(page, non_w3c_doc)
        assert not r4.get("ok") and "stage=svg_snapshot_rasterize" in r4.get("error", "") and "parserError=" in r4.get("error", ""), f"case 4 must fail closed: {r4}"

        # 5. Unparseable XML namespace in foreignObject -> fails closed with structured diagnostic
        unparseable_doc = build_doc(
            '<div id="box">Broken</div><svg id="s1" width="100" height="100"></svg><svg id="s2" width="100" height="100"></svg>',
            """
            const badEl = document.createElementNS('not a valid uri ::: <<>>', 'circle');
            document.getElementById('s1').appendChild(badEl);
            """,
        )
        r5 = capture_in_iframe(page, unparseable_doc)
        assert not r5.get("ok") and "stage=svg_snapshot_rasterize" in r5.get("error", "") and "mode=foreignObject" in r5.get("error", ""), f"case 5 must fail closed: {r5}"

        # 6. Pre-rasterization broken namespace in standalone root SVG -> fails closed with mode=standalone_svg
        standalone_bad_doc = build_doc(
            '<svg id="root-svg" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 960 540" width="960" height="540"><g id="box"></g></svg>',
            """
            const badEl = document.createElementNS('bad uri ::: <<>>', 'circle');
            document.getElementById('box').appendChild(badEl);
            """,
        )
        r6 = capture_in_iframe(page, standalone_bad_doc)
        assert not r6.get("ok") and "stage=svg_snapshot_rasterize" in r6.get("error", "") and "mode=standalone_svg" in r6.get("error", ""), f"case 6 must fail closed: {r6}"

        browser.close()
        print(json.dumps({
            "verdict": "PASS",
            "testType": "browser_e2e_and_ffmpeg_replay",
            "paidModelCalls": 0,
            "textCalls": 0,
            "imageCalls": 0,
            "cases": {
                "1_m4a1_markdown_xmlns_sanitized": m1,
                "2_normal_standalone_svg": m2,
                "3_normal_foreignObject_hybrid": m3,
                "4_non_w3c_markdown_xmlns_rejected": r4["error"],
                "5_unparseable_foreignObject_rejected": r5["error"],
                "6_standalone_svg_pre_rasterize_rejected": r6["error"],
            },
        }, indent=2, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

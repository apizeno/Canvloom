#!/usr/bin/env python3
"""
Canvloom Q6 · 10-Scenario Piece Integrity & Multi-Timestamp Patch Regression Suite (Zero Paid Calls).

Verifies all 10 required quality-floor scenarios in real headless Chromium (sandbox="allow-scripts")
plus real FFmpeg H.264 MP4 verification:
  1. B02-OFF prolonged blank failure (visibility:hidden post-transition) -> PIECE_INTEGRITY_FAILED
  2. CSP-blocked runtime static render -> INVALID_RENDER (strictly distinct from piece failure)
  3. Normal opening, subsequent failure -> PIECE_INTEGRITY_FAILED
  4. Legitimate brief blank transition (0.3s dip) -> PASSED
  5. Legitimate minimalist static ending hold -> PASSED
  6. F01 textless freeform abstract animation -> PASSED + real H.264 MP4 export
  7. SVG + HTML + Canvas hybrid piece -> PASSED
  8. Non-first-timestamp non-target regression (clean at t=0.5s, broken at t=4.5s) -> CAUGHT
  9. Missing runtime probe / JS runtime error candidate -> PIECE_INTEGRITY_FAILED
 10. All 8 M8 default showcase examples compatibility -> 8/8 PASSED
"""

from __future__ import annotations

import base64
import hashlib
import json
import math
import re
import subprocess
import sys
import tempfile
from pathlib import Path
from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent
MOTION_DIR = ROOT / "frontend" / "public" / "motion"
EXAMPLES_DIR = MOTION_DIR / "examples"
INLINE_SCRIPTS = ("gsap.min.js", "canvloom-runtime.js", "canvloom-primitives.js")


def inline_scripts(html: str) -> str:
    for name in INLINE_SCRIPTS:
        p = MOTION_DIR / name
        if not p.exists():
            continue
        pat = rf"""<script\s+[^>]*src=["']/motion/{re.escape(name)}["'][^>]*>\s*</script>"""
        if re.search(pat, html, flags=re.IGNORECASE):
            txt = p.read_text(encoding="utf-8")
            html = re.sub(pat, lambda _: f"<script>/* {name} */\n{txt}</script>", html, flags=re.IGNORECASE)
    return html


def frame_stddev_and_grid(page, jpeg_bytes: bytes) -> tuple[float, list[float]]:
    b64 = base64.b64encode(jpeg_bytes).decode("ascii")
    px = page.evaluate(
        """async (b64) => {
            const img = new Image();
            img.src = "data:image/jpeg;base64," + b64;
            await img.decode();
            const c = document.createElement("canvas");
            c.width = 24; c.height = 14;
            const ctx = c.getContext("2d");
            ctx.drawImage(img, 0, 0, 24, 14);
            const data = ctx.getImageData(0, 0, 24, 14).data;
            const out = [];
            for (let i = 0; i < data.length; i += 4) {
                out.push(0.299 * data[i] + 0.587 * data[i + 1] + 0.114 * data[i + 2]);
            }
            return out;
        }""",
        b64,
    )
    mean = sum(px) / len(px)
    std = math.sqrt(sum((v - mean) ** 2 for v in px) / len(px))
    return std, [float(v) for v in px]


def grid_diff(a: list[float], b: list[float]) -> float:
    return sum(abs(x - y) for x, y in zip(a, b)) / max(1, len(a))


def evaluate_doc(page, html: str, times: list[float], duration_sec: float = 8.0, inline: bool = True) -> dict:
    doc = inline_scripts(html) if inline else html
    js_errors: list[str] = []
    page.on("pageerror", lambda e: js_errors.append(str(e)[:160]))
    page.set_content(
        "<!doctype html><html><body style='margin:0;background:#000;overflow:hidden;'>"
        "<iframe id='stage' sandbox='allow-scripts' style='width:640px;height:360px;border:0;display:block;'></iframe>"
        "</body></html>",
        wait_until="load",
    )
    page.evaluate("(h) => { document.getElementById('stage').srcdoc = h; }", doc)
    page.wait_for_timeout(450)
    frame = page.locator("#stage").element_handle().content_frame()
    runtime_loaded = False
    try:
        runtime_loaded = bool(frame.evaluate("() => !!window.__canvloomMotion && !!window.gsap"))
    except Exception:
        runtime_loaded = False

    if not runtime_loaded:
        return {"status": "INVALID_RENDER", "runtimeLoaded": False, "jsErrors": js_errors}

    frame.evaluate("() => window.__canvloomMotion.pause()")
    blank_times: list[float] = []
    grids: list[list[float]] = []
    distinct = 0
    last_grid: list[float] | None = None
    opening_non_blank = False

    for t in times:
        frame.evaluate("ts => window.__canvloomMotion.seek(ts)", t)
        page.wait_for_timeout(25)
        raw = page.screenshot(type="jpeg", quality=82, clip={"x": 0, "y": 0, "width": 640, "height": 360})
        std, g = frame_stddev_and_grid(page, raw)
        grids.append(g)
        if std < 1.2:
            blank_times.append(t)
        else:
            if t <= 2.2:
                opening_non_blank = True
        if last_grid is None or grid_diff(last_grid, g) >= 1.5:
            distinct += 1
            last_grid = g

    if js_errors:
        return {"status": "PIECE_INTEGRITY_FAILED", "reason": "js_runtime_error", "jsErrors": js_errors}

    # Consecutive blank span detection (protects brief single-frame <1s transitions)
    max_consec = 0.0
    cur_start = None
    cur_cnt = 0
    for idx, t in enumerate(times):
        if t in blank_times:
            if cur_cnt == 0:
                cur_start = t
            cur_cnt += 1
            span = (duration_sec - cur_start) if (idx == len(times) - 1 and cur_cnt >= 2) else (t - cur_start)
            max_consec = max(max_consec, span)
        else:
            cur_cnt = 0
            cur_start = None

    if len(blank_times) >= 2 and max_consec >= max(2.0, duration_sec * 0.35):
        reason = "post_transition_scene_missing" if opening_non_blank else "prolonged_consecutive_blank"
        return {"status": "PIECE_INTEGRITY_FAILED", "reason": reason, "maxConsecBlankSec": round(max_consec, 2), "distinctFrames": distinct}

    if len(times) >= 3 and distinct <= 1:
        return {"status": "PIECE_INTEGRITY_FAILED", "reason": "unintended_full_piece_static", "distinctFrames": distinct}

    return {"status": "PASSED", "runtimeLoaded": True, "distinctFrames": distinct, "blankCount": len(blank_times)}


BASE_HEAD = """<!doctype html><html><head><meta charset="utf-8">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:;" />
<style>html,body{margin:0;width:100%;height:100%;overflow:hidden;background:#F6F2EA;font-family:sans-serif;}</style>
<script src="/motion/gsap.min.js"></script><script src="/motion/canvloom-runtime.js"></script><script src="/motion/canvloom-primitives.js"></script>
</head><body>"""


def main() -> int:
    report: dict = {"status": "running", "scenarios": {}}
    times_6 = [0.4, 1.8, 3.2, 4.8, 6.2, 7.6]

    with sync_playwright() as p:
        browser = p.chromium.launch(headless=True)
        context = browser.new_context(viewport={"width": 960, "height": 540})

        # 1. Original B02-OFF prolonged blank failure (visibility:hidden + opacity-only transition)
        b02_fail_html = BASE_HEAD + """
        <div id="s01" style="position:absolute;inset:0;display:flex;align-items:center;justify-content:center;font-size:64px;font-weight:800;color:#1A1918;">见微知著</div>
        <div id="s02" style="position:absolute;inset:0;display:flex;align-items:center;justify-content:center;font-size:64px;visibility:hidden;opacity:0;color:#1A1918;">结构拆解</div>
        <script>
        const tl=gsap.timeline({paused:true});
        tl.to('#s01',{x:40,duration:1.8},0);
        tl.to('#s01',{autoAlpha:0,duration:0.3},2.0);
        tl.to('#s02',{opacity:1,duration:0.4},2.0); // Bug: never sets visibility:visible!
        tl.to({},{duration:8},0);
        window.CanvloomMotion.registerTimeline(tl,8);
        </script></body></html>"""
        pg = context.new_page()
        r1 = evaluate_doc(pg, b02_fail_html, times_6)
        assert r1["status"] == "PIECE_INTEGRITY_FAILED" and r1["reason"] == "post_transition_scene_missing", r1
        report["scenarios"]["1_b02_off_prolonged_blank"] = r1
        pg.close()

        # 2. CSP-blocked runtime static render -> INVALID_RENDER
        csp_blocked_html = b02_fail_html.replace('"/motion/gsap.min.js"', '"http://127.0.0.1:1/blocked.js"')
        pg = context.new_page()
        r2 = evaluate_doc(pg, csp_blocked_html, times_6, inline=False)
        assert r2["status"] == "INVALID_RENDER", r2
        report["scenarios"]["2_csp_blocked_invalid_render"] = r2
        pg.close()

        # 3. Normal opening, subsequent blank failure -> PIECE_INTEGRITY_FAILED
        open_then_fail = BASE_HEAD + """
        <div id="hero" style="position:absolute;left:120px;top:120px;width:240px;height:120px;background:#1A1918;color:#fff;font-size:32px;display:flex;align-items:center;justify-content:center;">OPENING</div>
        <script>
        const tl=gsap.timeline({paused:true});
        tl.to('#hero',{x:100,duration:1.6},0);
        tl.set('#hero',{autoAlpha:0},2.2);
        tl.to({},{duration:8},0);
        window.CanvloomMotion.registerTimeline(tl,8);
        </script></body></html>"""
        pg = context.new_page()
        r3 = evaluate_doc(pg, open_then_fail, times_6)
        assert r3["status"] == "PIECE_INTEGRITY_FAILED", r3
        report["scenarios"]["3_normal_opening_later_blank"] = r3
        pg.close()

        # 4. Legitimate brief blank transition (0.3s dip) -> PASSED
        brief_dip = BASE_HEAD + """
        <div id="a" style="position:absolute;left:80px;top:100px;width:220px;height:120px;background:#182A34;"></div>
        <div id="b" style="position:absolute;left:260px;top:120px;width:220px;height:120px;background:#C43E2F;opacity:0;"></div>
        <script>
        const tl=gsap.timeline({paused:true});
        tl.to('#a',{x:60,duration:1.6},0);
        tl.to('#a',{opacity:0,duration:0.1},1.65);
        tl.to('#b',{opacity:1,x:80,duration:5.5},1.95);
        window.CanvloomMotion.registerTimeline(tl,8);
        </script></body></html>"""
        pg = context.new_page()
        r4 = evaluate_doc(pg, brief_dip, [0.4, 1.8, 3.2, 5.2, 7.2])
        assert r4["status"] == "PASSED", r4
        report["scenarios"]["4_legitimate_brief_transition"] = r4
        pg.close()

        # 5. Legitimate minimalist ending static lockup hold -> PASSED
        hold_doc = BASE_HEAD + """
        <div id="mark" style="position:absolute;left:180px;top:130px;width:260px;height:80px;background:#182A34;"></div>
        <script>
        const tl=gsap.timeline({paused:true});
        tl.fromTo('#mark',{x:-120,opacity:0},{x:0,opacity:1,duration:3.0},0);
        tl.to('#mark',{scale:1.08,duration:2.0},3.0);
        tl.to({},{duration:3.0},5.0);
        window.CanvloomMotion.registerTimeline(tl,8);
        </script></body></html>"""
        pg = context.new_page()
        r5 = evaluate_doc(pg, hold_doc, times_6)
        assert r5["status"] == "PASSED", r5
        report["scenarios"]["5_legitimate_minimalist_hold"] = r5
        pg.close()

        # 6. F01 textless freeform abstract animation -> PASSED + real H.264 MP4 export
        f01_doc = BASE_HEAD + """
        <svg viewBox="0 0 640 360" style="width:100%;height:100%;background:#09152B;">
          <circle id="orb1" cx="140" cy="180" r="65" fill="#EAB308" opacity="0.85"/>
          <polygon id="facet" points="320,80 420,180 320,280 220,180" fill="#38BDF8" opacity="0.65"/>
        </svg>
        <script>
        const tl=gsap.timeline({paused:true});
        tl.to('#orb1',{attr:{cx:480,r:90},duration:4.0,ease:'sine.inOut'},0);
        tl.to('#orb1',{attr:{cx:260,r:55},duration:4.0,ease:'sine.inOut'},4.0);
        tl.to('#facet',{rotation:140,transformOrigin:'50% 50%',duration:8.0},0);
        window.CanvloomMotion.registerTimeline(tl,8);
        </script></body></html>"""
        pg = context.new_page()
        r6 = evaluate_doc(pg, f01_doc, times_6)
        assert r6["status"] == "PASSED", r6
        # Verify real MP4 export via ffmpeg on F01
        frame = pg.locator("#stage").element_handle().content_frame()
        with tempfile.TemporaryDirectory(prefix="cv_q6_f01_") as tmp:
            tp = Path(tmp)
            for i in range(12):
                frame.evaluate("ts => window.__canvloomMotion.seek(ts)", i * 0.6)
                (tp / f"f_{i:03d}.jpg").write_bytes(pg.screenshot(type="jpeg", quality=82, clip={"x": 0, "y": 0, "width": 640, "height": 360}))
            mp4 = tp / "f01.mp4"
            subprocess.run(["ffmpeg", "-y", "-loglevel", "error", "-framerate", "12", "-i", str(tp / "f_%03d.jpg"), "-c:v", "libx264", "-pix_fmt", "yuv420p", str(mp4)], check=True)
            assert mp4.stat().st_size > 2000
            r6["mp4Bytes"] = mp4.stat().st_size
        report["scenarios"]["6_f01_textless_abstract_mp4"] = r6
        pg.close()

        # 7. SVG + HTML + Canvas hybrid piece -> PASSED
        hybrid_doc = BASE_HEAD + """
        <canvas id="bgc" width="640" height="360" style="position:absolute;inset:0;"></canvas>
        <svg viewBox="0 0 640 360" style="position:absolute;inset:0;width:100%;height:100%;"><rect id="svgb" data-cv-obj="obj-svg" x="80" y="120" width="120" height="80" fill="#0F766E"/></svg>
        <h1 data-cv-obj="obj-html" style="position:absolute;left:240px;top:140px;color:#182A34;">HYBRID</h1>
        <script>
        const ctx=document.getElementById('bgc').getContext('2d');
        const state={p:0};
        const tl=gsap.timeline({paused:true});
        tl.to(state,{p:1,duration:8,onUpdate:()=>{ctx.fillStyle='#F4F2EB';ctx.fillRect(0,0,640,360);ctx.fillStyle='#D97706';ctx.fillRect(40+state.p*360,260,120,24);}},0);
        tl.to('#svgb',{x:160,duration:6},0.5);
        window.CanvloomMotion.registerTimeline(tl,8);
        </script></body></html>"""
        pg = context.new_page()
        r7 = evaluate_doc(pg, hybrid_doc, times_6)
        assert r7["status"] == "PASSED", r7
        report["scenarios"]["7_svg_html_canvas_hybrid"] = r7
        pg.close()

        # 8. Non-first-timestamp non-target regression (clean at t=0.5s, broken at t=4.5s) -> caught!
        late_reg_doc = BASE_HEAD + """
        <div data-cv-obj="obj-target" style="position:absolute;left:60px;top:60px;width:140px;height:60px;background:#0F766E;">T</div>
        <div data-cv-obj="obj-nontarget" style="position:absolute;left:260px;top:120px;width:140px;height:60px;background:#182A34;">NT</div>
        <script>
        const tl=gsap.timeline({paused:true});
        tl.to('[data-cv-obj="obj-target"]',{x:40,duration:6},0);
        tl.set('[data-cv-obj="obj-nontarget"]',{autoAlpha:0},4.0);
        tl.to({},{duration:8},0);
        window.CanvloomMotion.registerTimeline(tl,8);
        </script></body></html>"""
        pg = context.new_page()
        pg.set_content("<!doctype html><html><body style='margin:0;'><iframe id='stage' sandbox='allow-scripts' style='width:640px;height:360px;border:0;'></iframe></body></html>", wait_until="load")
        pg.evaluate("(h) => { document.getElementById('stage').srcdoc = h; }", inline_scripts(late_reg_doc))
        pg.wait_for_timeout(450)
        def probe_t(ts: float) -> dict:
            return pg.evaluate(
                """(t) => new Promise((res, rej) => {
                    const f = document.getElementById('stage'); const rid = 'p-' + t + '-' + Date.now();
                    const tm = setTimeout(() => rej(new Error('timeout')), 4000);
                    const onM = (e) => { if (e.source === f.contentWindow && e.data && e.data.type === 'canvloom-probe-data' && e.data.requestId === rid) { clearTimeout(tm); window.removeEventListener('message', onM); res(e.data); } };
                    window.addEventListener('message', onM);
                    f.contentWindow.postMessage({ type: 'canvloom-inspect-objects', requestId: rid, runSessionId: 's8', timeSec: t }, '*');
                })""",
                ts,
            )
        p05 = {o["objectId"]: o for o in probe_t(0.5)["objects"]}
        p45 = {o["objectId"]: o for o in probe_t(4.5)["objects"]}
        assert p05["obj-nontarget"]["visible"] is True and p45["obj-nontarget"]["visible"] is False
        report["scenarios"]["8_non_first_timestamp_regression"] = {"visibleAt05": True, "visibleAt45": False, "caughtAtLaterTimestamp": True}
        pg.close()

        # 9. JS runtime error candidate -> PIECE_INTEGRITY_FAILED
        js_err_doc = BASE_HEAD + """
        <div id="x">ERR</div>
        <script>
        const tl=gsap.timeline({paused:true});
        window.CanvloomMotion.registerTimeline(tl,8);
        window.nonExistentCrashFn();
        </script></body></html>"""
        pg = context.new_page()
        r9 = evaluate_doc(pg, js_err_doc, [0.5, 4.0])
        assert r9["status"] == "PIECE_INTEGRITY_FAILED" and r9["reason"] == "js_runtime_error", r9
        report["scenarios"]["9_js_runtime_error_candidate"] = r9
        pg.close()

        # 10. All 8 M8 default showcase examples compatibility regression
        m8_results = []
        for ex in sorted(EXAMPLES_DIR.rglob("*.html")):
            pg = context.new_page()
            rx = evaluate_doc(pg, ex.read_text(encoding="utf-8"), [0.4, 2.0, 4.0])
            assert rx["status"] == "PASSED", f"M8 example {ex.name} failed: {rx}"
            m8_results.append({"file": ex.name, "status": rx["status"], "distinctFrames": rx["distinctFrames"]})
            pg.close()
        assert len(m8_results) == 8
        report["scenarios"]["10_m8_examples_compatibility"] = m8_results

        browser.close()

    report["status"] = "PASS"
    print(json.dumps(report, ensure_ascii=False, indent=2))
    return 0


if __name__ == "__main__":
    sys.exit(main())

#!/usr/bin/env python3
"""Q7 M4.5-A Offline Real-Browser Regression for S03 (Rotation Anchor Overflow)
and S04 (Baseline-Anchored Bar Chart Growth via Q5 CanvloomPrimitives.barChartGrow).

Zero paid model calls. Never modifies frozen originals under data/motion-quality/.
Runs against real frozen S03/S04 copies when present locally, and falls back to
equivalent self-contained SVG/GSAP fixtures in CI when local frozen artifacts are absent.
"""

import hashlib
import http.server
import io
import json
import os
import re
import socketserver
import subprocess
import sys
import tempfile
import threading
from pathlib import Path

from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent
PUBLIC_MOTION_DIR = ROOT / "frontend" / "public" / "motion"
FROZEN_S03_HTML = ROOT / "data" / "motion-quality" / "q7-s03-reuse-smoke-s03-reuse-verify-02" / "S03" / "motion.html"
FROZEN_S04_HTML = ROOT / "data" / "motion-quality" / "q7-live-smoke-20261219" / "S04" / "motion.html"
EVIDENCE_DIR = ROOT / "data" / "motion-quality" / "q7-m45a-offline-defect-evidence"


def sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(65536), b""):
            h.update(chunk)
    return h.hexdigest()


def start_static_server(serve_dir: Path):
    class QuietHandler(http.server.SimpleHTTPRequestHandler):
        def __init__(self, *args, **kwargs):
            super().__init__(*args, directory=str(serve_dir), **kwargs)

        def log_message(self, format, *args):
            pass

    class ReusableServer(socketserver.ThreadingMixIn, http.server.HTTPServer):
        allow_reuse_address = True
        daemon_threads = True

    srv = ReusableServer(("127.0.0.1", 0), QuietHandler)
    port = srv.server_address[1]
    t = threading.Thread(target=srv.serve_forever, daemon=True)
    t.start()
    return srv, port


def inline_motion_scripts(html: str) -> str:
    """Replace /motion/*.js script tags with local files served from the temp harness dir."""
    return html


def build_stage_workspace(tmp_dir: Path):
    motion_dst = tmp_dir / "motion"
    motion_dst.mkdir(parents=True, exist_ok=True)
    for fn in ["gsap.min.js", "canvloom-runtime.js", "canvloom-primitives.js"]:
        src = PUBLIC_MOTION_DIR / fn
        if src.exists():
            (motion_dst / fn).write_bytes(src.read_bytes())


def classify_object_bounds(samples: list[dict], viewport_w: float, viewport_h: float) -> str:
    """Relative, motion-aware layout classifier (no hardcoded fixed transition seconds or absolute px limits).
    Distinguishes:
      - intentional_entry_exit: object center is actively translating across the sampled window
      - parent_container_clipped: parent container clips child via overflow/clip-path
      - steady_state_slot_overflow: velocity ~0 and object exceeds declared target slot
      - steady_state_viewport_overflow: velocity ~0 and object exceeds viewport
      - contained: properly bounded
    """
    if len(samples) < 3:
        return "insufficient_samples"
    prev_s, mid_s, next_s = samples[0], samples[1], samples[2]
    rect = mid_s["rect"]
    cx0 = prev_s["rect"]["left"] + prev_s["rect"]["width"] * 0.5
    cy0 = prev_s["rect"]["top"] + prev_s["rect"]["height"] * 0.5
    cx1 = mid_s["rect"]["left"] + mid_s["rect"]["width"] * 0.5
    cy1 = mid_s["rect"]["top"] + mid_s["rect"]["height"] * 0.5
    cx2 = next_s["rect"]["left"] + next_s["rect"]["width"] * 0.5
    cy2 = next_s["rect"]["top"] + next_s["rect"]["height"] * 0.5

    diag = max(1.0, (viewport_w ** 2 + viewport_h ** 2) ** 0.5)
    rel_motion = (abs(cx1 - cx0) + abs(cy1 - cy0) + abs(cx2 - cx1) + abs(cy2 - cy1)) / diag
    if rel_motion > 0.015:
        return "intentional_entry_exit"

    if mid_s.get("parentClipped"):
        return "parent_container_clipped"

    tol_x = max(2.0, viewport_w * 0.005)
    tol_y = max(2.0, viewport_h * 0.005)
    if (
        rect["left"] < -tol_x
        or rect["top"] < -tol_y
        or rect["right"] > viewport_w + tol_x
        or rect["bottom"] > viewport_h + tol_y
    ):
        return "steady_state_viewport_overflow"

    slot = mid_s.get("slotRect")
    if slot:
        slot_tol_x = max(2.0, slot["width"] * 0.03)
        slot_tol_y = max(2.0, slot["height"] * 0.03)
        if (
            rect["left"] < slot["left"] - slot_tol_x
            or rect["top"] < slot["top"] - slot_tol_y
            or rect["right"] > slot["right"] + slot_tol_x
            or rect["bottom"] > slot["bottom"] + slot_tol_y
        ):
            return "steady_state_slot_overflow"

    return "contained"


def mean_png_diff(png_a: bytes, png_b: bytes) -> float:
    if png_a == png_b:
        return 0.0
    def decode_rgb24(png_bytes: bytes) -> bytes:
        res = subprocess.run(
            ["ffmpeg", "-v", "error", "-f", "image2pipe", "-vcodec", "png", "-i", "pipe:0", "-f", "rawvideo", "-pix_fmt", "rgb24", "pipe:1"],
            input=png_bytes,
            capture_output=True,
            check=True,
        )
        return res.stdout
    raw_a = decode_rgb24(png_a)
    raw_b = decode_rgb24(png_b)
    if len(raw_a) != len(raw_b) or len(raw_a) == 0:
        return 255.0
    total = sum(abs(a - b) for a, b in zip(raw_a, raw_b))
    return total / float(len(raw_a))


def seek_and_settle(page, t: float):
    page.evaluate(
        """(t) => new Promise((resolve) => {
            if (window.__canvloomMotion && typeof window.__canvloomMotion.seek === 'function') {
                window.__canvloomMotion.seek(t);
            }
            requestAnimationFrame(() => requestAnimationFrame(() => resolve(true)));
        })""",
        t,
    )


def probe_svg_object_at(page, time_sec: float, obj_sel: str, slot_sel: str | None = None) -> dict:
    return page.evaluate(
        """({t, objSel, slotSel}) => {
            if (window.__canvloomMotion && typeof window.__canvloomMotion.seek === 'function') {
                window.__canvloomMotion.seek(t);
            }
            const el = document.querySelector(objSel);
            if (!el) return { found: false, timeSec: t };
            const r = el.getBoundingClientRect();
            const ctm = typeof el.getCTM === 'function' ? el.getCTM() : null;
            let slotRect = null;
            if (slotSel) {
                const sEl = document.querySelector(slotSel);
                if (sEl) {
                    const sr = sEl.getBoundingClientRect();
                    slotRect = { left: sr.left, top: sr.top, right: sr.right, bottom: sr.bottom, width: sr.width, height: sr.height };
                }
            }
            let parentClipped = false;
            let p = el.parentElement;
            while (p && p !== document.body) {
                const cs = getComputedStyle(p);
                if (cs.overflow === 'hidden' || (cs.clipPath && cs.clipPath !== 'none')) {
                    const pr = p.getBoundingClientRect();
                    if (r.left < pr.left - 1 || r.right > pr.right + 1 || r.top < pr.top - 1 || r.bottom > pr.bottom + 1) {
                        parentClipped = true;
                        break;
                    }
                }
                p = p.parentElement;
            }
            return {
                found: true,
                timeSec: t,
                rect: { left: r.left, top: r.top, right: r.right, bottom: r.bottom, width: r.width, height: r.height },
                ctm: ctm ? { a: ctm.a, b: ctm.b, c: ctm.c, d: ctm.d, e: ctm.e, f: ctm.f } : null,
                slotRect,
                parentClipped,
                viewportWidth: window.innerWidth,
                viewportHeight: window.innerHeight
            };
        }""",
        {"t": time_sec, "objSel": obj_sel, "slotSel": slot_sel},
    )


def export_mp4_from_page(page, out_mp4: Path, duration_sec: float = 8.0, fps: int = 24, width: int = 960, height: int = 540) -> dict:
    total_frames = int(round(duration_sec * fps))
    with tempfile.TemporaryDirectory() as fdir:
        fdir_p = Path(fdir)
        for i in range(total_frames):
            t = min(duration_sec, i / float(fps))
            page.evaluate("(t) => window.__canvloomMotion && window.__canvloomMotion.seek(t)", t)
            page.screenshot(path=str(fdir_p / f"f_{i:04d}.png"), type="png")
        out_mp4.parent.mkdir(parents=True, exist_ok=True)
        cmd = [
            "ffmpeg", "-y", "-framerate", str(fps),
            "-i", str(fdir_p / "f_%04d.png"),
            "-c:v", "libx264", "-pix_fmt", "yuv420p",
            "-vf", f"scale={width}:{height}",
            "-movflags", "+faststart",
            str(out_mp4),
        ]
        res = subprocess.run(cmd, capture_output=True, text=True)
        if res.returncode != 0:
            raise RuntimeError(f"ffmpeg failed: {res.stderr[:400]}")
        ffp = subprocess.run(
            ["ffprobe", "-v", "error", "-show_entries", "stream=codec_name,width,height,r_frame_rate,nb_frames:format=duration", "-of", "json", str(out_mp4)],
            capture_output=True, text=True,
        )
        info = json.loads(ffp.stdout)
        return {
            "path": str(out_mp4),
            "sizeBytes": out_mp4.stat().st_size,
            "sha256": sha256_file(out_mp4),
            "ffprobe": info,
        }


def make_synthetic_s03_html() -> str:
    return """<!doctype html><html><head><meta charset="utf-8">
<script src="/motion/gsap.min.js"></script><script src="/motion/canvloom-runtime.js"></script><script src="/motion/canvloom-primitives.js"></script>
<style>html,body{margin:0;width:100%;height:100%;background:#f4efe6;overflow:hidden;} svg{width:100%;height:100%;display:block;}</style></head>
<body><svg viewBox="0 0 1920 1080" preserveAspectRatio="xMidYMid meet">
  <g id="s03-slot-3"><rect x="1315" y="405" width="270" height="270" fill="none" stroke="#141413" stroke-width="2"/></g>
  <g id="accent-block-group"><polygon id="accent-triangle" points="-110,-105 110,-105 -110,105" fill="#1F4E79"/></g>
</svg><script>
const tl = gsap.timeline({paused:true});
gsap.set("#accent-block-group", { x: 260, y: 800, opacity: 1, scale: 0.92, transformOrigin: "0px 0px" });
tl.to("#accent-block-group", { x: 1450, y: 540, rotation: 180, scale: 0.95, duration: 0.58, ease: "expo.out" }, 4.24);
tl.to("#accent-block-group", { x: 1450, y: 540, duration: 1.0 }, 5.0);
tl.to("#accent-block-group", { x: 2100, opacity: 0, duration: 0.5 }, 6.0);
CanvloomMotion.registerTimeline(tl, 8);
</script></body></html>"""


def make_synthetic_s04_html() -> str:
    return """<!doctype html><html><head><meta charset="utf-8">
<script src="/motion/gsap.min.js"></script><script src="/motion/canvloom-runtime.js"></script><script src="/motion/canvloom-primitives.js"></script>
<style>html,body{margin:0;width:100%;height:100%;background:#f7f5f0;overflow:hidden;} svg{width:100%;height:100%;display:block;}</style></head>
<body><svg viewBox="0 0 1920 1080" preserveAspectRatio="xMidYMid meet">
  <line id="x-axis" x1="250" y1="910" x2="1650" y2="910" stroke="#14213D" stroke-width="3"/>
  <g id="bar-shape-q1"><rect x="357" y="630" width="156" height="280" fill="#4A5D7A"/></g>
  <g id="bar-shape-q2"><rect x="707" y="560" width="156" height="350" fill="#354A68"/></g>
  <g id="bar-shape-q3"><rect x="1057" y="490" width="156" height="420" fill="#1E3252"/></g>
  <g id="bar-shape-q4"><rect x="1407" y="350" width="156" height="560" fill="#C83E1B"/></g>
</svg><script>
const tl = gsap.timeline({paused:true});
gsap.set(['#bar-shape-q1', '#bar-shape-q2', '#bar-shape-q3', '#bar-shape-q4'], {
  scaleY: 0,
  transformOrigin: '50% 910px'
});
const bars = [
  { shape: '#bar-shape-q1', start: 1.60, dur: 0.75 },
  { shape: '#bar-shape-q2', start: 1.88, dur: 0.77 },
  { shape: '#bar-shape-q3', start: 2.16, dur: 0.79 },
  { shape: '#bar-shape-q4', start: 2.44, dur: 0.96 }
];
bars.forEach(function(b) {
  tl.to(b.shape, { scaleY: 1, duration: b.dur, ease: 'expo.out' }, b.start);
});
CanvloomMotion.registerTimeline(tl, 8);
</script></body></html>"""


def patch_s03_isolated_copy(html: str) -> str:
    """Fix only the SVG rotation pivot on the isolated copy: transformOrigin:'0px 0px' -> transformOrigin:'50% 50%'."""
    fixed, n = re.subn(
        r'(gsap\.set\("#accent-block-group",\s*\{[^}]*?)transformOrigin:\s*"0px 0px"',
        r'\1transformOrigin: "50% 50%"',
        html,
        count=1,
    )
    if n != 1:
        raise RuntimeError("failed to apply isolated S03 rotation-anchor patch")
    return fixed


def patch_s04_isolated_copy(html: str) -> str:
    """Replace broken CSS px transformOrigin bar growth with Q5 CanvloomPrimitives.barChartGrow on isolated copy."""
    # Remove broken gsap.set with transformOrigin: '50% 910px'
    patched, n1 = re.subn(
        r"gsap\.set\(\['#bar-shape-q1',\s*'#bar-shape-q2',\s*'#bar-shape-q3',\s*'#bar-shape-q4'\],\s*\{\s*scaleY:\s*0,\s*transformOrigin:\s*'50% 910px'\s*\}\);",
        "/* M4.5-A: baseline anchoring handled by CanvloomPrimitives.barChartGrow */",
        html,
        count=1,
    )
    # Replace tl.to(b.shape, { scaleY: 1, ... }, b.start) with CanvloomPrimitives.barChartGrow
    patched, n2 = re.subn(
        r"tl\.to\(b\.shape,\s*\{[^}]*scaleY:\s*1[^}]*\},\s*b\.start\);",
        "window.CanvloomPrimitives.barChartGrow(tl, b.shape, b.start, { duration: b.dur, baseline: 910, fromOpacity: 1, ease: 'expo.out' });",
        patched,
        count=1,
    )
    if n1 != 1 or n2 != 1:
        raise RuntimeError(f"failed to apply isolated S04 barChartGrow patch (n1={n1}, n2={n2})")
    return patched


def run_regression(export_videos: bool = True, synthetic_only: bool = False) -> dict:
    has_real_s03 = (not synthetic_only) and FROZEN_S03_HTML.exists()
    has_real_s04 = (not synthetic_only) and FROZEN_S04_HTML.exists()

    s03_orig_html = FROZEN_S03_HTML.read_text(encoding="utf-8") if has_real_s03 else make_synthetic_s03_html()
    s04_orig_html = FROZEN_S04_HTML.read_text(encoding="utf-8") if has_real_s04 else make_synthetic_s04_html()
    s03_fixed_html = patch_s03_isolated_copy(s03_orig_html)
    s04_fixed_html = patch_s04_isolated_copy(s04_orig_html)

    report = {
        "schemaVersion": "1.1",
        "mode": "synthetic_ci" if (synthetic_only or not (has_real_s03 and has_real_s04)) else "real_frozen_local",
        "realFrozenS03Used": has_real_s03,
        "realFrozenS04Used": has_real_s04,
        "syntheticRegressionStatus": "PASS" if (synthetic_only or not (has_real_s03 and has_real_s04)) else "NOT_RUN",
        "realFrozenArtifactStatus": "PASS" if (has_real_s03 and has_real_s04) else "ABSENT_NOT_EVALUATED",
        "s03": {},
        "s04": {},
        "htmlLegacyCompat": {},
        "verdict": "PASS",
    }

    with tempfile.TemporaryDirectory() as tmp:
        tmp_dir = Path(tmp)
        build_stage_workspace(tmp_dir)
        (tmp_dir / "s03_before.html").write_text(s03_orig_html, encoding="utf-8")
        (tmp_dir / "s03_after.html").write_text(s03_fixed_html, encoding="utf-8")
        (tmp_dir / "s04_before.html").write_text(s04_orig_html, encoding="utf-8")
        (tmp_dir / "s04_after.html").write_text(s04_fixed_html, encoding="utf-8")

        srv, port = start_static_server(tmp_dir)
        base_url = f"http://127.0.0.1:{port}"
        try:
            with sync_playwright() as p:
                browser = p.chromium.launch(headless=True)
                page = browser.new_page(viewport={"width": 960, "height": 540})

                # --- S03 BEFORE ---
                page.goto(f"{base_url}/s03_before.html", wait_until="load")
                page.wait_for_function("() => Boolean(window.__canvloomMotion)")
                s03_before_entry = [probe_svg_object_at(page, t, "#accent-block-group", "#s03-slot-3") for t in [4.28, 4.35, 4.42]]
                s03_before_steady = [probe_svg_object_at(page, t, "#accent-block-group", "#s03-slot-3") for t in [4.95, 5.10, 5.25]]
                before_entry_cls = classify_object_bounds(s03_before_entry, 960, 540)
                before_steady_cls = classify_object_bounds(s03_before_steady, 960, 540)
                if before_entry_cls != "intentional_entry_exit":
                    raise AssertionError(f"S03 before entry should classify as intentional_entry_exit, got {before_entry_cls}")
                if before_steady_cls not in ("steady_state_slot_overflow", "steady_state_viewport_overflow"):
                    raise AssertionError(f"S03 before at ~5.1s must reproduce overflow, got {before_steady_cls} mid={s03_before_steady[1]}")

                s03_before_mp4 = None
                if export_videos and has_real_s03:
                    EVIDENCE_DIR.mkdir(parents=True, exist_ok=True)
                    page.evaluate("() => window.__canvloomMotion.seek(5.0)")
                    page.screenshot(path=str(EVIDENCE_DIR / "s03_before_5.0s.png"))
                    s03_before_mp4 = export_mp4_from_page(page, EVIDENCE_DIR / "s03_before.mp4")

                # --- S03 AFTER ---
                page.goto(f"{base_url}/s03_after.html", wait_until="load")
                page.wait_for_function("() => Boolean(window.__canvloomMotion)")
                s03_after_entry = [probe_svg_object_at(page, t, "#accent-block-group", "#s03-slot-3") for t in [4.28, 4.35, 4.42]]
                s03_after_steady = [probe_svg_object_at(page, t, "#accent-block-group", "#s03-slot-3") for t in [4.95, 5.10, 5.25]]
                after_entry_cls = classify_object_bounds(s03_after_entry, 960, 540)
                after_steady_cls = classify_object_bounds(s03_after_steady, 960, 540)
                if after_entry_cls != "intentional_entry_exit":
                    raise AssertionError(f"S03 after entry must still classify as intentional_entry_exit, got {after_entry_cls}")
                if after_steady_cls != "contained":
                    raise AssertionError(f"S03 after at ~5.1s must be contained in #s03-slot-3, got {after_steady_cls} mid={s03_after_steady[1]}")

                # Verify deterministic repeat seek at 5.0s
                seek_and_settle(page, 5.0)
                shot_a = page.screenshot(type="png")
                seek_and_settle(page, 1.5)
                seek_and_settle(page, 5.0)
                shot_b = page.screenshot(type="png")
                s03_repeat_diff = mean_png_diff(shot_a, shot_b)
                if s03_repeat_diff > 0.25:
                    raise AssertionError(f"S03 after repeat seek at 5.0s drifted: meanDiff={s03_repeat_diff:.4f}")

                s03_after_mp4 = None
                if export_videos and has_real_s03:
                    (EVIDENCE_DIR / "s03_after_5.0s.png").write_bytes(shot_a)
                    s03_after_mp4 = export_mp4_from_page(page, EVIDENCE_DIR / "s03_after.mp4")

                report["s03"] = {
                    "beforeEntryClass": before_entry_cls,
                    "beforeSteadyClass": before_steady_cls,
                    "beforeSteadyMid": s03_before_steady[1],
                    "afterEntryClass": after_entry_cls,
                    "afterSteadyClass": after_steady_cls,
                    "afterSteadyMid": s03_after_steady[1],
                    "repeatSeekMeanDiff": round(s03_repeat_diff, 4),
                    "beforeMp4": s03_before_mp4,
                    "afterMp4": s03_after_mp4,
                }

                # --- S04 BEFORE (Reproduce bar bottom drifting below X-axis) ---
                page.goto(f"{base_url}/s04_before.html", wait_until="load")
                page.wait_for_function("() => Boolean(window.__canvloomMotion)")
                # Measure baseline Y at settled time 3.8s
                settled_q1 = probe_svg_object_at(page, 3.8, "#bar-shape-q1")
                baseline_y_960 = settled_q1["rect"]["bottom"]
                mid_grow_q1_before = probe_svg_object_at(page, 1.80, "#bar-shape-q1")
                before_drift_px = abs(mid_grow_q1_before["rect"]["bottom"] - baseline_y_960)
                if before_drift_px < 40.0:
                    raise AssertionError(f"S04 before must reproduce baseline drift >40px, got {before_drift_px:.2f}px")

                s04_before_mp4 = None
                if export_videos and has_real_s04:
                    EVIDENCE_DIR.mkdir(parents=True, exist_ok=True)
                    page.evaluate("() => window.__canvloomMotion.seek(1.85)")
                    page.screenshot(path=str(EVIDENCE_DIR / "s04_before_1.85s.png"))
                    s04_before_mp4 = export_mp4_from_page(page, EVIDENCE_DIR / "s04_before.mp4")

                # --- S04 AFTER (P1-26: Verify Q5 CanvloomPrimitives.barChartGrow with strict sample count, height growth, final height, baseline lock, & 3 resolutions) ---
                viewport_results = {}
                axis_sel = "#x-axis, path.axis-main-line:nth-of-type(2)"
                bar_sels = [
                    "#bar-shape-q1 > rect:first-of-type",
                    "#bar-shape-q2 > rect:first-of-type",
                    "#bar-shape-q3 > rect:first-of-type",
                    "#bar-shape-q4 > rect:first-of-type",
                ]
                for vw, vh in [(960, 540), (1280, 720), (1920, 1080)]:
                    page.set_viewport_size({"width": vw, "height": vh})
                    page.goto(f"{base_url}/s04_after.html", wait_until="load")
                    page.wait_for_function("() => Boolean(window.__canvloomMotion)")
                    max_drift = 0.0
                    base_y_ref = 0.0
                    valid_samples = 0
                    # Forward playback + out-of-order seek sequence
                    for t in [1.75, 2.00, 2.30, 3.80, 1.85, 2.60, 1.85, 2.15]:
                        axis_pr = probe_svg_object_at(page, t, axis_sel)
                        axis_y = axis_pr["rect"]["top"] + axis_pr["rect"]["height"] * 0.5
                        base_y_ref = axis_y
                        for sel in bar_sels:
                            pr = probe_svg_object_at(page, t, sel)
                            if pr["rect"]["height"] > 2.0:
                                valid_samples += 1
                                drift = abs(pr["rect"]["bottom"] - axis_y)
                                if drift > max_drift:
                                    max_drift = drift
                    if valid_samples < 16:
                        raise AssertionError(f"P1-26: insufficient visible bar samples at {vw}x{vh}: got {valid_samples}, want >=16")
                    if max_drift > 2.0:
                        raise AssertionError(f"S04 after at {vw}x{vh} drifted {max_drift:.2f}px from X-axis baseline (max allowed 2.0px)")

                    # Verify actual height growth (early < mid < settled) for Q1 and expected final proportional heights (Q1 < Q2 < Q3 < Q4)
                    h_q1_early = probe_svg_object_at(page, 1.62, bar_sels[0])["rect"]["height"]
                    h_q1_mid = probe_svg_object_at(page, 1.80, bar_sels[0])["rect"]["height"]
                    h_q1_end = probe_svg_object_at(page, 3.80, bar_sels[0])["rect"]["height"]
                    if not (h_q1_early < h_q1_mid < h_q1_end):
                        raise AssertionError(f"P1-26: Q1 bar did not grow monotonically at {vw}x{vh}: early={h_q1_early:.2f}, mid={h_q1_mid:.2f}, end={h_q1_end:.2f}")
                    final_heights = [probe_svg_object_at(page, 3.80, s)["rect"]["height"] for s in bar_sels]
                    if not (final_heights[0] < final_heights[1] < final_heights[2] < final_heights[3]):
                        raise AssertionError(f"P1-26: final bar heights not strictly increasing at {vw}x{vh}: {final_heights}")
                    if final_heights[3] < vh * 0.40:
                        raise AssertionError(f"P1-26: tallest Q4 bar height too small at {vw}x{vh}: {final_heights[3]:.2f}px (expected >= {vh*0.40:.1f}px)")

                    viewport_results[f"{vw}x{vh}"] = {
                        "baselineY": round(base_y_ref, 2),
                        "maxBottomDriftPx": round(max_drift, 3),
                        "validSamples": valid_samples,
                        "q1GrowthHeightsPx": [round(h_q1_early, 2), round(h_q1_mid, 2), round(h_q1_end, 2)],
                        "finalBarHeightsPx": [round(h, 2) for h in final_heights],
                    }

                # Reset to 960x540 for repeat seek, runtime primitive evidence check, & MP4 export
                page.set_viewport_size({"width": 960, "height": 540})
                page.goto(f"{base_url}/s04_after.html", wait_until="load")
                page.wait_for_function("() => Boolean(window.__canvloomMotion)")
                seek_and_settle(page, 1.85)
                s4_a = page.screenshot(type="png")
                seek_and_settle(page, 3.50)
                seek_and_settle(page, 1.85)
                s4_b = page.screenshot(type="png")
                s04_repeat_diff = mean_png_diff(s4_a, s4_b)
                if s04_repeat_diff > 0.25:
                    raise AssertionError(f"S04 after repeat seek at 1.85s drifted: meanDiff={s04_repeat_diff:.4f}")

                prim_evidence = page.evaluate("() => window.CanvloomMotion.getPrimitivesEvidence()")
                bar_ev = next((e for e in prim_evidence.get("executed", []) if e.get("id") == "barChartGrow"), None)
                if not bar_ev or not bar_ev.get("animated") or bar_ev.get("degraded") or bar_ev.get("matchedCount", 0) < 4 or not bar_ev.get("baselineAnchored"):
                    raise AssertionError(f"P1-26: Runtime must record valid barChartGrow execution, got {bar_ev}")

                # P1-26: Verify HTML <div> bar compatibility with legacy barChartGrow(tl, sel, startAt, {duration, stagger}) signature
                legacy_html = """<!doctype html><html><head><meta charset="utf-8">
<script src="/motion/gsap.min.js"></script><script src="/motion/canvloom-runtime.js"></script><script src="/motion/canvloom-primitives.js"></script>
<style>html,body{margin:0;width:100%;height:100%;background:#111;} .wrap{position:absolute;left:100px;bottom:80px;display:flex;gap:20px;align-items:flex-end;height:200px;} .hbar{width:40px;background:#38bdf8;}</style></head>
<body><div class="wrap"><div class="hbar" style="height:100px"></div><div class="hbar" style="height:180px"></div></div><script>
const tl=gsap.timeline({paused:true});
window.CanvloomPrimitives.barChartGrow(tl, '.hbar', 0.2, { duration: 0.6, stagger: 0.1 });
CanvloomMotion.registerTimeline(tl, 2);
</script></body></html>"""
                (tmp_dir / "legacy_html_bar.html").write_text(legacy_html, encoding="utf-8")
                page.goto(f"{base_url}/legacy_html_bar.html", wait_until="load")
                page.wait_for_function("() => Boolean(window.__canvloomMotion)")
                h_early = probe_svg_object_at(page, 0.25, ".hbar:first-child")["rect"]["height"]
                h_end = probe_svg_object_at(page, 1.2, ".hbar:first-child")["rect"]["height"]
                if not (h_early < h_end and h_end >= 95.0):
                    raise AssertionError(f"P1-26: HTML legacy barChartGrow failed: early={h_early}, end={h_end}")
                report["htmlLegacyCompat"] = {"passed": True, "earlyHeightPx": round(h_early, 2), "endHeightPx": round(h_end, 2)}

                # Re-load s04_after.html before optional MP4 export
                if export_videos and has_real_s04:
                    page.goto(f"{base_url}/s04_after.html", wait_until="load")
                    page.wait_for_function("() => Boolean(window.__canvloomMotion)")
                s04_after_mp4 = None
                if export_videos and has_real_s04:
                    (EVIDENCE_DIR / "s04_after_1.85s.png").write_bytes(s4_a)
                    s04_after_mp4 = export_mp4_from_page(page, EVIDENCE_DIR / "s04_after.mp4")

                report["s04"] = {
                    "beforeBottomDriftPxAt1_80s": round(before_drift_px, 2),
                    "afterViewportResults": viewport_results,
                    "repeatSeekMeanDiff": round(s04_repeat_diff, 4),
                    "primitivesExecuted": prim_evidence.get("executed", []),
                    "beforeMp4": s04_before_mp4,
                    "afterMp4": s04_after_mp4,
                }

                browser.close()
        finally:
            srv.shutdown()

    if export_videos and (has_real_s03 or has_real_s04):
        EVIDENCE_DIR.mkdir(parents=True, exist_ok=True)
        (EVIDENCE_DIR / "m45a-defect-regression-report.json").write_text(
            json.dumps(report, ensure_ascii=False, indent=2), encoding="utf-8"
        )
    return report


if __name__ == "__main__":
    no_video = "--no-video" in sys.argv
    synthetic_only = "--synthetic-only" in sys.argv
    rep = run_regression(export_videos=not no_video, synthetic_only=synthetic_only)
    print(json.dumps({
        "verdict": rep["verdict"],
        "mode": rep["mode"],
        "syntheticRegressionStatus": rep["syntheticRegressionStatus"],
        "realFrozenArtifactStatus": rep["realFrozenArtifactStatus"],
        "realFrozenS03Used": rep["realFrozenS03Used"],
        "realFrozenS04Used": rep["realFrozenS04Used"],
        "s03BeforeSteady": rep["s03"]["beforeSteadyClass"],
        "s03AfterSteady": rep["s03"]["afterSteadyClass"],
        "s04BeforeDriftPx": rep["s04"]["beforeBottomDriftPxAt1_80s"],
        "s04AfterViewports": rep["s04"]["afterViewportResults"],
        "htmlLegacyCompat": rep["htmlLegacyCompat"],
    }, ensure_ascii=False, indent=2))

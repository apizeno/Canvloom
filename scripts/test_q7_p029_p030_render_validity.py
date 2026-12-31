#!/usr/bin/env python3
"""Canvloom Q7 P0-29 & P0-30 Zero-Paid Browser + Negative Validity Regression Suite.

Tests:
  P0-29 (Unified Logical Design Canvas vs Output Resolution):
    1. Fixed-pixel 1920x1080 landscape stage in 960x540 (540p) vs 1920x1080 (1080p):
       consistent normalized framing, scale=0.5 at 540p, scale=1.0 at 1080p.
    2. Fixed-pixel 1080x1920 portrait stage in 540x960.
    3. Fixed-pixel 1080x1080 square stage in 720x720.
    4. Responsive 100vw x 100vh stage in 960x540 -> responsive_native, scale=1.0 (ZERO double-scaling).
    5. Ambiguous incoherent overflow (3000x400 in 960x540) -> ambiguous_overflow, adapted=False, rejected.
    6. Three.js 1920x1080 logical stage in 960x540 container -> fit_container, zero overflow, valid WebGL2.
  P0-30 (M7 Validity Gate Negative Tests):
    7. Non-deterministic seek (wall-clock / counter drift) -> deterministicSeekStatus=FAIL.
    8. Abnormal whole-canvas clipping -> geometryStatus=FAIL.
    9. Missing/broken Three.js runtime when expect_three=True -> threeRuntimeStatus=FAIL.
   10. Wrong-duration / missing-frames MP4 -> ffprobe_and_keyframes validRender=False.
   11. Missing/contradictory call ledger -> conservatively charges full reserved cap (2 calls).
"""

from __future__ import annotations

import json
import os
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "scripts"))

from run_q7_m7_live_eval import (  # noqa: E402
    build_harness_dist,
    compute_conservative_text_calls,
    evaluate_runtime_validity,
    ffprobe_and_keyframes,
    start_server,
)


def make_fixed_stage_html(w: int, h: int, dur: int = 2) -> str:
    return f"""<!doctype html><html><head><meta charset="utf-8"><style>
html,body{{margin:0;padding:0;overflow:hidden;background:#0b1220;font-family:sans-serif}}
#stage{{position:relative;width:{w}px;height:{h}px;background:#0f172a;overflow:hidden}}
#hero{{position:absolute;left:{int(w*0.2)}px;top:{int(h*0.25)}px;width:{int(w*0.6)}px;height:{int(h*0.5)}px;background:#38bdf8;border-radius:24px}}
#title{{position:absolute;left:{int(w*0.1)}px;top:{int(h*0.08)}px;color:#f8fafc;font-size:{int(h*0.06)}px;font-weight:700}}
</style></head><body>
<div id="stage" data-cv-scene="s01">
  <div id="title" data-cv-obj="obj-title" data-cv-text="obj-title">LOGICAL {w}x{h}</div>
  <div id="hero" data-cv-obj="obj-hero"></div>
</div>
<script src="/motion/gsap.min.js"></script>
<script src="/motion/canvloom-runtime.js"></script>
<script>
const tl = gsap.timeline({{paused:true}});
tl.to('#hero', {{x: {int(w*0.08)}, duration: {dur}, ease: 'none'}}, 0);
window.CanvloomMotion.registerTimeline(tl, {dur});
</script></body></html>"""


def make_responsive_html(dur: int = 2) -> str:
    return f"""<!doctype html><html><head><meta charset="utf-8"><style>
html,body{{margin:0;width:100vw;height:100vh;overflow:hidden;background:#0b1220}}
#box{{position:absolute;left:15%;top:25%;width:30%;height:40%;background:#22c55e;border-radius:16px}}
</style></head><body>
<div data-cv-scene="s01"><div id="box" data-cv-obj="obj-box"></div></div>
<script src="/motion/gsap.min.js"></script>
<script src="/motion/canvloom-runtime.js"></script>
<script>
const tl = gsap.timeline({{paused:true}});
tl.to('#box', {{x: 180, duration: {dur}, ease: 'none'}}, 0);
window.CanvloomMotion.registerTimeline(tl, {dur});
</script></body></html>"""


def make_ambiguous_overflow_html() -> str:
    return """<!doctype html><html><head><meta charset="utf-8"><style>
html,body{margin:0;overflow:hidden;background:#111}
#wide{position:relative;width:3000px;height:400px;overflow:hidden;background:#ef4444}
#a{position:absolute;left:1800px;top:50px;width:400px;height:100px;background:#fff}
#b{position:absolute;left:2200px;top:200px;width:400px;height:100px;background:#ff0}
</style></head><body>
<div id="wide" data-cv-scene="s01">
  <div id="a" data-cv-obj="obj-a">A</div>
  <div id="b" data-cv-obj="obj-b">B</div>
</div>
<script src="/motion/gsap.min.js"></script>
<script src="/motion/canvloom-runtime.js"></script>
<script>
const tl = gsap.timeline({paused:true});
tl.to('#a', {x: 100, duration: 2}, 0);
window.CanvloomMotion.registerTimeline(tl, 2);
</script></body></html>"""


def make_nondeterministic_seek_html() -> str:
    return """<!doctype html><html><head><meta charset="utf-8"><style>
html,body{margin:0;width:100vw;height:100vh;overflow:hidden;background:#0b1220}
#box{position:absolute;left:100px;top:120px;width:260px;height:260px;background:#f59e0b}
</style></head><body>
<div data-cv-scene="s01"><div id="box" data-cv-obj="obj-box"></div></div>
<script src="/motion/gsap.min.js"></script>
<script src="/motion/canvloom-runtime.js"></script>
<script>
let seekCounter = 0;
const tl = gsap.timeline({paused:true});
tl.to('#box', {x: 200, duration: 2}, 0);
const bridge = window.CanvloomMotion.registerTimeline(tl, 2);
const origSeek = bridge.seek;
bridge.seek = function(t) {
  origSeek(t);
  seekCounter++;
  document.getElementById('box').style.background = (seekCounter % 2 === 0) ? '#ef4444' : '#38bdf8';
  document.getElementById('box').style.left = (100 + seekCounter * 90) + 'px';
};
</script></body></html>"""


def make_responsive_with_oversized_glow_and_mask_html() -> str:
    return """<!doctype html><html><head><meta charset="utf-8"><style>
html,body{margin:0;width:100vw;height:100vh;overflow:hidden;background:#0b1220}
.ambient-glow{position:fixed;left:-600px;top:-400px;width:2400px;height:1400px;pointer-events:none;background:radial-gradient(circle,rgba(56,189,248,0.22),transparent 70%)}
.transition-wipe{position:fixed;left:-200px;top:-200px;width:1800px;height:1200px;pointer-events:none;clip-path:inset(0 100% 0 0);background:#1e293b}
#hero{position:absolute;left:18%;top:28%;width:34%;height:36%;background:#38bdf8;border-radius:16px}
#label{position:absolute;left:18%;top:12%;color:#f8fafc;font-size:28px;font-weight:700}
</style></head><body>
<div class="ambient-glow" data-cv-role="background"></div>
<div class="transition-wipe" data-cv-role="mask"></div>
<div data-cv-scene="s01">
  <div id="label" data-cv-obj="obj-label">GLOW + MASK SAFE</div>
  <div id="hero" data-cv-obj="obj-hero"></div>
</div>
<script src="/motion/gsap.min.js"></script>
<script src="/motion/canvloom-runtime.js"></script>
<script>
const tl = gsap.timeline({paused:true});
tl.to('#hero', {x: 160, duration: 2, ease: 'none'}, 0);
window.CanvloomMotion.registerTimeline(tl, 2);
</script></body></html>"""


def make_author_scaled_fixed_stage_html() -> str:
    return """<!doctype html><html><head><meta charset="utf-8"><style>
html,body{margin:0;width:100vw;height:100vh;overflow:hidden;background:#090d16}
#stage{position:absolute;left:0;top:0;width:1920px;height:1080px;transform-origin:0 0;transform:scale(0.5);overflow:hidden;background:#0f172a}
#box{position:absolute;left:300px;top:300px;width:600px;height:400px;background:#a855f7;border-radius:20px}
</style></head><body>
<div id="stage" data-cv-scene="s01"><div id="box" data-cv-obj="obj-box"></div></div>
<script src="/motion/gsap.min.js"></script>
<script src="/motion/canvloom-runtime.js"></script>
<script>
const tl = gsap.timeline({paused:true});
tl.to('#box', {x: 320, duration: 2, ease: 'none'}, 0);
window.CanvloomMotion.registerTimeline(tl, 2);
</script></body></html>"""


def make_transient_entrance_clip_html() -> str:
    return """<!doctype html><html><head><meta charset="utf-8"><style>
html,body{margin:0;width:100vw;height:100vh;overflow:hidden;background:#0b1220}
#card{position:absolute;left:760px;top:160px;width:300px;height:160px;background:#22c55e;border-radius:12px}
#title{position:absolute;left:80px;top:60px;color:#fff;font-size:28px}
</style></head><body>
<div data-cv-scene="s01">
  <div id="title" data-cv-obj="obj-title">ENTRANCE SLIDE</div>
  <div id="card" data-cv-obj="obj-card"></div>
</div>
<script src="/motion/gsap.min.js"></script>
<script src="/motion/canvloom-runtime.js"></script>
<script>
const tl = gsap.timeline({paused:true});
tl.to('#card', {x: -420, duration: 1.0, ease: 'power2.out'}, 0);
tl.to('#card', {y: 40, duration: 1.0, ease: 'none'}, 1.0);
window.CanvloomMotion.registerTimeline(tl, 2);
</script></body></html>"""


def make_persistent_single_hero_clip_html() -> str:
    """Q8 P0-30 negative test: clean unclipped title + single primary hero persistently clipped."""
    return """<!doctype html><html><head><meta charset="utf-8"><style>
html,body{margin:0;width:100vw;height:100vh;overflow:hidden;background:#0b1220}
#title{position:absolute;left:64px;top:48px;color:#f8fafc;font-size:28px;font-weight:700}
#hero{position:absolute;left:760px;top:160px;width:360px;height:240px;background:#38bdf8;border-radius:18px}
</style></head><body>
<div data-cv-scene="s01">
  <div id="title" data-cv-obj="obj-title">SINGLE HERO PERSISTENTLY CLIPPED</div>
  <div id="hero" data-cv-obj="obj-hero" data-cv-role="hero"></div>
</div>
<script src="/motion/gsap.min.js"></script>
<script src="/motion/canvloom-runtime.js"></script>
<script>
const tl = gsap.timeline({paused:true});
tl.to('#hero', {y: 28, duration: 2, ease: 'none'}, 0);
window.CanvloomMotion.registerTimeline(tl, 2);
</script></body></html>"""


def make_transient_single_hero_entrance_html() -> str:
    """Q8-P1-02 positive test: standalone hero is genuinely right-clipped at t=0.4s (20%) then fully visible at 1.0s & 1.6s."""
    return """<!doctype html><html><head><meta charset="utf-8"><style>
html,body{margin:0;width:100vw;height:100vh;overflow:hidden;background:#0b1220}
#hero{position:absolute;left:920px;top:150px;width:300px;height:220px;background:#38bdf8;border-radius:18px}
</style></head><body>
<div data-cv-scene="s01">
  <div id="hero" data-cv-obj="obj-hero" data-cv-role="hero"></div>
</div>
<script src="/motion/gsap.min.js"></script>
<script src="/motion/canvloom-runtime.js"></script>
<script>
const tl = gsap.timeline({paused:true});
tl.to('#hero', {x: -520, duration: 0.9, ease: 'power2.in'}, 0);
tl.to('#hero', {y: 24, duration: 1.1, ease: 'none'}, 0.9);
window.CanvloomMotion.registerTimeline(tl, 2);
</script></body></html>"""


def make_three_logical_1080p_html() -> str:
    return """<!doctype html><html><head><meta charset="utf-8"><style>
html,body{margin:0;width:100vw;height:100vh;overflow:hidden;background:#090d16}
#mount{position:absolute;inset:0;width:100%;height:100%}
</style></head><body>
<div id="mount" data-cv-scene="s01"></div>
<span data-cv-obj="part-cube" data-cv-three-part="part-cube"></span>
<script src="/motion/gsap.min.js"></script>
<script src="/motion/canvloom-runtime.js"></script>
<script src="/motion/vendor/three/three.min.js"></script>
<script src="/motion/canvloom-three-bridge.js"></script>
<script>
const stage = window.CanvloomThree.createStage('#mount', { width: 1920, height: 1080, backgroundColor: '#090d16' });
const mesh = new THREE.Mesh(
  new THREE.BoxGeometry(1.8, 1.8, 1.8),
  new THREE.MeshStandardMaterial({ color: 0x38bdf8, metalness: 0.4, roughness: 0.3 })
);
stage.scene.add(mesh);
const light = new THREE.DirectionalLight(0xffffff, 2.2);
light.position.set(3, 4, 5);
stage.scene.add(light);
stage.scene.add(new THREE.AmbientLight(0xffffff, 0.7));
stage.registerPart('part-cube', mesh, { explodeOffset: [1.2, 0.5, 0], lifecycle: [0, 2] });
const tl = gsap.timeline({paused:true});
tl.to({}, { duration: 2 }, 0);
stage.bindToTimeline(tl, 2, function(t, api) {
  api.setPartExplode('part-cube', t / 2.0);
  mesh.rotation.y = t * 1.4;
});
</script></body></html>"""


def main() -> int:
    # 11. Unit test: conservative call-ledger accounting (P0-30, including malformed/bool/str/negative).
    for bad_rep in [
        {"textCalls": 0},
        {"textCalls": -3},
        {"textCalls": "two"},
        {"textCalls": True},
        {"textCalls": None},
        {"textCalls": 1, "stageReports": [{}, {}]},
        {"textCalls": 2, "stageReports": "malformed"},
        None,
    ]:
        c_val, fb_val = compute_conservative_text_calls(502, bad_rep, reserved_per_sample=2)
        assert c_val == 2 and fb_val is True, f"expected conservative 2 for {bad_rep}, got {c_val}/{fb_val}"
    c_badreq, fb_badreq = compute_conservative_text_calls(400, {"textCalls": 0, "stageReports": []}, reserved_per_sample=2)
    assert c_badreq == 0 and fb_badreq is False, f"expected 0 on clean 400 validation reject, got {c_badreq}/{fb_badreq}"

    # 12. Unit test: missing geometry evidence -> NOT_EVALUATED and passed=False (NEVER passes!).
    val_missing_geom = evaluate_runtime_validity({"frames": [], "viewportState": None, "probesByTime": []}, 960, 540)
    assert not val_missing_geom["passed"] and val_missing_geom["geometryStatus"] == "NOT_EVALUATED", f"missing geom MUST be NOT_EVALUATED: {val_missing_geom}"

    tmp_work = Path(tempfile.mkdtemp(prefix="canvloom-p029-p030-"))
    server_proc = None
    server_log = None
    try:
        # 10. Negative test: 1s MP4 checked against expected 8s fails ffprobe_and_keyframes.
        short_mp4 = tmp_work / "short_1s.mp4"
        subprocess.run(
            ["ffmpeg", "-v", "error", "-y", "-f", "lavfi", "-i", "testsrc=size=960x540:rate=24:duration=1", "-c:v", "libx264", "-pix_fmt", "yuv420p", str(short_mp4)],
            check=True,
        )
        mp4_bad = ffprobe_and_keyframes(short_mp4, tmp_work / "short_kf", duration_sec=8.0, expected_w=960, expected_h=540, expected_fps=24)
        assert not mp4_bad["validRender"], f"expected short 1s MP4 to fail 8s gate, got {mp4_bad}"
        assert any("unexpected_duration" in v for v in mp4_bad["mp4Violations"]), f"missing duration violation: {mp4_bad}"
        assert any("missing_frames" in v for v in mp4_bad["mp4Violations"]), f"missing frames violation: {mp4_bad}"

        bin_path = tmp_work / ("canvloom-server.exe" if os.name == "nt" else "canvloom-server")
        subprocess.run(["go", "build", "-o", str(bin_path), "./cmd/server"], cwd=ROOT, check=True)
        harness_dist = build_harness_dist(tmp_work / "harness-dist")
        data_dir = tmp_work / "data"
        data_dir.mkdir(parents=True, exist_ok=True)
        server_proc, server_log, base_url = start_server(bin_path, data_dir, harness_dist, tmp_work / "server.log", live_mode=False)

        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True, args=["--use-gl=angle", "--use-angle=swiftshader", "--enable-unsafe-swiftshader"])
            page = browser.new_context(viewport={"width": 1920, "height": 1080}).new_page()
            page.goto(f"{base_url}/?__q7_harness=1", wait_until="networkidle")

            def run_verify(html: str, w: int, h: int, dur: int = 2, resize_seq=None) -> dict:
                return page.evaluate(
                    """async (a) => await window.__Q7_PROD_HARNESS__.verifyRuntimeAndSeek({
                        html: a.html, assetManifest: [], durationSec: a.dur, width: a.w, height: a.h, resizeSequence: a.resizeSeq
                    })""",
                    {"html": html, "w": w, "h": h, "dur": dur, "resizeSeq": resize_seq},
                )

            # 1. Fixed 1920x1080 landscape in 960x540 vs 1920x1080
            html_1080 = make_fixed_stage_html(1920, 1080, 2)
            rt_540 = run_verify(html_1080, 960, 540, 2)
            val_540 = evaluate_runtime_validity(rt_540, 960, 540)
            assert val_540["passed"], f"540p fixed stage failed: {val_540}"
            assert rt_540["viewportState"]["mode"] == "fixed_design_scaled", f"expected fixed_design_scaled: {rt_540['viewportState']}"
            assert abs(rt_540["viewportState"]["scaleX"] - 0.5) < 0.01, f"expected scaleX=0.5: {rt_540['viewportState']}"

            rt_1080 = run_verify(html_1080, 1920, 1080, 2)
            val_1080 = evaluate_runtime_validity(rt_1080, 1920, 1080)
            assert val_1080["passed"], f"1080p fixed stage failed: {val_1080}"
            assert rt_1080["viewportState"]["mode"] == "responsive_native", f"expected responsive_native at 1080p: {rt_1080['viewportState']}"
            hero_540 = [o for o in rt_540["probeAtMid"]["objects"] if o["objectId"] == "obj-hero"][0]["bbox"]
            hero_1080 = [o for o in rt_1080["probeAtMid"]["objects"] if o["objectId"] == "obj-hero"][0]["bbox"]
            for k in ("x", "y", "width", "height"):
                assert abs(hero_540[k] - hero_1080[k]) <= 0.02, f"540p vs 1080p framing mismatch on {k}: {hero_540} vs {hero_1080}"

            # 2. Portrait 1080x1920 in 540x960
            rt_port = run_verify(make_fixed_stage_html(1080, 1920, 2), 540, 960, 2)
            val_port = evaluate_runtime_validity(rt_port, 540, 960)
            assert val_port["passed"] and rt_port["viewportState"]["mode"] == "fixed_design_scaled", f"portrait failed: {val_port}"

            # 3. Square 1080x1080 in 720x720
            rt_sq = run_verify(make_fixed_stage_html(1080, 1080, 2), 720, 720, 2)
            val_sq = evaluate_runtime_validity(rt_sq, 720, 720)
            assert val_sq["passed"] and rt_sq["viewportState"]["mode"] == "fixed_design_scaled", f"square failed: {val_sq}"

            # 4. Responsive work MUST NOT double-scale
            rt_resp = run_verify(make_responsive_html(2), 960, 540, 2)
            val_resp = evaluate_runtime_validity(rt_resp, 960, 540)
            assert val_resp["passed"], f"responsive failed: {val_resp}"
            assert rt_resp["viewportState"]["mode"] == "responsive_native" and rt_resp["viewportState"]["adapted"] is False and rt_resp["viewportState"]["scaleX"] == 1, f"responsive double-scaled: {rt_resp['viewportState']}"

            # 5 & 8. Ambiguous overflow & abnormal clipping MUST FAIL
            rt_ovf = run_verify(make_ambiguous_overflow_html(), 960, 540, 2)
            val_ovf = evaluate_runtime_validity(rt_ovf, 960, 540)
            assert not val_ovf["passed"], f"ambiguous overflow MUST fail: {val_ovf}"
            assert val_ovf["geometryStatus"] == "FAIL", f"expected geometryStatus=FAIL: {val_ovf}"
            assert rt_ovf["viewportState"]["mode"] == "ambiguous_overflow", f"expected ambiguous_overflow: {rt_ovf['viewportState']}"

            # 7. Non-deterministic seek MUST FAIL
            rt_nd = run_verify(make_nondeterministic_seek_html(), 960, 540, 2)
            val_nd = evaluate_runtime_validity(rt_nd, 960, 540)
            assert not val_nd["passed"] and val_nd["deterministicSeekStatus"] == "FAIL", f"non-deterministic seek MUST fail: {val_nd}"

            # 6. Three.js 1920x1080 logical stage in 960x540 container -> fit_container & PASS
            rt_3d = run_verify(make_three_logical_1080p_html(), 960, 540, 2)
            val_3d = evaluate_runtime_validity(rt_3d, 960, 540, expect_three=True)
            assert val_3d["passed"] and val_3d["threeRuntimeStatus"] == "PASS", f"Three.js 1920x1080 in 540p failed: {val_3d}"

            # 9. Broken/missing 3D runtime when expect_three=True MUST FAIL
            val_3d_missing = evaluate_runtime_validity(rt_resp, 960, 540, expect_three=True)
            assert not val_3d_missing["passed"] and val_3d_missing["threeRuntimeStatus"] == "FAIL", f"missing 3D MUST fail: {val_3d_missing}"

            # 13. Responsive stage with oversized decorative glow & transition mask -> MUST NOT scale body
            rt_glow = run_verify(make_responsive_with_oversized_glow_and_mask_html(), 960, 540, 2)
            val_glow = evaluate_runtime_validity(rt_glow, 960, 540)
            assert val_glow["passed"], f"oversized glow+mask responsive stage failed: {val_glow}"
            assert rt_glow["viewportState"]["mode"] == "responsive_native" and rt_glow["viewportState"]["adapted"] is False and rt_glow["viewportState"]["scaleX"] == 1, f"glow/mask falsely triggered body scaling: {rt_glow['viewportState']}"

            # 14. Author-scaled fixed design stage -> MUST NOT double-scale
            rt_auth = run_verify(make_author_scaled_fixed_stage_html(), 960, 540, 2)
            val_auth = evaluate_runtime_validity(rt_auth, 960, 540)
            assert val_auth["passed"], f"author-scaled stage failed: {val_auth}"
            assert rt_auth["viewportState"]["adapted"] is False and rt_auth["viewportState"]["scaleX"] == 1, f"author-scaled stage double-scaled: {rt_auth['viewportState']}"

            # 15. Same-instance resize (960x540 -> 1920x1080 -> 960x540) + out-of-order seek -> full html/body restore
            rt_resize = run_verify(html_1080, 960, 540, 2, resize_seq=[{"width": 1920, "height": 1080}, {"width": 960, "height": 540}])
            rs = rt_resize.get("resizeStates") or []
            assert len(rs) == 2, f"expected 2 resize states, got {rs}"
            assert rs[0]["viewportState"]["mode"] == "responsive_native" and rs[0]["viewportState"]["scaleX"] == 1, f"resize to 1080p did not restore cleanly: {rs[0]}"
            assert rs[1]["viewportState"]["mode"] == "fixed_design_scaled" and abs(rs[1]["viewportState"]["scaleX"] - 0.5) < 0.01, f"resize back to 540p failed: {rs[1]}"

            # 16. Transient single-timestamp entrance slide clip -> MUST PASS (distinguished from persistent clipping)
            rt_trans = run_verify(make_transient_entrance_clip_html(), 960, 540, 2)
            val_trans = evaluate_runtime_validity(rt_trans, 960, 540)
            assert val_trans["passed"] and val_trans["geometryStatus"] == "PASS", f"transient entrance clip falsely failed: {val_trans}"

            # 17. Q8 P0-30 negative test: single primary hero persistently clipped across timestamps MUST FAIL
            rt_hero_clip = run_verify(make_persistent_single_hero_clip_html(), 960, 540, 2)
            val_hero_clip = evaluate_runtime_validity(rt_hero_clip, 960, 540)
            clip_probes = rt_hero_clip.get("probesByTime") or []
            assert len(clip_probes) >= 3, f"expected >=3 probe timestamps, got {len(clip_probes)}"
            hero_clip_hits = sum(
                1 for item in clip_probes
                for o in ((item.get("probe") or {}).get("objects") or [])
                if o.get("objectId") == "obj-hero" and o.get("clipped") and "right" in (o.get("clippedEdges") or [])
            )
            assert hero_clip_hits >= 2, f"expected >=2 clipped timestamps for persistent hero clip, got {hero_clip_hits}"
            assert not val_hero_clip["passed"] and val_hero_clip["geometryStatus"] == "FAIL", f"single hero persistent clip MUST fail: {val_hero_clip}"
            assert "obj-hero" in (val_hero_clip["geometryEvidence"].get("persistentPrimaryClippedObjects") or []), f"expected obj-hero in persistentPrimaryClippedObjects: {val_hero_clip}"

            # 18. Q8-P1-02 positive test: standalone hero MUST be genuinely right-clipped at first probe (t=0.4s)
            # and unclipped at the later two probes (t=1.0s, t=1.6s), proving real single-timestamp exemption.
            rt_hero_enter = run_verify(make_transient_single_hero_entrance_html(), 960, 540, 2)
            val_hero_enter = evaluate_runtime_validity(rt_hero_enter, 960, 540)
            enter_probes = rt_hero_enter.get("probesByTime") or []
            assert len(enter_probes) == 3, f"expected 3 probe timestamps, got {len(enter_probes)}"
            hero_by_ts = [
                next((o for o in ((item.get("probe") or {}).get("objects") or []) if o.get("objectId") == "obj-hero"), None)
                for item in enter_probes
            ]
            assert all(h is not None for h in hero_by_ts), f"missing obj-hero in probes: {enter_probes}"
            assert hero_by_ts[0].get("clipped") is True and "right" in (hero_by_ts[0].get("clippedEdges") or []), (
                f"t=0.4s probe MUST genuinely clip on right edge: {hero_by_ts[0]}"
            )
            assert hero_by_ts[1].get("clipped") is False and not (hero_by_ts[1].get("clippedEdges") or []), (
                f"t=1.0s probe MUST be fully visible: {hero_by_ts[1]}"
            )
            assert hero_by_ts[2].get("clipped") is False and not (hero_by_ts[2].get("clippedEdges") or []), (
                f"t=1.6s probe MUST be fully visible: {hero_by_ts[2]}"
            )
            ge_enter = val_hero_enter["geometryEvidence"]
            assert ge_enter.get("transientClippedObjects") == ["obj-hero"], f"expected transientClippedObjects=['obj-hero'], got {ge_enter}"
            assert ge_enter.get("persistentClippedObjects") == [], f"expected no persistentClippedObjects, got {ge_enter}"
            assert ge_enter.get("persistentPrimaryClippedObjects") == [], f"expected no persistentPrimaryClippedObjects, got {ge_enter}"
            assert val_hero_enter["passed"] and val_hero_enter["geometryStatus"] == "PASS", f"standalone hero transient entrance falsely failed: {val_hero_enter}"

            browser.close()

        print(json.dumps({
            "p029_540p_vs_1080p_framing": "PASS",
            "p029_portrait_and_square": "PASS",
            "p029_responsive_no_double_scale": "PASS",
            "p029_oversized_glow_and_mask_safe": "PASS",
            "p029_author_scaled_stage_safe": "PASS",
            "p029_same_instance_resize_restore": "PASS",
            "p029_threejs_1080p_fit_540p": "PASS",
            "p030_ambiguous_overflow_rejected": "PASS",
            "p030_transient_entrance_clip_allowed": "PASS",
            "p030_single_hero_persistent_clip_rejected": "PASS",
            "p030_single_hero_transient_entrance_allowed": "PASS",
            "p030_missing_geometry_not_evaluated": "PASS",
            "p030_nondeterministic_seek_rejected": "PASS",
            "p030_missing_3d_rejected": "PASS",
            "p030_short_mp4_rejected": "PASS",
            "p030_conservative_malformed_ledger": "PASS",
        }, indent=2))
        return 0
    finally:
        if server_proc:
            server_proc.terminate()
            try:
                server_proc.wait(timeout=5)
            except Exception:
                server_proc.kill()
        if server_log:
            server_log.close()
        shutil.rmtree(tmp_work, ignore_errors=True)


if __name__ == "__main__":
    raise SystemExit(main())

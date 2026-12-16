#!/usr/bin/env python3
"""
Q5 M3 Targeted Single-Pass Revision Builder for C01 v1.1 & C06 v1.1.
- Never overwrites v1.0 approved/reviewed artifacts in frontend/public/motion/references/
- Saves independent v1.1 HTML, 960x540 24fps preview.mp4, 4 keyframes, and SHA-256 manifest
  under data/motion-quality/q5-m3-c01-c06-revisions/
- Generates a standalone Before/After side-by-side Review Workbench for maintainer confirmation.
"""
from __future__ import annotations

import base64
import hashlib
import json
import shutil
import subprocess
import tempfile
from pathlib import Path
from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent
MOTION_DIR = ROOT / "frontend" / "public" / "motion"
REFS_DIR = MOTION_DIR / "references"
OUT_DIR = ROOT / "data" / "motion-quality" / "q5-m3-c01-c06-revisions"

GSAP_JS = (MOTION_DIR / "gsap.min.js").read_text(encoding="utf-8")
RUNTIME_JS = (MOTION_DIR / "canvloom-runtime.js").read_text(encoding="utf-8")
PRIMITIVES_JS = (MOTION_DIR / "canvloom-primitives.js").read_text(encoding="utf-8")


def sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(65536), b""):
            h.update(chunk)
    return h.hexdigest()


# C01 v1.1: Preserve exact geometry, timing, and callout layout of v1.0; upgrade product material & color harmony
def make_c01_v11_html() -> str:
    v1_html = (REFS_DIR / "ref-b01-optical-cutaway" / "implementation" / "index.html").read_text(encoding="utf-8")
    replacements = [
        ("<title>C01 · 精密光学模组等距拆解</title>", "<title>C01 v1.1 · 精密光学模组等距拆解（材质与配色优化版）</title>"),
        ("background: #F4F2EB; color: #182A34;", "background: #F5F4F0; color: #1B2833;"),
        ('<rect width="960" height="540" fill="#F4F2EB"/>', '<rect width="960" height="540" fill="#F5F4F0"/>'),
        # Upgraded brushed titanium-slate housing gradient
        ('<stop offset="0%" stop-color="#2A414E"/>\n        <stop offset="100%" stop-color="#182A34"/>',
         '<stop offset="0%" stop-color="#4A5D6B"/>\n        <stop offset="52%" stop-color="#2E3D49"/>\n        <stop offset="100%" stop-color="#1E2B35"/>'),
        # Upgraded sapphire-teal coated optical glass
        ('<stop offset="0%" stop-color="#7EE8DF" stop-opacity="0.88"/>\n        <stop offset="50%" stop-color="#006B65" stop-opacity="0.72"/>\n        <stop offset="100%" stop-color="#0D3B44" stop-opacity="0.9"/>',
         '<stop offset="0%" stop-color="#A8F0F2" stop-opacity="0.92"/>\n        <stop offset="48%" stop-color="#148F99" stop-opacity="0.78"/>\n        <stop offset="100%" stop-color="#0E4A5C" stop-opacity="0.92"/>'),
        # Upgraded champagne brushed brass-gold cell (replacing muddy dark brown-orange)
        ('<stop offset="0%" stop-color="#C86D41"/>\n        <stop offset="50%" stop-color="#A34A21"/>\n        <stop offset="100%" stop-color="#7B3314"/>',
         '<stop offset="0%" stop-color="#E2C28B"/>\n        <stop offset="50%" stop-color="#C59B5F"/>\n        <stop offset="100%" stop-color="#9A723D"/>'),
        ('stroke="#6B2B10"', 'stroke="#7D5A2D"'),
        ('fill="#8C3D1A"', 'fill="#AE8449"'),
        ('fill="#6F2F13" stroke="#59220C"', 'fill="#8F6935" stroke="#705025"'),
        ('fill="#E8B67D"', 'fill="#F6E2BA"'),
        ('fill="#F2C894"', 'fill="#FFF2D6"'),
        # Upgraded deep obsidian-teal PCB
        ('<stop offset="0%" stop-color="#1E4D4A"/>\n        <stop offset="100%" stop-color="#102C2E"/>',
         '<stop offset="0%" stop-color="#204A56"/>\n        <stop offset="100%" stop-color="#122B34"/>'),
        ('fill="#1E3440"', 'fill="#364856"'),
        ('fill="#13232C"', 'fill="#24333F"'),
        ("dotColor: '#A34A21'", "dotColor: '#B8894A'"),
        ("CANVLOOM REFERENCE · C01", "CANVLOOM REFERENCE · C01 v1.1"),
    ]
    out = v1_html
    for old, new in replacements:
        assert old in out, f"C01 v1.1 patch target missing: {old[:50]}"
        out = out.replace(old, new)
    return out


# C06 v1.1: Cohesive 2.5D layered paper-craft architectural diorama with unified golden-hour lighting,
# integrated terraced pavilion & bridge over reflective water, drifting mist layers, and harmonious palette.
C06_V11_HTML = """<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8" />
<meta name="viewport" content="width=960, initial-scale=1.0" />
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src data:;" />
<title>C06 v1.1 · 多层立体纸艺微缩建筑场景（空间融合精修版）</title>
<style>
  * { box-sizing: border-box; margin: 0; padding: 0; }
  html, body {
    width: 960px; height: 540px; overflow: hidden;
    background: #FBF2E3; color: #1C343F;
    font-family: system-ui, -apple-system, 'PingFang SC', 'Microsoft YaHei', 'Segoe UI', sans-serif;
  }
  #cam { width: 960px; height: 540px; position: relative; overflow: hidden; }
  .sky-title {
    position: absolute; top: 40px; left: 64px; z-index: 6; pointer-events: none;
  }
  .sky-kicker { font-size: 11px; font-weight: 700; letter-spacing: 0.18em; color: #A66A43; margin-bottom: 6px; }
  .sky-h1 { font-size: 32px; font-weight: 700; color: #1C343F; letter-spacing: 0.04em; }
  .sky-sub { font-size: 13px; color: #4A6670; margin-top: 6px; }
</style>
<script src="/motion/gsap.min.js"></script>
<script src="/motion/canvloom-runtime.js"></script>
<script src="/motion/canvloom-primitives.js"></script>
</head>
<body>
<div id="cam">
  <div class="sky-title">
    <div id="kicker" class="sky-kicker">2.5D PAPER-CRAFT DIORAMA · V1.1</div>
    <h1 id="title" class="sky-h1">山岚亭影 · 纸艺微缩</h1>
    <div id="sub" class="sky-sub">统一暖阳侧光 · 阶梯山岚与水榭倒影空间融合</div>
  </div>

  <svg id="diorama-svg" viewBox="0 0 960 540" width="960" height="540" style="position:absolute;inset:0;">
    <defs>
      <linearGradient id="sky-warm" x1="0" y1="0" x2="1" y2="1">
        <stop offset="0%" stop-color="#FCF5E8"/>
        <stop offset="55%" stop-color="#F6E5CC"/>
        <stop offset="100%" stop-color="#EBD1B1"/>
      </linearGradient>
      <radialGradient id="sun-glow" cx="50%" cy="50%" r="50%">
        <stop offset="0%" stop-color="#F2A96B" stop-opacity="0.95"/>
        <stop offset="65%" stop-color="#E9985A" stop-opacity="0.72"/>
        <stop offset="100%" stop-color="#E9985A" stop-opacity="0"/>
      </radialGradient>
      <linearGradient id="far-hill" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" stop-color="#CED9D2"/>
        <stop offset="100%" stop-color="#B1C2BC"/>
      </linearGradient>
      <linearGradient id="mid-hill" x1="0" y1="0" x2="1" y2="1">
        <stop offset="0%" stop-color="#9BB5AF"/>
        <stop offset="100%" stop-color="#769693"/>
      </linearGradient>
      <linearGradient id="terrace-hill" x1="0" y1="0" x2="1" y2="1">
        <stop offset="0%" stop-color="#4A707C"/>
        <stop offset="100%" stop-color="#2E4E5A"/>
      </linearGradient>
      <linearGradient id="water-grad" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" stop-color="#D9C8B2" stop-opacity="0.65"/>
        <stop offset="100%" stop-color="#2B4B57" stop-opacity="0.92"/>
      </linearGradient>
      <!-- Unified directional paper shadow (warm light from upper-right -> shadow bottom-left) -->
      <filter id="paper-cut" x="-8%" y="-12%" width="116%" height="130%">
        <feDropShadow dx="-4" dy="-5" stdDeviation="6" flood-color="#1C343F" flood-opacity="0.2"/>
      </filter>
      <filter id="soft-mist" x="-10%" y="-20%" width="120%" height="140%">
        <feGaussianBlur stdDeviation="5"/>
      </filter>
    </defs>

    <!-- Plane 0: Warm Golden-Hour Sky & Glowing Sun -->
    <rect width="960" height="540" fill="url(#sky-warm)"/>
    <g id="sun-group">
      <circle cx="744" cy="126" r="88" fill="url(#sun-glow)"/>
      <circle cx="744" cy="126" r="38" fill="#F2AE72"/>
    </g>

    <!-- Plane 1: Far Misty Mountain Range -->
    <g id="plane-far" filter="url(#paper-cut)">
      <path d="M -50 540 L -50 286 Q 90 218 228 258 Q 375 182 542 246 Q 690 192 848 242 Q 930 220 1010 264 L 1010 540 Z" fill="url(#far-hill)"/>
      <!-- Rim light edge from upper right -->
      <path d="M -50 286 Q 90 218 228 258 Q 375 182 542 246 Q 690 192 848 242 Q 930 220 1010 264" fill="none" stroke="#FBF5EB" stroke-opacity="0.7" stroke-width="2"/>
    </g>

    <!-- Paper Mist Layer A -->
    <g id="mist-1" filter="url(#soft-mist)" opacity="0.58">
      <path d="M -60 326 Q 180 288 410 314 Q 650 284 1020 318 L 1020 364 L -60 364 Z" fill="#FBF2E3"/>
    </g>

    <!-- Plane 2: Midground Layered Sage Ridges -->
    <g id="plane-mid" filter="url(#paper-cut)">
      <path d="M -50 540 L -50 338 Q 140 274 330 324 Q 520 268 724 316 Q 875 288 1010 330 L 1010 540 Z" fill="url(#mid-hill)"/>
      <path d="M -50 338 Q 140 274 330 324 Q 520 268 724 316 Q 875 288 1010 330" fill="none" stroke="#EAE1CE" stroke-opacity="0.55" stroke-width="1.8"/>
    </g>

    <!-- Plane 3: Hero Terraced Peninsula, Integrated Pavilion, Arched Bridge & Reflective Water -->
    <g id="plane-hero" filter="url(#paper-cut)">
      <!-- Serene reflective water basin -->
      <rect x="-40" y="388" width="1040" height="152" fill="url(#water-grad)"/>
      <!-- Warm lantern reflection on water -->
      <ellipse cx="628" cy="422" rx="34" ry="7" fill="#F7CE8B" fill-opacity="0.45"/>
      <ellipse cx="628" cy="438" rx="22" ry="4" fill="#F7CE8B" fill-opacity="0.28"/>

      <!-- Left & Right stone bank terraces -->
      <path d="M -50 540 L -50 374 Q 115 352 254 388 L 254 440 L -50 440 Z" fill="url(#terrace-hill)"/>
      <path d="M 412 390 Q 540 356 690 360 Q 845 358 1010 384 L 1010 460 L 412 460 Z" fill="url(#terrace-hill)"/>
      <!-- Terraced stone retaining wall under pavilion -->
      <path d="M 526 364 L 732 364 L 748 394 L 510 394 Z" fill="#2A4854" stroke="#E8D8BE" stroke-opacity="0.32" stroke-width="1.2"/>

      <!-- Integrated Arched Stone Bridge connecting left & right banks cleanly -->
      <g id="bridge">
        <path d="M 226 392 Q 332 332 438 392 L 438 412 Q 332 362 226 412 Z" fill="#355865" stroke="#EBDAC2" stroke-opacity="0.45" stroke-width="1.4"/>
        <path d="M 234 384 Q 332 326 430 384" fill="none" stroke="#EBDAC2" stroke-opacity="0.6" stroke-width="2" stroke-dasharray="10 6"/>
      </g>

      <!-- Architectural Double-Eave Pavilion seated firmly on stone terrace -->
      <g id="pavilion-focus" transform="translate(556, 246)">
        <!-- Finial spire -->
        <line x1="72" y1="6" x2="72" y2="26" stroke="#D9A066" stroke-width="2.5" stroke-linecap="round"/>
        <circle cx="72" cy="8" r="3.5" fill="#F6CE8A"/>
        <!-- Upper curved tiled roof with sunlit right edge -->
        <path d="M 18 44 Q 72 16 126 44 L 112 52 L 32 52 Z" fill="#223C47"/>
        <path d="M 72 22 Q 100 32 126 44" fill="none" stroke="#EBC89A" stroke-opacity="0.6" stroke-width="1.8"/>
        <!-- Clerestory frieze -->
        <rect x="44" y="52" width="56" height="14" fill="#385B68"/>
        <!-- Lower sweeping eaves -->
        <path d="M 2 76 Q 72 52 142 76 L 128 84 L 16 84 Z" fill="#1C343F"/>
        <path d="M 72 58 Q 108 66 142 76" fill="none" stroke="#EBC89A" stroke-opacity="0.55" stroke-width="1.8"/>
        <!-- Wooden colonnade pillars anchored to stone terrace y=118 -->
        <rect x="30" y="84" width="7" height="36" fill="#172B35"/>
        <rect x="56" y="84" width="6" height="36" fill="#233D48"/>
        <rect x="82" y="84" width="6" height="36" fill="#233D48"/>
        <rect x="107" y="84" width="7" height="36" fill="#172B35"/>
        <!-- Warm glowing interior screen + hanging lantern -->
        <rect x="62" y="90" width="20" height="26" rx="2" fill="#F5CA82" fill-opacity="0.72"/>
        <circle cx="72" cy="97" r="6" fill="#FFF3D1"/>
        <!-- Terrace railing -->
        <line x1="16" y1="114" x2="128" y2="114" stroke="#C59C6D" stroke-width="2"/>
      </g>
    </g>

    <!-- Plane 4: Foreground Framing Ridge & Sculpted Layered Paper Pines -->
    <g id="plane-fg" filter="url(#paper-cut)">
      <path d="M -50 540 L -50 434 Q 125 412 276 462 Q 485 496 710 458 Q 860 426 1010 448 L 1010 540 Z" fill="#1C343F"/>
      <!-- Left foreground layered pine cluster -->
      <g transform="translate(82, 336)">
        <rect x="26" y="76" width="8" height="44" fill="#14262F"/>
        <polygon points="30,0 4,46 56,46" fill="#1C343F"/>
        <polygon points="30,26 -4,76 64,76" fill="#182E38"/>
        <polygon points="30,52 -12,102 72,102" fill="#14262F"/>
      </g>
      <!-- Right foreground layered pine cluster -->
      <g transform="translate(836, 356)">
        <rect x="24" y="64" width="7" height="40" fill="#14262F"/>
        <polygon points="28,0 4,42 52,42" fill="#1C343F"/>
        <polygon points="28,24 -4,68 60,68" fill="#182E38"/>
      </g>
    </g>
  </svg>
</div>

<script>
  var tl = gsap.timeline({ paused: true });

  // 1. Cohesive paper planes unfold with golden-hour sun rise (0 - 2.0s)
  tl.fromTo('#sun-group', { y: 36, opacity: 0 }, { y: 0, opacity: 1, duration: 1.2, ease: 'power3.out' }, 0.08);
  tl.fromTo('#plane-far', { y: 90, opacity: 0 }, { y: 0, opacity: 1, duration: 0.95, ease: 'power3.out' }, 0.14);
  tl.fromTo('#mist-1', { x: -30, opacity: 0 }, { x: 24, opacity: 0.58, duration: 1.4, ease: 'sine.out' }, 0.35);
  tl.fromTo('#plane-mid', { y: 110, opacity: 0 }, { y: 0, opacity: 1, duration: 1.0, ease: 'power3.out' }, 0.32);
  tl.fromTo('#plane-hero', { y: 130, opacity: 0 }, { y: 0, opacity: 1, duration: 1.05, ease: 'power3.out' }, 0.54);
  tl.fromTo('#plane-fg', { y: 150, opacity: 0 }, { y: 0, opacity: 1, duration: 1.05, ease: 'power3.out' }, 0.78);

  // 2. Editorial sky title reveal (0.85s - 2.0s)
  tl.fromTo('#kicker', { opacity: 0, y: 10 }, { opacity: 1, y: 0, duration: 0.45 }, 0.82);
  CanvloomPrimitives.safeTypeReveal(tl, '#title', 0.95, { maxWidth: 440, minFontPx: 22, maxFontPx: 32, duration: 0.65, stagger: 0.04, y: 18 });
  tl.fromTo('#sub', { opacity: 0, y: 8 }, { opacity: 1, y: 0, duration: 0.5 }, 1.4);

  // 3. Unified multi-speed atmospheric parallax (2.0s - 6.8s)
  CanvloomPrimitives.heroParallax(tl, [
    { el: '#sun-group', x: -10, y: -5, scale: 1.02 },
    { el: '#plane-far', x: -12, y: 0, scale: 1.01 },
    { el: '#mist-1', x: 38, y: 0, scale: 1.02 },
    { el: '#plane-mid', x: 16, y: -3, scale: 1.02 },
    { el: '#plane-hero', x: -20, y: -5, scale: 1.03 },
    { el: '#plane-fg', x: 32, y: 4, scale: 1.05 }
  ], 2.0, { duration: 4.5, ease: 'sine.inOut' });

  // 4. Gentle camera focus toward the terraced pavilion & reflection (3.1s - 7.1s)
  CanvloomPrimitives.cameraFocus(tl, '#cam', '#pavilion-focus', 3.1, {
    scale: 1.12, duration: 1.5, holdDuration: 1.2, returnDuration: 1.2, ease: 'power2.inOut'
  });

  CanvloomMotion.registerTimeline(tl, 8);
</script>
</body>
</html>
"""


def render_variant(browser, variant_id: str, html_text: str, kf_times: list[float], out_sub: Path) -> dict:
    out_sub.mkdir(parents=True, exist_ok=True)
    html_path = out_sub / "index.html"
    html_path.write_text(html_text, encoding="utf-8")

    inlined = (
        html_text.replace('<script src="/motion/gsap.min.js"></script>', f"<script>{GSAP_JS}</script>")
        .replace('<script src="/motion/canvloom-runtime.js"></script>', f"<script>{RUNTIME_JS}</script>")
        .replace('<script src="/motion/canvloom-primitives.js"></script>', f"<script>{PRIMITIVES_JS}</script>")
    )

    page = browser.new_page(viewport={"width": 960, "height": 540})
    host_html = """<!DOCTYPE html><html><body style="margin:0;background:#000;">
    <iframe id="f" sandbox="allow-scripts" style="width:960px;height:540px;border:0;display:block;"></iframe>
    <script>
      window.__readyPayload = null;
      window.__frames = {};
      window.addEventListener('message', function(e) {
        var d = e.data || {};
        if (d.type === 'canvloom-ready') window.__readyPayload = d;
        if (d.type === 'canvloom-frame-data') window.__frames[d.requestId] = d.dataUrl;
        if (d.type === 'canvloom-frame-error') window.__frames[d.requestId] = 'ERROR:' + d.error;
      });
      window.__loadDoc = function(h) { document.getElementById('f').srcdoc = h; };
      window.__ping = function() { document.getElementById('f').contentWindow.postMessage({ type: 'canvloom-ping', requestId: 'p1' }, '*'); };
      window.__capture = function(id, t, w, h, q) {
        document.getElementById('f').contentWindow.postMessage({ type: 'canvloom-capture-frame', requestId: id, timeSec: t, width: w, height: h, quality: q }, '*');
      };
    </script></body></html>"""

    page.set_content(host_html)
    page.evaluate("(h) => window.__loadDoc(h)", inlined)
    page.wait_for_timeout(150)
    page.evaluate("() => window.__ping()")
    page.wait_for_function("() => window.__readyPayload !== null", timeout=10000)

    def grab(req_id: str, t: float, q: float = 0.86) -> bytes:
        page.evaluate("([id, t, w, h, q]) => window.__capture(id, t, w, h, q)", [req_id, t, 960, 540, q])
        page.wait_for_function(f"() => Boolean(window.__frames['{req_id}'])", timeout=10000)
        du = page.evaluate(f"() => window.__frames['{req_id}']")
        assert not str(du).startswith("ERROR:"), du
        return base64.b64decode(du.split(",", 1)[1])

    kfs = []
    for idx, t in enumerate(kf_times, 1):
        kf_path = out_sub / f"kf-0{idx}-{t:.1f}s.jpg"
        kf_path.write_bytes(grab(f"kf{idx}", t, 0.86))
        kfs.append({"id": f"kf-0{idx}", "timeSec": t, "file": kf_path.name, "sha256": sha256_file(kf_path)})

    video_path = out_sub / "preview.mp4"
    fps = 24
    with tempfile.TemporaryDirectory() as tmpdir:
        tmp = Path(tmpdir)
        for i in range(8 * fps):
            (tmp / f"f_{i:04d}.jpg").write_bytes(grab(f"v{i}", i / fps, 0.85))
        subprocess.run([
            "ffmpeg", "-y", "-loglevel", "error", "-framerate", str(fps),
            "-i", str(tmp / "f_%04d.jpg"),
            "-c:v", "libx264", "-pix_fmt", "yuv420p", "-crf", "24", "-preset", "medium",
            "-movflags", "+faststart", str(video_path),
        ], check=True)

    page.close()
    return {
        "variantId": variant_id,
        "status": "candidate_unreviewed",
        "htmlSha256": sha256_file(html_path),
        "videoSha256": sha256_file(video_path),
        "videoKB": round(video_path.stat().st_size / 1024, 1),
        "keyframes": kfs,
    }


def main():
    OUT_DIR.mkdir(parents=True, exist_ok=True)
    # Copy v1.0 previews for side-by-side comparison (read-only copy; v1.0 originals untouched)
    for src_id, dst_name in [("ref-b01-optical-cutaway", "c01-v1.0"), ("ref-papercraft-diorama", "c06-v1.0")]:
        d = OUT_DIR / dst_name
        d.mkdir(parents=True, exist_ok=True)
        shutil.copy2(REFS_DIR / src_id / "preview.mp4", d / "preview.mp4")
        for kf in (REFS_DIR / src_id / "keyframes").glob("*.jpg"):
            shutil.copy2(kf, d / kf.name)

    with sync_playwright() as p:
        browser = p.chromium.launch(headless=True)
        try:
            c01_v11 = render_variant(browser, "ref-b01-optical-cutaway@v1.1", make_c01_v11_html(), [0.6, 2.2, 4.4, 7.5], OUT_DIR / "c01-v1.1")
            c06_v11 = render_variant(browser, "ref-papercraft-diorama@v1.1", C06_V11_HTML, [0.9, 2.2, 4.6, 7.4], OUT_DIR / "c06-v1.1")
        finally:
            browser.close()

    meta = {"c01_v1_1": c01_v11, "c06_v1_1": c06_v11}
    (OUT_DIR / "revisions-manifest.json").write_text(json.dumps(meta, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")

    html = f"""<!DOCTYPE html>
<html lang="zh-CN"><head><meta charset="UTF-8"/><title>Canvloom Q5 · C01 & C06 v1.0 vs v1.1 定向修订对比审核台</title>
<style>
  body {{ margin:0; font-family: system-ui, -apple-system, 'PingFang SC', sans-serif; background:#0F1419; color:#E7ECF0; padding:28px; }}
  .wrap {{ max-width: 1320px; margin: 0 auto; }}
  .pair {{ background:#161E26; border:1px solid #26323D; border-radius:14px; padding:20px; margin-bottom:24px; }}
  .cols {{ display:grid; grid-template-columns:1fr 1fr; gap:20px; margin-top:14px; }}
  video {{ width:100%; border-radius:10px; border:1px solid #334155; background:#000; }}
  .kfs {{ display:grid; grid-template-columns:1fr 1fr; gap:8px; margin-top:10px; }}
  .kfs img {{ width:100%; border-radius:6px; border:1px solid #26323D; }}
  .tag {{ display:inline-block; padding:3px 10px; border-radius:999px; font-size:12px; font-weight:700; background:#3B2F13; color:#FBBF24; }}
</style></head><body><div class="wrap">
<h1>Canvloom Q5 · C01 &amp; C06 定向修订对比审核台（v1.0 原版 vs v1.1 修订候选）</h1>
<p style="color:#94A3B8;font-size:13px;">v1.0 原始审核产物完整保留未覆盖；v1.1 当前为 <code>candidate_unreviewed</code>，未经维护者重新确认不会进入正式精品索引。</p>

<div class="pair">
  <h2>C01 · 精密光学模组等距拆解 <span class="tag">v1.1 仅优化材质与配色协调</span></h2>
  <p style="color:#CBD5E1;font-size:13px;">保持 v1.0 主体完整性、拆解时序与 4 条非交叉标注布局不变；将外壳升级为拉丝钛灰金属、光学镜片升级为蓝青镀膜、电芯由暗褐红改为香槟铜金。</p>
  <div class="cols">
    <div><h3>v1.0 原始版（已批准，美感 3/5）</h3><video controls loop src="c01-v1.0/preview.mp4"></video><div class="kfs"><img src="c01-v1.0/kf-03-4.4s.jpg"/><img src="c01-v1.0/kf-01-0.6s.jpg"/></div></div>
    <div><h3>v1.1 修订候选（SHA: <code>{c01_v11['videoSha256'][:12]}</code>）</h3><video controls loop src="c01-v1.1/preview.mp4"></video><div class="kfs"><img src="c01-v1.1/kf-03-4.4s.jpg"/><img src="c01-v1.1/kf-01-0.6s.jpg"/></div></div>
  </div>
</div>

<div class="pair">
  <h2>C06 · 多层立体纸艺微缩建筑场景 <span class="tag">v1.1 空间融合与光影统一精修</span></h2>
  <p style="color:#CBD5E1;font-size:13px;">统一右上暖阳侧光与纸雕边缘高光、新增层间山岚雾带、亭阁坐落于阶梯石台并衔接拱桥与倒影水榭，整体色板由暖杏天空自然过渡至青黛远山与松墨前景。</p>
  <div class="cols">
    <div><h3>v1.0 原始版（需修订，3/5）</h3><video controls loop src="c06-v1.0/preview.mp4"></video><div class="kfs"><img src="c06-v1.0/kf-02-2.2s.jpg"/><img src="c06-v1.0/kf-03-4.6s.jpg"/></div></div>
    <div><h3>v1.1 修订候选（SHA: <code>{c06_v11['videoSha256'][:12]}</code>）</h3><video controls loop src="c06-v1.1/preview.mp4"></video><div class="kfs"><img src="c06-v1.1/kf-02-2.2s.jpg"/><img src="c06-v1.1/kf-03-4.6s.jpg"/></div></div>
  </div>
</div>
</div></body></html>"""
    (OUT_DIR / "index.html").write_text(html, encoding="utf-8")
    print(f"[OK] C01 v1.1 ({c01_v11['videoKB']}KB, sha={c01_v11['videoSha256'][:12]}) & C06 v1.1 ({c06_v11['videoKB']}KB, sha={c06_v11['videoSha256'][:12]}) rendered.")
    print(f"[WORKBENCH] {OUT_DIR / 'index.html'}")


if __name__ == "__main__":
    main()

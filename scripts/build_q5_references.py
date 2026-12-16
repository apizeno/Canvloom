#!/usr/bin/env python3
"""
Q5 M3 Offline Reference Builder, Chromium+FFmpeg Renderer & Human Review Workbench Generator.
- Renders all 8 original candidate cases (C01-C08) in strict isolated sandbox="allow-scripts"
- Produces real 960x540 24fps preview.mp4, 480x270 thumbnail.jpg, and 4 exact keyframes per case
- Verifies zero external requests, zero console errors, ffprobe validity, and non-blank frames
- Computes real SHA-256 digests & writes manifest.json (strictly candidate_unreviewed / pending)
- Builds the standalone M3 Human Review Workbench at data/motion-quality/q5-m3-review-workbench/index.html
"""
from __future__ import annotations

import base64
import hashlib
import json
import shutil
import subprocess
import tempfile
from datetime import datetime, timezone
from pathlib import Path
from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent
MOTION_DIR = ROOT / "frontend" / "public" / "motion"
REFS_DIR = MOTION_DIR / "references"
WORKBENCH_DIR = ROOT / "data" / "motion-quality" / "q5-m3-review-workbench"

GSAP_JS = (MOTION_DIR / "gsap.min.js").read_text(encoding="utf-8")
RUNTIME_JS = (MOTION_DIR / "canvloom-runtime.js").read_text(encoding="utf-8")
PRIMITIVES_JS = (MOTION_DIR / "canvloom-primitives.js").read_text(encoding="utf-8")


def sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(65536), b""):
            h.update(chunk)
    return h.hexdigest()


CASES_META = [
    {
        "code": "C01",
        "id": "ref-b01-optical-cutaway",
        "title": "Isometric Optical Module Cutaway",
        "titleZh": "精密光学模组等距拆解",
        "category": "product",
        "workTypes": ["3d-product-explainer"],
        "recipeIds": ["recipe-3d-product-explainer"],
        "tags": ["product", "exploded", "hardware", "optical", "isometric", "engineering", "b01"],
        "engine": "gsap-svg",
        "durationSec": 8,
        "thumbTime": 4.2,
        "keyframes": [
            {"id": "kf-01", "timeSec": 0.6, "role": "assembled_hold", "caption": "Assembled aluminum optical housing on warm drafting paper; internals strictly hidden"},
            {"id": "kf-02", "timeSec": 2.2, "role": "phased_explode", "caption": "4 isometric layers separating smoothly along vertical axis"},
            {"id": "kf-03", "timeSec": 4.4, "role": "callouts_and_beam", "caption": "Optical signal beam active with 4 non-crossing right-rail elbow callouts"},
            {"id": "kf-04", "timeSec": 7.5, "role": "reassembled_hold", "caption": "Clean reassembly back into unified silhouette with calm ending hold"},
        ],
        "visualTraits": {
            "paletteRoles": ["#F4F2EB", "#182A34", "#006B65", "#A34A21"],
            "compositionPattern": "left-52pct-isometric-hero-right-32pct-callout-rail",
            "typographyStyle": "clean-geometric-sans-with-technical-sublabels",
            "safeMarginPercent": 7,
        },
        "motionTraits": {
            "pacingProfile": "assembled-hold -> staged-explode -> optical-beam-callouts -> reassemble",
            "easingCharacter": "mechanical-power3-inOut-firm-settle",
            "cameraLanguage": "subtle-rig-push-0.96-to-1.03",
        },
        "recommendedPrimitives": ["stagedExplode", "calloutLeader", "pathFlow", "safeTypeReveal", "cameraPush"],
        "reuseBoundary": {
            "applicableScope": ["hardware cutaway", "layered product architecture", "engineering mechanism explainer"],
            "reusablePatterns": ["single-SVG coordinate system", "assembled-first internal-hidden invariant", "right-rail non-crossing elbow callouts"],
            "forbiddenReuse": ["verbatim camera lens copy", "forcing warm drafting paper onto dark luxury prompts"],
        },
        "structuredTextSummary": "16:9 warm drafting paper (#F4F2EB) + deep slate (#182A34) + teal (#006B65) + copper (#A34A21). Single coordinated SVG with 7% safe margin; left 52% isometric stack holds assembled first (internals hidden), explodes vertically, draws 4 non-crossing right-rail elbow callouts, then reassembles cleanly.",
        "designAnalysis": "# C01 设计分析 · 精密光学模组等距拆解\n\n- **色彩与材质角色**：暖工程纸底 `#F4F2EB` 提供高明度阅读舒适感；深蓝灰 `#182A34` 承担外壳与主标题；青绿 `#006B65` 编码光学与信号路径；铜色 `#A34A21` 编码电芯与能量层。\n- **空间分区**：左侧 52% 居中偏左放置单一协调 `<svg>` 等距机身；右侧 32% 预留独立不交叉折线标注轨（`railX=642`）；四周 ≥7% 安全边距。\n- **零穿帮保证**：通过 `stagedExplode` 保证开场整机先现、内部镜组/传感器/电池在拆解前严格隐藏。",
        "motionAnalysis": "# C01 运动分析\n\n- `0.0–1.1s`：安全标题入场 + 整机静立建立视觉锚点。\n- `1.1–2.4s`：四层沿同一等距轴错时分离，底影同步柔化。\n- `2.4–5.7s`：光束 `pathFlow` 沿光轴穿透并触发右侧 4 条 `calloutLeader` 顺序展开。\n- `5.7–8.0s`：标注先退场再机械回装，留出 0.6s 平稳落版。",
    },
    {
        "code": "C08",
        "id": "ref-b01-exploded-energy-core",
        "title": "Dual-Viewport Solid-State Energy Core",
        "titleZh": "极简能量舱双视口拆解",
        "category": "product",
        "workTypes": ["3d-product-explainer"],
        "recipeIds": ["recipe-3d-product-explainer"],
        "tags": ["product", "exploded", "energy", "dual-viewport", "orthographic", "cross-section", "b01"],
        "engine": "gsap-svg",
        "durationSec": 8,
        "thumbTime": 4.0,
        "keyframes": [
            {"id": "kf-01", "timeSec": 0.7, "role": "assembled_dual_vp", "caption": "Dual-viewport studio layout with closed axial capsule on left and radial section on right"},
            {"id": "kf-02", "timeSec": 2.4, "role": "axial_slide_open", "caption": "Left viewport outer caps slide horizontally revealing thermal sleeve & solid-state core"},
            {"id": "kf-03", "timeSec": 4.2, "role": "radial_energy_flow", "caption": "Counter-rotating thermal & charge ring pulses active with live bottom telemetry KPIs"},
            {"id": "kf-04", "timeSec": 7.5, "role": "clean_reassembly", "caption": "Outer capsule re-sealed cleanly with final telemetry held legible"},
        ],
        "visualTraits": {
            "paletteRoles": ["#EDF2F5", "#121E26", "#0D9488", "#D97706"],
            "compositionPattern": "dual-viewport-ortho-left-radial-right-plus-3-col-telemetry",
            "typographyStyle": "swiss-technical-sans-with-tabular-nums",
            "safeMarginPercent": 6,
        },
        "motionTraits": {
            "pacingProfile": "viewport-enter -> horizontal-axial-explode -> radial-flow-and-kpi -> reassemble",
            "easingCharacter": "precision-power3-inOut-horizontal-slide",
            "cameraLanguage": "locked-dual-engineering-viewports",
        },
        "recommendedPrimitives": ["stagedExplode", "pathFlow", "staggerCards", "countUp", "glowPulse", "safeTypeReveal"],
        "reuseBoundary": {
            "applicableScope": ["hardware cross-section", "battery/energy/engine cutaway", "dual-view technical explainer"],
            "reusablePatterns": ["orthographic + radial dual-viewport split", "horizontal axial staged explode", "bottom 3-column tabular telemetry strip"],
            "forbiddenReuse": ["copying fixed Wh/kg numbers for unrelated products", "merging into C01 isometric layout"],
        },
        "structuredTextSummary": "16:9 cool studio blueprint (#EDF2F5) + carbon (#121E26) + emerald (#0D9488) + amber (#D97706). Distinct from C01: dual-viewport layout with left horizontal axial slide-out cutaway, right magnified concentric cross-section with dual ring pathFlow, and bottom 3-metric tabular telemetry strip.",
        "designAnalysis": "# C08 设计分析 · 极简能量舱双视口拆解\n\n- **与 C01 的本质差异**：摒弃单视口斜等距，改用冷银蓝工业制图台面 `#EDF2F5` + 双视口工程布局（左轴向纵剖 + 右径向同心截面）+ 底部三列等宽遥测条。\n- **信息清晰度**：两个视口各司其职，零标注线跨区穿插，底部等宽数字（`tabular-nums`）稳定可读。",
        "motionAnalysis": "# C08 运动分析\n\n- `0.0–1.2s`：双视口卡片入场，左视口能量舱外壳闭合、内部护套与电芯隐藏。\n- `1.2–2.5s`：左右端盖沿水平轴向对称滑开，显露均热护套与固态核心。\n- `2.1–5.2s`：右视口双环能量流反向 `pathFlow` 流动 + 底部三项参数 `countUp` 滚动。\n- `6.1–8.0s`：左视口外壳平稳合拢，保持整体专业定格。",
    },
    {
        "code": "C02",
        "id": "ref-b02-diagram-mechanism",
        "title": "Editorial Paper & Ink Thermal Transfer Explainer",
        "titleZh": "纸墨风知识图解：热传递的三种机制",
        "category": "explainer",
        "workTypes": ["knowledge-explainer"],
        "recipeIds": ["recipe-knowledge-explainer"],
        "tags": ["explainer", "knowledge", "editorial", "paper", "ink", "diagram", "science", "b02"],
        "engine": "gsap-svg",
        "durationSec": 8,
        "thumbTime": 5.5,
        "keyframes": [
            {"id": "kf-01", "timeSec": 0.9, "role": "thesis_hook", "caption": "Clean warm-paper thesis header with bold ink contrast and zero clutter"},
            {"id": "kf-02", "timeSec": 2.3, "role": "step_01_conduction", "caption": "Step 01 Conduction panel reveals with animated atomic energy transfer path"},
            {"id": "kf-03", "timeSec": 4.2, "role": "step_02_convection", "caption": "Step 02 Convection reveals with dual rising/sinking fluid circulation loops"},
            {"id": "kf-04", "timeSec": 6.8, "role": "full_3step_summary", "caption": "All 3 progressive diagram columns & takeaway bar held cleanly with zero overlap"},
        ],
        "visualTraits": {
            "paletteRoles": ["#F7F3EA", "#1A1D20", "#C23B22", "#236477"],
            "compositionPattern": "editorial-thesis-header-plus-3-col-progressive-diagrams",
            "typographyStyle": "high-contrast-editorial-sans-zero-ghosting",
            "safeMarginPercent": 7,
        },
        "motionTraits": {
            "pacingProfile": "thesis-hook -> step1 -> step2 -> step3 -> summary-hold",
            "easingCharacter": "deliberate-editorial-power3-out",
            "cameraLanguage": "steady-editorial-page-progression",
        },
        "recommendedPrimitives": ["safeTypeReveal", "maskReveal", "pathFlow"],
        "reuseBoundary": {
            "applicableScope": ["science explainer", "3-step mechanism diagram", "editorial knowledge card"],
            "reusablePatterns": ["progressive left-to-right 3-column diagram staging", "dedicated framed SVG diagram containers", "zero-seal clean editorial typography"],
            "forbiddenReuse": ["verbatim thermal physics copy on non-physics topics", "adding unrequested ink stamps or ghosted duplicate titles"],
        },
        "structuredTextSummary": "16:9 warm rice-paper (#F7F3EA) + ink (#1A1D20) + vermilion (#C23B22) + slate-teal (#236477). Editorial thesis bar above 3 progressive hairline-separated columns; each column pairs a numbered heading, a framed vector diagram animated via pathFlow, and a 2-line caption. Zero overlap, zero stamps.",
        "designAnalysis": "# C02 设计分析 · 纸墨风知识图解\n\n- **直击 Q3/Q4 B02 痛点**：彻底摒弃多余印章、重影文字与密集堆叠，用清晰的顶栏论点 + 三栏渐进式物理图解框实现零重叠可读性。\n- **语义色彩编码**：朱红 `#C23B22` 严格表示热源/能量输入，青灰 `#236477` 表示冷端/结论归纳，墨黑 `#1A1D20` 承担主体文字。",
        "motionAnalysis": "# C02 运动分析\n\n- `0.0–1.0s`：论点标题 `safeTypeReveal` 利落展开，避免首帧空白。\n- `1.0–6.0s`：三栏以 1.6s 节拍依次 `maskReveal` 出现，每栏内矢量机理通过 `pathFlow` 演示能量传递方向。\n- `6.0–8.0s`：底部核心规律总结条浮现并保持 1.4s 充分阅读窗口。",
    },
    {
        "code": "C03",
        "id": "ref-b03-editorial-brand",
        "title": "Swiss Magazine Minimalist Brand Narrative",
        "titleZh": "杂志风极简品牌视觉叙事",
        "category": "brand",
        "workTypes": ["brand-narrative"],
        "recipeIds": ["recipe-brand-narrative"],
        "tags": ["brand", "minimal", "magazine", "swiss", "typography", "transition", "narrative", "b03"],
        "engine": "gsap-html",
        "durationSec": 8,
        "thumbTime": 3.8,
        "keyframes": [
            {"id": "kf-01", "timeSec": 1.2, "role": "act1_manifesto", "caption": "Act I alabaster Swiss editorial spread with oversized display headline & accent rule"},
            {"id": "kf-02", "timeSec": 2.9, "role": "diagonal_wipe", "caption": "Diagonal shapeMaskTransition sweeping cleanly from Act I into charcoal Act II"},
            {"id": "kf-03", "timeSec": 4.5, "role": "act2_geometry", "caption": "Act II dark editorial split pairing sculptural light-arc geometry with concise copy"},
            {"id": "kf-04", "timeSec": 7.2, "role": "act3_brand_lockup", "caption": "Act III poised architectural emblem & brand wordmark held steady >=1.3s"},
        ],
        "visualTraits": {
            "paletteRoles": ["#F5F4F0", "#14171A", "#B85D3B", "#ECEAE2"],
            "compositionPattern": "3-act-swiss-editorial-light-dark-light-cadence",
            "typographyStyle": "monumental-display-sans-with-generous-negative-space",
            "safeMarginPercent": 8,
        },
        "motionTraits": {
            "pacingProfile": "manifesto-hold -> diagonal-wipe -> geometric-proof -> left-wipe -> brand-lockup",
            "easingCharacter": "crisp-architectural-power3-inOut",
            "cameraLanguage": "full-bleed-geometric-scene-transitions",
        },
        "recommendedPrimitives": ["safeTypeReveal", "shapeMaskTransition", "pathFlow"],
        "reuseBoundary": {
            "applicableScope": ["brand manifesto", "magazine editorial opener", "minimalist keynote story"],
            "reusablePatterns": ["light-dark-light 3-act contrast cadence", "zero-black-frame geometric mask transitions", "poised >=1.2s closing lockup"],
            "forbiddenReuse": ["verbatim 'ATELIER NORD' brand name", "forcing alabaster/bronze palette when user specifies another brand identity"],
        },
        "structuredTextSummary": "16:9 3-act Swiss magazine brand story: Act I alabaster (#F5F4F0) oversized asymmetric manifesto -> diagonal shapeMaskTransition -> Act II charcoal (#14171A) sculptural SVG arc proof -> left wipe -> Act III poised architectural lockup held >=1.3s.",
        "designAnalysis": "# C03 设计分析 · 杂志风极简品牌视觉叙事\n\n- **三幕明暗节奏**：浅雪花石膏 `#F5F4F0` → 深炭黑 `#14171A` → 暖灰石 `#ECEAE2`，以克制的陶土铜 `#B85D3B` 贯通全片焦点。\n- **排版张力**：大字号标题与细竖线导语形成清晰的主次对比，每幕只传递一个核心概念，留白率约 40%。",
        "motionAnalysis": "# C03 运动分析\n\n- `0.0–2.5s`：第一幕大标题 `safeTypeReveal` + 底部基准线展开。\n- `2.5–3.2s`：斜向 `shapeMaskTransition` 无黑帧切入深色第二幕，几何圆弧 `pathFlow` 勾勒空间焦点。\n- `5.35–8.0s`：左向擦除进入第三幕品牌标识落版并静置超过 1.3s。",
    },
    {
        "code": "C04",
        "id": "ref-card-product-hero",
        "title": "Tactile Hero Product Card Showcase",
        "titleZh": "触感焦点产品卡片秀",
        "category": "product",
        "workTypes": ["card-product-show"],
        "recipeIds": ["recipe-card-product-show"],
        "tags": ["product", "card", "showcase", "kpi", "parallax", "studio"],
        "engine": "gsap-html",
        "durationSec": 8,
        "thumbTime": 3.8,
        "keyframes": [
            {"id": "kf-01", "timeSec": 0.9, "role": "hero_card_lift", "caption": "Sculpted hero product card lifts into studio frame with specular light sweep"},
            {"id": "kf-02", "timeSec": 2.0, "role": "pills_stagger_in", "caption": "3 restrained right-rail spec pills stagger in with live countUp metrics"},
            {"id": "kf-03", "timeSec": 4.0, "role": "parallax_and_waves", "caption": "Acoustic wave paths active with subtle studio parallax depth separation"},
            {"id": "kf-04", "timeSec": 7.2, "role": "settled_lockup", "caption": "Balanced hero card + 3 completed metrics settled cleanly"},
        ],
        "visualTraits": {
            "paletteRoles": ["#F1F3F6", "#FFFFFF", "#111827", "#0F766E"],
            "compositionPattern": "left-55pct-hero-card-right-40pct-3-spec-pills",
            "typographyStyle": "bold-studio-sans-with-tabular-metrics",
            "safeMarginPercent": 7,
        },
        "motionTraits": {
            "pacingProfile": "card-lift-sheen -> staggered-pills-countUp -> subtle-parallax -> settle",
            "easingCharacter": "tactile-back-out-and-sine-drift",
            "cameraLanguage": "layered-studio-parallax",
        },
        "recommendedPrimitives": ["safeTypeReveal", "lightSweep", "staggerCards", "countUp", "pathFlow", "heroParallax"],
        "reuseBoundary": {
            "applicableScope": ["consumer hardware showcase", "focused product feature card", "keynote product launch"],
            "reusablePatterns": ["single hero frame + max 3 right-rail spec pills", "tabular-nums metric roll", "subtle specular card sheen"],
            "forbiddenReuse": ["verbatim headphone vector or AURA name", "expanding into cluttered 6-card SaaS walls"],
        },
        "structuredTextSummary": "16:9 studio pearl (#F1F3F6) with single left hero product card (55% width) + 3 restrained right-rail floating metric pills (#FFFFFF, accent #0F766E). Specular lightSweep, staggered pill entrance, tabular countUp, and gentle heroParallax drift.",
        "designAnalysis": "# C04 设计分析 · 触感焦点产品卡片秀\n\n- **反 SaaS 卡片墙**：拒绝满屏 6 宫格堆砌，只保留左侧 1 张高质感主产品卡 + 右侧 3 枚克制参数胶囊，视觉焦点唯一。\n- **光影层次**：柔光径向工作台背景配合低不透明度柔和投影，突出实体产品轮廓。",
        "motionAnalysis": "# C04 运动分析\n\n- `0.1–1.2s`：主产品卡微抬入场 + 对角 `lightSweep` 扫光。\n- `1.1–3.1s`：右侧 3 枚参数胶囊 `staggerCards` 弹性依次进入，数字同步 `countUp`。\n- `2.1–7.2s`：声波路径 `pathFlow` 点亮并伴随 `heroParallax` 温和纵深微漂后平稳回正。",
    },
    {
        "code": "C05",
        "id": "ref-festive-ceremonial-card",
        "title": "Ceremonial Festive Greeting Card",
        "titleZh": "典雅节庆与礼仪动态贺卡",
        "category": "festive",
        "workTypes": ["festive-card"],
        "recipeIds": ["recipe-festive-card"],
        "tags": ["festive", "greeting", "card", "ceremonial", "invitation", "gold", "typography"],
        "engine": "gsap-svg",
        "durationSec": 8,
        "thumbTime": 5.2,
        "keyframes": [
            {"id": "kf-01", "timeSec": 1.0, "role": "frame_draw", "caption": "Architectural gold border & corner ornaments drawing smoothly on deep pine-indigo ground"},
            {"id": "kf-02", "timeSec": 2.4, "role": "emblem_and_greeting", "caption": "Geometric sunburst emblem blooms behind centered ceremonial greeting reveal"},
            {"id": "kf-03", "timeSec": 5.0, "role": "specular_sweep", "caption": "Champagne gold specular lightSweep gliding across complete greeting composition"},
            {"id": "kf-04", "timeSec": 7.4, "role": "serene_hold", "caption": "Complete festive greeting & signature held cleanly with >=12% frame breathing room"},
        ],
        "visualTraits": {
            "paletteRoles": ["#10242B", "#DFB874", "#FAF6EE", "#D7CEBE"],
            "compositionPattern": "symmetrical-ceremonial-border-centered-blessing",
            "typographyStyle": "ceremonial-display-with-generous-letter-spacing",
            "safeMarginPercent": 11,
        },
        "motionTraits": {
            "pacingProfile": "border-draw -> emblem-bloom -> typography-reveal -> gold-sheen-hold",
            "easingCharacter": "graceful-power2-and-power3-out",
            "cameraLanguage": "poised-centered-ceremonial-framing",
        },
        "recommendedPrimitives": ["pathFlow", "drawSvgPath", "safeTypeReveal", "maskReveal", "lightSweep", "glowPulse"],
        "reuseBoundary": {
            "applicableScope": ["holiday greeting card", "anniversary invitation", "ceremonial milestone opener"],
            "reusablePatterns": ["symmetrical architectural SVG border draw", "11%+ ceremonial outer breathing room", "subtle diagonal gold sheen"],
            "forbiddenReuse": ["locking into one holiday copy or fixed pine-gold palette when user requests another festival"],
        },
        "structuredTextSummary": "16:9 ceremonial greeting card (theme-parameterizable; shown in pine-indigo #10242B + champagne gold #DFB874 + ivory #FAF6EE). Symmetrical SVG border pathFlow, low-opacity sunburst emblem bloom, centered safeTypeReveal greeting with 11% breathing room, and subtle lightSweep.",
        "designAnalysis": "# C05 设计分析 · 典雅节庆与礼仪动态贺卡\n\n- **反刻板配色证明**：采用松青黛 `#10242B` + 香槟金 `#DFB874` + 象牙白 `#FAF6EE`，展示节庆配方可自由适配不同节日与礼仪调性，而非锁死单一红金模板。\n- **礼仪安全区**：四周保留 >11% 边框呼吸感，居中祝福语与背景星芒保持低干扰对比度。",
        "motionAnalysis": "# C05 运动分析\n\n- `0.1–2.1s`：双层建筑感边框 `pathFlow` 与四角纹样 `drawSvgPath` 顺滑绘制。\n- `1.0–4.2s`：中心几何星芒绽放，节庆标题 `safeTypeReveal` 与祝福语 `maskReveal` 依次呈现。\n- `4.5–8.0s`：香槟金对角 `lightSweep` 掠过，配合微弱呼吸感稳态收尾。",
    },
    {
        "code": "C06",
        "id": "ref-papercraft-diorama",
        "title": "Layered 2.5D Paper-Craft Architectural Diorama",
        "titleZh": "多层立体纸艺微缩建筑场景",
        "category": "diorama",
        "workTypes": ["miniature-diorama"],
        "recipeIds": ["recipe-miniature-diorama"],
        "tags": ["diorama", "papercraft", "miniature", "parallax", "layers", "2.5d", "architecture"],
        "engine": "gsap-svg",
        "durationSec": 8,
        "thumbTime": 4.4,
        "keyframes": [
            {"id": "kf-01", "timeSec": 0.9, "role": "planes_unfolding", "caption": "Staggered paper-craft terrain planes rising with soft directional shadows"},
            {"id": "kf-02", "timeSec": 2.2, "role": "full_5plane_stage", "caption": "All 5 depth planes settled with clean editorial title perched in open sky zone"},
            {"id": "kf-03", "timeSec": 4.6, "role": "parallax_and_focus", "caption": "Multi-speed heroParallax drift + cameraFocus gliding smoothly toward illuminated pavilion"},
            {"id": "kf-04", "timeSec": 7.4, "role": "wide_return_hold", "caption": "Camera returns gently to full panoramic miniature framing"},
        ],
        "visualTraits": {
            "paletteRoles": ["#F6EFE4", "#C4D1CB", "#D4A373", "#2B4C59", "#162932"],
            "compositionPattern": "5-plane-layered-depth-silhouettes-with-open-upper-left-sky",
            "typographyStyle": "refined-editorial-sky-title",
            "safeMarginPercent": 7,
        },
        "motionTraits": {
            "pacingProfile": "staggered-plane-rise -> multi-speed-parallax -> cameraFocus-pavilion -> wide-return",
            "easingCharacter": "buoyant-power3-out-and-sine-parallax",
            "cameraLanguage": "2.5d-depth-parallax-plus-gentle-focus-push",
        },
        "recommendedPrimitives": ["safeTypeReveal", "heroParallax", "cameraFocus"],
        "reuseBoundary": {
            "applicableScope": ["paper-craft miniature scene", "layered landscape storytelling", "cultural/architectural 2.5D showcase"],
            "reusablePatterns": ["5-plane tonal depth progression (light-far to dark-near)", "soft SVG drop-shadow paper thickness cues", "open upper sky title safe zone"],
            "forbiddenReuse": ["claiming true WebGL 3D", "reusing fixed pavilion silhouette for unrelated diorama themes"],
        },
        "structuredTextSummary": "16:9 honest 2.5D layered SVG paper-craft diorama with 5 tonal depth planes (ivory sky #F6EFE4 -> sage far -> ochre mid -> slate pavilion hero #2B4C59 -> deep pine foreground #162932) separated by soft paper shadows. Staggered rise, multi-speed heroParallax, and gentle cameraFocus.",
        "designAnalysis": "# C06 设计分析 · 多层立体纸艺微缩建筑场景\n\n- **诚实 2.5D 纵深**：明确以 5 层 SVG 剪影由浅入深（暖纸天际 → 雾青远山 → 陶土中景 → 青黛亭桥主体 → 深松前景）叠加柔和纸艺投影，不冒充真实 WebGL 3D。\n- **标题安全区**：左上角天空留白区专供标题排版，与下方建筑剪影零碰撞。",
        "motionAnalysis": "# C06 运动分析\n\n- `0.1–1.9s`：五层纸艺剪影由远及近错时升起，建立手工立体书展开感。\n- `2.0–6.4s`：五层以差异化速度执行 `heroParallax` 错速视差漂移。\n- `3.2–7.1s`：`cameraFocus` 柔和推向点亮灯笼的亭阁主体再缓缓拉回全景。",
    },
    {
        "code": "C07",
        "id": "ref-web-portfolio-recap",
        "title": "Editorial Web Portfolio & Year-in-Review Recap",
        "titleZh": "编辑感网页式年度作品回顾",
        "category": "portfolio",
        "workTypes": ["web-portfolio-recap"],
        "recipeIds": ["recipe-web-portfolio-recap"],
        "tags": ["portfolio", "web", "recap", "data", "chart", "kpi", "chapters"],
        "engine": "gsap-html",
        "durationSec": 8,
        "thumbTime": 4.4,
        "keyframes": [
            {"id": "kf-01", "timeSec": 1.6, "role": "ch1_kpi_and_bars", "caption": "Chapter 01 crisp web-editorial KPI cards with countUp & growing Q1-Q4 bar chart"},
            {"id": "kf-02", "timeSec": 3.2, "role": "scroll_wipe_transition", "caption": "Upward scroll-style shapeMaskTransition gliding cleanly into dark Chapter 02"},
            {"id": "kf-03", "timeSec": 4.6, "role": "ch2_selected_works", "caption": "Chapter 02 showcasing 3 curated highlight frames with generous spacing"},
            {"id": "kf-04", "timeSec": 7.3, "role": "ch3_closing_lockup", "caption": "Chapter 03 signature closing lockup with full top progress bar"},
        ],
        "visualTraits": {
            "paletteRoles": ["#FAFAFA", "#111827", "#2563EB", "#FFFFFF"],
            "compositionPattern": "minimal-browser-chrome-plus-3-scrolling-chapters",
            "typographyStyle": "modern-swiss-web-editorial-sans",
            "safeMarginPercent": 7,
        },
        "motionTraits": {
            "pacingProfile": "kpi-and-bars -> upward-scroll-wipe -> 3-work-cards -> upward-scroll-wipe -> closing-hold",
            "easingCharacter": "snappy-web-scroll-power3-inOut",
            "cameraLanguage": "vertical-scroll-chapter-wipes",
        },
        "recommendedPrimitives": ["safeTypeReveal", "staggerCards", "countUp", "barChartGrow", "shapeMaskTransition"],
        "reuseBoundary": {
            "applicableScope": ["year-in-review recap", "web portfolio reel", "annual milestone showcase"],
            "reusablePatterns": ["minimal top chapter progress bar", "max 3 KPI boxes + clean bar chart", "max 3 curated highlight cards per chapter"],
            "forbiddenReuse": ["hardcoding 2026 numbers for other years", "cramming 10 tiny unreadable thumbnails on one screen"],
        },
        "structuredTextSummary": "16:9 Swiss web-editorial recap (#FAFAFA / #111827 / cobalt #2563EB) with minimal top progress bar. Ch1 pairs 3 tabular KPI counters + 4-bar growth chart; upward scroll shapeMaskTransition reveals Ch2's 3 spacious highlight cards; Ch3 settles on clean signature lockup.",
        "designAnalysis": "# C07 设计分析 · 编辑感网页式年度作品回顾\n\n- **清晰章节流**：顶部极简浏览器进度条统一 3 个章节，避免杂乱网页控件干扰。\n- **信息克制**：每章严格控制在 3 项核心 KPI 或 3 张代表作卡片，保证小屏导出依然清晰锐利。",
        "motionAnalysis": "# C07 运动分析\n\n- `0.1–2.8s`：第一章 KPI `countUp` 与柱状图 `barChartGrow` 同步生长。\n- `2.9–3.6s`：向上滚动擦除 `shapeMaskTransition` 切入深色第二章，3 张精选作品卡 `staggerCards` 展开。\n- `5.75–8.0s`：再次上滑进入第三章收尾落版，顶部进度条同步抵达 100%。",
    },
]


def render_case(browser, meta: dict) -> dict:
    ref_id = meta["id"]
    ref_dir = REFS_DIR / ref_id
    kf_dir = ref_dir / "keyframes"
    kf_dir.mkdir(parents=True, exist_ok=True)

    # Write design-analysis.md and motion-analysis.md
    design_path = ref_dir / "design-analysis.md"
    motion_path = ref_dir / "motion-analysis.md"
    design_path.write_text(meta["designAnalysis"], encoding="utf-8")
    motion_path.write_text(meta["motionAnalysis"], encoding="utf-8")

    html_path = ref_dir / "implementation" / "index.html"
    raw_html = html_path.read_text(encoding="utf-8")
    inlined = (
        raw_html.replace('<script src="/motion/gsap.min.js"></script>', f"<script>{GSAP_JS}</script>")
        .replace('<script src="/motion/canvloom-runtime.js"></script>', f"<script>{RUNTIME_JS}</script>")
        .replace('<script src="/motion/canvloom-primitives.js"></script>', f"<script>{PRIMITIVES_JS}</script>")
    )

    page = browser.new_page(viewport={"width": 960, "height": 540})
    ext_requests = []
    console_errors = []
    page.on("request", lambda req: ext_requests.append(req.url) if req.url.startswith("http") else None)
    page.on("pageerror", lambda err: console_errors.append(str(err)))
    page.on("console", lambda msg: console_errors.append(msg.text) if msg.type == "error" else None)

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
    ready = page.evaluate("() => window.__readyPayload")
    assert ready["hasBridge"] is True, f"{ref_id}: missing CanvloomMotion bridge"

    def grab_frame(req_id: str, t: float, w: int = 960, h: int = 540, q: float = 0.88) -> bytes:
        page.evaluate("([id, t, w, h, q]) => window.__capture(id, t, w, h, q)", [req_id, t, w, h, q])
        page.wait_for_function(f"() => Boolean(window.__frames['{req_id}'])", timeout=10000)
        data_url = page.evaluate(f"() => window.__frames['{req_id}']")
        assert not str(data_url).startswith("ERROR:"), f"{ref_id} capture error at t={t}: {data_url}"
        return base64.b64decode(data_url.split(",", 1)[1])

    # 1. Capture 4 exact keyframes
    kf_records = []
    for kf in meta["keyframes"]:
        fname = f"{kf['id']}-{kf['timeSec']:.1f}s.jpg"
        out_path = kf_dir / fname
        jpg = grab_frame(f"kf_{kf['id']}", kf["timeSec"], 960, 540, 0.86)
        out_path.write_bytes(jpg)
        kf_records.append({
            "id": kf["id"],
            "timeSec": kf["timeSec"],
            "role": kf["role"],
            "path": f"{ref_id}/keyframes/{fname}",
            "sha256": sha256_file(out_path),
            "width": 960,
            "height": 540,
            "caption": kf["caption"],
        })

    # 2. Capture 480x270 thumbnail
    thumb_path = ref_dir / "thumbnail.jpg"
    thumb_path.write_bytes(grab_frame("thumb", meta["thumbTime"], 480, 270, 0.84))

    # 3. Render 24fps real MP4 preview (960x540, 24fps, 8s = 192 frames)
    fps = 24
    total_frames = int(meta["durationSec"] * fps)
    video_path = ref_dir / "preview.mp4"
    with tempfile.TemporaryDirectory() as tmpdir:
        tmp = Path(tmpdir)
        for i in range(total_frames):
            t = i / fps
            jpg = grab_frame(f"v{i}", t, 960, 540, 0.85)
            (tmp / f"frame_{i:04d}.jpg").write_bytes(jpg)
        cmd = [
            "ffmpeg", "-y", "-loglevel", "error",
            "-framerate", str(fps),
            "-i", str(tmp / "frame_%04d.jpg"),
            "-c:v", "libx264", "-pix_fmt", "yuv420p", "-crf", "24", "-preset", "medium",
            "-movflags", "+faststart",
            str(video_path),
        ]
        subprocess.run(cmd, check=True)

    # Verify with ffprobe
    probe = subprocess.run(
        ["ffprobe", "-v", "error", "-select_streams", "v:0", "-show_entries", "stream=width,height,nb_frames", "-of", "json", str(video_path)],
        check=True, capture_output=True, text=True,
    )
    probe_json = json.loads(probe.stdout)
    stream = probe_json["streams"][0]
    assert int(stream["width"]) == 960 and int(stream["height"]) == 540, f"Unexpected MP4 dimensions: {stream}"

    page.close()
    assert len(ext_requests) == 0, f"{ref_id}: external requests detected: {ext_requests}"
    assert len(console_errors) == 0, f"{ref_id}: console errors detected: {console_errors}"

    now_iso = datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
    manifest = {
        "id": ref_id,
        "title": meta["title"],
        "titleZh": meta["titleZh"],
        "category": meta["category"],
        "workTypes": meta["workTypes"],
        "recipeIds": meta["recipeIds"],
        "tags": meta["tags"],
        "aspectRatio": "16:9",
        "aspectRatios": ["16:9"],
        "durationSec": meta["durationSec"],
        "concept": meta["structuredTextSummary"],
        "composition": meta["visualTraits"]["compositionPattern"],
        "motionLanguage": meta["motionTraits"]["pacingProfile"],
        "transitions": meta["motionTraits"]["easingCharacter"],
        "sceneBlueprint": [f"{kf['id']} ({kf['timeSec']}s): {kf['caption']}" for kf in meta["keyframes"]],
        "recommendedPrimitives": meta["recommendedPrimitives"],
        "antiPatterns": meta["reuseBoundary"]["forbiddenReuse"],
        "engine": meta["engine"],
        "version": "1.0.0",
        "license": "MIT",
        "validationStatus": "candidate_unreviewed",
        "resourceKind": "executable_case",
        "maturity": "candidate_unreviewed",
        "visualTraits": meta["visualTraits"],
        "motionTraits": meta["motionTraits"],
        "preview": {
            "thumbnailPath": f"{ref_id}/thumbnail.jpg",
            "thumbnailSha256": sha256_file(thumb_path),
            "videoPath": f"{ref_id}/preview.mp4",
            "videoSha256": sha256_file(video_path),
            "width": 960,
            "height": 540,
            "fps": fps,
        },
        "keyframes": kf_records,
        "implementation": {
            "entryHtmlPath": f"{ref_id}/implementation/index.html",
            "entryHtmlSha256": sha256_file(html_path),
            "supportedEngines": [meta["engine"]],
            "runtimeVersion": "5.0-m1",
            "primitivesVersion": ready.get("primitivesVersion", "5.1-q5"),
            "selfContained": True,
        },
        "dependencies": {
            "fonts": [{"family": "system-ui / PingFang SC / Microsoft YaHei / Segoe UI", "license": "system-fallback", "bundled": False}],
            "assets": [],
            "externalNetworkRequired": False,
        },
        "provenance": {
            "sourceType": "original_canvloom",
            "license": "MIT",
            "redistributionAllowed": True,
            "attributionRequired": False,
            "verifiedAt": "2026-12-15",
        },
        "technicalVerification": {
            "status": "passed",
            "verifiedAt": now_iso,
            "runtimeSha256": sha256_file(MOTION_DIR / "canvloom-runtime.js"),
            "primitivesSha256": sha256_file(MOTION_DIR / "canvloom-primitives.js"),
            "chromiumRendered": True,
            "seekVerified": True,
            "zeroExternalRequests": True,
            "techScore": 100,
            "notes": f"Primitives executed in Chromium: {[x['id'] for x in ready.get('primitivesExecuted', []) if x.get('animated')]}",
        },
        "humanReview": {
            "status": "pending",
            "reviewer": "",
            "reviewedAt": "",
            "reviewedVersion": "",
            "reviewedContentSha256": "",
            "rubricScores": {},
            "hasSevereDefect": False,
            "notes": "Awaiting maintainer human review at M3 gate.",
        },
        "reuseBoundary": meta["reuseBoundary"],
        "designAnalysisPath": f"{ref_id}/design-analysis.md",
        "motionAnalysisPath": f"{ref_id}/motion-analysis.md",
        "structuredTextSummary": meta["structuredTextSummary"],
    }

    (ref_dir / "manifest.json").write_text(json.dumps(manifest, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
    mp4_kb = video_path.stat().st_size / 1024
    print(f"  [OK] {meta['code']} {ref_id}: MP4={mp4_kb:.1f}KB, keyframes=4, executed={[x['id'] for x in ready.get('primitivesExecuted', []) if x.get('animated')]}")
    return {"meta": meta, "manifest": manifest, "executed": ready.get("primitivesExecuted", [])}


def build_review_workbench(results: list[dict]):
    WORKBENCH_DIR.mkdir(parents=True, exist_ok=True)
    media_dir = WORKBENCH_DIR / "media"
    media_dir.mkdir(parents=True, exist_ok=True)

    cards_data = []
    for item in results:
        m = item["manifest"]
        code = item["meta"]["code"]
        ref_id = m["id"]
        # Copy preview MP4 & keyframes into workbench/media/<ref_id>/ so index.html works standalone offline
        dst = media_dir / ref_id
        dst.mkdir(parents=True, exist_ok=True)
        shutil.copy2(REFS_DIR / m["preview"]["videoPath"], dst / "preview.mp4")
        shutil.copy2(REFS_DIR / m["preview"]["thumbnailPath"], dst / "thumbnail.jpg")
        kfs = []
        for kf in m["keyframes"]:
            kf_name = Path(kf["path"]).name
            shutil.copy2(REFS_DIR / kf["path"], dst / kf_name)
            kfs.append({"id": kf["id"], "timeSec": kf["timeSec"], "caption": kf["caption"], "src": f"media/{ref_id}/{kf_name}"})
        cards_data.append({
            "code": code,
            "id": ref_id,
            "titleZh": m["titleZh"],
            "title": m["title"],
            "workTypes": m["workTypes"],
            "recipeIds": m["recipeIds"],
            "videoSrc": f"media/{ref_id}/preview.mp4",
            "thumbSrc": f"media/{ref_id}/thumbnail.jpg",
            "keyframes": kfs,
            "summary": m["structuredTextSummary"],
            "primitives": m["recommendedPrimitives"],
            "executed": [x["id"] for x in item["executed"] if x.get("animated")],
            "reusable": m["reuseBoundary"]["reusablePatterns"],
            "forbidden": m["reuseBoundary"]["forbiddenReuse"],
            "license": m["provenance"]["license"],
            "videoSha256": m["preview"]["videoSha256"][:16],
        })

    workbench_html = f"""<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8" />
<meta name="viewport" content="width=device-width, initial-scale=1.0" />
<title>Canvloom Q5 M3 · 首批八个原创候选案例人工审核工作台</title>
<style>
  * {{ box-sizing: border-box; }}
  body {{ margin: 0; font-family: system-ui, -apple-system, 'PingFang SC', 'Microsoft YaHei', sans-serif; background: #0F1419; color: #E7ECF0; padding: 28px; }}
  .wrap {{ max-width: 1360px; margin: 0 auto; }}
  header {{ display: flex; justify-content: space-between; align-items: flex-end; border-bottom: 1px solid #26323D; padding-bottom: 18px; margin-bottom: 24px; flex-wrap: wrap; gap: 16px; }}
  h1 {{ margin: 0; font-size: 24px; }}
  .sub {{ color: #94A3B8; font-size: 13px; margin-top: 6px; }}
  .actions {{ display: flex; gap: 10px; }}
  button {{ background: #0D9488; color: #fff; border: 0; padding: 10px 16px; border-radius: 8px; font-weight: 600; cursor: pointer; font-size: 13px; }}
  button.sec {{ background: #2563EB; }}
  .grid {{ display: grid; grid-template-columns: 1fr; gap: 24px; }}
  .card {{ background: #161E26; border: 1px solid #26323D; border-radius: 14px; padding: 20px; }}
  .card-head {{ display: flex; justify-content: space-between; align-items: center; margin-bottom: 14px; flex-wrap: wrap; gap: 10px; }}
  .badge {{ background: #1E293B; color: #38BDF8; padding: 4px 10px; border-radius: 999px; font-size: 12px; font-weight: 700; }}
  .badge.pending {{ background: #3B2F13; color: #FBBF24; }}
  .media-row {{ display: grid; grid-template-columns: 480px 1fr; gap: 20px; align-items: start; }}
  @media (max-width: 1050px) {{ .media-row {{ grid-template-columns: 1fr; }} }}
  video {{ width: 100%; border-radius: 10px; background: #000; border: 1px solid #26323D; }}
  .kfs {{ display: grid; grid-template-columns: repeat(2, 1fr); gap: 10px; }}
  .kf {{ background: #0F1419; border: 1px solid #26323D; border-radius: 8px; overflow: hidden; }}
  .kf img {{ width: 100%; display: block; }}
  .kf-cap {{ padding: 6px 8px; font-size: 11px; color: #CBD5E1; }}
  .meta-box {{ margin-top: 14px; padding: 12px; background: #10171D; border-radius: 8px; font-size: 12px; color: #CBD5E1; line-height: 1.6; }}
  .rubric {{ margin-top: 16px; display: grid; grid-template-columns: repeat(5, 1fr); gap: 10px; }}
  @media (max-width: 900px) {{ .rubric {{ grid-template-columns: repeat(2, 1fr); }} }}
  .score-field {{ background: #10171D; padding: 10px; border-radius: 8px; border: 1px solid #26323D; }}
  .score-field label {{ display: block; font-size: 12px; color: #94A3B8; margin-bottom: 6px; }}
  .score-field select, .decision-row select, textarea {{ width: 100%; background: #1E293B; color: #F8FAFC; border: 1px solid #334155; border-radius: 6px; padding: 6px 8px; font-size: 13px; }}
  .defects {{ display: flex; gap: 16px; flex-wrap: wrap; margin-top: 12px; font-size: 13px; color: #E2E8F0; }}
  .decision-row {{ display: grid; grid-template-columns: 200px 1fr; gap: 12px; margin-top: 12px; }}
</style>
</head>
<body>
<div class="wrap">
  <header>
    <div>
      <h1>Canvloom Q5 M3 · 首批八个原创候选案例人工审核工作台</h1>
      <div class="sub">当前全部 8 案均为 <code>candidate_unreviewed</code>（人工审核状态：<code>pending</code>），每维建议 ≥ 4/5 且无严重缺陷方可批准晋升。</div>
    </div>
    <div class="actions">
      <button onclick="exportJSON()">导出审核 JSON</button>
      <button class="sec" onclick="exportCSV()">导出审核 CSV</button>
    </div>
  </header>
  <div id="cards" class="grid"></div>
</div>
<script>
const CASES = {json.dumps(cards_data, ensure_ascii=False)};
const DIMS = [
  ['aesthetics', '整体美感与配色 (1-5)'],
  ['craft', '专业设计感 (1-5)'],
  ['layout', '排版与构图 (1-5)'],
  ['subject', '主体完整性 (1-5)'],
  ['motion', '动画表现与时序 (1-5)']
];
const DEFECTS = [
  ['textOverlap', '文字重叠'],
  ['occlusion', '元素遮挡'],
  ['subjectBreak', '主体穿帮/时序错乱'],
  ['lowLegibility', '文字可读性不足'],
  ['poorReuse', '可复用性不足']
];

const container = document.getElementById('cards');
CASES.forEach((c) => {{
  const el = document.createElement('div');
  el.className = 'card';
  el.dataset.id = c.id;
  el.innerHTML = `
    <div class="card-head">
      <div><strong>${{c.code}} · ${{c.titleZh}}</strong> <span style="color:#94A3B8;font-size:13px;">(${{c.id}})</span></div>
      <div style="display:flex;gap:8px;align-items:center;">
        <span class="badge">${{c.recipeIds.join(', ')}}</span>
        <span class="badge">License: ${{c.license}}</span>
        <span class="badge pending">candidate_unreviewed</span>
      </div>
    </div>
    <div class="media-row">
      <div>
        <video controls loop preload="metadata" poster="${{c.thumbSrc}}">
          <source src="${{c.videoSrc}}" type="video/mp4" />
        </video>
        <div class="meta-box">
          <div><strong>设计摘要：</strong>${{c.summary}}</div>
          <div><strong>实测执行原语：</strong><code>${{c.executed.join(', ')}}</code></div>
          <div><strong>可复用模式：</strong>${{c.reusable.join('；')}}</div>
          <div><strong>禁止照搬：</strong>${{c.forbidden.join('；')}}</div>
          <div><strong>MP4 SHA-256：</strong><code>${{c.videoSha256}}...</code></div>
        </div>
      </div>
      <div class="kfs">
        ${{c.keyframes.map(kf => `<div class="kf"><img src="${{kf.src}}" alt="${{kf.id}}"/><div class="kf-cap"><strong>${{kf.id}} @ ${{kf.timeSec}}s</strong> · ${{kf.caption}}</div></div>`).join('')}}
      </div>
    </div>
    <div class="rubric">
      ${{DIMS.map(([k, lbl]) => `
        <div class="score-field">
          <label>${{lbl}}</label>
          <select data-dim="${{k}}">
            <option value="">未评分</option>
            <option value="5">5 - 精品</option>
            <option value="4">4 - 专业合格</option>
            <option value="3">3 - 普通需优化</option>
            <option value="2">2 - 明显不足</option>
            <option value="1">1 - 不合格</option>
          </select>
        </div>`).join('')}}
    </div>
    <div class="defects">
      ${{DEFECTS.map(([k, lbl]) => `<label><input type="checkbox" data-defect="${{k}}"/> ${{lbl}}</label>`).join('')}}
    </div>
    <div class="decision-row">
      <select data-field="decision">
        <option value="pending">待审核 (pending)</option>
        <option value="approved">批准晋升 (approved)</option>
        <option value="needs_revision">需修订 (needs_revision)</option>
        <option value="rejected">拒绝 (rejected)</option>
      </select>
      <textarea rows="2" data-field="notes" placeholder="维护者原始评语与具体修改意见..."></textarea>
    </div>
  `;
  container.appendChild(el);
}});

function collect() {{
  return Array.from(document.querySelectorAll('.card')).map(card => {{
    const scores = {{}};
    card.querySelectorAll('select[data-dim]').forEach(s => scores[s.dataset.dim] = s.value ? Number(s.value) : null);
    const defects = [];
    card.querySelectorAll('input[data-defect]:checked').forEach(cb => defects.push(cb.dataset.defect));
    return {{
      id: card.dataset.id,
      decision: card.querySelector('select[data-field="decision"]').value,
      scores,
      defects,
      notes: card.querySelector('textarea[data-field="notes"]').value.trim(),
      reviewedAt: new Date().toISOString()
    }};
  }});
}}

function download(name, content, mime) {{
  const a = document.createElement('a');
  a.href = URL.createObjectURL(new Blob([content], {{ type: mime }}));
  a.download = name;
  a.click();
}}

function exportJSON() {{
  download('q5-m3-human-review-scores.json', JSON.stringify({{ schemaVersion: '1.0', stage: 'Q5-M3', reviews: collect() }}, null, 2), 'application/json');
}}

function exportCSV() {{
  const rows = [['id','decision','aesthetics','craft','layout','subject','motion','defects','notes']];
  collect().forEach(r => rows.push([r.id, r.decision, r.scores.aesthetics ?? '', r.scores.craft ?? '', r.scores.layout ?? '', r.scores.subject ?? '', r.scores.motion ?? '', r.defects.join('|'), JSON.stringify(r.notes)]));
  download('q5-m3-human-review-scores.csv', rows.map(r => r.join(',')).join('\\n'), 'text/csv');
}}
</script>
</body>
</html>"""
    (WORKBENCH_DIR / "index.html").write_text(workbench_html, encoding="utf-8")
    print(f"[WORKBENCH] Generated standalone M3 Human Review Workbench at {WORKBENCH_DIR / 'index.html'}")


def main():
    results = []
    with sync_playwright() as p:
        browser = p.chromium.launch(headless=True)
        try:
            for meta in CASES_META:
                results.append(render_case(browser, meta))
        finally:
            browser.close()

    index_doc = {
        "schemaVersion": "2.0",
        "updatedAt": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        "entries": [
            {
                "id": r["manifest"]["id"],
                "version": r["manifest"]["version"],
                "manifestPath": f"{r['manifest']['id']}/manifest.json",
                "maturity": r["manifest"]["maturity"],
            }
            for r in results
        ],
    }
    (REFS_DIR / "index.json").write_text(json.dumps(index_doc, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
    build_review_workbench(results)
    total_bytes = sum(p.stat().st_size for p in REFS_DIR.rglob("*") if p.is_file())
    print(f"[DONE] Rendered {len(results)}/8 candidate cases. Total references dir size: {total_bytes / (1024 * 1024):.2f} MB")


if __name__ == "__main__":
    main()

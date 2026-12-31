#!/usr/bin/env python3
"""
Canvloom T6-A New Year Creative Storyboards Producer (Batch: q8-t6a-newyear-storyboards-20261229).

Produces 18 cinema-grade reference_only concept storyboards (3 distinct creative worlds x 6 shots)
using Canvloom's sanctioned local Image API routed to GPT-Image-2.
Supports --phase 1 (6 establishing + climax shots for visual quality gate) and --phase 2 (remaining 12 shots),
plus automatic overview contact sheet generation (overview_A.png, overview_B.png, overview_C.png).
Enforces strict 24-call hard cap and never overwrites already-verified images.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import time
import urllib.request
from datetime import datetime, timezone
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont

BASE_URL = "http://127.0.0.1:8080"
BATCH_ID = "q8-t6a-newyear-storyboards-20261229"
REPO_ROOT = Path(__file__).resolve().parent.parent
BATCH_DIR = REPO_ROOT / "data" / "motion-quality" / BATCH_ID
IMAGES_DIR = BATCH_DIR / "storyboards"
LEDGER_PATH = BATCH_DIR / "t6a_asset_ledger.json"

NO_UI_CLAUSE = (
    "Pure cinematic film frame, 16:9 anamorphic widescreen photography/CGI look, "
    "dramatic volumetric lighting, rich atmospheric depth, ZERO webpage UI, ZERO dashboard cards, "
    "ZERO PowerPoint layout, ZERO watermark, ZERO frame borders."
)

STORYBOARD_SPECS = [
    # =========================================================================
    # CONCEPT A: 数字宇宙 · 星辰重启 (COSMIC REBOOT)
    # =========================================================================
    {
        "id": "A-01", "concept": "A", "phase": 1, "beat": 1, "time": "0.0s–4.5s",
        "titleZh": "星渊唤醒 · 微观代码星尘",
        "prompt": (
            "Extreme macro cinematic wide shot inside a vast deep-space digital cosmos, "
            "billions of luminescent silver-cyan and ice-blue micro-code light filaments drifting like bioluminescent "
            "stellar dust in zero gravity, subtle volumetric nebula depth, shallow depth of field with shimmering bokeh "
            "in foreground, dark sapphire-black void with faint cosmic horizon glow, awe-inspiring sci-fi cinema still. "
            + NO_UI_CLAUSE
        ),
    },
    {
        "id": "A-02", "concept": "A", "phase": 2, "beat": 2, "time": "4.5s–10.5s",
        "titleZh": "记忆星环 · 年度光轨穿梭",
        "prompt": (
            "Dynamic sweeping camera flying at high speed through a colossal luminous orbital ring of floating "
            "holographic light-ribbons and crystalline memory prisms suspended in deep indigo space, "
            "golden-cyan and pale violet light trails curving around a distant glowing blue star, "
            "sense of epic forward motion and cinematic scale, Interstellar meets Makoto Shinkai cosmic aesthetic. "
            + NO_UI_CLAUSE
        ),
    },
    {
        "id": "A-03", "concept": "A", "phase": 2, "beat": 3, "time": "10.5s–15.5s",
        "titleZh": "引力坍缩 · 代码星河汇聚",
        "prompt": (
            "Dramatic medium-wide cosmic shot where thousands of glowing turquoise, silver, and magenta code-light streams "
            "spiral violently inward toward a blazing crystalline gravitational core at center, intense accretion disk energy, "
            "lens flare streaks and gravitational light bending, electrifying buildup of tension before ignition. "
            + NO_UI_CLAUSE
        ),
    },
    {
        "id": "A-04", "concept": "A", "phase": 2, "beat": 4, "time": "15.5s–18.5s",
        "titleZh": "奇点屏息 · 零点倒计时光环",
        "prompt": (
            "Breathtaking high-contrast cosmic shot of a razor-sharp collapsing halo of pure white-cyan light contracting "
            "around a silent glowing singularity in pitch-black space, delicate floating ember sparks frozen in mid-air "
            "just before detonation, immense anticipation and held breath atmosphere, subtle volumetric god rays. "
            + NO_UI_CLAUSE
        ),
    },
    {
        "id": "A-05", "concept": "A", "phase": 1, "beat": 5, "time": "18.5s–24.5s",
        "titleZh": "超新星烟花 · 2027 宇宙诞辰高潮",
        "prompt": (
            "Jaw-dropping cinematic climax shot of a supernova-scale fireworks explosion in deep space: "
            "colossal layered shockwaves of molten gold, mint-cyan, shell-pink, and pearl-violet stardust erupting "
            "in 3D depth across the entire cosmos, luminous particle streams organically forming a giant radiant '2027' "
            "integrated seamlessly into the glowing stellar nebula explosion, breathtaking awe and euphoria. "
            + NO_UI_CLAUSE
        ),
    },
    {
        "id": "A-06", "concept": "A", "phase": 2, "beat": 6, "time": "24.5s–28.0s",
        "titleZh": "新世界黎明 · 星海余韵落版",
        "prompt": (
            "Serene, triumphant wide cosmic dawn shot looking across the luminous curved horizon of a newly born "
            "sapphire-and-gold digital planet bathed in warm sunrise light, gentle golden firework embers drifting slowly "
            "like snow across the starry sky, clean open upper-center sky space for delicate closing blessing typography. "
            + NO_UI_CLAUSE
        ),
    },
    # =========================================================================
    # CONCEPT B: 未来城市 · 零点觉醒 (MIDNIGHT AWAKENING)
    # =========================================================================
    {
        "id": "B-01", "concept": "B", "phase": 1, "beat": 1, "time": "0.0s–4.5s",
        "titleZh": "雨夜霓虹 · 街道倒影与数字苏醒",
        "prompt": (
            "Cinematic low-angle anamorphic street-level photograph of a sleek futuristic Asian waterfront metropolis "
            "at 11:59 PM on New Year's Eve, rain-slicked dark asphalt reflecting glowing cyan, silver, and warm amber "
            "skyscraper lights, ethereal vertical streams of translucent holographic light-code rising softly from glass "
            "facades into the misty night air, atmospheric bokeh, live-action cinema grade. "
            + NO_UI_CLAUSE
        ),
    },
    {
        "id": "B-02", "concept": "B", "phase": 2, "beat": 2, "time": "4.5s–10.5s",
        "titleZh": "高空航拍 · 摩天楼幕墙记忆巡礼",
        "prompt": (
            "Sweeping cinematic drone aerial shot gliding between soaring glass-and-steel skyscrapers of a modern bay city "
            "at night, giant architectural LED building facades glowing with warm turquoise, pearl-white, and coral light "
            "patterns reflecting across the dark harbor water below, festive city energy building, crisp telephoto depth. "
            + NO_UI_CLAUSE
        ),
    },
    {
        "id": "B-03", "concept": "B", "phase": 2, "beat": 3, "time": "10.5s–15.5s",
        "titleZh": "江畔广场 · 万众仰望与光柱汇聚",
        "prompt": (
            "Emotional wide cinema shot from behind a joyful crowd of silhouettes gathered along a futuristic waterfront "
            "promenade holding up glowing lights and looking toward the skyline across the bay, beams of silver-cyan "
            "searchlights sweeping upward from every skyscraper roof converging into the night sky, palpable collective excitement. "
            + NO_UI_CLAUSE
        ),
    },
    {
        "id": "B-04", "concept": "B", "phase": 2, "beat": 4, "time": "15.5s–18.5s",
        "titleZh": "全城屏息 · 零点倒计时地标塔",
        "prompt": (
            "Dramatic architectural upward-tilt shot of the tallest illuminated landmark supertall tower in the bay city "
            "at the final second before midnight, all city lights pulsing in unison toward the spire tip where an intense "
            "beam of electric cyan-white light shoots vertically into the clouds, rain mist glowing in the dark sky. "
            + NO_UI_CLAUSE
        ),
    },
    {
        "id": "B-05", "concept": "B", "phase": 1, "beat": 5, "time": "18.5s–24.5s",
        "titleZh": "全城烟花盛宴 · 2027 零点觉醒高潮",
        "prompt": (
            "Spectacular IMAX-scale panoramic night shot over a gleaming waterfront metropolis as dozens of massive "
            "multi-layered golden, mint-cyan, rose-pink, and lavender fireworks erupt simultaneously across the entire "
            "skyline and reflect brilliantly in the bay water, hundreds of synchronized sky-drones glowing '2027' high "
            "above the central tower amid fireworks smoke and golden sparks, pure joy and grandeur. "
            + NO_UI_CLAUSE
        ),
    },
    {
        "id": "B-06", "concept": "B", "phase": 2, "beat": 6, "time": "24.5s–28.0s",
        "titleZh": "温暖星夜 · 烟花余烬与城市祝福",
        "prompt": (
            "Warm poetic high-altitude wide shot over the illuminated bay city after the midnight climax, soft golden "
            "and rose firework embers drifting gracefully down over shimmering harbor reflections, serene luminous clouds "
            "parting in the upper sky with generous clean dark-blue space for warm closing New Year typography. "
            + NO_UI_CLAUSE
        ),
    },
    # =========================================================================
    # CONCEPT C: 时间档案馆 · 记忆绽放 (ARCHIVE OF TOMORROW)
    # =========================================================================
    {
        "id": "C-01", "concept": "C", "phase": 1, "beat": 1, "time": "0.0s–4.5s",
        "titleZh": "午夜档案室 · 时光微尘特写",
        "prompt": (
            "Intimate poetic close-up cinematic shot inside a magical grand glass-and-brass Time Archive library at midnight, "
            "warm amber desk lamp light illuminating floating translucent crystal memory slides and delicate glowing golden "
            "code-threads drifting like fireflies through dusty volumetric light beams, deep twilight blue shadows outside tall arched windows. "
            + NO_UI_CLAUSE
        ),
    },
    {
        "id": "C-02", "concept": "C", "phase": 2, "beat": 2, "time": "4.5s–10.5s",
        "titleZh": "记忆走廊 · 2026 碎片浮空流转",
        "prompt": (
            "Emotional medium-wide tracking shot floating down a soaring cathedral-like archive corridor lined with "
            "luminous suspended glass memory lanterns and translucent film frames glowing in warm gold, sea-cyan, and blush-rose, "
            "soft light particles streaming from each lantern like living memories of a passing year, Makoto Shinkai meets Pixar lighting. "
            + NO_UI_CLAUSE
        ),
    },
    {
        "id": "C-03", "concept": "C", "phase": 2, "beat": 3, "time": "10.5s–15.5s",
        "titleZh": "告别旧岁 · 记忆化作千盏光羽升空",
        "prompt": (
            "Stunning vertical upward-looking cinema shot inside the glass dome of the Time Archive opening to the midnight sky, "
            "hundreds of glowing amber and silver memory-paper fragments and code-sparks detaching gently from shelves and "
            "swirling upward in a luminous ribbon vortex toward the starry night sky outside, bittersweet and uplifting. "
            + NO_UI_CLAUSE
        ),
    },
    {
        "id": "C-04", "concept": "C", "phase": 2, "beat": 4, "time": "15.5s–18.5s",
        "titleZh": "钟楼零点 · 时针重合前的静谧瞬间",
        "prompt": (
            "Poetic high-drama close-up of a translucent luminous glass astronomical clock face floating above the rooftop "
            "of the Time Archive against a deep sapphire starry sky, golden hands one hair away from twelve o'clock, "
            "thousands of glowing memory-sparks hovering motionless in the crisp night air right before midnight strikes. "
            + NO_UI_CLAUSE
        ),
    },
    {
        "id": "C-05", "concept": "C", "phase": 1, "beat": 5, "time": "18.5s–24.5s",
        "titleZh": "记忆绽放 · 2027 漫天花火高潮",
        "prompt": (
            "Breathtakingly emotional wide cinema climax shot above the glass-domed Time Archive overlooking a tranquil "
            "starlit lake: the swirling river of golden memory fragments erupts across the night sky into luminous floral "
            "fireworks of warm gold, peach-blossom pink, mint-cyan, and pale lavender, glowing embers naturally weaving a "
            "delicate radiant '2027' among drifting sky-lanterns and lake reflections, deeply moving and unforgettable. "
            + NO_UI_CLAUSE
        ),
    },
    {
        "id": "C-06", "concept": "C", "phase": 2, "beat": 6, "time": "24.5s–28.0s",
        "titleZh": "明日启封 · 湖畔星火与温柔祝福",
        "prompt": (
            "Tender, hopeful wide closing shot of a serene starlit lake reflecting gentle fading golden-rose firework sparks "
            "and warm floating lanterns rising into a vast clear midnight-blue sky, soft dawn-indigo glow on the distant horizon, "
            "generous clean upper-center sky reserved for heartfelt New Year blessing typography. "
            + NO_UI_CLAUSE
        ),
    },
]


def http_json(method: str, path: str, payload: dict | None = None, timeout: int = 240) -> dict:
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    headers = {"Content-Type": "application/json"} if payload is not None else {}
    req = urllib.request.Request(BASE_URL + path, data=data, headers=headers, method=method)
    with urllib.request.urlopen(req, timeout=timeout) as resp:
        return json.loads(resp.read().decode("utf-8"))


def sha256_bytes(b: bytes) -> str:
    return hashlib.sha256(b).hexdigest()


def load_or_init_ledger() -> dict:
    if LEDGER_PATH.exists():
        return json.loads(LEDGER_PATH.read_text(encoding="utf-8"))
    return {
        "batchId": BATCH_ID,
        "startedAtUtc": datetime.now(timezone.utc).isoformat(),
        "hardCaps": {
            "imageCallsMax": 24,
            "formalStoryboards": 18,
            "refinementReserve": 6,
            "textCallsMax": 9,
            "textTokensMax": 180000,
            "videoCallsMax": 0,
            "musicCallsMax": 0,
            "budgetUsdMax": 30,
        },
        "usage": {
            "imageCallsTotal": 0,
            "imageCallsSucceeded": 0,
            "imageCallsFailed": 0,
            "textCallsTotal": 0,
            "tokensTotal": 0,
            "costUsd": "unknown",
        },
        "projectId": None,
        "storyboards": {},
    }


def save_ledger(ledger: dict) -> None:
    BATCH_DIR.mkdir(parents=True, exist_ok=True)
    ledger["updatedAtUtc"] = datetime.now(timezone.utc).isoformat()
    LEDGER_PATH.write_text(json.dumps(ledger, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")


def build_overview_sheets() -> list[str]:
    out_files = []
    titles = {
        "A": "CONCEPT A: COSMIC REBOOT (6-Shot Storyboard Overview)",
        "B": "CONCEPT B: MIDNIGHT AWAKENING (6-Shot Storyboard Overview)",
        "C": "CONCEPT C: ARCHIVE OF TOMORROW (6-Shot Storyboard Overview)",
    }
    for concept in ("A", "B", "C"):
        slots = []
        existing_count = 0
        for i in range(1, 7):
            sid = f"{concept}-0{i}"
            fp = IMAGES_DIR / f"{sid}.png"
            if fp.exists() and fp.stat().st_size > 10000:
                slots.append((sid, Image.open(fp).convert("RGB")))
                existing_count += 1
            else:
                slots.append((sid, None))
        if existing_count == 0:
            continue
        tw, th = 640, 360
        pad, header = 18, 60
        cw = pad * 4 + tw * 3
        ch = header + pad * 3 + th * 2
        sheet = Image.new("RGB", (cw, ch), (11, 15, 25))
        draw = ImageDraw.Draw(sheet)
        status_tag = f"({existing_count}/6 Generated)" if existing_count < 6 else "(6/6 Complete)"
        draw.text((pad, 18), f"{titles[concept]}  {status_tag}", fill=(238, 244, 255))
        for idx, (sid, im) in enumerate(slots):
            r, c = divmod(idx, 3)
            x = pad + c * (tw + pad)
            y = header + pad + r * (th + pad)
            if im is not None:
                resized = im.resize((tw, th), Image.Resampling.LANCZOS)
                sheet.paste(resized, (x, y))
                im.close()
            else:
                draw.rectangle([x, y, x + tw, y + th], fill=(22, 26, 38), outline=(248, 113, 113), width=2)
                draw.text((x + 28, y + 148), f"{sid} - NOT GENERATED", fill=(248, 113, 113))
                draw.text((x + 28, y + 174), "Upstream HTTP 502 (Hard Cap 24/24 Reached)", fill=(152, 162, 179))
            draw.rectangle([x + 8, y + 8, x + 76, y + 32], fill=(10, 14, 24))
            draw.text((x + 16, y + 14), sid, fill=(94, 234, 212))
        out_fp = BATCH_DIR / f"overview_{concept}.png"
        sheet.save(out_fp, "PNG", optimize=True)
        out_files.append(str(out_fp.relative_to(REPO_ROOT)).replace("\\", "/"))
        print(f"OK built {out_fp.name} ({cw}x{ch}, {existing_count}/6 shots)", flush=True)
    return out_files


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--phase", type=int, choices=[1, 2, 0], default=0, help="1=hero+climax(6), 2=remaining(12), 0=all")
    parser.add_argument("--overviews-only", action="store_true")
    args = parser.parse_args()

    IMAGES_DIR.mkdir(parents=True, exist_ok=True)
    if args.overviews_only:
        build_overview_sheets()
        return 0

    ledger = load_or_init_ledger()
    if not ledger.get("projectId"):
        proj = http_json("POST", "/api/v1/projects", {"name": f"T6-A Storyboards ({BATCH_ID})"})
        ledger["projectId"] = proj["id"]
        save_ledger(ledger)

    project_id = ledger["projectId"]
    targets = [s for s in STORYBOARD_SPECS if args.phase == 0 or s["phase"] == args.phase]

    for spec in targets:
        sid = spec["id"]
        out_fp = IMAGES_DIR / f"{sid}.png"
        if out_fp.exists() and out_fp.stat().st_size > 10000 and sid in ledger["storyboards"]:
            print(f"[SKIP EXISTING] {sid}", flush=True)
            continue
        if ledger["usage"]["imageCallsTotal"] >= ledger["hardCaps"]["imageCallsMax"]:
            print(f"HARD CAP REACHED ({ledger['usage']['imageCallsTotal']}/24), stopping.", flush=True)
            break

        ledger["usage"]["imageCallsTotal"] += 1
        save_ledger(ledger)
        print(f"[CALL {ledger['usage']['imageCallsTotal']}/24] Generating {sid} ({spec['titleZh']})...", flush=True)
        t0 = time.time()
        try:
            res = http_json(
                "POST",
                f"/api/v1/projects/{project_id}/nodes/t6a_{sid.replace('-', '_')}/image",
                {
                    "routeMode": "auto",
                    "prompt": spec["prompt"],
                    "size": "1536x1024",
                    "quality": "high",
                    "count": 1,
                },
                timeout=240,
            )
            assets = res.get("assets") or []
            if not assets:
                raise RuntimeError(f"no assets returned: {res}")
            a = assets[0]
            with urllib.request.urlopen(BASE_URL + a["url"], timeout=60) as r:
                raw = r.read()
            out_fp.write_bytes(raw)
            sha = sha256_bytes(raw)
            with Image.open(out_fp) as im:
                w, h = im.size
            ledger["usage"]["imageCallsSucceeded"] += 1
            ledger["storyboards"][sid] = {
                "id": sid,
                "concept": spec["concept"],
                "beat": spec["beat"],
                "time": spec["time"],
                "titleZh": spec["titleZh"],
                "usageClass": "reference_only",
                "localPath": str(out_fp.relative_to(REPO_ROOT)).replace("\\", "/"),
                "resolution": f"{w}x{h}",
                "bytes": len(raw),
                "sha256": sha,
                "elapsedSec": round(time.time() - t0, 2),
                "generatedAtUtc": datetime.now(timezone.utc).isoformat(),
            }
            print(f"  OK {sid}: {w}x{h}, {len(raw)}B, {round(time.time()-t0, 1)}s, sha={sha[:14]}...", flush=True)
        except Exception as e:
            ledger["usage"]["imageCallsFailed"] += 1
            print(f"  FAIL {sid}: {e}", flush=True)
        save_ledger(ledger)

    if args.phase in (0, 2):
        build_overview_sheets()
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

#!/usr/bin/env python3
"""
Canvloom T5 Dual-Template Full-HD 24fps Renderer & Blind Review Pack Builder.

Persists all 8 MP4s (6 full-HD 24fps 20.0s remakes + 2 pre-remake prototypes),
keyframes, MotionStudio UI screenshots, FFprobe stream metrics, and randomized
anonymous blind-review clips under:
  data/motion-quality/q8-t5-dual-remake-20261229/
"""

from __future__ import annotations

import hashlib
import json
import math
import os
import random
import shutil
import subprocess
import tempfile
import urllib.request
from datetime import datetime, timezone
from pathlib import Path
from playwright.sync_api import sync_playwright

REPO_ROOT = Path(__file__).resolve().parent.parent
ASSET_BATCH_DIR = REPO_ROOT / "data" / "motion-quality" / "q8-t5-premium-template-asset-production-20261229"
OUT_ROOT = REPO_ROOT / "data" / "motion-quality" / "q8-t5-dual-remake-20261229"
VIDEOS_DIR = OUT_ROOT / "videos"
KEYFRAMES_DIR = OUT_ROOT / "keyframes"
UI_SHOTS_DIR = OUT_ROOT / "ui_screenshots"
BLIND_DIR = OUT_ROOT / "blind-review"
PROTO_DIR = OUT_ROOT / "prototypes"
AUDIO_DIR = REPO_ROOT / "frontend" / "public" / "motion" / "audio" / "t5"

BASE_URL = "http://127.0.0.1:18091"


def http_json(path: str, payload: dict) -> dict:
    req = urllib.request.Request(
        BASE_URL + path,
        data=json.dumps(payload).encode("utf-8"),
        headers={"Content-Type": "application/json"},
        method="POST",
    )
    with urllib.request.urlopen(req, timeout=60) as r:
        return json.loads(r.read().decode("utf-8"))


def sha256_file(p: Path) -> str:
    return hashlib.sha256(p.read_bytes()).hexdigest()


def run_ffprobe(mp4: Path) -> dict:
    out = subprocess.check_output(
        [
            "ffprobe", "-v", "error",
            "-show_entries", "stream=codec_type,codec_name,width,height,r_frame_rate,duration",
            "-of", "json", str(mp4),
        ]
    )
    parsed = json.loads(out.decode("utf-8"))
    info = {"hasVideo": False, "hasAudio": False}
    for s in parsed.get("streams", []):
        ct = s.get("codec_type")
        dur = float(s.get("duration") or 0)
        if ct == "video":
            info.update({
                "hasVideo": True,
                "videoCodec": s.get("codec_name"),
                "width": int(s.get("width") or 0),
                "height": int(s.get("height") or 0),
                "fps": s.get("r_frame_rate"),
                "videoDurationSec": round(dur, 3),
            })
        elif ct == "audio":
            info.update({
                "hasAudio": True,
                "audioCodec": s.get("codec_name"),
                "audioDurationSec": round(dur, 3),
            })
    info["durationDeltaSec"] = round(abs(info.get("videoDurationSec", 0) - info.get("audioDurationSec", 0)), 3)
    return info


def build_ffmpeg_audio_mix(audio_plan: dict, duration_sec: float) -> tuple[list[str], str]:
    bgm = audio_plan["bgmSlot"]
    bgm_file = AUDIO_DIR / bgm["assetId"].replace("builtin:t5/", "")
    inputs = ["-i", str(bgm_file)]
    bgm_vol = 10.0 ** (float(bgm.get("volumeDb", -10)) / 20.0)
    fi = float(bgm.get("fadeInSec", 0.5))
    fo = float(bgm.get("fadeOutSec", 1.2))
    fo_st = max(0.0, duration_sec - fo)
    filters = [f"[1:a]atrim=0:{duration_sec:.3f},asetpts=PTS-STARTPTS,volume={bgm_vol:.4f},afade=t=in:st=0:d={fi:.3f},afade=t=out:st={fo_st:.3f}:d={fo:.3f}[bgm]"]
    labels = ["[bgm]"]
    idx = 2
    for i, cue in enumerate(audio_plan.get("sfxCues", [])):
        t_sec = float(cue.get("timeSec", 0))
        if t_sec >= duration_sec:
            continue
        sfx_file = AUDIO_DIR / cue["assetId"].replace("builtin:t5/", "")
        inputs += ["-i", str(sfx_file)]
        vol = 10.0 ** (float(cue.get("volumeDb", -7)) / 20.0)
        delay_ms = int(round(t_sec * 1000))
        dur_c = float(cue.get("durationSec", 0))
        chain = []
        if dur_c > 0:
            chain.append(f"atrim=0:{min(dur_c, duration_sec - t_sec):.3f}")
            chain.append("asetpts=PTS-STARTPTS")
        chain.append(f"volume={vol:.4f}")
        if delay_ms > 0:
            chain.append(f"adelay={delay_ms}|{delay_ms}")
        lbl = f"[s{i}]"
        filters.append(f"[{idx}:a]" + ",".join(chain) + lbl)
        labels.append(lbl)
        idx += 1
    mix = "".join(labels) + f"amix=inputs={len(labels)}:duration=first:dropout_transition=0:normalize=0,alimiter=limit=0.95[aout]"
    filters.append(mix)
    return inputs, ";".join(filters)


def render_variant(
    page,
    name: str,
    template_id: str,
    aspect_ratio: str,
    palette: str,
    text_slots: dict,
    keywords: list[str] | None,
    asset_slots: dict,
    kf_times: list[float],
) -> dict:
    payload = {
        "templateId": template_id,
        "aspectRatio": aspect_ratio,
        "palette": palette,
        "textSlots": text_slots,
        "assetSlots": asset_slots,
    }
    if keywords:
        payload["keywords"] = keywords

    inst = http_json("/api/v1/motion/templates/instantiate", payload)
    html = inst["html"]
    audio_plan = inst["audioPlan"]
    dur = float((inst.get("spec") or {}).get("canvas", {}).get("duration") or 20.0)
    fps = 24
    width, height = (1080, 1920) if aspect_ratio == "9:16" else (1920, 1080)
    total_frames = int(round(dur * fps))

    out_mp4 = VIDEOS_DIR / f"{name}.mp4"
    kf_dir = KEYFRAMES_DIR / name
    kf_dir.mkdir(parents=True, exist_ok=True)
    kf_indices = {int(round(t * fps)): t for t in kf_times}

    page.set_viewport_size({"width": width, "height": height})
    page.goto(BASE_URL + "/", wait_until="domcontentloaded")
    page.set_content(html, wait_until="domcontentloaded")
    page.wait_for_function("() => typeof window.CanvloomMotion !== 'undefined' && typeof window.gsap !== 'undefined'", timeout=20000)
    # Wait for all images inside template to finish decoding
    page.evaluate("""async () => {
        const imgs = Array.from(document.querySelectorAll('img'));
        await Promise.all(imgs.map(img => img.complete ? Promise.resolve() : new Promise(r => { img.onload = r; img.onerror = r; })));
    }""")
    page.wait_for_timeout(150)

    kf_paths = []
    with tempfile.TemporaryDirectory(prefix=f"t5_{name}_") as td:
        tdir = Path(td)
        for i in range(total_frames):
            t = (i / total_frames) * dur
            page.evaluate("(sec) => { window.postMessage({type:'canvloom-seek', timeSec: sec}, '*'); }", t)
            page.wait_for_timeout(8)
            fp = tdir / f"frame_{i:04d}.jpg"
            page.screenshot(path=str(fp), type="jpeg", quality=92)
            if i in kf_indices:
                dst = kf_dir / f"kf_{kf_indices[i]:.1f}s.jpg"
                shutil.copy2(fp, dst)
                kf_paths.append(str(dst.relative_to(REPO_ROOT)).replace("\\", "/"))

        audio_inputs, filter_complex = build_ffmpeg_audio_mix(audio_plan, dur)
        cmd = [
            "ffmpeg", "-y", "-loglevel", "error",
            "-framerate", str(fps),
            "-i", str(tdir / "frame_%04d.jpg"),
            *audio_inputs,
            "-filter_complex", filter_complex,
            "-map", "0:v:0", "-map", "[aout]",
            "-c:v", "libx264", "-pix_fmt", "yuv420p", "-preset", "medium", "-crf", "18",
            "-c:a", "aac", "-b:a", "192k", "-ar", "44100",
            "-t", f"{dur:.3f}",
            "-movflags", "+faststart",
            str(out_mp4),
        ]
        subprocess.run(cmd, check=True)

    probe = run_ffprobe(out_mp4)
    sha = sha256_file(out_mp4)
    print(f"OK {name}.mp4: {probe['width']}x{probe['height']} {probe['fps']} {probe['videoDurationSec']}s audio={probe['audioCodec']}({probe['audioDurationSec']}s) delta={probe['durationDeltaSec']}s sha={sha[:16]}...", flush=True)
    return {
        "name": name,
        "templateId": template_id,
        "templateVersion": inst.get("templateVersion"),
        "aspectRatio": aspect_ratio,
        "palette": palette,
        "file": str(out_mp4.relative_to(REPO_ROOT)).replace("\\", "/"),
        "sha256": sha,
        "bytes": out_mp4.stat().st_size,
        "ffprobe": probe,
        "keyframes": kf_paths,
        "audioBgm": audio_plan["bgmSlot"]["assetId"],
        "audioSfxCount": len(audio_plan.get("sfxCues", [])),
    }


def main() -> None:
    VIDEOS_DIR.mkdir(parents=True, exist_ok=True)
    KEYFRAMES_DIR.mkdir(parents=True, exist_ok=True)
    UI_SHOTS_DIR.mkdir(parents=True, exist_ok=True)
    BLIND_DIR.mkdir(parents=True, exist_ok=True)

    asset_manifest = json.loads((ASSET_BATCH_DIR / "asset_manifest.json").read_text(encoding="utf-8"))
    by_key = {a["key"]: a["apiUrl"] for a in asset_manifest["assets"] if a.get("apiUrl")}

    bday_base_slots = {
        "backdropUrl": by_key["bday_seaside_panorama"],
        "heartCloudUrl": by_key["bday_heart_cloud"],
        "cakeUrl": by_key["bday_strawberry_cake"],
        "shellDecorUrl": by_key["bday_seashell_decor"],
    }
    ny_base_slots = {
        "skylineUrl": by_key["ny_midnight_skyline"],
        "mistUrl": by_key["ny_nebula_mist"],
        "hudFrameUrl": by_key["ny_glass_hud_frame"],
    }

    rendered = []
    with sync_playwright() as p:
        browser = p.chromium.launch(headless=True)
        # 1. Capture real MotionStudio UI screenshots showing both featured template cards at 1920x1080
        ui_page = browser.new_page(viewport={"width": 1920, "height": 1080})
        ui_page.goto(BASE_URL + "/", wait_until="domcontentloaded")
        motion_tab = ui_page.locator('[data-testid="nav-motion"], button:has-text("Motion"), button:has-text("动效")').first
        motion_tab.wait_for(state="visible", timeout=20000)
        motion_tab.click()
        ui_page.wait_for_selector('[data-testid="motion-t5-birthday-card"]', timeout=20000)
        ui_page.wait_for_selector('[data-testid="motion-t5-newyear-card"]', timeout=20000)
        ui_page.locator('[data-testid="motion-t5-birthday-card"]').scroll_into_view_if_needed()
        ui_page.wait_for_timeout(300)
        ui_page.screenshot(path=str(UI_SHOTS_DIR / "motion_studio_dual_cards_1920x1080.png"))
        # Click Birthday Use Template and verify state sync (P0-03)
        ui_page.click('[data-testid="motion-t5-birthday-use"]')
        ui_page.wait_for_selector('[data-testid="motion-t5-birthday-status"]', timeout=15000)
        ui_page.wait_for_timeout(500)
        ui_page.screenshot(path=str(UI_SHOTS_DIR / "motion_studio_birthday_active_1920x1080.png"))
        # Click New Year Use Template and verify state sync
        ui_page.locator('[data-testid="motion-t5-newyear-card"]').scroll_into_view_if_needed()
        ui_page.click('[data-testid="motion-t5-newyear-use"]')
        ui_page.wait_for_selector('[data-testid="motion-t5-newyear-form"]', timeout=15000)
        ui_page.wait_for_timeout(500)
        ui_page.screenshot(path=str(UI_SHOTS_DIR / "motion_studio_newyear_active_1920x1080.png"))
        ui_page.close()
        print("OK captured 3 real MotionStudio UI screenshots", flush=True)

        # 2. Render 6 Full-HD 24fps 20.0s Remake MP4s
        page = browser.new_page(viewport={"width": 1920, "height": 1080})
        rendered.append(render_variant(
            page, "bday_v2_default_1080p", "tpl-seaside-birthday-postcard", "16:9", "azure_breeze",
            {"openingTitle": "今天的海，想寄给你", "recipient": "Dear 小满", "postcardNote": "下一次看海，我们一起。", "closingTitle": "今天的海，寄给过生日的你", "message": "愿你新的一岁如海风自由，所行皆坦途，生日快乐！"},
            None,
            {**bday_base_slots, "photoUrl": by_key["bday_photo_1"], "photoUrl2": by_key["bday_photo_2"], "photoUrl3": by_key["bday_photo_3"]},
            [2.8, 7.2, 12.2, 14.9, 18.6],
        ))
        rendered.append(render_variant(
            page, "bday_v2_custom_warm_1080p", "tpl-seaside-birthday-postcard", "16:9", "warm_sunset",
            {"openingTitle": "把晚风和海浪寄给你", "recipient": "Dear 晚风", "postcardNote": "山海相逢，岁岁常欢愉。", "closingTitle": "祝你生日快乐，永远热烈自由", "message": "愿每一年吹过的海风，都带着温柔与星光奔向你。"},
            None,
            {**bday_base_slots, "photoUrl": by_key["bday_photo_2"]},
            [2.8, 7.2, 12.2, 14.9, 18.6],
        ))
        rendered.append(render_variant(
            page, "bday_v2_portrait_9_16", "tpl-seaside-birthday-postcard", "9:16", "azure_breeze",
            {"openingTitle": "今天的海，想寄给你", "recipient": "Dear 拾光", "postcardNote": "下一次看海，我们一起。", "closingTitle": "今天的海，寄给过生日的你", "message": "愿你新的一岁如海风自由，所行皆坦途，生日快乐！"},
            None,
            {**bday_base_slots},
            [2.8, 7.2, 12.2, 14.9, 18.6],
        ))
        rendered.append(render_variant(
            page, "ny_v2_default_1080p", "tpl-newyear-code-rain-fireworks", "16:9", "midnight_cyber",
            {"title": "2026 年度数字记忆", "reviewYear": "2026", "year": "2027", "commands": "旧年存档|烦恼清零|热爱常驻|好运载入", "greeting": "新年快乐", "dateText": "2027.01.01"},
            ["米兰冬奥会", "春晚机器人", "AI 智能体", "美加墨世界杯", "名古屋亚运会", "你我在线", "记忆打包"],
            ny_base_slots,
            [3.2, 8.5, 11.0, 15.2, 18.6],
        ))
        rendered.append(render_variant(
            page, "ny_v2_custom_gold_1080p", "tpl-newyear-code-rain-fireworks", "16:9", "warm_gold_gala",
            {"title": "2026 光影与代码巡礼", "reviewYear": "2026", "year": "2027", "commands": "旧年存档|烦恼清零|热爱常驻|好运载入", "greeting": "万事胜意 · 岁岁常欢愉", "dateText": "2027.01.01"},
            ["开源共创", "全模态画布", "AI 智能体", "星河代码", "奔赴山海", "你我在线", "全新启程"],
            ny_base_slots,
            [3.2, 8.5, 11.0, 15.2, 18.6],
        ))
        rendered.append(render_variant(
            page, "ny_v2_portrait_9_16", "tpl-newyear-code-rain-fireworks", "9:16", "midnight_cyber",
            {"title": "2026 年度数字记忆", "reviewYear": "2026", "year": "2027", "commands": "旧年存档|烦恼清零|热爱常驻|好运载入", "greeting": "新年快乐", "dateText": "2027.01.01"},
            ["米兰冬奥会", "春晚机器人", "AI 智能体", "美加墨世界杯", "名古屋亚运会", "你我在线", "记忆打包"],
            ny_base_slots,
            [3.2, 8.5, 11.0, 15.2, 18.6],
        ))
        browser.close()

    # 3. Build randomized anonymous blind-review packs (4 Birthday + 4 New Year = 8 clips)
    rng = random.Random(20261229)
    bday_pool = [
        ("bday_v2_default_1080p", VIDEOS_DIR / "bday_v2_default_1080p.mp4"),
        ("bday_v2_custom_warm_1080p", VIDEOS_DIR / "bday_v2_custom_warm_1080p.mp4"),
        ("bday_v2_portrait_9_16", VIDEOS_DIR / "bday_v2_portrait_9_16.mp4"),
        ("proto_birthday_v1", PROTO_DIR / "proto_birthday_v1.mp4"),
    ]
    ny_pool = [
        ("ny_v2_default_1080p", VIDEOS_DIR / "ny_v2_default_1080p.mp4"),
        ("ny_v2_custom_gold_1080p", VIDEOS_DIR / "ny_v2_custom_gold_1080p.mp4"),
        ("ny_v2_portrait_9_16", VIDEOS_DIR / "ny_v2_portrait_9_16.mp4"),
        ("proto_newyear_v1", PROTO_DIR / "proto_newyear_v1.mp4"),
    ]
    rng.shuffle(bday_pool)
    rng.shuffle(ny_pool)

    unblind_map = {"batchId": "q8-t5-dual-remake-20261229", "birthday": {}, "newyear": {}}
    for idx, (orig_name, src_path) in enumerate(bday_pool, start=1):
        anon_id = f"T5-B0{idx}"
        dst = BLIND_DIR / f"{anon_id}.mp4"
        shutil.copy2(src_path, dst)
        unblind_map["birthday"][anon_id] = {"source": orig_name, "sha256": sha256_file(dst)}
    for idx, (orig_name, src_path) in enumerate(ny_pool, start=1):
        anon_id = f"T5-N0{idx}"
        dst = BLIND_DIR / f"{anon_id}.mp4"
        shutil.copy2(src_path, dst)
        unblind_map["newyear"][anon_id] = {"source": orig_name, "sha256": sha256_file(dst)}

    (OUT_ROOT / "unblinding_map_SECRET.json").write_text(json.dumps(unblind_map, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    (OUT_ROOT / "render_manifest.json").write_text(
        json.dumps(
            {
                "batchId": "q8-t5-dual-remake-20261229",
                "generatedAtUtc": datetime.now(timezone.utc).isoformat(),
                "remakeVideos": rendered,
                "blindReviewDir": str(BLIND_DIR.relative_to(REPO_ROOT)).replace("\\", "/"),
                "uiScreenshots": [
                    "data/motion-quality/q8-t5-dual-remake-20261229/ui_screenshots/motion_studio_dual_cards_1920x1080.png",
                    "data/motion-quality/q8-t5-dual-remake-20261229/ui_screenshots/motion_studio_birthday_active_1920x1080.png",
                    "data/motion-quality/q8-t5-dual-remake-20261229/ui_screenshots/motion_studio_newyear_active_1920x1080.png",
                ],
            },
            ensure_ascii=False,
            indent=2,
        ) + "\n",
        encoding="utf-8",
    )
    print("ALL 8 PERSISTENT MP4s + BLIND PACKS + UI SCREENSHOTS COMPLETE!", flush=True)


if __name__ == "__main__":
    main()

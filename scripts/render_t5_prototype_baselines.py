#!/usr/bin/env python3
"""Captures authentic pre-remake prototype baselines (Birthday v1.1.0-t5 & NewYear v1.0.0-t1)
at 1920x1080 24fps into data/motion-quality/q8-t5-dual-remake-20261229/prototypes/."""

from __future__ import annotations

import hashlib
import json
import subprocess
import tempfile
import urllib.request
from pathlib import Path
from playwright.sync_api import sync_playwright

BASE_URL = "http://127.0.0.1:8080"
REPO_ROOT = Path(__file__).resolve().parent.parent
OUT_DIR = REPO_ROOT / "data" / "motion-quality" / "q8-t5-dual-remake-20261229" / "prototypes"


def http_json(path: str, payload: dict) -> dict:
    req = urllib.request.Request(
        BASE_URL + path,
        data=json.dumps(payload).encode("utf-8"),
        headers={"Content-Type": "application/json"},
        method="POST",
    )
    with urllib.request.urlopen(req, timeout=60) as r:
        return json.loads(r.read().decode("utf-8"))


def render_html_to_mp4(html: str, duration_sec: float, fps: int, width: int, height: int, out_mp4: Path) -> dict:
    OUT_DIR.mkdir(parents=True, exist_ok=True)
    total_frames = max(2, int(round(duration_sec * fps)))
    with tempfile.TemporaryDirectory(prefix="t5_proto_") as td:
        tdir = Path(td)
        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            page = browser.new_page(viewport={"width": width, "height": height})
            page.goto(BASE_URL + "/", wait_until="domcontentloaded")
            page.set_content(html, wait_until="domcontentloaded")
            page.wait_for_function("() => typeof window.CanvloomMotion !== 'undefined' && typeof window.gsap !== 'undefined'", timeout=20000)
            page.wait_for_timeout(150)
            for i in range(total_frames):
                t = (i / total_frames) * duration_sec
                page.evaluate("(sec) => { window.postMessage({type:'canvloom-seek', timeSec: sec}, '*'); }", t)
                page.wait_for_timeout(12)
                page.screenshot(path=str(tdir / f"frame_{i:04d}.jpg"), type="jpeg", quality=90)
            browser.close()

        subprocess.run(
            [
                "ffmpeg", "-y", "-loglevel", "error",
                "-framerate", str(fps),
                "-i", str(tdir / "frame_%04d.jpg"),
                "-f", "lavfi", "-i", f"anullsrc=r=44100:cl=stereo:d={duration_sec:.3f}",
                "-c:v", "libx264", "-pix_fmt", "yuv420p", "-preset", "fast", "-crf", "20",
                "-c:a", "aac", "-b:a", "128k", "-shortest",
                "-movflags", "+faststart",
                str(out_mp4),
            ],
            check=True,
        )
    sha = hashlib.sha256(out_mp4.read_bytes()).hexdigest()
    return {"file": str(out_mp4.relative_to(REPO_ROOT)).replace("\\", "/"), "sha256": sha, "bytes": out_mp4.stat().st_size}


def main() -> None:
    targets = [
        ("proto_birthday_v1.mp4", "tpl-seaside-birthday-postcard", "16:9", 10.0),
        ("proto_newyear_v1.mp4", "tpl-newyear-code-rain-fireworks", "16:9", 10.0),
    ]
    results = []
    for fname, tid, ar, dur in targets:
        out_mp4 = OUT_DIR / fname
        if out_mp4.exists() and out_mp4.stat().st_size > 10000:
            print(f"[SKIP EXISTING] {fname}", flush=True)
            continue
        inst = http_json("/api/v1/motion/templates/instantiate", {"templateId": tid, "aspectRatio": ar})
        info = render_html_to_mp4(inst["html"], dur, 24, 1920, 1080, out_mp4)
        info["templateId"] = tid
        info["templateVersion"] = inst.get("templateVersion")
        results.append(info)
        print(f"OK {fname}: version={info['templateVersion']} bytes={info['bytes']} sha256={info['sha256'][:16]}...", flush=True)
    (OUT_DIR / "prototypes_manifest.json").write_text(json.dumps(results, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    main()

#!/usr/bin/env python3
"""Q7 First-Round Live Capability Smoke Verification Runner (Mock + Live).

Reuses the real Canvloom Go server, production Motion API, ImageService,
Asset Governance, isolated compile-time Q7ProductionHarness (real MotionPlayer,
sandboxMaterializer, motionExporter, runtimeProbe, canvloom-runtime.js), and
backend FFmpeg MP4 export.

Modes:
  --mode mock  Zero-paid full end-to-end verification against local Mock Gemini
               & OpenAI Images servers in an isolated temp directory.
  --mode live  Authorized sequential live smoke (S04 -> S01 -> S02 + M4 -> S03)
               against local ./data/canvloom.db using gemini-4-neon (gemini.generate)
               and gpt-image-2 (openai.images.generate).
"""

from __future__ import annotations

import argparse
import base64
import datetime as dt
import hashlib
import http.server
import io
import json
import os
import random
import shutil
import socket
import struct
import subprocess
import sys
import tempfile
import threading
import time
import urllib.error
import urllib.request
import zlib
from pathlib import Path
from typing import Any

from PIL import Image
from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent
FRONTEND_DIR = ROOT / "frontend"

# Authorized verbatim prompts (from formal execution instruction)
PROMPTS = {
    "S04": (
        "制作一段 8 秒、16:9 的季度营收增长数据可视化动画。"
        "使用虚构示例数据：Q1 为 80 万元、Q2 为 100 万元、Q3 为 120 万元、Q4 为 160 万元。"
        "以清晰的坐标轴、柱状图和精确数字标注展示四个季度的营收变化，"
        "最后通过增长率公式（Q4 − Q1）÷ Q1 × 100% 展示从 Q1 到 Q4 增长 100% 的结果。"
        "强调信息准确、视觉层次、清晰排版与连贯动画。"
    ),
    "S01": (
        "制作一段 8 秒、16:9 的高端无线头戴式耳机概念产品宣传动效。"
        "产品采用深石墨黑金属与柔软皮革材质，突出优雅的工业设计、精致细节和真实光泽。"
        "运用电影级灯光、产品主体揭示、层次化构图、流畅镜头运动及精简的程序化文字排版，"
        "营造高端科技品牌广告的视觉质感。"
    ),
    "S02": (
        "制作一段 8 秒、16:9 的高端无线头戴式耳机概念产品宣传动效。"
        "产品采用深石墨黑金属与柔软皮革材质，突出优雅的工业设计、精致细节和真实光泽。"
        "运用电影级灯光、产品主体揭示、层次化构图、流畅镜头运动及精简的程序化文字排版，"
        "营造高端科技品牌广告的视觉质感。"
    ),
    "S03": "把品牌故事画成极简几何叙事动画，用色块变形与大字标题讲清理念",
}

EXECUTION_ORDER = ["S04", "S01", "S02", "S03"]
KEYFRAME_TIMES = [0.0, 1.6, 3.2, 4.8, 6.4, 7.9]
MAX_TOTAL_TEXT_CALLS = 16
MAX_TOTAL_IMAGE_CALLS = 2
PER_TASK_MAX_TEXT_CALLS = 4
PER_TASK_DEADLINE_SEC = 360
TARGET_BUDGET_USD = 5.0


def find_free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return int(s.getsockname()[1])


def sha256_bytes(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def sha256_file(path: Path) -> str:
    return sha256_bytes(path.read_bytes())


def make_png_bytes(width: int, height: int, variant: int = 1) -> bytes:
    """Create a deterministic, visually distinct PNG image offline (0 paid calls)."""
    img = Image.new("RGBA", (width, height))
    px = img.load()
    for y in range(height):
        for x in range(width):
            if variant == 1:
                # Deep studio charcoal + warm amber spotlight ring
                dx = (x - width / 2) / (width / 2)
                dy = (y - height / 2) / (height / 2)
                d = (dx * dx + dy * dy) ** 0.5
                if 0.35 < d < 0.68:
                    px[x, y] = (230, 165, 60, 255)
                else:
                    px[x, y] = (22 + int(20 * (1 - min(d, 1))), 28, 42, 255)
            elif variant == 2:
                # High-contrast teal/cyan geometric studio card (M4 replacement asset)
                if (x // 48 + y // 48) % 2 == 0:
                    px[x, y] = (14, 165, 185, 255)
                else:
                    px[x, y] = (245, 158, 11, 255)
                if width * 0.25 < x < width * 0.75 and height * 0.25 < y < height * 0.75:
                    px[x, y] = (15, 23, 42, 255)
                if width * 0.36 < x < width * 0.64 and height * 0.36 < y < height * 0.64:
                    px[x, y] = (248, 250, 252, 255)
            else:
                # Minimalist geometric brand styleframe (variant 3)
                if x < width // 2:
                    px[x, y] = (15, 23, 42, 255)
                else:
                    px[x, y] = (56, 189, 248, 255)
                if (x - width // 2) ** 2 + (y - height // 2) ** 2 < (min(width, height) // 4) ** 2:
                    px[x, y] = (244, 63, 94, 255)
    buf = io.BytesIO()
    img.save(buf, format="PNG")
    return buf.getvalue()


def http_json(url: str, method: str = "GET", payload: dict | None = None, timeout: int = 380) -> tuple[int, Any]:
    data = json.dumps(payload, ensure_ascii=False).encode("utf-8") if payload is not None else None
    headers = {"Content-Type": "application/json"} if data is not None else {}
    req = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=timeout) as resp:
            raw = resp.read().decode("utf-8", errors="replace")
            try:
                return resp.status, json.loads(raw)
            except json.JSONDecodeError:
                return resp.status, raw
    except urllib.error.HTTPError as e:
        raw = e.read().decode("utf-8", errors="replace")
        try:
            return e.code, json.loads(raw)
        except json.JSONDecodeError:
            return e.code, raw


def http_upload_png(url: str, png_bytes: bytes, filename: str) -> tuple[int, Any]:
    boundary = "----CanvloomQ7Boundary987654"
    body = (
        f"--{boundary}\r\n"
        f'Content-Disposition: form-data; name="file"; filename="{filename}"\r\n'
        f"Content-Type: image/png\r\n\r\n"
    ).encode("utf-8") + png_bytes + f"\r\n--{boundary}--\r\n".encode("utf-8")
    req = urllib.request.Request(
        url,
        data=body,
        headers={"Content-Type": f"multipart/form-data; boundary={boundary}"},
        method="POST",
    )
    try:
        with urllib.request.urlopen(req, timeout=30) as resp:
            return resp.status, json.loads(resp.read().decode("utf-8"))
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode("utf-8", errors="replace")


def image_mean_abs_diff(path_a: Path, path_b: Path) -> float:
    img_a = Image.open(path_a).convert("RGB")
    img_b = Image.open(path_b).convert("RGB").resize(img_a.size)
    a_bytes = img_a.tobytes()
    b_bytes = img_b.tobytes()
    if not a_bytes:
        return 0.0
    total = sum(abs(x - y) for x, y in zip(a_bytes, b_bytes))
    return round(total / len(a_bytes), 4)


def image_stats(path: Path) -> dict[str, Any]:
    img = Image.open(path).convert("RGB")
    data = img.tobytes()
    n = len(data)
    mean_luma = sum(data) / n if n else 0.0
    # Compute rough variance to detect pure single-color/blank frames
    step = max(1, len(data) // 9000)
    sample = data[::step]
    mean_s = sum(sample) / len(sample) if sample else 0.0
    var_s = sum((v - mean_s) ** 2 for v in sample) / len(sample) if sample else 0.0
    return {
        "width": img.width,
        "height": img.height,
        "sha256": sha256_file(path),
        "meanBrightness": round(mean_luma, 2),
        "pixelVariance": round(var_s, 2),
        "isNearlyBlack": mean_luma < 3.0 and var_s < 4.0,
        "isSolidBlank": var_s < 1.0,
    }


def ffprobe_and_decode_check(mp4_path: Path) -> dict[str, Any]:
    if not mp4_path.is_file():
        return {"exists": False, "valid": False, "error": "mp4 file missing"}
    probe = subprocess.run(
        [
            "ffprobe",
            "-v",
            "error",
            "-show_entries",
            "stream=width,height,r_frame_rate,nb_frames,codec_name:format=duration,size",
            "-of",
            "json",
            str(mp4_path),
        ],
        capture_output=True,
        text=True,
        check=False,
    )
    if probe.returncode != 0:
        return {"exists": True, "valid": False, "error": probe.stderr.strip()}
    info = json.loads(probe.stdout)
    streams = info.get("streams") or []
    fmt = info.get("format") or {}
    vstream = streams[0] if streams else {}
    dec = subprocess.run(
        ["ffmpeg", "-v", "error", "-i", str(mp4_path), "-f", "null", "-"],
        capture_output=True,
        text=True,
        check=False,
    )
    width = int(vstream.get("width") or 0)
    height = int(vstream.get("height") or 0)
    fps_str = str(vstream.get("r_frame_rate") or "0/1")
    num, den = (fps_str.split("/") + ["1"])[:2]
    fps = round(float(num) / max(float(den), 1.0), 3)
    duration = round(float(fmt.get("duration") or 0.0), 3)
    decode_ok = dec.returncode == 0 and not dec.stderr.strip()
    dims_ok = width == 960 and height == 540
    fps_ok = abs(fps - 24.0) <= 0.5
    dur_ok = 7.0 <= duration <= 9.0
    return {
        "exists": True,
        "sizeBytes": mp4_path.stat().st_size,
        "sha256": sha256_file(mp4_path),
        "width": width,
        "height": height,
        "fps": fps,
        "durationSec": duration,
        "codec": vstream.get("codec_name"),
        "decodeOk": decode_ok,
        "decodeStderr": dec.stderr.strip(),
        "dimsOk": dims_ok,
        "fpsOk": fps_ok,
        "durationOk": dur_ok,
        "valid": bool(decode_ok and dims_ok and fps_ok and dur_ok),
    }


def build_harness_dist(out_dir: Path) -> Path:
    pnpm = "pnpm.cmd" if os.name == "nt" else "pnpm"
    env = os.environ.copy()
    env["VITE_ENABLE_Q7_HARNESS"] = "true"
    res = subprocess.run(
        [pnpm, "exec", "vite", "build", "--outDir", str(out_dir), "--emptyOutDir"],
        cwd=FRONTEND_DIR,
        env=env,
        capture_output=True,
        text=True,
        check=False,
    )
    if res.returncode != 0:
        raise RuntimeError(f"harness build failed:\n{res.stdout}\n{res.stderr}")
    return out_dir


def start_canvloom_server(
    bin_path: Path,
    data_dir: Path,
    static_dir: Path,
    log_path: Path,
    enable_q7_env: bool = True,
) -> tuple[subprocess.Popen, Any, str]:
    port = find_free_port()
    env = {k: v for k, v in os.environ.items() if not k.startswith("CANVLOOM_")}
    env.update(
        {
            "CANVLOOM_ENV": "development",
            "CANVLOOM_ADDR": f"127.0.0.1:{port}",
            "CANVLOOM_DATA_DIR": str(data_dir),
            "CANVLOOM_DB_PATH": str(data_dir / "canvloom.db"),
            "CANVLOOM_ASSETS_DIR": str(data_dir / "assets"),
            "CANVLOOM_STATIC_DIR": str(static_dir),
        }
    )
    if enable_q7_env:
        env["CANVLOOM_MOTION_Q7_NATIVE_STYLEFRAME"] = "true"
        env["CANVLOOM_MOTION_Q7_MULTIMODAL_ASSETS"] = "true"
    log_file = open(log_path, "w", encoding="utf-8")
    proc = subprocess.Popen(
        [str(bin_path)],
        cwd=ROOT,
        env=env,
        stdout=log_file,
        stderr=subprocess.STDOUT,
        text=True,
    )
    base_url = f"http://127.0.0.1:{port}"
    for _ in range(60):
        try:
            st, _ = http_json(f"{base_url}/api/v1/health", timeout=2)
            if st == 200:
                return proc, log_file, base_url
        except Exception:
            pass
        time.sleep(0.25)
    proc.terminate()
    log_file.close()
    raise RuntimeError(f"Canvloom server failed to become healthy; see {log_path}")


def start_mock_upstream() -> tuple[http.server.ThreadingHTTPServer, int, dict[str, Any]]:
    """Local Mock Gemini + OpenAI Images server for zero-paid pre-flight verification."""
    png_hero = make_png_bytes(256, 256, variant=1)
    png_sf = make_png_bytes(384, 256, variant=3)
    b64_hero = base64.b64encode(png_hero).decode("ascii")
    b64_sf = base64.b64encode(png_sf).decode("ascii")
    state: dict[str, Any] = {
        "image_calls": 0,
        "text_calls": 0,
        "image_requests": [],
        "gemini_inline_shas": [],
    }

    class Handler(http.server.BaseHTTPRequestHandler):
        def log_message(self, format, *args):
            return

        def do_POST(self):
            length = int(self.headers.get("Content-Length", "0"))
            raw_body = self.rfile.read(length).decode("utf-8", errors="replace")
            body = json.loads(raw_body or "{}")
            if "/images/generations" in self.path:
                state["image_calls"] += 1
                state["image_requests"].append(
                    {"model": body.get("model"), "size": body.get("size"), "n": body.get("n")}
                )
                is_sf = "styleframe" in str(body.get("prompt", "")).lower() or body.get("size") == "1536x1024"
                chosen = b64_sf if is_sf else b64_hero
                out = json.dumps(
                    {
                        "model": str(body.get("model") or "gpt-image-2"),
                        "output_format": "png",
                        "size": body.get("size") or "1024x1024",
                        "usage": {"input_tokens": 36, "output_tokens": 384, "total_tokens": 420},
                        "data": [{"b64_json": chosen}],
                    }
                ).encode("utf-8")
                self.send_response(200)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(out)))
                self.end_headers()
                self.wfile.write(out)
                return

            # Gemini generateContent / streamGenerateContent
            state["text_calls"] += 1
            joined_text = ""
            for c in body.get("contents") or []:
                for part in c.get("parts") or []:
                    if "text" in part:
                        joined_text += str(part["text"]) + "\n"
                    if "inlineData" in part and isinstance(part["inlineData"], dict):
                        d = part["inlineData"].get("data") or ""
                        if d:
                            state["gemini_inline_shas"].append(sha256_bytes(base64.b64decode(d)))

            is_planning = state["text_calls"] % 2 == 1
            asset_id = ""
            if 'assetId="ast_' in joined_text:
                rest = joined_text.split('assetId="', 1)[1]
                asset_id = rest.split('"', 1)[0]

            if is_planning:
                if asset_id or ("耳机" in joined_text and state["image_calls"] >= 1):
                    objs = [
                        {
                            "id": "obj-hero-asset-1",
                            "label": "Headphone Hero",
                            "role": "hero_subject",
                            "renderKind": "image_layer",
                            "lifecycle": [0, 8],
                            "editableProps": ["position", "scale", "visibility", "zIndex", "replace_asset", "set_image_frame"],
                        },
                        {
                            "id": "obj-headline",
                            "label": "Headline",
                            "role": "headline",
                            "renderKind": "html",
                            "lifecycle": [0, 8],
                            "copyText": "APEX ACOUSTICS",
                            "editableProps": ["text", "position", "color"],
                        },
                    ]
                else:
                    objs = [
                        {
                            "id": "obj-headline",
                            "label": "Headline",
                            "role": "headline",
                            "renderKind": "html",
                            "lifecycle": [0, 8],
                            "copyText": "MOTION SHOWCASE",
                            "editableProps": ["text", "position", "color"],
                        }
                    ]
                content = json.dumps(
                    {
                        "schemaVersion": "2.0",
                        "title": "Q7 Mock Smoke",
                        "intent": {"type": "showcase", "objective": "smoke"},
                        "narrative": {
                            "contentCategory": "product_showcase",
                            "narrativeMode": "progressive_explanation",
                            "coreThesis": "Mock smoke scene",
                            "viewerTakeaway": "Clear motion",
                            "externalFactChecked": False,
                        },
                        "canvas": {"width": 960, "height": 540, "fps": 24, "duration": 8},
                        "seed": 42,
                        "artDirection": {
                            "concept": "studio",
                            "palette": ["#0b1220", "#38bdf8", "#f59e0b"],
                            "typography": "sans",
                            "composition": "balanced",
                            "motionLanguage": "smooth",
                        },
                        "scenes": [
                            {
                                "id": "s01",
                                "start": 0,
                                "end": 8,
                                "purpose": "hero",
                                "visual": "animated scene",
                                "objects": objs,
                            }
                        ],
                    }
                )
            else:
                if asset_id:
                    content = (
                        '<!doctype html><html><head><meta charset="utf-8">'
                        "<style>html,body{margin:0;width:100%;height:100%;background:#0b1220;overflow:hidden;font-family:sans-serif;}</style>"
                        "</head><body><div data-cv-scene=\"s01\">"
                        f'<img id="hero-img" data-cv-obj="obj-hero-asset-1" data-cv-asset-id="{asset_id}" '
                        f'src="/api/v1/assets/{asset_id}/content" '
                        'style="position:absolute;left:90px;top:90px;width:360px;height:360px;object-fit:contain;" />'
                        '<div id="headline" data-cv-obj="obj-headline" '
                        'style="position:absolute;left:500px;top:210px;color:#f8fafc;font-size:40px;font-weight:700;">APEX ACOUSTICS</div>'
                        "</div><script>"
                        "const tl=gsap.timeline({paused:true});"
                        "tl.fromTo('#hero-img',{x:-40,scale:0.92,opacity:0.4},{x:40,scale:1.04,opacity:1,duration:8,ease:'power2.inOut'},0);"
                        "tl.fromTo('#headline',{y:24,opacity:0},{y:0,opacity:1,duration:2.5},0.5);"
                        "CanvloomMotion.registerTimeline(tl,8);"
                        "</script></body></html>"
                    )
                else:
                    content = (
                        '<!doctype html><html><head><meta charset="utf-8">'
                        "<style>html,body{margin:0;width:100%;height:100%;background:#0f172a;overflow:hidden;font-family:sans-serif;}</style>"
                        "</head><body><div data-cv-scene=\"s01\">"
                        '<div id="bar" style="position:absolute;left:120px;bottom:100px;width:120px;height:240px;background:#38bdf8;"></div>'
                        '<div id="headline" data-cv-obj="obj-headline" '
                        'style="position:absolute;left:320px;top:180px;color:#f8fafc;font-size:42px;font-weight:700;">Q1 80 -> Q4 160 (+100%)</div>'
                        "</div><script>"
                        "const tl=gsap.timeline({paused:true});"
                        "tl.fromTo('#bar',{scaleY:0.1,transformOrigin:'bottom'},{scaleY:1,duration:6,ease:'power2.out'},0);"
                        "tl.fromTo('#headline',{x:-30,opacity:0.2},{x:30,opacity:1,duration:8},0);"
                        "CanvloomMotion.registerTimeline(tl,8);"
                        "</script></body></html>"
                    )

            chunk = json.dumps(
                {
                    "modelVersion": "gemini-4-neon-mock",
                    "candidates": [
                        {
                            "content": {"role": "model", "parts": [{"text": content}]},
                            "finishReason": "STOP",
                        }
                    ],
                    "usageMetadata": {
                        "promptTokenCount": 320,
                        "candidatesTokenCount": 510,
                        "totalTokenCount": 830,
                    },
                }
            )
            payload_bytes = f"data: {chunk}\n\n".encode("utf-8")
            self.send_response(200)
            self.send_header("Content-Type", "text/event-stream")
            self.send_header("Content-Length", str(len(payload_bytes)))
            self.end_headers()
            self.wfile.write(payload_bytes)

    server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Handler)
    port = int(server.server_address[1])
    threading.Thread(target=server.serve_forever, daemon=True).start()
    return server, port, state


def render_and_export_in_browser(
    base_url: str,
    page: Any,
    html: str,
    asset_manifest: list[dict],
    duration_sec: int,
    sample_dir: Path,
    title: str,
    export_filename: str = "export.mp4",
) -> dict[str, Any]:
    """Render in real MotionPlayer (Q7ProductionHarness), capture 6 keyframes, verify determinism, export MP4."""
    kf_dir = sample_dir / "keyframes"
    kf_dir.mkdir(parents=True, exist_ok=True)

    # Mount in real MotionPlayer
    page.evaluate(
        """(payload) => {
            window.__Q7_PROD_HARNESS__.setPlayerPayload(payload);
        }""",
        {"html": html, "assetManifest": asset_manifest, "durationSec": duration_sec},
    )

    # Wait for iframe and CanvloomMotion runtime to boot
    iframe_loc = page.locator("iframe").first
    iframe_loc.wait_for(state="visible", timeout=20000)
    page.wait_for_timeout(1200)

    # Check CSP/sandbox attributes on real MotionPlayer iframe
    sandbox_attr = iframe_loc.get_attribute("sandbox") or ""
    if "allow-same-origin" in sandbox_attr or "allow-scripts" not in sandbox_attr:
        raise RuntimeError(f"Sandbox integrity violation: sandbox={sandbox_attr!r}")

    # Capture 6 keyframes + repeat seek determinism check at t=3.2s using real canvloom-capture-frame
    def capture_frame_at(t_sec: float, out_path: Path) -> None:
        res = page.evaluate(
            """async (t) => {
                const iframe = document.querySelector('iframe');
                if (!iframe || !iframe.contentWindow) throw new Error('iframe missing');
                return await new Promise((resolve, reject) => {
                    const timer = setTimeout(() => {
                        window.removeEventListener('message', onMsg);
                        reject(new Error('canvloom-capture-frame timeout at t=' + t));
                    }, 15000);
                    const onMsg = (e) => {
                        if (e.source !== iframe.contentWindow) return;
                        const d = e.data;
                        if (d && d.type === 'canvloom-frame-data') {
                            clearTimeout(timer);
                            window.removeEventListener('message', onMsg);
                            resolve(d);
                        } else if (d && d.type === 'canvloom-frame-error') {
                            clearTimeout(timer);
                            window.removeEventListener('message', onMsg);
                            reject(new Error(d.error || 'frame error'));
                        }
                    };
                    window.addEventListener('message', onMsg);
                    iframe.contentWindow.postMessage({ type: 'canvloom-capture-frame', timeSec: t, width: 960, height: 540, quality: 0.95 }, '*');
                });
            }""",
            t_sec,
        )
        data_url = res.get("dataUrl") or ""
        if "," not in data_url:
            raise RuntimeError(f"canvloom-capture-frame returned no dataUrl at t={t_sec}")
        raw_img = base64.b64decode(data_url.split(",", 1)[1])
        # Convert to PNG for lossless deterministic comparison
        im = Image.open(io.BytesIO(raw_img)).convert("RGB")
        im.save(out_path, format="PNG")

    kf_stats: list[dict[str, Any]] = []
    kf_paths: list[Path] = []
    for idx, t_sec in enumerate(KEYFRAME_TIMES):
        kf_path = kf_dir / f"kf_{idx:02d}_{t_sec:.1f}s.png"
        capture_frame_at(t_sec, kf_path)
        st = image_stats(kf_path)
        st["timeSec"] = t_sec
        st["file"] = kf_path.name
        kf_stats.append(st)
        kf_paths.append(kf_path)

    # Repeat seek at 3.2s to verify deterministic seek
    repeat_path = kf_dir / "kf_repeat_3.2s.png"
    capture_frame_at(3.2, repeat_path)
    repeat_diff = image_mean_abs_diff(kf_paths[2], repeat_path)

    # Compute inter-frame motion diffs
    motion_diffs = [
        image_mean_abs_diff(kf_paths[i], kf_paths[i + 1]) for i in range(len(kf_paths) - 1)
    ]
    max_motion_diff = max(motion_diffs) if motion_diffs else 0.0
    all_blank = all(s["isSolidBlank"] or s["isNearlyBlack"] for s in kf_stats)

    # Run real production exportMotionVideo -> backend FFmpeg MP4
    mp4_path = sample_dir / export_filename
    export_error = ""
    try:
        export_res = page.evaluate(
            """async (opts) => {
                return await window.__Q7_PROD_HARNESS__.exportVideo(opts);
            }""",
            {
                "html": html,
                "assetManifest": asset_manifest,
                "durationSec": duration_sec,
                "title": title,
            },
        )
        if isinstance(export_res, dict) and export_res.get("downloadUrl"):
            dl_url = export_res["downloadUrl"]
            if dl_url.startswith("/"):
                dl_url = base_url + dl_url
            with urllib.request.urlopen(dl_url, timeout=60) as r_mp4:
                mp4_path.write_bytes(r_mp4.read())
        else:
            export_error = f"exportVideo returned no downloadUrl: {export_res}"
    except Exception as e:
        export_res = None
        export_error = str(e)

    ffprobe_info = ffprobe_and_decode_check(mp4_path)
    render_valid = bool(
        ffprobe_info.get("valid")
        and not all_blank
        and repeat_diff <= 2.0
    )
    return {
        "sandboxAttr": sandbox_attr,
        "keyframes": kf_stats,
        "repeatSeekDiffAt3_2s": repeat_diff,
        "interFrameDiffs": motion_diffs,
        "maxInterFrameDiff": max_motion_diff,
        "allFramesBlankOrBlack": all_blank,
        "exportResult": export_res,
        "exportError": export_error,
        "mp4": ffprobe_info,
        "renderStatus": "VALID" if render_valid else "INVALID_RENDER",
    }


def atomic_write_json(path: Path, data: Any) -> None:
    """Atomically write JSON via temp file + os.replace so partial writes never corrupt ledgers."""
    path.parent.mkdir(parents=True, exist_ok=True)
    tmp = path.with_suffix(path.suffix + ".tmp")
    tmp.write_text(json.dumps(data, ensure_ascii=False, indent=2), encoding="utf-8")
    os.replace(tmp, path)


def ensure_clean_output_dir(out_dir: Path) -> None:
    """P0-12: Refuse to overwrite or reuse an output directory that already contains run evidence."""
    if not out_dir.exists():
        out_dir.mkdir(parents=True, exist_ok=True)
        return
    protected_markers = {
        "budget-ledger.json",
        "run-manifest.json",
        "render-integrity.json",
        "S01",
        "S02",
        "S03",
        "S04",
        "M4-edit",
        "blind-review",
    }
    existing = {p.name for p in out_dir.iterdir()}
    overlap = sorted(existing & protected_markers)
    if overlap:
        raise RuntimeError(
            f"Refusing to reuse non-empty output directory {out_dir} containing existing artifacts: {overlap}. "
            "Use a new unique batch directory."
        )


def verify_live_route_config(
    base_url: str,
    provider_id: str,
    text_channel_id: str,
    image_channel_id: str,
    expected_text_proto: str,
    expected_image_proto: str,
    text_model: str,
    image_model: str,
    s03_reuse_only: bool = False,
) -> dict[str, Any]:
    """P0-12 & P0-15: Zero-paid pre-flight verification of provider, channel bindings, protocols, models, and vision support."""
    if not provider_id or not text_channel_id:
        raise RuntimeError(
            "Live mode requires explicit --provider-id and --channel-id (no hardcoded local defaults)"
        )
    if not s03_reuse_only and not image_channel_id:
        raise RuntimeError(
            "Full 4-sample live mode requires explicit --image-channel-id (use --s03-reuse-only for 0-image S03 reuse)"
        )
    st_p, p_data = http_json(f"{base_url}/api/v1/providers", timeout=15)
    if st_p != 200 or not isinstance(p_data, dict):
        raise RuntimeError(f"Pre-flight /api/v1/providers failed ({st_p}): {p_data}")
    providers = p_data.get("providers") or []
    prov = next((p for p in providers if p.get("id") == provider_id), None)
    if not prov or not prov.get("enabled"):
        raise RuntimeError(f"Pre-flight failed: provider {provider_id!r} not found or disabled")
    channels = {ch.get("id"): ch for ch in (prov.get("channels") or [])}
    t_ch = channels.get(text_channel_id)
    if not t_ch or not t_ch.get("enabled"):
        raise RuntimeError(f"Pre-flight failed: text channel {text_channel_id!r} not found/enabled under {provider_id}")
    if t_ch.get("protocolType") != expected_text_proto:
        raise RuntimeError(
            f"Pre-flight protocol mismatch: text channel {text_channel_id} is {t_ch.get('protocolType')!r}, expected {expected_text_proto!r}"
        )
    i_proto = None
    if not s03_reuse_only:
        i_ch = channels.get(image_channel_id)
        if not i_ch or not i_ch.get("enabled"):
            raise RuntimeError(f"Pre-flight failed: image channel {image_channel_id!r} not found/enabled under {provider_id}")
        if i_ch.get("protocolType") != expected_image_proto:
            raise RuntimeError(
                f"Pre-flight protocol mismatch: image channel {image_channel_id} is {i_ch.get('protocolType')!r}, expected {expected_image_proto!r}"
            )
        i_proto = i_ch.get("protocolType")
    st_m, m_data = http_json(f"{base_url}/api/v1/models", timeout=15)
    if st_m != 200 or not isinstance(m_data, dict):
        raise RuntimeError(f"Pre-flight /api/v1/models failed ({st_m}): {m_data}")
    models = m_data.get("models") or []
    text_m = next(
        (
            m
            for m in models
            if m.get("enabled")
            and m.get("providerId") == provider_id
            and m.get("providerModelId") == text_model
            and m.get("channelId") == text_channel_id
        ),
        None,
    )
    if not text_m:
        raise RuntimeError(
            f"Pre-flight model registry check failed: enabled textModel={text_model!r} bound to channelId={text_channel_id!r} not found"
        )
    # P0-15: Verify vision capability for multimodal styleframe attachment (not explicitly disabled).
    caps = text_m.get("capabilities") or {}
    if isinstance(caps, dict) and caps.get("supportsVision") is False:
        raise RuntimeError(f"Pre-flight vision check failed: model {text_model!r} has supportsVision=false")
    if s03_reuse_only and not any(k in text_model.lower() for k in ("gemini", "gpt-4", "gpt-5", "gpt-6", "claude")):
        if not (isinstance(caps, dict) and caps.get("supportsVision") is True):
            raise RuntimeError(f"Pre-flight vision check failed: cannot confirm vision support for {text_model!r}")

    if not s03_reuse_only:
        has_img = any(
            m.get("enabled")
            and m.get("providerId") == provider_id
            and m.get("providerModelId") == image_model
            and (not m.get("channelId") or m.get("channelId") == image_channel_id)
            for m in models
        )
        if not has_img:
            raise RuntimeError(
                f"Pre-flight model registry check failed: enabled imageModel={image_model!r} under provider={provider_id!r} not found"
            )
    return {
        "providerId": provider_id,
        "textChannelId": text_channel_id,
        "textProtocol": t_ch.get("protocolType"),
        "imageChannelId": image_channel_id if not s03_reuse_only else "",
        "imageProtocol": i_proto,
        "textModel": text_model,
        "imageModel": image_model if not s03_reuse_only else "",
        "s03ReuseOnly": s03_reuse_only,
        "visionVerified": True,
    }


def extract_call_counts(resp: dict[str, Any]) -> tuple[int, int, dict[str, Any], bool, str]:
    """P1-20 & Gate 2: Extract text/image call counts and honest token breakdown.
    Rejects blank, incomplete, negative, or contradictory RunReports (never parses them as valid 0 calls).
    """
    empty_tok = {"inputTokens": 0, "outputTokens": 0, "reasoningTokens": 0, "billableOutputTokens": 0, "totalTokens": 0}
    run_report = resp.get("runReport")
    if not isinstance(run_report, dict) or not run_report:
        return 0, 0, empty_tok, False, "missing or empty runReport"

    raw_text_calls = run_report.get("textCalls")
    raw_total_calls = run_report.get("totalCalls")
    stages = run_report.get("stageReports")
    if stages is None:
        stages = []
    if not isinstance(stages, list):
        return 0, 0, empty_tok, False, "malformed runReport.stageReports"

    if raw_text_calls is None and raw_total_calls is None and len(stages) == 0:
        return 0, 0, empty_tok, False, "runReport contains neither textCalls nor stageReports"

    try:
        text_calls = int(raw_text_calls) if raw_text_calls is not None else 0
    except (TypeError, ValueError):
        return 0, 0, empty_tok, False, f"invalid textCalls: {raw_text_calls!r}"
    if text_calls < 0:
        return 0, 0, empty_tok, False, f"negative textCalls: {text_calls}"

    stage_call_count = sum(1 for s in stages if isinstance(s, dict) and s.get("stage"))
    if stage_call_count > 0 and text_calls == 0:
        return 0, 0, empty_tok, False, f"contradictory runReport: textCalls=0 but {stage_call_count} stageReports recorded"
    if stage_call_count > 0 and text_calls < stage_call_count:
        return 0, 0, empty_tok, False, f"contradictory runReport: textCalls={text_calls} < stageReports={stage_call_count}"

    image_ledger = resp.get("imageLedger")
    if image_ledger is None:
        image_ledger = run_report.get("imageLedger") or []
    if not isinstance(image_ledger, list):
        return 0, 0, empty_tok, False, "malformed imageLedger"

    raw_img_calls = run_report.get("imageCalls")
    try:
        image_calls = int(raw_img_calls) if raw_img_calls is not None else len(image_ledger)
    except (TypeError, ValueError):
        return 0, 0, empty_tok, False, f"invalid imageCalls: {raw_img_calls!r}"
    if image_calls < 0:
        return 0, 0, empty_tok, False, f"negative imageCalls: {image_calls}"
    if len(image_ledger) > image_calls:
        return 0, 0, empty_tok, False, f"contradictory imageCalls={image_calls} < len(imageLedger)={len(image_ledger)}"

    reasoning_tokens = sum(int(s.get("reasoningTokens") or 0) for s in stages if isinstance(s, dict))
    tokens = {
        "inputTokens": int(run_report.get("totalInputTokens") or 0),
        "outputTokens": int(run_report.get("totalOutputTokens") or 0),
        "reasoningTokens": reasoning_tokens,
        "billableOutputTokens": int(run_report.get("totalBillableOutputTokens") or 0),
        "totalTokens": int(run_report.get("totalTokens") or 0),
    }
    if any(v < 0 for v in tokens.values()):
        return 0, 0, empty_tok, False, f"negative token counts in runReport: {tokens}"
    return text_calls, image_calls, tokens, True, ""


def validate_resolved_route_and_caps(
    resp: dict[str, Any],
    expected_provider_id: str,
    expected_channel_id: str,
    expected_protocol: str,
    actual_text_calls: int,
    max_text_calls: int,
    actual_image_calls: int,
    max_image_calls: int,
) -> tuple[bool, str, dict[str, str]]:
    """Gate 2: Require explicit non-empty resolvedProviderId/resolvedChannelId/resolvedProtocolType matching expected config,
    and verify actual calls did not exceed reserved caps."""
    r_prov = str(resp.get("resolvedProviderId") or "").strip()
    r_ch = str(resp.get("resolvedChannelId") or "").strip()
    r_proto = str(resp.get("resolvedProtocolType") or "").strip()
    route = {"resolvedProviderId": r_prov, "resolvedChannelId": r_ch, "resolvedProtocolType": r_proto}
    if not r_prov or not r_ch or not r_proto:
        return False, f"missing resolved route fields in response: {route}", route
    if r_prov != expected_provider_id:
        return False, f"resolvedProviderId {r_prov!r} != expected {expected_provider_id!r}", route
    if r_ch != expected_channel_id:
        return False, f"resolvedChannelId {r_ch!r} != expected {expected_channel_id!r}", route
    if r_proto != expected_protocol:
        return False, f"resolvedProtocolType {r_proto!r} != expected {expected_protocol!r}", route
    if actual_text_calls > max_text_calls:
        return False, f"actual textCalls ({actual_text_calls}) exceeded cap ({max_text_calls})", route
    if actual_image_calls > max_image_calls:
        return False, f"actual imageCalls ({actual_image_calls}) exceeded cap ({max_image_calls})", route
    return True, "", route


def evaluate_s03_reuse_verdict(
    http_status: int,
    resp: dict[str, Any],
    expected_sf_id: str,
    expected_proto: str,
    render_info: dict[str, Any] | None,
) -> tuple[str, list[str]]:
    """Gate 2: Evaluate explicit PASS / PARTIAL / FAIL verdict for S03 zero-image styleframe reuse.
    Never passes solely because the image exists or video rendered; requires real Gemini attachment evidence."""
    reasons: list[str] = []
    if http_status != 200:
        return "FAIL", [f"HTTP status {http_status} != 200"]
    q7 = resp.get("q7Report") or {}
    sf = q7.get("styleframeEvidence") or {}
    if not sf.get("reusedExistingStyleframe"):
        reasons.append("reusedExistingStyleframe is not true")
    if sf.get("reusedFromAssetId") != expected_sf_id:
        reasons.append(f"reusedFromAssetId {sf.get('reusedFromAssetId')!r} != expected {expected_sf_id!r}")
    if sf.get("imageApiCalled") or sf.get("imageGenerated"):
        reasons.append("imageApiCalled or imageGenerated must be false for zero-image reuse")
    if not sf.get("reuseRefPinned"):
        reasons.append("reuseRefPinned is not true")
    if not sf.get("attachmentPrepared"):
        reasons.append("attachmentPrepared is not true")
    if not sf.get("sentToTextModel"):
        reasons.append("sentToTextModel is not true")
    if not sf.get("providerResponded"):
        reasons.append("providerResponded is not true")
    if not sf.get("attachedToTextModel"):
        reasons.append("attachedToTextModel is not true")
    if sf.get("attachedProtocol") != expected_proto:
        reasons.append(f"attachedProtocol {sf.get('attachedProtocol')!r} != expected {expected_proto!r}")
    if render_info is None or render_info.get("renderStatus") != "VALID":
        reasons.append(f"renderStatus is {None if render_info is None else render_info.get('renderStatus')!r} (expected VALID)")
    if not reasons:
        return "PASS", []
    # Distinguish PARTIAL (styleframe attached & sent, but render failed) from FAIL
    if sf.get("sentToTextModel") and sf.get("attachedToTextModel") and (render_info is None or render_info.get("renderStatus") != "VALID"):
        return "PARTIAL", reasons
    return "FAIL", reasons


def reserve_sample_in_ledger(
    ledger: dict[str, Any],
    ledger_path: Path,
    sample_id: str,
    reserved_text_calls: int,
    reserved_image_calls: int,
) -> None:
    """P0-12: Durably persist pre-call reservation before sending any upstream request."""
    ledger["inFlightSample"] = {
        "sampleId": sample_id,
        "startedAt": dt.datetime.now(dt.timezone.utc).isoformat(),
        "reservedTextCalls": reserved_text_calls,
        "reservedImageCalls": reserved_image_calls,
        "status": "in_flight",
    }
    atomic_write_json(ledger_path, ledger)


def reconcile_uncertain_sample_in_ledger(
    ledger: dict[str, Any],
    ledger_path: Path,
    sample_id: str,
    reserved_text_calls: int,
    reserved_image_calls: int,
    reason: str,
) -> None:
    """P0-12: Conservatively consume reserved quota and abort when outcome/usage is uncertain."""
    ledger["cumulativeTextCalls"] += reserved_text_calls
    ledger["cumulativeImageCalls"] += reserved_image_calls
    ledger["inFlightSample"] = None
    ledger["aborted"] = True
    ledger["abortReason"] = reason
    ledger["samples"][sample_id] = {
        "status": "uncertain_or_failed",
        "conservativelyChargedTextCalls": reserved_text_calls,
        "conservativelyChargedImageCalls": reserved_image_calls,
        "error": reason,
    }
    atomic_write_json(ledger_path, ledger)


def run_m4_edit_on_s02(
    base_url: str,
    page: Any,
    s02_resp: dict[str, Any],
    s02_dir: Path,
    m4_dir: Path,
    frame_zoom: float = 1.12,
    probe_times: list[float] | None = None,
) -> dict[str, Any]:
    """Execute full zero-LLM M4 edit cycle on S02's REAL generated image_layer."""
    m4_dir.mkdir(parents=True, exist_ok=True)
    run_id = s02_resp.get("runId") or ""
    rev_id = s02_resp.get("revisionId") or ""
    html_sha = s02_resp.get("htmlSha256") or ""
    spec_sha = s02_resp.get("specSha256") or ""
    orig_html = s02_resp.get("html") or ""
    orig_manifest = s02_resp.get("assetManifest") or []
    spec_obj = s02_resp.get("spec") or {}

    # Find an actual registered image_layer object in S02's real output
    target_obj_id = ""
    for scene in spec_obj.get("scenes") or []:
        for obj in scene.get("objects") or []:
            if obj.get("renderKind") == "image_layer" or obj.get("assetBinding"):
                target_obj_id = str(obj.get("id") or "")
                break
        if target_obj_id:
            break
    if not target_obj_id:
        # Check objectBindingReport for any bound image_layer
        obr = s02_resp.get("objectBindingReport") or {}
        for item in obr.get("items") or []:
            if item.get("renderKind") == "image_layer" and item.get("status") == "unique_bound":
                target_obj_id = str(item.get("objectId") or "")
                break

    if not run_id or not target_obj_id:
        return {
            "status": "NOT_APPLICABLE_OR_FAIL",
            "reason": f"S02 real output did not register an editable image_layer (runId={run_id!r}, targetObj={target_obj_id!r})",
            "textModelCalls": 0,
            "imageModelCalls": 0,
        }

    # Upload offline-generated deterministic PNG replacement asset (0 paid calls)
    repl_png = make_png_bytes(512, 512, variant=2)
    repl_path = m4_dir / "offline_replacement_asset.png"
    repl_path.write_bytes(repl_png)
    up_st, up_resp = http_upload_png(f"{base_url}/api/v1/assets", repl_png, "q7-m4-offline-replacement.png")
    if up_st not in (200, 201):
        return {"status": "FAIL", "reason": f"upload replacement asset failed: {up_st} {up_resp}", "textModelCalls": 0, "imageModelCalls": 0}
    repl_asset_id = up_resp["id"]

    # Apply replace_asset + set_image_frame (0 LLM calls)
    patch_payload = {
        "baseRevisionId": rev_id,
        "baseHtmlSha256": html_sha,
        "baseSpecSha256": spec_sha,
        "ops": [
            {"op": "replace_asset", "objectId": target_obj_id, "assetId": repl_asset_id},
            {
                "op": "set_image_frame",
                "objectId": target_obj_id,
                "fit": "cover",
                "zoom": frame_zoom,
                "posX": 55,
                "posY": 45,
            },
        ],
    }
    p_st, p_resp = http_json(f"{base_url}/api/v1/motion/runs/{run_id}/patch", method="POST", payload=patch_payload, timeout=30)
    (m4_dir / "patch_response.json").write_text(json.dumps(p_resp, ensure_ascii=False, indent=2), encoding="utf-8")
    if p_st != 200:
        return {"status": "FAIL", "reason": f"patch failed ({p_st}): {p_resp}", "targetObjectId": target_obj_id, "textModelCalls": 0, "imageModelCalls": 0}

    patched_html = p_resp.get("html") or ""
    patched_manifest = p_resp.get("assetManifest") or []
    patched_rev_id = p_resp.get("revisionId") or ""
    patched_html_sha = p_resp.get("htmlSha256") or ""
    patched_spec_sha = p_resp.get("specSha256") or ""
    (m4_dir / "patched.html").write_text(patched_html, encoding="utf-8")

    probe_times = probe_times or [0.8, 3.2, 6.4]

    def collect_probes_and_frames(html_in: str, manifest_in: list[dict], prefix: str) -> tuple[list[dict], list[str]]:
        page.evaluate(
            "(payload) => window.__Q7_PROD_HARNESS__.setPlayerPayload(payload)",
            {"html": html_in, "assetManifest": manifest_in, "durationSec": 8},
        )
        iframe_loc = page.locator("iframe").first
        iframe_loc.wait_for(state="visible", timeout=20000)
        page.wait_for_timeout(1200)
        probes: list[dict] = []
        frames: list[str] = []
        for idx, t_sec in enumerate(probe_times):
            probe_res = page.evaluate(
                """async (arg) => {
                    const iframe = document.querySelector('iframe');
                    return await window.__Q7_PROD_HARNESS__.probe(iframe, {
                        runSessionId: arg.runId,
                        timeSec: arg.timeSec,
                        timeoutMs: 8000,
                    });
                }""",
                {"runId": run_id, "timeSec": t_sec},
            )
            if isinstance(probe_res, dict):
                probes.append(probe_res)
            frame_res = page.evaluate(
                """async (t) => {
                    const iframe = document.querySelector('iframe');
                    return await new Promise((resolve, reject) => {
                        const timer = setTimeout(() => { window.removeEventListener('message', onMsg); reject(new Error('frame timeout')); }, 15000);
                        const onMsg = (e) => {
                            if (e.source !== iframe.contentWindow) return;
                            const d = e.data;
                            if (d && d.type === 'canvloom-frame-data') {
                                clearTimeout(timer); window.removeEventListener('message', onMsg); resolve(d);
                            } else if (d && d.type === 'canvloom-frame-error') {
                                clearTimeout(timer); window.removeEventListener('message', onMsg); reject(new Error(d.error || 'frame error'));
                            }
                        };
                        window.addEventListener('message', onMsg);
                        iframe.contentWindow.postMessage({ type: 'canvloom-capture-frame', timeSec: t, width: 960, height: 540, quality: 0.92 }, '*');
                    });
                }""",
                t_sec,
            )
            data_url = frame_res.get("dataUrl") or ""
            frames.append(data_url)
            if "," in data_url:
                im = Image.open(io.BytesIO(base64.b64decode(data_url.split(",", 1)[1]))).convert("RGB")
                im.save(m4_dir / f"{prefix}_probe_{idx}_{t_sec:.1f}s.png", format="PNG")
        return probes, frames

    # Collect beforeProbes + beforeFrames on ORIGINAL S02 work
    before_probes, before_frames = collect_probes_and_frames(orig_html, orig_manifest, "before")
    # Collect afterProbes + afterFrames on PATCHED S02 work
    after_probes, after_frames = collect_probes_and_frames(patched_html, patched_manifest, "after")

    # Call official action='verify' with real before/after probes & frames
    verify_payload = {
        "revisionId": patched_rev_id,
        "htmlSha256": patched_html_sha,
        "specSha256": patched_spec_sha,
        "action": "verify",
        "runSessionId": run_id,
        "beforeProbes": before_probes,
        "afterProbes": after_probes,
        "beforeFrames": before_frames,
        "afterFrames": after_frames,
    }
    v_st, v_resp = http_json(f"{base_url}/api/v1/motion/runs/{run_id}/patch/verify", method="POST", payload=verify_payload, timeout=30)
    (m4_dir / "verify_response.json").write_text(json.dumps(v_resp, ensure_ascii=False, indent=2), encoding="utf-8")

    # Export patched MP4 via real motionExporter + FFmpeg
    patched_render = render_and_export_in_browser(
        base_url, page, patched_html, patched_manifest, 8, m4_dir / "patched_render", "S02_M4_Patched", "patched.mp4"
    )

    # Execute official rollback (action='undo')
    u_st, u_resp = http_json(
        f"{base_url}/api/v1/motion/runs/{run_id}/rollback",
        method="POST",
        payload={"action": "undo"},
        timeout=30,
    )
    (m4_dir / "undo_response.json").write_text(json.dumps(u_resp, ensure_ascii=False, indent=2), encoding="utf-8")

    undo_html = u_resp.get("html") or "" if isinstance(u_resp, dict) else ""
    undo_manifest = u_resp.get("assetManifest") or [] if isinstance(u_resp, dict) else []
    undo_render = None
    if u_st == 200 and undo_html:
        undo_render = render_and_export_in_browser(
            base_url, page, undo_html, undo_manifest, 8, m4_dir / "undo_render", "S02_M4_Undo", "undo_restored.mp4"
        )

    # Pixel comparison: Original S02 t=3.2s vs Patched t=3.2s vs Undo-Restored t=3.2s
    orig_kf = s02_dir / "keyframes" / "kf_02_3.2s.png"
    patched_kf = m4_dir / "patched_render" / "keyframes" / "kf_02_3.2s.png"
    undo_kf = m4_dir / "undo_render" / "keyframes" / "kf_02_3.2s.png"
    diff_orig_vs_patched = image_mean_abs_diff(orig_kf, patched_kf) if orig_kf.is_file() and patched_kf.is_file() else None
    diff_orig_vs_undo = image_mean_abs_diff(orig_kf, undo_kf) if orig_kf.is_file() and undo_kf.is_file() else None

    undo_rev_ok = isinstance(u_resp, dict) and u_resp.get("revisionId") == rev_id and u_resp.get("htmlSha256") == html_sha
    m4_ok = (
        p_st == 200
        and v_st == 200
        and isinstance(v_resp, dict)
        and not v_resp.get("rolledBack")
        and patched_render.get("renderStatus") == "VALID"
        and u_st == 200
        and undo_rev_ok
        and undo_render is not None
        and undo_render.get("renderStatus") == "VALID"
        and (diff_orig_vs_patched or 0.0) > 0.5
        and (diff_orig_vs_undo is not None and diff_orig_vs_undo <= 2.5)
    )
    return {
        "status": "PASS" if m4_ok else "PARTIAL_OR_FAIL",
        "targetObjectId": target_obj_id,
        "replacementAssetId": repl_asset_id,
        "replacementAssetSha256": sha256_bytes(repl_png),
        "patchHttpStatus": p_st,
        "patchedRevisionId": patched_rev_id,
        "verifyHttpStatus": v_st,
        "verifyRolledBack": v_resp.get("rolledBack") if isinstance(v_resp, dict) else None,
        "verifySummary": v_resp.get("verification") if isinstance(v_resp, dict) else None,
        "undoHttpStatus": u_st,
        "undoRestoredRevisionId": u_resp.get("revisionId") if isinstance(u_resp, dict) else None,
        "undoMatchesOriginalSha": undo_rev_ok,
        "pixelDiffOrigVsPatchedAt3_2s": diff_orig_vs_patched,
        "pixelDiffOrigVsUndoAt3_2s": diff_orig_vs_undo,
        "patchedRender": patched_render,
        "undoRender": undo_render,
        "textModelCalls": 0,
        "imageModelCalls": 0,
    }


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--mode", choices=["mock", "live"], required=True)
    parser.add_argument("--s03-reuse-only", action="store_true", help="P0-15: Run ONLY S03 reusing an existing reference_only styleframeAssetId with 0 image calls.")
    parser.add_argument("--styleframe-asset-id", type=str, default="ast_f5b2b56d-3698-4559-bc2b-fa368884227f")
    parser.add_argument("--max-text-calls", type=int, default=0, help="Explicit max text calls override (defaults to 2 in --s03-reuse-only, 16 in full 4-sample mode).")
    parser.add_argument("--out-dir", type=str, default="")
    parser.add_argument("--batch-id", type=str, default="")
    parser.add_argument("--provider-id", type=str, default="")
    parser.add_argument("--channel-id", type=str, default="")
    parser.add_argument("--image-channel-id", type=str, default="")
    parser.add_argument("--expected-text-protocol", type=str, default="gemini.generate")
    parser.add_argument("--expected-image-protocol", type=str, default="openai.images.generate")
    parser.add_argument("--text-model", type=str, default="gemini-4-neon")
    parser.add_argument("--image-model", type=str, default="gpt-image-2")
    args = parser.parse_args()

    s03_reuse_only = bool(args.s03_reuse_only)
    active_order = ["S03"] if s03_reuse_only else EXECUTION_ORDER
    max_total_img_calls = 0 if s03_reuse_only else MAX_TOTAL_IMAGE_CALLS
    if args.max_text_calls > 0:
        max_total_txt_calls = args.max_text_calls
    else:
        max_total_txt_calls = 2 if s03_reuse_only else MAX_TOTAL_TEXT_CALLS
    per_task_txt_cap = min(PER_TASK_MAX_TEXT_CALLS, max_total_txt_calls) if s03_reuse_only else PER_TASK_MAX_TEXT_CALLS

    batch_id = args.batch_id.strip() or dt.datetime.now().strftime("%Y%m%d-%H%M%S")
    if args.out_dir:
        out_dir = Path(args.out_dir).resolve()
    elif args.mode == "live":
        prefix = "q7-s03-reuse-smoke" if s03_reuse_only else "q7-live-smoke"
        out_dir = ROOT / "data" / "motion-quality" / f"{prefix}-{batch_id}"
    else:
        out_dir = Path(tempfile.mkdtemp(prefix="canvloom-q7-smoke-mock-"))
    ensure_clean_output_dir(out_dir)

    if args.mode == "live":
        if not args.provider_id.strip() or not args.channel_id.strip():
            raise RuntimeError(
                "P0-12/P0-15: --mode live requires explicit --provider-id and --channel-id (no hardcoded local defaults)"
            )
        if not s03_reuse_only and not args.image_channel_id.strip():
            raise RuntimeError(
                "P0-12: --mode live requires explicit --provider-id, --channel-id, and --image-channel-id "
                "(no hardcoded local defaults)"
            )
        if s03_reuse_only and not args.styleframe_asset_id.strip():
            raise RuntimeError("P0-15: --s03-reuse-only requires a non-empty --styleframe-asset-id")

    tmp_work = Path(tempfile.mkdtemp(prefix="canvloom-q7-smoke-build-"))
    bin_path = tmp_work / ("canvloom-server.exe" if os.name == "nt" else "canvloom-server")
    print(f"[Q7-Smoke:{args.mode}] Building Go server binary...")
    subprocess.run(["go", "build", "-o", str(bin_path), "./cmd/server"], cwd=ROOT, check=True)

    print(f"[Q7-Smoke:{args.mode}] Building isolated Q7ProductionHarness frontend bundle...")
    harness_dist = build_harness_dist(tmp_work / "harness-dist")

    mock_server = None
    mock_state: dict[str, Any] = {}
    server_proc = None
    server_log = None
    ledger_path = out_dir / "budget-ledger.json"

    try:
        if args.mode == "mock":
            data_dir = tmp_work / "mock-data"
            data_dir.mkdir(parents=True, exist_ok=True)
            mock_server, mock_port, mock_state = start_mock_upstream()
            server_proc, server_log, base_url = start_canvloom_server(
                bin_path, data_dir, harness_dist, out_dir / "server.log", enable_q7_env=True
            )
            st, prov = http_json(
                f"{base_url}/api/v1/providers",
                method="POST",
                payload={
                    "name": "Q7 Mock Gemini+Images",
                    "baseUrl": f"http://127.0.0.1:{mock_port}",
                    "apiKey": "mock-key",
                    "channels": [
                        {"protocolType": "gemini.generate", "baseUrlMode": "root", "timeoutMs": 30000},
                        {"protocolType": "openai.images.generate", "baseUrlMode": "root", "timeoutMs": 30000},
                    ],
                },
            )
            assert st in (200, 201), f"mock provider create failed: {st} {prov}"
            prov_id = prov["id"]
            text_ch_id = next(c["id"] for c in prov["channels"] if c["protocolType"] == "gemini.generate")
            img_ch_id = next(c["id"] for c in prov["channels"] if c["protocolType"] == "openai.images.generate")
            text_model = "gemini-4-neon"
            image_model = "gpt-image-2"
            reuse_sf_id = ""
            if s03_reuse_only:
                # Seed an isolated persisted reference_only styleframe in mock SQLite (0 image API calls)
                import sqlite3
                up_st, up_sf = http_upload_png(
                    f"{base_url}/api/v1/assets", make_png_bytes(384, 256, variant=3), "mock-reused-sf.png"
                )
                assert up_st in (200, 201), f"seed mock styleframe failed: {up_st} {up_sf}"
                reuse_sf_id = up_sf["id"]
                conn = sqlite3.connect(str(data_dir / "canvloom.db"))
                conn.execute(
                    "INSERT OR REPLACE INTO asset_governance (asset_id, origin_kind, usage_class, license, has_alpha, pixel_count, verified, provenance_json, updated_at) VALUES (?, 'ai_generated', 'reference_only', 'provider_generated_terms', 1, 98304, 1, '{}', datetime('now'))",
                    (reuse_sf_id,),
                )
                conn.commit()
                conn.close()
            preflight_route = {
                "providerId": prov_id,
                "textChannelId": text_ch_id,
                "textProtocol": "gemini.generate",
                "imageChannelId": "" if s03_reuse_only else img_ch_id,
                "imageProtocol": None if s03_reuse_only else "openai.images.generate",
                "textModel": text_model,
                "imageModel": "" if s03_reuse_only else image_model,
                "s03ReuseOnly": s03_reuse_only,
                "styleframeAssetId": reuse_sf_id,
            }
        else:
            data_dir = ROOT / "data"
            server_proc, server_log, base_url = start_canvloom_server(
                bin_path, data_dir, harness_dist, out_dir / "server.log", enable_q7_env=True
            )
            prov_id = args.provider_id.strip()
            text_ch_id = args.channel_id.strip()
            img_ch_id = args.image_channel_id.strip()
            text_model = args.text_model
            image_model = args.image_model
            reuse_sf_id = args.styleframe_asset_id.strip() if s03_reuse_only else ""
            preflight_route = verify_live_route_config(
                base_url,
                prov_id,
                text_ch_id,
                img_ch_id,
                args.expected_text_protocol,
                args.expected_image_protocol,
                text_model,
                image_model,
                s03_reuse_only=s03_reuse_only,
            )

        ledger: dict[str, Any] = {
            "batchId": batch_id,
            "mode": args.mode,
            "startedAt": dt.datetime.now(dt.timezone.utc).isoformat(),
            "preflightRoute": preflight_route,
            "costBudgetMode": "target_only",
            "targetBudgetUsd": TARGET_BUDGET_USD,
            "hardCaps": {
                "maxTotalTextCalls": max_total_txt_calls,
                "maxTotalImageCalls": max_total_img_calls,
                "perTaskMaxTextCalls": per_task_txt_cap,
                "perTaskDeadlineSec": PER_TASK_DEADLINE_SEC,
                "m4EditModelCalls": 0,
            },
            "cumulativeTextCalls": 0,
            "cumulativeImageCalls": 0,
            "cumulativeInputTokens": 0,
            "cumulativeOutputTokens": 0,
            "cumulativeReasoningTokens": 0,
            "cumulativeBillableOutputTokens": 0,
            "cumulativeTotalTokens": 0,
            "actualCostUsd": None,
            "costStatus": "unknown",
            "inFlightSample": None,
            "aborted": False,
            "abortReason": "",
            "samples": {},
        }
        atomic_write_json(ledger_path, ledger)
        render_integrity: dict[str, Any] = {}
        sample_responses: dict[str, dict[str, Any]] = {}

        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            page = browser.new_page(viewport={"width": 1280, "height": 800})
            page.goto(f"{base_url}/?__q7_harness=1", wait_until="domcontentloaded")
            page.wait_for_function("() => Boolean(window.__Q7_PROD_HARNESS__)", timeout=20000)

            for sample_id in active_order:
                if ledger["aborted"]:
                    break

                # Enforce hard cumulative caps BEFORE sending request
                rem_text = max_total_txt_calls - ledger["cumulativeTextCalls"]
                rem_img = max_total_img_calls - ledger["cumulativeImageCalls"]
                if rem_text <= 0:
                    ledger["aborted"] = True
                    ledger["abortReason"] = f"cumulative text call cap ({max_total_txt_calls}) reached"
                    atomic_write_json(ledger_path, ledger)
                    break

                req_text_cap = min(per_task_txt_cap, rem_text)
                if s03_reuse_only:
                    q7a, q7b, auth_img, img_cap, img_size = True, False, False, 0, ""
                elif sample_id == "S04":
                    q7a, q7b, auth_img, img_cap, img_size = False, True, True, min(1, rem_img), "1024x1024"
                elif sample_id == "S01":
                    q7a, q7b, auth_img, img_cap, img_size = False, False, False, 0, ""
                elif sample_id == "S02":
                    q7a, q7b, auth_img, img_cap, img_size = False, True, True, min(1, rem_img), "1024x1024"
                else:  # S03
                    q7a, q7b, auth_img, img_cap, img_size = True, False, True, min(1, rem_img), "1536x1024"

                if auth_img and img_cap <= 0:
                    ledger["aborted"] = True
                    ledger["abortReason"] = f"cumulative image call cap ({max_total_img_calls}) exhausted before {sample_id}"
                    atomic_write_json(ledger_path, ledger)
                    break

                sample_dir = out_dir / sample_id
                sample_dir.mkdir(parents=True, exist_ok=True)

                payload: dict[str, Any] = {
                    "prompt": PROMPTS[sample_id],
                    "aspectRatio": "16:9",
                    "durationSec": 8,
                    "language": "zh",
                    "mode": "standard",
                    "routeMode": "manual",
                    "providerId": prov_id,
                    "channelId": text_ch_id,
                    "model": text_model,
                    "disableQualityLoop": True,
                    "enableMotionSpecV2": True,
                    "enableLocalPatchEdit": True,
                    "enableNativeStyleframe": q7a,
                    "enableMultimodalAssets": q7b,
                    "authorizeImageGeneration": auth_img,
                    "maxImageCalls": img_cap,
                    "budget": {
                        "maxCalls": req_text_cap,
                        "maxWallTimeSeconds": PER_TASK_DEADLINE_SEC,
                        "disableQualityLoop": True,
                    },
                }
                if s03_reuse_only:
                    payload["styleframeAssetId"] = reuse_sf_id
                    payload["strictStyleframeReuse"] = True
                    payload["budget"]["disableRetries"] = True
                if auth_img:
                    payload["imageRouteMode"] = "manual"
                    payload["imageProviderId"] = prov_id
                    payload["imageChannelId"] = img_ch_id
                    payload["imageModel"] = image_model
                    if img_size:
                        payload["imageSize"] = img_size

                atomic_write_json(sample_dir / "request.json", payload)
                # P0-12: Durably persist reservation BEFORE issuing upstream request
                reserve_sample_in_ledger(ledger, ledger_path, sample_id, req_text_cap, img_cap if auth_img else 0)

                print(f"[Q7-Smoke:{args.mode}] Running {sample_id} (Q7-A={q7a}, Q7-B={q7b}, imgCap={img_cap}, imgSize={img_size or 'N/A'})...")
                t0 = time.time()
                try:
                    st, resp = http_json(
                        f"{base_url}/api/v1/motion/generate",
                        method="POST",
                        payload=payload,
                        timeout=PER_TASK_DEADLINE_SEC + 30,
                    )
                except Exception as exc:
                    reconcile_uncertain_sample_in_ledger(
                        ledger,
                        ledger_path,
                        sample_id,
                        req_text_cap,
                        img_cap if auth_img else 0,
                        f"{sample_id} request exception/timeout: {exc}",
                    )
                    render_integrity[sample_id] = {"renderStatus": "REQUEST_EXCEPTION", "error": str(exc)}
                    break
                wall_ms = int((time.time() - t0) * 1000)

                atomic_write_json(sample_dir / "response.json", resp)

                if not isinstance(resp, dict):
                    reconcile_uncertain_sample_in_ledger(
                        ledger,
                        ledger_path,
                        sample_id,
                        req_text_cap,
                        img_cap if auth_img else 0,
                        f"{sample_id} non-JSON HTTP {st}",
                    )
                    render_integrity[sample_id] = {"renderStatus": "NON_JSON_RESPONSE", "httpStatus": st}
                    break

                t_calls, i_calls, tok, has_report, report_err = extract_call_counts(resp)
                if not has_report:
                    reconcile_uncertain_sample_in_ledger(
                        ledger,
                        ledger_path,
                        sample_id,
                        req_text_cap,
                        img_cap if auth_img else 0,
                        f"{sample_id} invalid/missing runReport (HTTP {st}, {report_err}); conservatively charged reserved quota",
                    )
                    render_integrity[sample_id] = {"renderStatus": "INVALID_RUN_REPORT", "httpStatus": st, "error": report_err}
                    break

                route_ok, route_err, resolved_route = validate_resolved_route_and_caps(
                    resp,
                    prov_id,
                    text_ch_id,
                    args.expected_text_protocol,
                    t_calls,
                    req_text_cap,
                    i_calls,
                    img_cap if auth_img else 0,
                )

                ledger["cumulativeTextCalls"] += t_calls
                ledger["cumulativeImageCalls"] += i_calls
                ledger["cumulativeInputTokens"] += tok["inputTokens"]
                ledger["cumulativeOutputTokens"] += tok["outputTokens"]
                ledger["cumulativeReasoningTokens"] += tok["reasoningTokens"]
                ledger["cumulativeBillableOutputTokens"] += tok["billableOutputTokens"]
                ledger["cumulativeTotalTokens"] += tok["totalTokens"]
                ledger["inFlightSample"] = None

                rr = resp.get("runReport") or {}
                resolved_proto = resolved_route["resolvedProtocolType"]
                resolved_ch = resolved_route["resolvedChannelId"]
                resolved_prov = resolved_route["resolvedProviderId"]

                sample_entry = {
                    "httpStatus": st,
                    "wallMs": wall_ms,
                    "textCalls": t_calls,
                    "imageCalls": i_calls,
                    "tokens": tok,
                    "requestedModel": text_model,
                    "returnedModel": resp.get("providerReturnedModel") or rr.get("providerReturnedModel"),
                    "resolvedProviderId": resolved_prov,
                    "resolvedChannelId": resolved_ch,
                    "resolvedProtocolType": resolved_proto,
                    "runId": resp.get("runId"),
                    "revisionId": resp.get("revisionId"),
                    "q7Report": resp.get("q7Report"),
                    "imageLedger": resp.get("imageLedger"),
                    "assetManifestCount": len(resp.get("assetManifest") or []),
                }
                ledger["samples"][sample_id] = sample_entry
                sample_responses[sample_id] = resp
                atomic_write_json(ledger_path, ledger)

                # Save HTML, Spec, AssetManifest, and copy any generated/referenced assets
                html_str = resp.get("html") or ""
                if html_str:
                    (sample_dir / "motion.html").write_text(html_str, encoding="utf-8")
                if resp.get("spec"):
                    atomic_write_json(sample_dir / "spec.json", resp["spec"])
                manifest = resp.get("assetManifest") or []
                atomic_write_json(sample_dir / "asset_manifest.json", manifest)

                # Download persisted assets for evidence archival
                assets_out = sample_dir / "assets"
                assets_out.mkdir(exist_ok=True)
                for idx_a, entry in enumerate(manifest):
                    aid = entry.get("assetId")
                    if aid:
                        try:
                            with urllib.request.urlopen(f"{base_url}/api/v1/assets/{aid}/content", timeout=15) as r_a:
                                raw_a = r_a.read()
                                ext = ".jpg" if "jpeg" in str(entry.get("mimeType", "")).lower() else ".png"
                                (assets_out / f"{idx_a}_{aid}_{entry.get('usageClass','asset')}{ext}").write_bytes(raw_a)
                        except Exception:
                            pass

                # Gate 2 / P0-12: Hard stop if resolved route is missing/drifted or actual calls exceeded reserved cap
                if not route_ok:
                    ledger["aborted"] = True
                    ledger["abortReason"] = f"{sample_id} route/cap guard triggered: {route_err}"
                    atomic_write_json(ledger_path, ledger)
                    print(f"[Q7-Smoke:{args.mode}] HARD STOP: {ledger['abortReason']}")
                    break

                # Hard stop check for S04 unexpected image call
                if sample_id == "S04" and i_calls > 0:
                    ledger["aborted"] = True
                    ledger["abortReason"] = f"S04 unexpectedly invoked image generation ({i_calls} calls)"
                    atomic_write_json(ledger_path, ledger)
                    print(f"[Q7-Smoke:{args.mode}] HARD STOP: {ledger['abortReason']}")
                    break

                # Render & export MP4 in real MotionPlayer
                if st == 200 and html_str:
                    print(f"[Q7-Smoke:{args.mode}] Rendering & exporting {sample_id} in real MotionPlayer...")
                    r_info = render_and_export_in_browser(
                        base_url, page, html_str, manifest, 8, sample_dir, f"Q7_{sample_id}", "export.mp4"
                    )
                    render_integrity[sample_id] = r_info
                    print(
                        f"[Q7-Smoke:{args.mode}] {sample_id}: HTTP={st}, proto={resolved_proto}, textCalls={t_calls}, imgCalls={i_calls}, "
                        f"render={r_info['renderStatus']}, mp4Valid={r_info['mp4'].get('valid')}, "
                        f"repeatSeekDiff={r_info['repeatSeekDiffAt3_2s']}"
                    )
                else:
                    render_integrity[sample_id] = {"renderStatus": "GENERATION_FAILED", "httpStatus": st}
                    print(f"[Q7-Smoke:{args.mode}] {sample_id} generation failed: HTTP {st}")

                # Immediately execute M4 zero-LLM edit verification after S02
                if sample_id == "S02" and st == 200 and html_str:
                    print(f"[Q7-Smoke:{args.mode}] Running M4 zero-LLM edit verification on real S02 work...")
                    m4_res = run_m4_edit_on_s02(base_url, page, resp, sample_dir, out_dir / "M4-edit")
                    atomic_write_json(out_dir / "M4-edit" / "m4_summary.json", m4_res)
                    render_integrity["M4-edit"] = m4_res
                    print(
                        f"[Q7-Smoke:{args.mode}] M4-edit status={m4_res.get('status')}, "
                        f"origVsPatched={m4_res.get('pixelDiffOrigVsPatchedAt3_2s')}, "
                        f"origVsUndo={m4_res.get('pixelDiffOrigVsUndoAt3_2s')}"
                    )

            browser.close()

        # Build anonymous blind-review pack ONLY from fresh VALID S01 & S02 outputs produced in THIS batch
        blind_dir = out_dir / "blind-review"
        blind_dir.mkdir(exist_ok=True)
        s01_ok = "S01" in sample_responses and (render_integrity.get("S01") or {}).get("renderStatus") == "VALID"
        s02_ok = "S02" in sample_responses and (render_integrity.get("S02") or {}).get("renderStatus") == "VALID"
        s01_mp4 = out_dir / "S01" / "export.mp4"
        s02_mp4 = out_dir / "S02" / "export.mp4"
        if s01_ok and s02_ok and s01_mp4.is_file() and s02_mp4.is_file():
            pair = [("S01", s01_mp4), ("S02", s02_mp4)]
            rng = random.SystemRandom()
            rng.shuffle(pair)
            labels = ["Clip_Alpha", "Clip_Beta"]
            unblind_map = {}
            for lbl, (sid, src_mp4) in zip(labels, pair):
                dst = blind_dir / f"{lbl}.mp4"
                shutil.copy2(src_mp4, dst)
                unblind_map[lbl] = {"sampleId": sid, "batchId": batch_id, "sha256": sha256_file(dst)}
            atomic_write_json(blind_dir / "unblinding-map.json", unblind_map)

        # Compute explicit final verdict (PASS / PARTIAL / FAIL)
        verdict = "PASS"
        verdict_reasons: list[str] = []
        if ledger["aborted"]:
            verdict = "FAIL"
            verdict_reasons.append(ledger["abortReason"])
        elif s03_reuse_only:
            s03_resp = sample_responses.get("S03") or {}
            s03_st = int((ledger["samples"].get("S03") or {}).get("httpStatus") or 0)
            verdict, verdict_reasons = evaluate_s03_reuse_verdict(
                s03_st, s03_resp, reuse_sf_id, args.expected_text_protocol, render_integrity.get("S03")
            )
        else:
            all_valid = all(
                (render_integrity.get(sid) or {}).get("renderStatus") == "VALID"
                for sid in active_order
            )
            if not all_valid:
                verdict = "PARTIAL" if any((render_integrity.get(sid) or {}).get("renderStatus") == "VALID" for sid in active_order) else "FAIL"
                verdict_reasons.append("one or more samples did not reach VALID renderStatus")

        ledger["verdict"] = verdict
        ledger["verdictReasons"] = verdict_reasons
        ledger["finishedAt"] = dt.datetime.now(dt.timezone.utc).isoformat()
        if args.mode == "mock":
            ledger["mockUpstreamAudit"] = {
                "imageCalls": mock_state["image_calls"],
                "textCalls": mock_state["text_calls"],
                "imageRequests": mock_state["image_requests"],
                "geminiInlineDataCount": len(mock_state["gemini_inline_shas"]),
                "geminiInlineDataShas": mock_state["gemini_inline_shas"],
            }

        atomic_write_json(ledger_path, ledger)
        atomic_write_json(out_dir / "render-integrity.json", render_integrity)
        atomic_write_json(
            out_dir / "run-manifest.json",
            {
                "batchId": batch_id,
                "mode": args.mode,
                "s03ReuseOnly": s03_reuse_only,
                "styleframeAssetId": reuse_sf_id if s03_reuse_only else "",
                "outDir": str(out_dir),
                "textModel": text_model,
                "imageModel": "" if s03_reuse_only else image_model,
                "expectedTextProtocol": args.expected_text_protocol,
                "expectedImageProtocol": "" if s03_reuse_only else args.expected_image_protocol,
                "executionOrder": active_order,
                "hardCaps": ledger["hardCaps"],
                "costBudgetMode": "target_only",
                "targetBudgetUsd": TARGET_BUDGET_USD,
                "verdict": verdict,
                "verdictReasons": verdict_reasons,
                "aborted": ledger["aborted"],
                "abortReason": ledger["abortReason"],
            },
        )

        print(f"\n[Q7-Smoke:{args.mode}] Complete. Verdict={verdict}, Evidence saved to: {out_dir}")
        print(
            f"[Q7-Smoke:{args.mode}] Cumulative textCalls={ledger['cumulativeTextCalls']}/{max_total_txt_calls}, "
            f"imageCalls={ledger['cumulativeImageCalls']}/{max_total_img_calls}, aborted={ledger['aborted']}"
        )

        if args.mode == "mock":
            assert not ledger["aborted"], f"Mock smoke aborted: {ledger['abortReason']}"
            assert verdict == "PASS", f"Mock smoke verdict={verdict}: {verdict_reasons}"
            if s03_reuse_only:
                assert list(ledger["samples"].keys()) == ["S03"], f"P0-15: expected ONLY S03, got {list(ledger['samples'].keys())}"
                assert ledger["cumulativeTextCalls"] <= max_total_txt_calls, f"Expected <= {max_total_txt_calls} text calls"
                assert ledger["cumulativeImageCalls"] == 0 and mock_state["image_calls"] == 0, "P0-15: S03 reuse must make 0 image calls"
                assert len(mock_state["gemini_inline_shas"]) == 1, "P0-15: S03 reuse must attach real Gemini inlineData"
                assert render_integrity["S03"]["renderStatus"] == "VALID", f"S03 render invalid: {render_integrity['S03']}"
                print("[Q7-Smoke:mock:s03-reuse-only] ALL ZERO-IMAGE S03 REUSE ASSERTIONS PASSED!")
            else:
                assert ledger["samples"]["S04"]["imageCalls"] == 0, "S04 must skip image generation"
                assert ledger["samples"]["S01"]["imageCalls"] == 0, "S01 must have 0 image calls"
                assert ledger["samples"]["S02"]["imageCalls"] == 1, "S02 must have 1 image call"
                assert ledger["samples"]["S03"]["imageCalls"] == 1, "S03 must have 1 image call"
                assert mock_state["image_calls"] == 2, f"Expected 2 total mock image calls, got {mock_state['image_calls']}"
                assert any(r["size"] == "1536x1024" for r in mock_state["image_requests"]), "S03 must request 1536x1024"
                assert len(mock_state["gemini_inline_shas"]) == 1, "S03 must send real Gemini inlineData attachment"
                assert render_integrity["M4-edit"]["status"] == "PASS", f"M4 mock failed: {render_integrity['M4-edit']}"
                for sid in EXECUTION_ORDER:
                    assert render_integrity[sid]["renderStatus"] == "VALID", f"{sid} render invalid: {render_integrity[sid]}"
                print("[Q7-Smoke:mock] ALL ZERO-PAID MOCK ASSERTIONS PASSED!")
            return 0
        return 0 if verdict == "PASS" else 1
    finally:
        if server_proc is not None:
            server_proc.terminate()
            try:
                server_proc.wait(timeout=5)
            except Exception:
                server_proc.kill()
        if server_log is not None:
            server_log.close()
        if mock_server is not None:
            mock_server.shutdown()
            mock_server.server_close()
        shutil.rmtree(tmp_work, ignore_errors=True)


if __name__ == "__main__":
    raise SystemExit(main())

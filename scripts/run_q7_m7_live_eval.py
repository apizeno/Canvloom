#!/usr/bin/env python3
"""Canvloom Motion Agent 2.5 — Q7 M7 Official 7-Sample Live Quality Evaluation Runner.

Supports:
  - `--mode mock`: Zero-paid offline verification of all 7 samples (A1, A2, B1, B2, C1, C2, C3),
    shared 14-call text / 0-call image budget ledger, protocol-drift circuit breaker,
    official Q7ProductionHarness MP4 export, deterministic seek, and sealed blind mapping.
  - `--mode live`: Executes the maintainer-authorized 7-sample live evaluation against
    `gemini-4-neon` (`gemini.generate`) with strict hard caps:
      * totalMaxTextCalls = 14 (max 2 per sample: Planning 1 + Implementing 1)
      * totalMaxImageCalls = 0 (reuses frozen B03 styleframe, S02 headphones PNG, and real Blender 4.2.23 GLB)
      * disableRetries = true, disableQualityLoop = true, per-task deadline = 360s
      * Unified controlled parameters: 16:9, 8s, 24fps, 960x540, zh, standard, MotionSpec 2.0
"""

from __future__ import annotations

import argparse
import base64
import hashlib
import http.server
import json
import os
import random
import shutil
import socket
import socketserver
import subprocess
import sys
import tempfile
import threading
import time
import urllib.error
import urllib.request
from datetime import datetime, timezone
from pathlib import Path

from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent
FRONTEND_DIR = ROOT / "frontend"
REAL_BLENDER_GLB = ROOT / "data" / "motion-quality" / "q7-m45c2-real-blender-6s-evidence" / "b01_real_blender.glb"
_NO_PROXY_OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))

PROVIDER_ID_DEFAULT = os.environ.get("CANVLOOM_EVAL_PROVIDER_ID", "")
CHANNEL_ID_DEFAULT = os.environ.get("CANVLOOM_EVAL_CHANNEL_ID", "")
TEXT_MODEL_DEFAULT = "gemini-4-neon"
TEXT_PROTOCOL_DEFAULT = "gemini.generate"
B03_STYLEFRAME_ID = "ast_f5b2b56d-3698-4559-bc2b-fa368884227f"
B03_STYLEFRAME_SHA = "e9cf4677e381a367cde114b5dfb2e0c82b625575c361e7aafbfbffc289ac7f82"
S02_HEADPHONE_ASSET_ID = "ast_1aad76b7-f87a-4d70-bf0a-ca2c2cda6f38"

PROMPT_B03 = "把品牌故事画成极简几何叙事动画，用色块变形与大字标题讲清理念"
PROMPT_Q7_P01 = (
    "制作一段 8 秒、16:9 的高端无线头戴式耳机概念产品宣传动效。"
    "产品采用深石墨黑金属与柔软皮革材质，突出优雅的工业设计、精致细节和真实光泽。"
    "运用电影级灯光、产品主体揭示、层次化构图、流畅镜头运动及精简的程序化文字排版，营造高端科技品牌广告的视觉质感。"
)
PROMPT_B01_3D = (
    "制作一段 8 秒、16:9 的精密智能影像硬件核心结构爆炸拆解与重组动效。"
    "重点展示四大独立核心部件：CNC 金属外壳（part-housing-shell）、光学镜头组（part-optical-lens）、"
    "主控芯片（part-main-soc）与高密度电池（part-battery-pack），"
    "配合真实空间透视镜头运动、清晰引导线与精简中文技术规格标注，先聚合展示，再空间爆炸拆解并多角度观察，最后精准重组。"
)


def sha256_bytes(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def sha256_file(p: Path) -> str:
    return sha256_bytes(p.read_bytes())


def find_free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return int(s.getsockname()[1])


def http_req(
    url: str,
    method: str = "GET",
    body: bytes | None = None,
    content_type: str = "application/json",
    timeout: int = 390,
) -> tuple[int, dict]:
    req = urllib.request.Request(url, data=body, method=method)
    if body is not None:
        req.add_header("Content-Type", content_type)
    try:
        with _NO_PROXY_OPENER.open(req, timeout=timeout) as resp:
            raw = resp.read().decode("utf-8", errors="replace")
            return resp.status, json.loads(raw) if raw.strip() else {}
    except urllib.error.HTTPError as e:
        raw = e.read().decode("utf-8", errors="replace")
        try:
            return e.code, json.loads(raw) if raw.strip() else {}
        except Exception:
            return e.code, {"raw": raw}


def http_json(url: str, method: str = "GET", payload: dict | None = None, timeout: int = 390) -> tuple[int, dict]:
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    return http_req(url, method=method, body=data, content_type="application/json", timeout=timeout)


def build_harness_dist(out_dir: Path) -> Path:
    pnpm = "pnpm.cmd" if os.name == "nt" else "pnpm"
    env = os.environ.copy()
    env["VITE_ENABLE_Q7_HARNESS"] = "true"
    res = subprocess.run(
        [pnpm, "exec", "vite", "build", "--outDir", str(out_dir), "--emptyOutDir"],
        cwd=FRONTEND_DIR, env=env, capture_output=True, text=True, check=False,
    )
    if res.returncode != 0:
        raise RuntimeError(f"harness build failed:\n{res.stdout}\n{res.stderr}")
    return out_dir


def start_server(bin_path: Path, data_dir: Path, static_dir: Path, log_path: Path, live_mode: bool):
    port = find_free_port()
    env = {k: v for k, v in os.environ.items() if not k.startswith("CANVLOOM_")}
    env.update({
        "CANVLOOM_ENV": "development" if live_mode else "test",
        "CANVLOOM_ADDR": f"127.0.0.1:{port}",
        "CANVLOOM_DATA_DIR": str(data_dir),
        "CANVLOOM_DB_PATH": str(data_dir / "canvloom.db"),
        "CANVLOOM_ASSETS_DIR": str(data_dir / "assets"),
        "CANVLOOM_STATIC_DIR": str(static_dir),
        "CANVLOOM_MOTION_Q6_ENABLED": "true",
        "CANVLOOM_MOTION_Q7_NATIVE_STYLEFRAME": "true",
        "CANVLOOM_MOTION_Q7_MULTIMODAL_ASSETS": "true",
    })
    if not live_mode:
        env["CANVLOOM_MASTER_KEY"] = "m7-mock-eval-master-key"
    log_f = open(log_path, "w", encoding="utf-8")
    proc = subprocess.Popen([str(bin_path)], cwd=ROOT, env=env, stdout=log_f, stderr=subprocess.STDOUT, text=True)
    base_url = f"http://127.0.0.1:{port}"
    for _ in range(40):
        try:
            st, _ = http_json(f"{base_url}/api/v1/health", timeout=2)
            if st == 200:
                return proc, log_f, base_url
        except Exception:
            pass
        time.sleep(0.25)
    proc.terminate()
    log_f.close()
    raise RuntimeError("Canvloom server failed to become healthy")


def decode_image_bytes_to_rgb(img_bytes: bytes, width: int, height: int) -> bytes:
    proc = subprocess.run(
        [
            "ffmpeg", "-v", "error", "-f", "image2pipe", "-i", "pipe:0",
            "-vf", f"scale={width}:{height}", "-f", "rawvideo", "-pix_fmt", "rgb24", "pipe:1",
        ],
        input=img_bytes,
        capture_output=True,
        check=True,
    )
    return proc.stdout


def mean_rgb_diff(a: bytes, b: bytes) -> float:
    if not a or not b or len(a) != len(b):
        return 255.0
    return sum(abs(x - y) for x, y in zip(a, b)) / float(len(a))


def compute_conservative_text_calls(http_status: int, run_rep: dict, reserved_per_sample: int = 2) -> tuple[int, bool]:
    """P0-30: Never undercount missing, malformed, or contradictory run reports."""
    if not isinstance(run_rep, dict):
        return reserved_per_sample, True
    raw_calls = run_rep.get("textCalls")
    stages = run_rep.get("stageReports")
    if stages is not None and not isinstance(stages, list):
        return reserved_per_sample, True
    stage_count = len(stages) if isinstance(stages, list) else 0
    # Strict integer check (reject bool, str, float, None, negative).
    is_valid_int = isinstance(raw_calls, int) and not isinstance(raw_calls, bool)
    if is_valid_int and raw_calls > 0 and raw_calls >= stage_count:
        return raw_calls, False
    if http_status == 400 and is_valid_int and raw_calls == 0 and stage_count == 0:
        return 0, False
    safe_raw = raw_calls if (is_valid_int and raw_calls > 0) else 0
    return max(safe_raw, stage_count, reserved_per_sample), True


def evaluate_runtime_validity(
    rt: dict,
    width: int,
    height: int,
    expect_three: bool = False,
) -> dict:
    """P0-30: Multi-timestamp geometry audit, deterministic seek check, and real WebGL/3D status."""
    frames = rt.get("frames") or []
    vp = rt.get("viewportState")
    three_st = rt.get("threeStatus") or {}
    probes_by_time = rt.get("probesByTime")
    if not isinstance(probes_by_time, list) or len(probes_by_time) == 0:
        # Fallback to legacy single probeAtMid only if explicitly present as a dict.
        single_probe = rt.get("probeAtMid")
        probes_by_time = [{"timeSec": 0.4, "probe": single_probe}] if isinstance(single_probe, dict) else []
    violations: list[str] = []

    # 1. Real deterministic seek verification (repeated, reverse, out-of-order on same Runtime instance).
    seek_status = "NOT_EVALUATED"
    seek_evidence: dict = {"frameCount": len(frames), "repeatDiffs": [], "motionDiffs": [], "frameSha256s": []}
    if len(frames) >= 5:
        rgbs: list[bytes] = []
        for fr in frames:
            du = str(fr.get("dataUrl") or "")
            if "," not in du:
                violations.append("seek_frame_missing_data_url")
                continue
            raw_img = base64.b64decode(du.split(",", 1)[1])
            seek_evidence["frameSha256s"].append(sha256_bytes(raw_img))
            rgbs.append(decode_image_bytes_to_rgb(raw_img, width, height))
        if len(rgbs) >= 5:
            d_rev = round(mean_rgb_diff(rgbs[0], rgbs[2]), 3)
            d_ooo = round(mean_rgb_diff(rgbs[0], rgbs[4]), 3)
            d_mot1 = round(mean_rgb_diff(rgbs[0], rgbs[1]), 3)
            d_mot2 = round(mean_rgb_diff(rgbs[0], rgbs[3]), 3)
            seek_evidence["repeatDiffs"] = [d_rev, d_ooo]
            seek_evidence["motionDiffs"] = [d_mot1, d_mot2]
            if max(d_rev, d_ooo) <= 1.5:
                seek_status = "PASS"
            else:
                seek_status = "FAIL"
                violations.append(f"non_deterministic_seek (reverseDiff={d_rev}, outOfOrderDiff={d_ooo} > 1.5)")
            if max(d_mot1, d_mot2) < 0.25:
                violations.append(f"static_or_frozen_timeline (motionDiffs={d_mot1},{d_mot2})")
    else:
        violations.append("missing_seek_evidence")

    # 2. Multi-timestamp canvas geometry & persistent clipping audit.
    # Missing viewportState or missing probe data -> NOT_EVALUATED (NEVER PASS!).
    geom_status = "NOT_EVALUATED"
    geom_evidence: dict = {
        "viewportState": vp,
        "sampledTimestamps": len(probes_by_time),
        "persistentClippedObjects": [],
        "transientClippedObjects": [],
    }
    if not isinstance(vp, dict) or not vp.get("mode") or len(probes_by_time) == 0:
        geom_status = "NOT_EVALUATED"
        violations.append("missing_geometry_evidence")
    else:
        geom_status = "PASS"
        if vp.get("mode") == "ambiguous_overflow":
            geom_status = "FAIL"
            violations.append(f"ambiguous_canvas_overflow: {vp.get('diagnostic')}")

        clip_counts: dict[str, int] = {}
        vis_counts: dict[str, int] = {}
        primary_subject_ids: set[str] = set()
        heavy_clip_timestamps = 0
        primary_tokens = ("hero", "subject", "product", "main", "focal", "model", "character", "stage")

        def is_primary_subject(obj: dict, visible_count: int) -> bool:
            oid_l = str(obj.get("objectId") or "").lower()
            role_l = str(obj.get("role") or "").lower()
            if any(tok in oid_l or tok in role_l for tok in primary_tokens):
                return True
            if visible_count == 1:
                return True
            bbox = obj.get("bbox")
            if isinstance(bbox, dict):
                try:
                    area = float(bbox.get("width") or 0.0) * float(bbox.get("height") or 0.0)
                    if area >= 0.12:
                        return True
                except (TypeError, ValueError):
                    pass
            return False

        for item in probes_by_time:
            pr = item.get("probe") if isinstance(item, dict) else None
            objs = pr.get("objects") if isinstance(pr, dict) and isinstance(pr.get("objects"), list) else []
            vis_non_dec = [o for o in objs if o.get("visible") and not o.get("isDecorativeLayer")]
            clipped_here = []
            for o in vis_non_dec:
                oid = str(o.get("objectId") or "")
                if not oid:
                    continue
                vis_counts[oid] = vis_counts.get(oid, 0) + 1
                if is_primary_subject(o, len(vis_non_dec)):
                    primary_subject_ids.add(oid)
                if (
                    o.get("clipped")
                    and not o.get("hasClipOrMask")
                    and any(e in (o.get("clippedEdges") or []) for e in ("left", "right", "top", "bottom"))
                ):
                    clip_counts[oid] = clip_counts.get(oid, 0) + 1
                    clipped_here.append(oid)
            if len(vis_non_dec) >= 2 and (len(clipped_here) / float(len(vis_non_dec))) >= 0.6:
                heavy_clip_timestamps += 1

        # Distinguish transient single-timestamp entrance/exit clips from persistent subject clipping.
        # Q8 P0-30 strengthening: a single primary/hero subject persistently clipped across timestamps MUST fail.
        min_persist = 2 if len(probes_by_time) >= 2 else 1
        persistent = sorted(oid for oid, cnt in clip_counts.items() if cnt >= min_persist)
        persistent_primary = sorted(oid for oid in persistent if oid in primary_subject_ids)
        transient = sorted(oid for oid, cnt in clip_counts.items() if 0 < cnt < min_persist)
        geom_evidence["persistentClippedObjects"] = persistent
        geom_evidence["persistentPrimaryClippedObjects"] = persistent_primary
        geom_evidence["primarySubjectIds"] = sorted(primary_subject_ids)
        geom_evidence["transientClippedObjects"] = transient
        if heavy_clip_timestamps >= min_persist or len(persistent) >= 2 or len(persistent_primary) >= 1:
            geom_status = "FAIL"
            violations.append(
                f"persistent_abnormal_clipping (persistent={persistent}, primary={persistent_primary}, heavyTimestamps={heavy_clip_timestamps}/{len(probes_by_time)})"
            )

    # 3. Real WebGL / 3D runtime status (not HTML string matching).
    three_runtime_status = "not_applicable"
    if expect_three or bool(three_st.get("isThreePiece")):
        if not three_st:
            three_runtime_status = "NOT_EVALUATED"
            violations.append("three_runtime_status_missing")
        elif three_st.get("isThreePiece") and three_st.get("available") and int(three_st.get("renderCount") or 0) >= 1:
            three_runtime_status = "PASS"
        else:
            three_runtime_status = "FAIL"
            violations.append(
                f"three_runtime_invalid (available={three_st.get('available')}, reason={three_st.get('reason')}, renderCount={three_st.get('renderCount')})"
            )

    passed = (
        seek_status == "PASS"
        and geom_status == "PASS"
        and three_runtime_status in ("PASS", "not_applicable")
        and len(violations) == 0
    )
    return {
        "passed": passed,
        "deterministicSeekStatus": seek_status,
        "seekEvidence": seek_evidence,
        "geometryStatus": geom_status,
        "geometryEvidence": geom_evidence,
        "threeRuntimeStatus": three_runtime_status,
        "threeStatus": three_st,
        "violations": violations,
    }


def ffprobe_and_keyframes(
    mp4_path: Path,
    kf_dir: Path,
    duration_sec: float,
    expected_w: int = 960,
    expected_h: int = 540,
    expected_fps: int = 24,
) -> dict:
    kf_dir.mkdir(parents=True, exist_ok=True)
    ffp = json.loads(subprocess.run(
        ["ffprobe", "-v", "error", "-show_entries", "stream=codec_name,width,height,r_frame_rate,nb_frames:format=duration", "-of", "json", str(mp4_path)],
        check=True, capture_output=True, text=True,
    ).stdout)
    st = ffp["streams"][0]
    dur = float(ffp["format"]["duration"])
    nb = int(st.get("nb_frames", "0"))
    fps_raw = str(st.get("r_frame_rate", "0/1"))
    fps_num = float(fps_raw.split("/")[0]) / float(fps_raw.split("/")[1]) if "/" in fps_raw else float(fps_raw or 0)
    dec = subprocess.run(["ffmpeg", "-v", "error", "-i", str(mp4_path), "-f", "null", "-"], capture_output=True, text=True)
    decode_ok = dec.returncode == 0 and not dec.stderr.strip()

    times = [0.0, min(2.0, duration_sec * 0.25), min(4.0, duration_sec * 0.5), min(6.0, duration_sec * 0.75), max(0.0, duration_sec - 0.2)]
    kf_paths = []
    for idx, t in enumerate(times):
        out_p = kf_dir / f"kf_{idx:02d}_{t:.1f}s.png"
        subprocess.run(["ffmpeg", "-v", "error", "-y", "-ss", f"{t:.3f}", "-i", str(mp4_path), "-frames:v", "1", str(out_p)], check=True)
        kf_paths.append(out_p.name)

    def grab_rgb(t_sec: float) -> bytes:
        return subprocess.run(
            ["ffmpeg", "-v", "error", "-ss", f"{t_sec:.3f}", "-i", str(mp4_path), "-frames:v", "1", "-f", "rawvideo", "-pix_fmt", "rgb24", "pipe:1"],
            check=True, capture_output=True,
        ).stdout

    rgb0 = grab_rgb(min(0.5, duration_sec * 0.1))
    rgb1 = grab_rgb(min(4.0, duration_sec * 0.5))
    rgb2 = grab_rgb(max(0.4, duration_sec - 0.3))
    diff_01 = mean_rgb_diff(rgb0, rgb1)
    diff_12 = mean_rgb_diff(rgb1, rgb2)

    mp4_violations: list[str] = []
    if not decode_ok:
        mp4_violations.append("ffmpeg_decode_failed")
    if st["codec_name"] != "h264":
        mp4_violations.append(f"unexpected_codec:{st['codec_name']}")
    if st["width"] != expected_w or st["height"] != expected_h:
        mp4_violations.append(f"unexpected_dimensions:{st['width']}x{st['height']}!=expected_{expected_w}x{expected_h}")
    if abs(fps_num - expected_fps) > 0.5:
        mp4_violations.append(f"unexpected_fps:{fps_num}!=expected_{expected_fps}")
    if abs(dur - duration_sec) > 0.25:
        mp4_violations.append(f"unexpected_duration:{dur:.3f}s!=expected_{duration_sec:.3f}s")
    min_frames = max(24, int(round(duration_sec * expected_fps)) - 2)
    if nb < min_frames:
        mp4_violations.append(f"missing_frames:{nb}<min_{min_frames}")
    if max(diff_01, diff_12) < 0.5:
        mp4_violations.append(f"static_mp4_frames:{diff_01:.3f},{diff_12:.3f}")

    return {
        "codec": st["codec_name"],
        "width": st["width"],
        "height": st["height"],
        "fps": fps_raw,
        "nbFrames": nb,
        "durationSec": round(dur, 3),
        "decodeOk": decode_ok,
        "decodeStderr": dec.stderr.strip(),
        "sizeBytes": mp4_path.stat().st_size,
        "sha256": sha256_file(mp4_path),
        "motionDiffStartToMid": round(diff_01, 3),
        "motionDiffMidToEnd": round(diff_12, 3),
        "keyframes": kf_paths,
        "mp4Violations": mp4_violations,
        "validRender": len(mp4_violations) == 0,
    }


def start_mock_gemini_m7():
    state = {"calls": 0}
    mock_spec = json.dumps({
        "schemaVersion": "2.0", "title": "M7 Mock Piece",
        "canvas": {"width": 960, "height": 540, "fps": 24, "duration": 8},
        "intent": {"type": "brand-story", "objective": "M7 mock dry-run"},
        "artDirection": {"concept": "Clean geometric motion", "palette": ["#0B1220", "#38BDF8", "#F59E0B"]},
        "scenes": [{
            "id": "s01", "start": 0, "end": 8, "purpose": "Main showcase", "visual": "Animated geometric stage",
            "objects": [{"id": "obj-title", "label": "Title", "role": "headline", "renderKind": "html", "lifecycle": [0, 8], "copyText": "M7 MOCK", "editableProps": ["text"]}],
        }],
    })
    mock_html = """<!doctype html><html><head><meta charset="utf-8"><style>
html,body{margin:0;width:960px;height:540px;background:#0b1220;overflow:hidden;font-family:sans-serif}
#box{position:absolute;left:120px;top:180px;width:180px;height:180px;border-radius:24px;background:linear-gradient(135deg,#38bdf8,#f59e0b)}
#t{position:absolute;left:120px;top:70px;color:#f8fafc;font-size:42px;font-weight:700}
</style></head><body><div data-cv-scene="s01"><div id="t" data-cv-obj="obj-title" data-cv-text="obj-title">M7 MOCK</div><div id="box"></div></div>
<script>const tl=gsap.timeline({paused:true});tl.to('#box',{x:520,rotation:180,scale:1.25,duration:8,ease:'power2.inOut'},0);window.CanvloomMotion.registerTimeline(tl,8);</script></body></html>"""

    class Handler(http.server.BaseHTTPRequestHandler):
        def log_message(self, format, *args):
            return

        def do_POST(self):
            length = int(self.headers.get("Content-Length", "0"))
            _ = self.rfile.read(length)
            state["calls"] += 1
            txt = mock_spec if (state["calls"] % 2 == 1) else mock_html
            evt = {"candidates": [{"content": {"parts": [{"text": txt}]}, "finishReason": "STOP"}], "usageMetadata": {"promptTokenCount": 50, "candidatesTokenCount": 90, "totalTokenCount": 140}}
            payload = f"data: {json.dumps(evt)}\n\n".encode("utf-8")
            self.send_response(200)
            self.send_header("Content-Type", "text/event-stream")
            self.send_header("Content-Length", str(len(payload)))
            self.end_headers()
            self.wfile.write(payload)

    srv = socketserver.TCPServer(("127.0.0.1", 0), Handler)
    port = srv.server_address[1]
    threading.Thread(target=srv.serve_forever, daemon=True).start()
    return srv, f"http://127.0.0.1:{port}", state


def build_samples(glb_asset_id: str | None, live_mode: bool) -> list[dict]:
    return [
        {
            "id": "A1", "group": "A", "task": "B03_brand_narrative", "condition": "Q7-OFF",
            "prompt": PROMPT_B03,
            "flags": {"enableNativeStyleframe": False, "enableMultimodalAssets": False, "enableThreeHybrid": False},
        },
        {
            "id": "A2", "group": "A", "task": "B03_brand_narrative", "condition": "Q7-A_native_styleframe_reuse",
            "prompt": PROMPT_B03,
            "flags": {
                "enableNativeStyleframe": True, "enableMultimodalAssets": False, "enableThreeHybrid": False,
                **({"styleframeAssetId": B03_STYLEFRAME_ID, "strictStyleframeReuse": True} if live_mode else {}),
            },
        },
        {
            "id": "B1", "group": "B", "task": "Q7-P01_headphones", "condition": "Q7-OFF",
            "prompt": PROMPT_Q7_P01,
            "flags": {"enableNativeStyleframe": False, "enableMultimodalAssets": False, "enableThreeHybrid": False},
        },
        {
            "id": "B2", "group": "B", "task": "Q7-P01_headphones", "condition": "Q7-B_production_asset_reuse",
            "prompt": PROMPT_Q7_P01,
            "flags": {
                "enableNativeStyleframe": False, "enableMultimodalAssets": True, "enableThreeHybrid": False,
                **({"authorizedAssetIds": [S02_HEADPHONE_ASSET_ID]} if live_mode else {}),
            },
        },
        {
            "id": "C1", "group": "C", "task": "B01_hardware_teardown", "condition": "Q7-OFF",
            "prompt": PROMPT_B01_3D,
            "flags": {"enableNativeStyleframe": False, "enableMultimodalAssets": False, "enableThreeHybrid": False},
        },
        {
            "id": "C2", "group": "C", "task": "B01_hardware_teardown", "condition": "M45C1_three_hybrid_autonomous",
            "prompt": PROMPT_B01_3D,
            "flags": {"enableNativeStyleframe": False, "enableMultimodalAssets": False, "enableThreeHybrid": True},
        },
        {
            "id": "C3", "group": "C", "task": "B01_hardware_teardown", "condition": "M45C2_three_plus_real_blender_glb",
            "prompt": PROMPT_B01_3D,
            "flags": {
                "enableNativeStyleframe": False, "enableMultimodalAssets": False, "enableThreeHybrid": True,
                **({"authorizedAssetIds": [glb_asset_id]} if glb_asset_id else {}),
            },
        },
    ]


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--mode", choices=["mock", "live"], required=True)
    parser.add_argument("--batch-id", default="q7-m7-live-20261221")
    parser.add_argument("--provider-id", default=PROVIDER_ID_DEFAULT)
    parser.add_argument("--channel-id", default=CHANNEL_ID_DEFAULT)
    parser.add_argument("--text-model", default=TEXT_MODEL_DEFAULT)
    args = parser.parse_args()

    live_mode = args.mode == "live"
    duration_sec = 8 if live_mode else 2
    out_root = ROOT / "data" / "motion-quality" / (args.batch_id if live_mode else "q7-m7-mock-dryrun")
    if live_mode and out_root.exists():
        raise RuntimeError(f"Refusing to overwrite existing live batch directory: {out_root}")
    out_root.mkdir(parents=True, exist_ok=True)

    tmp_work = Path(tempfile.mkdtemp(prefix="canvloom-m7-eval-"))
    bin_path = tmp_work / ("canvloom-server.exe" if os.name == "nt" else "canvloom-server")
    subprocess.run(["go", "build", "-o", str(bin_path), "./cmd/server"], cwd=ROOT, check=True)
    harness_dist = build_harness_dist(tmp_work / "harness-dist")

    mock_srv = None
    server_proc = None
    server_log = None
    try:
        if live_mode:
            # Reuse real local data/ (with verified providers, channels, B03 styleframe, S02 headphones PNG)
            data_dir = ROOT / "data"
            server_proc, server_log, base_url = start_server(bin_path, data_dir, harness_dist, out_root / "server.log", live_mode=True)
            prov_id = args.provider_id
            chan_id = args.channel_id
            # Upload real Blender 4.2.23 LTS GLB into live asset service (0 paid calls!)
            if not REAL_BLENDER_GLB.is_file():
                raise RuntimeError(f"Missing real Blender GLB: {REAL_BLENDER_GLB}")
            st_glb, glb_resp = http_req(
                f"{base_url}/api/v1/assets/glb?fileName=b01_real_blender_m7.glb&source=blender_4.2.23_lts",
                method="POST", body=REAL_BLENDER_GLB.read_bytes(), content_type="model/gltf-binary",
            )
            if st_glb != 201:
                raise RuntimeError(f"Failed to register real Blender GLB for C3: {st_glb} {glb_resp}")
            glb_asset_id = glb_resp["asset"]["id"]
        else:
            data_dir = tmp_work / "mock-data"
            data_dir.mkdir(parents=True, exist_ok=True)
            server_proc, server_log, base_url = start_server(bin_path, data_dir, harness_dist, out_root / "server.log", live_mode=False)
            mock_srv, mock_url, _ = start_mock_gemini_m7()
            st_p, pr = http_json(f"{base_url}/api/v1/providers", "POST", {
                "name": "M7 Mock Gemini", "baseUrl": mock_url, "apiKey": "offline-only",
                "channels": [{"protocolType": "gemini.generate", "baseUrlMode": "root", "timeoutMs": 15000}],
            })
            if st_p not in (200, 201):
                raise RuntimeError(f"mock provider failed: {st_p} {pr}")
            prov_id, chan_id = pr["id"], pr["channels"][0]["id"]
            glb_asset_id = None

        samples = build_samples(glb_asset_id, live_mode)
        total_max_text_calls = 14
        total_max_image_calls = 0
        used_text_calls = 0
        used_image_calls = 0
        ledger: list[dict] = []
        results: dict[str, dict] = {}
        batch_halted_reason: str | None = None

        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True, args=["--use-gl=angle", "--use-angle=swiftshader", "--enable-unsafe-swiftshader"])
            ctx = browser.new_context(viewport={"width": 1280, "height": 800})
            page = ctx.new_page()
            page.goto(f"{base_url}/?__q7_harness=1", wait_until="networkidle")

            for s in samples:
                sid = s["id"]
                s_dir = out_root / sid
                s_dir.mkdir(parents=True, exist_ok=True)

                if used_text_calls + 2 > total_max_text_calls:
                    batch_halted_reason = f"hard_text_call_budget_exhausted_before_{sid} ({used_text_calls}/{total_max_text_calls})"
                    break

                req_payload = {
                    "routeMode": "manual",
                    "providerId": prov_id,
                    "channelId": chan_id,
                    "model": args.text_model,
                    "prompt": s["prompt"],
                    "mode": "standard",
                    "durationSec": duration_sec,
                    "aspectRatio": "16:9",
                    "language": "zh",
                    "visionEnabled": True,
                    "disableQualityLoop": True,
                    "enableMotionSpecV2": True,
                    "enableLocalPatchEdit": True,
                    "authorizeImageGeneration": False,
                    "maxImageCalls": 0,
                    "budget": {
                        "maxCalls": 2,
                        "disableQualityLoop": True,
                        "disableRetries": True,
                        "costBudgetMode": "target_only",
                        "maxDurationMs": 360000,
                    },
                    **s["flags"],
                }
                (s_dir / "request.json").write_text(json.dumps(req_payload, indent=2, ensure_ascii=False), encoding="utf-8")

                print(f"[M7 {args.mode}] Running {sid} ({s['task']} | {s['condition']})...", flush=True)
                t0 = time.perf_counter()
                http_status, resp = http_json(f"{base_url}/api/v1/motion/generate", "POST", req_payload, timeout=390)
                elapsed_s = round(time.perf_counter() - t0, 2)

                # Save full sanitized response & sub-artifacts
                (s_dir / "response_sanitized.json").write_text(json.dumps(resp, indent=2, ensure_ascii=False), encoding="utf-8")
                run_rep = resp.get("runReport") or {}
                (s_dir / "run_report.json").write_text(json.dumps(run_rep, indent=2, ensure_ascii=False), encoding="utf-8")
                if resp.get("spec") is not None:
                    (s_dir / "spec.json").write_text(json.dumps(resp["spec"], indent=2, ensure_ascii=False), encoding="utf-8")
                html_str = resp.get("html") or ""
                if html_str:
                    (s_dir / "motion.html").write_text(html_str, encoding="utf-8")
                manifest = resp.get("assetManifest") or []
                (s_dir / "asset_manifest.json").write_text(json.dumps(manifest, indent=2, ensure_ascii=False), encoding="utf-8")

                # P0-30: Conservative call ledger accounting (missing/contradictory charges full reserved cap=2).
                actual_text, conservative_charged = compute_conservative_text_calls(http_status, run_rep, reserved_per_sample=2)
                actual_img = len(resp.get("imageLedger") or [])
                used_text_calls += actual_text
                used_image_calls += actual_img

                resolved_proto = str(resp.get("resolvedProtocolType") or "")
                proto_ok = (resolved_proto == TEXT_PROTOCOL_DEFAULT) if resolved_proto else False

                entry = {
                    "sampleId": sid,
                    "group": s["group"],
                    "task": s["task"],
                    "condition": s["condition"],
                    "httpStatus": http_status,
                    "status": resp.get("status"),
                    "error": resp.get("error"),
                    "elapsedSec": elapsed_s,
                    "requestedModel": args.text_model,
                    "returnedModel": run_rep.get("providerReturnedModel"),
                    "resolvedProviderId": resp.get("resolvedProviderId"),
                    "resolvedChannelId": resp.get("resolvedChannelId"),
                    "resolvedProtocolType": resolved_proto,
                    "protocolMatch": proto_ok,
                    "textCallsUsed": actual_text,
                    "conservativeLedgerFallback": conservative_charged,
                    "imageCallsUsed": actual_img,
                    "totalInputTokens": run_rep.get("totalInputTokens"),
                    "totalOutputTokens": run_rep.get("totalOutputTokens"),
                    "totalBillableOutputTokens": run_rep.get("totalBillableOutputTokens"),
                    "totalTokens": run_rep.get("totalTokens"),
                    "unknownPricingCalls": run_rep.get("unknownPricingCalls"),
                    "costUsd": run_rep.get("estimatedCostUsd"),
                    "stageReports": run_rep.get("stageReports") or [],
                    "technicalPassed": run_rep.get("technicalPassed"),
                    "q7Flags": run_rep.get("q7Flags"),
                    "q7Report": run_rep.get("q7Report"),
                    "usesThreeJS": False,
                    "usesGLTFLoader": "/motion/vendor/three/gltf-loader.min.js" in html_str and "loadGLBFromDataUrl" in html_str,
                    "validityClass": "TECHNICAL_FAILED" if http_status != 200 else "INVALID_RENDER",
                    "renderStatus": "NOT_RENDERED",
                    "mp4": None,
                    "runtimeValidity": None,
                    "deterministicSeekStatus": "not_evaluated",
                }

                # Render & export MP4 + real P0-30 runtime/seek/geometry/WebGL audit via Q7ProductionHarness
                if html_str.strip():
                    try:
                        rt_raw = page.evaluate(
                            """async (a) => await window.__Q7_PROD_HARNESS__.verifyRuntimeAndSeek({
                                html: a.html, assetManifest: a.manifest, durationSec: a.dur, width: 960, height: 540
                            })""",
                            {"html": html_str, "manifest": manifest, "dur": duration_sec},
                        )
                        expect_three = bool(s["flags"].get("enableThreeHybrid")) and not live_mode is False and "/motion/vendor/three/three.min.js" in html_str
                        rt_val = evaluate_runtime_validity(rt_raw, 960, 540, expect_three=expect_three)
                        entry["runtimeValidity"] = rt_val
                        entry["deterministicSeekStatus"] = rt_val["deterministicSeekStatus"]
                        entry["usesThreeJS"] = rt_val["threeRuntimeStatus"] == "PASS"

                        exp = page.evaluate(
                            """async (a) => await window.__Q7_PROD_HARNESS__.exportVideo({
                                html: a.html, assetManifest: a.manifest, durationSec: a.dur, title: a.title
                            })""",
                            {"html": html_str, "manifest": manifest, "dur": duration_sec, "title": f"m7_{sid}"},
                        )
                        mp4_bytes = _NO_PROXY_OPENER.open(f"{base_url}{exp['downloadUrl']}", timeout=60).read()
                        mp4_path = s_dir / "export.mp4"
                        mp4_path.write_bytes(mp4_bytes)
                        mp4_meta = ffprobe_and_keyframes(mp4_path, s_dir / "keyframes", float(duration_sec))
                        entry["mp4"] = mp4_meta
                        if mp4_meta["validRender"] and rt_val["passed"]:
                            entry["renderStatus"] = "RENDERED_OK"
                            entry["validityClass"] = "VALID_RENDER"
                        else:
                            entry["renderStatus"] = "INVALID_RENDER"
                            entry["validityClass"] = "INVALID_RENDER"
                    except Exception as exp_err:
                        entry["renderStatus"] = "INVALID_RENDER"
                        entry["validityClass"] = "INVALID_RENDER"
                        entry["renderError"] = str(exp_err)

                ledger.append(entry)
                results[sid] = entry
                (s_dir / "sample_evidence.json").write_text(json.dumps(entry, indent=2, ensure_ascii=False), encoding="utf-8")
                print(
                    f"[M7 {args.mode}] {sid} done: http={http_status} textCalls={actual_text} (cum={used_text_calls}/{total_max_text_calls}) "
                    f"proto={resolved_proto} render={entry['renderStatus']} three={entry['usesThreeJS']} gltf={entry['usesGLTFLoader']} ({elapsed_s}s)",
                    flush=True,
                )

                # Protocol drift or unauthorized image call circuit breaker
                if resolved_proto and not proto_ok:
                    batch_halted_reason = f"protocol_drift_detected_on_{sid}: expected {TEXT_PROTOCOL_DEFAULT}, got {resolved_proto}"
                    break
                if used_image_calls > total_max_image_calls:
                    batch_halted_reason = f"unauthorized_image_call_detected_on_{sid}: {used_image_calls} > 0"
                    break

            browser.close()

        # Build sealed randomized blind-review clips per group (A, B, C)
        blind_dir = out_root / "blind-review"
        blind_dir.mkdir(parents=True, exist_ok=True)
        rng = random.Random(20261221)
        blind_mapping: dict[str, list[dict]] = {"A": [], "B": [], "C": []}
        for grp in ("A", "B", "C"):
            grp_samples = [r for r in ledger if r["group"] == grp]
            rng.shuffle(grp_samples)
            for idx_g, item in enumerate(grp_samples, start=1):
                anon_id = f"M7_{grp}_{idx_g}"
                src_mp4 = out_root / item["sampleId"] / "export.mp4"
                dst_mp4 = blind_dir / f"{anon_id}.mp4"
                mp4_sha = None
                if src_mp4.is_file():
                    shutil.copy2(src_mp4, dst_mp4)
                    mp4_sha = sha256_file(dst_mp4)
                blind_mapping[grp].append({
                    "anonymousId": anon_id,
                    "sampleId": item["sampleId"],
                    "condition": item["condition"],
                    "renderStatus": item["renderStatus"],
                    "file": dst_mp4.name if dst_mp4.is_file() else None,
                    "mp4Sha256": mp4_sha,
                })

        (out_root / "blind-mapping-sealed.json").write_text(json.dumps(blind_mapping, indent=2, ensure_ascii=False), encoding="utf-8")
        (out_root / "call_ledger.json").write_text(json.dumps(ledger, indent=2, ensure_ascii=False), encoding="utf-8")

        manifest_summary = {
            "schemaVersion": "1.0",
            "batchId": args.batch_id if live_mode else "q7-m7-mock-dryrun",
            "mode": args.mode,
            "completedAtUtc": datetime.now(timezone.utc).isoformat(),
            "textModel": args.text_model,
            "expectedProtocol": TEXT_PROTOCOL_DEFAULT,
            "totalMaxTextCalls": total_max_text_calls,
            "totalTextCallsUsed": used_text_calls,
            "totalImageCallsUsed": used_image_calls,
            "batchHaltedReason": batch_halted_reason,
            "realBlenderGlbAssetId": glb_asset_id,
            "humanQualityImproved": "not_evaluated",
            "samplesSummary": [
                {
                    "id": r["sampleId"], "condition": r["condition"], "httpStatus": r["httpStatus"],
                    "textCalls": r["textCallsUsed"], "imageCalls": r["imageCallsUsed"],
                    "protocol": r["resolvedProtocolType"], "technicalPassed": r["technicalPassed"],
                    "usesThreeJS": r["usesThreeJS"], "usesGLTFLoader": r["usesGLTFLoader"],
                    "renderStatus": r["renderStatus"], "totalTokens": r["totalTokens"],
                    "elapsedSec": r["elapsedSec"],
                }
                for r in ledger
            ],
        }
        (out_root / "run_manifest.json").write_text(json.dumps(manifest_summary, indent=2, ensure_ascii=False), encoding="utf-8")
        print(json.dumps(manifest_summary, indent=2, ensure_ascii=False))
        return 0 if batch_halted_reason is None else 1
    finally:
        if mock_srv:
            mock_srv.shutdown()
            mock_srv.server_close()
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

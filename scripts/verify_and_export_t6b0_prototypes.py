#!/usr/bin/env python3
"""Canvloom T6-B0 Real-Time 5s Climax Prototypes — Chromium Sandbox Verifier & FFmpeg Exporter.

Zero paid model calls. Runs all 3 prototypes inside a real `sandbox="allow-scripts"` iframe via
Canvloom's production `canvloom-runtime.js` postMessage bridge:
  1. Verifies 0 JS console errors, 0 page errors, 0 static image stitching.
  2. Verifies `canvloom-probe-objects` recognizes all 8 required objects.
  3. Verifies deterministic repeat seek(3.2s) pixel-for-pixel SHA-256 identity.
  4. Captures 6 keyframe PNGs (0s, 1s, 2.5s, 3.2s, 4.5s, 5s) + 120 frames (5.0s @ 24fps, 960x540).
  5. Exports H.264 + AAC MP4 via FFmpeg with MIT prototype audio cues & exact adelay sync.
  6. Runs FFprobe + decoded-frame non-blank/motion checks.
  7. Stages anonymous blind-review MP4s (T6B0-P01..P03) and saves complete evidence JSON.
"""

from __future__ import annotations

import base64
import functools
import hashlib
import http.server
import io
import json
import shutil
import socketserver
import subprocess
import tempfile
import threading
from datetime import datetime, timezone
from pathlib import Path
from PIL import Image, ImageChops, ImageStat
from playwright.sync_api import sync_playwright

REPO_ROOT = Path(__file__).resolve().parent.parent
PUBLIC_DIR = REPO_ROOT / "frontend" / "public"
AUDIO_DIR = PUBLIC_DIR / "motion" / "audio" / "t5"
BATCH_ID = "q8-t6b0-climax-prototypes-20261229"
OUT_ROOT = REPO_ROOT / "data" / "motion-quality" / BATCH_ID

REQUIRED_OBJECTS = [
    "background",
    "particleSystem",
    "countdown",
    "fireworkEmitter",
    "yearText",
    "lightBurst",
    "cameraOrViewport",
    "audioCue",
]

KEYFRAME_TIMES = [0.0, 1.0, 2.5, 3.2, 4.5, 5.0]

PROTOTYPES = [
    {
        "id": "t6b0_cosmic_reboot",
        "concept": "A",
        "anonId": "T6B0-P02",
        "title": "原型 A：数字宇宙 · 星辰重启",
        "urlPath": "/motion/prototypes/t6b0/t6b0_cosmic_reboot/index.html",
        "specPath": PUBLIC_DIR / "motion" / "prototypes" / "t6b0" / "t6b0_cosmic_reboot" / "motion-spec.json",
        "bgmStartSec": 0.0,
        "cues": [
            ("t5_ny_sfx_code_flow.mp3", 200, 0.55),
            ("t5_ny_sfx_countdown_hit.mp3", 2250, 0.85),
            ("t5_ny_sfx_countdown_hit.mp3", 2480, 0.90),
            ("t5_ny_sfx_countdown_hit.mp3", 2710, 0.95),
            ("t5_ny_sfx_firework_burst.mp3", 3000, 1.00),
            ("t5_ny_sfx_greeting_bloom.mp3", 4200, 0.72),
        ],
    },
    {
        "id": "t6b0_midnight_awakening",
        "concept": "B",
        "anonId": "T6B0-P03",
        "title": "原型 B：未来城市 · 零点觉醒",
        "urlPath": "/motion/prototypes/t6b0/t6b0_midnight_awakening/index.html",
        "specPath": PUBLIC_DIR / "motion" / "prototypes" / "t6b0" / "t6b0_midnight_awakening" / "motion-spec.json",
        "bgmStartSec": 4.0,
        "cues": [
            ("t5_ny_sfx_code_flow.mp3", 800, 0.55),
            ("t5_ny_sfx_countdown_hit.mp3", 2250, 0.85),
            ("t5_ny_sfx_countdown_hit.mp3", 2460, 0.90),
            ("t5_ny_sfx_countdown_hit.mp3", 2680, 0.95),
            ("t5_ny_sfx_launch_rise.mp3", 2850, 0.80),
            ("t5_ny_sfx_firework_burst.mp3", 3000, 1.00),
            ("t5_ny_sfx_firework_burst.mp3", 3440, 0.75),
            ("t5_ny_sfx_greeting_bloom.mp3", 4250, 0.70),
        ],
    },
    {
        "id": "t6b0_archive_of_tomorrow",
        "concept": "C",
        "anonId": "T6B0-P01",
        "title": "原型 C：时间档案馆 · 记忆绽放",
        "urlPath": "/motion/prototypes/t6b0/t6b0_archive_of_tomorrow/index.html",
        "specPath": PUBLIC_DIR / "motion" / "prototypes" / "t6b0" / "t6b0_archive_of_tomorrow" / "motion-spec.json",
        "bgmStartSec": 8.0,
        "cues": [
            ("t5_ny_sfx_code_flow.mp3", 600, 0.50),
            ("t5_ny_sfx_countdown_hit.mp3", 2250, 0.80),
            ("t5_ny_sfx_countdown_hit.mp3", 2410, 0.85),
            ("t5_ny_sfx_countdown_hit.mp3", 2570, 0.90),
            ("t5_ny_sfx_firework_burst.mp3", 3000, 1.00),
            ("t5_ny_sfx_greeting_bloom.mp3", 4200, 0.78),
        ],
    },
]

HOST_HTML = """<!DOCTYPE html>
<html><head><meta charset="utf-8"><style>
html,body{margin:0;padding:0;width:960px;height:540px;overflow:hidden;background:#000;}
iframe{width:960px;height:540px;border:0;display:block;}
</style></head>
<body>
<iframe id="sandboxFrame" sandbox="allow-scripts"></iframe>
<script>
window.__pending = new Map();
window.addEventListener('message', (e) => {
  const d = e.data || {};
  if (!d.requestId || !window.__pending.has(d.requestId)) return;
  const { resolve, reject } = window.__pending.get(d.requestId);
  window.__pending.delete(d.requestId);
  if (d.type === 'canvloom-frame-error' || d.type === 'canvloom-probe-error') {
    reject(new Error(d.error || 'sandbox error'));
  } else {
    resolve(d);
  }
});
window.callSandbox = function(msg) {
  return new Promise((resolve, reject) => {
    const reqId = 'req_' + Math.random().toString(36).slice(2);
    window.__pending.set(reqId, { resolve, reject });
    document.getElementById('sandboxFrame').contentWindow.postMessage({ ...msg, requestId: reqId }, '*');
    setTimeout(() => {
      if (window.__pending.has(reqId)) {
        window.__pending.delete(reqId);
        reject(new Error('timeout waiting for ' + msg.type));
      }
    }, 15000);
  });
};
</script>
</body></html>
"""


class QuietHandler(http.server.SimpleHTTPRequestHandler):
    def log_message(self, format, *args):
        pass

    def do_GET(self):
        if self.path == "/__t6b0_host.html":
            raw = HOST_HTML.encode("utf-8")
            self.send_response(200)
            self.send_header("Content-Type", "text/html; charset=utf-8")
            self.send_header("Content-Length", str(len(raw)))
            self.end_headers()
            self.wfile.write(raw)
            return
        return super().do_GET()


def sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for ch in iter(lambda: f.read(65536), b""):
            h.update(ch)
    return h.hexdigest()


def decode_data_url(data_url: str) -> bytes:
    _, b64 = data_url.split(",", 1)
    return base64.b64decode(b64)


def image_stats(path: Path) -> dict:
    with Image.open(path).convert("RGB") as im:
        gray = im.convert("L")
        st = ImageStat.Stat(gray)
        return {
            "width": im.width,
            "height": im.height,
            "meanLuma": round(st.mean[0], 2),
            "stdLuma": round(st.stddev[0], 2),
        }


def image_mad(p1: Path, p2: Path) -> float:
    with Image.open(p1).convert("RGB") as im1, Image.open(p2).convert("RGB") as im2:
        diff = ImageChops.difference(im1, im2)
        st = ImageStat.Stat(diff)
        return round(sum(st.mean) / 3.0, 3)


def export_mp4_with_audio(frames_dir: Path, out_mp4: Path, bgm_start: float, cues: list[tuple[str, int, float]]) -> dict:
    out_mp4.parent.mkdir(parents=True, exist_ok=True)
    bgm_fp = AUDIO_DIR / "t5_newyear_electronic_bgm.mp3"
    cmd = [
        "ffmpeg", "-y", "-hide_banner", "-loglevel", "error",
        "-framerate", "24",
        "-i", str(frames_dir / "frame_%04d.jpg"),
        "-ss", f"{bgm_start:.2f}", "-t", "5.0", "-i", str(bgm_fp),
    ]
    for fname, _, _ in cues:
        cmd += ["-i", str(AUDIO_DIR / fname)]

    # Build filter_complex: BGM base (trimmed to 5s, fade-out 4.55..5.0) + delayed SFX cues -> amix -> alimiter
    filters = ["[1:a]volume=0.38,afade=t=in:st=0:d=0.25,afade=t=out:st=4.55:d=0.45[bgm]"]
    mix_labels = ["[bgm]"]
    for idx, (_, delay_ms, vol) in enumerate(cues):
        in_idx = idx + 2
        lbl = f"[sfx{idx}]"
        filters.append(f"[{in_idx}:a]adelay={delay_ms}|{delay_ms},volume={vol:.2f}{lbl}")
        mix_labels.append(lbl)
    n_in = len(mix_labels)
    filters.append(
        f"{''.join(mix_labels)}amix=inputs={n_in}:duration=first:normalize=0,alimiter=limit=0.92,atrim=0:5.0[aout]"
    )

    cmd += [
        "-filter_complex", ";".join(filters),
        "-map", "0:v:0", "-map", "[aout]",
        "-c:v", "libx264", "-pix_fmt", "yuv420p", "-crf", "18", "-preset", "medium",
        "-r", "24", "-movflags", "+faststart",
        "-c:a", "aac", "-b:a", "192k", "-ar", "48000", "-ac", "2",
        "-shortest",
        str(out_mp4),
    ]
    subprocess.run(cmd, check=True)

    # Run FFprobe
    probe_out = subprocess.check_output(
        [
            "ffprobe", "-v", "error", "-print_format", "json",
            "-show_format", "-show_streams", str(out_mp4),
        ],
        text=True,
    )
    probe = json.loads(probe_out)
    vstream = next(s for s in probe["streams"] if s["codec_type"] == "video")
    astream = next(s for s in probe["streams"] if s["codec_type"] == "audio")
    dur = float(probe["format"]["duration"])
    assert vstream["codec_name"] == "h264", vstream
    assert int(vstream["width"]) == 960 and int(vstream["height"]) == 540, vstream
    assert abs(dur - 5.0) <= 0.15, f"Unexpected duration: {dur}"
    assert astream["codec_name"] == "aac", astream

    # Verify decoded frames from exported MP4 are non-blank and dynamically changing
    decoded_checks = {}
    with tempfile.TemporaryDirectory(prefix="t6b0-dec-") as dec_tmp:
        dec_dir = Path(dec_tmp)
        for ts in (0.0, 2.5, 3.2, 4.5):
            dp = dec_dir / f"dec_{ts:.1f}.png"
            subprocess.run(
                [
                    "ffmpeg", "-y", "-hide_banner", "-loglevel", "error",
                    "-ss", f"{ts:.2f}", "-i", str(out_mp4),
                    "-frames:v", "1", str(dp),
                ],
                check=True,
            )
            st = image_stats(dp)
            assert st["stdLuma"] > 3.0, f"Blank/flat decoded frame at {ts}s: {st}"
            decoded_checks[f"{ts:.1f}s"] = st
        mad_0_32 = image_mad(dec_dir / "dec_0.0.png", dec_dir / "dec_3.2.png")
        mad_25_32 = image_mad(dec_dir / "dec_2.5.png", dec_dir / "dec_3.2.png")
        mad_32_45 = image_mad(dec_dir / "dec_3.2.png", dec_dir / "dec_4.5.png")
        assert mad_0_32 > 8.0 and mad_25_32 > 8.0, f"Insufficient motion delta in MP4: {mad_0_32}, {mad_25_32}"

    return {
        "videoCodec": vstream["codec_name"],
        "audioCodec": astream["codec_name"],
        "width": int(vstream["width"]),
        "height": int(vstream["height"]),
        "fps": vstream.get("r_frame_rate"),
        "durationSec": round(dur, 3),
        "bytes": out_mp4.stat().st_size,
        "sha256": sha256_file(out_mp4),
        "decodedFrameChecks": decoded_checks,
        "decodedMotionMAD": {
            "0.0s_to_3.2s": mad_0_32,
            "2.5s_to_3.2s": mad_25_32,
            "3.2s_to_4.5s": mad_32_45,
        },
    }


def main() -> None:
    OUT_ROOT.mkdir(parents=True, exist_ok=True)
    blind_dir = OUT_ROOT / "blind-review"
    blind_dir.mkdir(parents=True, exist_ok=True)

    handler = functools.partial(QuietHandler, directory=str(PUBLIC_DIR))
    srv = socketserver.TCPServer(("127.0.0.1", 0), handler)
    port = srv.server_address[1]
    threading.Thread(target=srv.serve_forever, daemon=True).start()
    base_url = f"http://127.0.0.1:{port}"

    audio_provenance = {}
    for mp3_name in sorted({
        "t5_newyear_electronic_bgm.mp3",
        *[c[0] for p in PROTOTYPES for c in p["cues"]],
    }):
        fp = AUDIO_DIR / mp3_name
        audio_provenance[mp3_name] = {
            "path": f"frontend/public/motion/audio/t5/{mp3_name}",
            "license": "MIT (Canvloom original procedural prototype audio, NOT commercial licensed soundtrack)",
            "sha256": sha256_file(fp),
            "bytes": fp.stat().st_size,
        }

    results = []
    unblinding = {}

    try:
        with sync_playwright() as pw:
            browser = pw.chromium.launch(headless=True)
            page = browser.new_page(viewport={"width": 960, "height": 540})

            for proto in PROTOTYPES:
                pid = proto["id"]
                pdir = OUT_ROOT / pid
                kf_dir = pdir / "keyframes"
                kf_dir.mkdir(parents=True, exist_ok=True)

                console_errors = []
                page_errors = []
                page.on("console", lambda msg: console_errors.append(msg.text) if msg.type == "error" else None)
                page.on("pageerror", lambda err: page_errors.append(str(err)))

                # Verify zero static image stitching in prototype source HTML
                src_html = (PUBLIC_DIR / proto["urlPath"].lstrip("/")).read_text(encoding="utf-8")
                assert "<img " not in src_html.lower() and "background-image" not in src_html.lower(), f"Static image detected in {pid}"

                page.goto(f"{base_url}/__t6b0_host.html", wait_until="load")
                page.evaluate(
                    """(src) => {
                        const f = document.getElementById('sandboxFrame');
                        f.src = src;
                    }""",
                    f"{base_url}{proto['urlPath']}",
                )
                page.wait_for_timeout(450)

                ready = page.evaluate("() => window.callSandbox({ type: 'canvloom-ping' })")
                assert ready.get("hasBridge") is True, f"Bridge missing for {pid}: {ready}"
                assert abs(float(ready.get("durationSec", 0)) - 5.0) < 0.01, ready

                # Probe all 8 required objects at climax (3.2s)
                probe = page.evaluate("() => window.callSandbox({ type: 'canvloom-inspect-objects', timeSec: 3.2, maxObjects: 40 })")
                found_ids = sorted({o["objectId"] for o in probe.get("objects", [])})
                missing_objs = [oid for oid in REQUIRED_OBJECTS if oid not in found_ids]
                assert not missing_objs, f"{pid} missing probed objects: {missing_objs}; found={found_ids}"

                # Capture 6 keyframe PNGs + verify deterministic repeat seek(3.2s)
                kf_meta = {}
                for kt in KEYFRAME_TIMES:
                    cap = page.evaluate(
                        "(t) => window.callSandbox({ type: 'canvloom-capture-frame', timeSec: t, width: 960, height: 540, quality: 0.92 })",
                        kt,
                    )
                    raw = decode_data_url(cap["dataUrl"])
                    kfp = kf_dir / f"t_{kt:.1f}s.png"
                    with Image.open(io.BytesIO(raw)) as im:
                        im.save(kfp, "PNG")
                    kf_meta[f"{kt:.1f}s"] = {
                        "file": f"{pid}/keyframes/t_{kt:.1f}s.png",
                        "rawCaptureSha256": hashlib.sha256(raw).hexdigest(),
                        "sha256": sha256_file(kfp),
                        **image_stats(kfp),
                    }

                # Deterministic repeat check: seek(0.0) -> seek(3.2) and verify exact byte identity!
                page.evaluate("() => window.callSandbox({ type: 'canvloom-capture-frame', timeSec: 0.0, width: 960, height: 540, quality: 0.92 })")
                cap_repeat = page.evaluate("() => window.callSandbox({ type: 'canvloom-capture-frame', timeSec: 3.2, width: 960, height: 540, quality: 0.92 })")
                repeat_sha = hashlib.sha256(decode_data_url(cap_repeat["dataUrl"])).hexdigest()
                deterministic_ok = (repeat_sha == kf_meta["3.2s"]["rawCaptureSha256"])
                assert deterministic_ok, f"Non-deterministic repeat seek(3.2s) for {pid}"

                # Capture all 120 frames (5.0s @ 24fps) inside isolated temp dir and export MP4
                mp4_path = pdir / f"{pid}.mp4"
                with tempfile.TemporaryDirectory(prefix=f"frames-{pid}-") as ftmp:
                    fdir = Path(ftmp)
                    for frame_idx in range(120):
                        t_sec = round(frame_idx / 24.0, 4)
                        cap = page.evaluate(
                            "(t) => window.callSandbox({ type: 'canvloom-capture-frame', timeSec: t, width: 960, height: 540, quality: 0.92 })",
                            t_sec,
                        )
                        (fdir / f"frame_{frame_idx:04d}.jpg").write_bytes(decode_data_url(cap["dataUrl"]))
                    ff_res = export_mp4_with_audio(fdir, mp4_path, proto["bgmStartSec"], proto["cues"])

                # Copy to anonymous blind-review path
                anon_mp4 = blind_dir / f"{proto['anonId']}.mp4"
                shutil.copy2(mp4_path, anon_mp4)
                unblinding[proto["anonId"]] = {
                    "prototypeId": pid,
                    "concept": proto["concept"],
                    "title": proto["title"],
                    "mp4Sha256": ff_res["sha256"],
                }

                assert len(console_errors) == 0 and len(page_errors) == 0, f"JS errors in {pid}: {console_errors} {page_errors}"

                results.append(
                    {
                        "prototypeId": pid,
                        "concept": proto["concept"],
                        "anonymousId": proto["anonId"],
                        "title": proto["title"],
                        "sandbox": "allow-scripts",
                        "consoleErrors": len(console_errors),
                        "pageErrors": len(page_errors),
                        "staticImageStitching": False,
                        "deterministicSeek3_2sExactMatch": deterministic_ok,
                        "viewport": {"width": probe.get("viewportWidth"), "height": probe.get("viewportHeight")},
                        "probedObjectsCount": len(found_ids),
                        "probedObjectIds": found_ids,
                        "requiredObjectsAllPresent": True,
                        "keyframes": kf_meta,
                        "ffmpegAndFfprobe": ff_res,
                        "verdict": "PASS",
                    }
                )
                print(
                    f"[PASS] {pid} ({proto['anonId']}): 120 frames -> {ff_res['bytes']}B MP4, "
                    f"dur={ff_res['durationSec']}s, objects={len(found_ids)}/8, det={deterministic_ok}, sha={ff_res['sha256'][:14]}...",
                    flush=True,
                )

            browser.close()
    finally:
        srv.shutdown()
        srv.server_close()

    evidence = {
        "schemaVersion": "1.0",
        "batchId": BATCH_ID,
        "generatedAtUtc": datetime.now(timezone.utc).isoformat().replace("+00:00", "Z"),
        "budgetLedger": {
            "imageCallsUsed": 0,
            "imageCallsHardCap": 6,
            "textCallsUsed": 0,
            "textCallsHardCap": 3,
            "textTokensUsed": 0,
            "textTokensHardCap": 60000,
            "musicCallsUsed": 0,
            "musicCallsHardCap": 1,
            "costUsd": 0,
            "note": "Zero paid model calls used in T6-B0; 100% real-time procedural Canvas/3D projection + existing MIT Canvloom prototype audio.",
        },
        "audioProvenance": audio_provenance,
        "prototypes": results,
    }
    (OUT_ROOT / "t6b0_verification_evidence.json").write_text(json.dumps(evidence, ensure_ascii=False, indent=2), encoding="utf-8")
    (OUT_ROOT / "unblinding_map.json").write_text(json.dumps(unblinding, ensure_ascii=False, indent=2), encoding="utf-8")
    print(f"ALL 3 T6-B0 PROTOTYPES VERIFIED & EXPORTED -> {OUT_ROOT}", flush=True)


if __name__ == "__main__":
    main()

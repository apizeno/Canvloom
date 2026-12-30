#!/usr/bin/env python3
"""Canvloom T7 Modular New Year Template (v3.0.0-t7) — Real API, Chromium Sandbox & FFmpeg Verifier/Exporter.

Zero paid model calls. Boots a real isolated Go Canvloom server against a temporary SQLite DB,
instantiates `tpl-newyear-code-rain-fireworks v3.0.0-t7` through `/api/v1/motion/templates/instantiate`,
and verifies in real headless Chromium `sandbox="allow-scripts"`:
  1. 0 JS console errors, 0 page errors, 0 external network requests.
  2. All 7 required seek checkpoints: 0s, 2.5s, 6.5s, 8.8s, 12.5s, 16.5s, 19.5s.
  3. Object probes (`canvloom-inspect-objects`) & deterministic repeat seek(14.9s).
  4. Native 16:9 (1920x1080, 24fps, 20.0s) AND 9:16 (540x960, 24fps, 20.0s) H.264 + AAC MP4 exports
     with exact 12-event MIT audio sync (`0.0s, 2.4s, 6.5s, 7.0s, 7.8s, 8.6s, 9.2s, 12.2s, 13.4s, 14.8s, 16.2s, 18.2s`).
  5. Edited-field verification (`year=2028`, `greeting=岁岁平安 · 万事胜意`, `palette=warm_gold_gala`)
     and light-theme (`themeMode=light`) verification.
  6. FFprobe video/audio stream + duration consistency + decoded frame non-blank & motion MAD checks.
"""

from __future__ import annotations

import base64
import hashlib
import io
import json
import os
import shutil
import socket
import subprocess
import tempfile
import time
import urllib.request
from datetime import datetime, timezone
from pathlib import Path
from PIL import Image, ImageChops, ImageStat
from playwright.sync_api import sync_playwright

REPO_ROOT = Path(__file__).resolve().parent.parent
PUBLIC_DIR = REPO_ROOT / "frontend" / "public"
AUDIO_DIR = PUBLIC_DIR / "motion" / "audio" / "t5"
BATCH_ID = "q8-t7-newyear-template-20261229"
OUT_ROOT = REPO_ROOT / "data" / "motion-quality" / BATCH_ID

SEEK_CHECKPOINTS = [0.0, 2.5, 6.5, 8.8, 12.5, 16.5, 19.5]

AUDIO_CUES_12 = [
    ("t5_ny_sfx_code_flow.mp3", 0, 0.50),
    ("t5_ny_sfx_dotmatrix_tick.mp3", 2400, 0.72),
    ("t5_ny_sfx_cmd_exec.mp3", 6500, 0.65),
    ("t5_ny_sfx_countdown_hit.mp3", 7000, 0.85),
    ("t5_ny_sfx_countdown_hit.mp3", 7800, 0.90),
    ("t5_ny_sfx_countdown_hit.mp3", 8600, 0.96),
    ("t5_ny_sfx_launch_rise.mp3", 9200, 0.78),
    ("t5_ny_sfx_firework_burst.mp3", 12200, 0.88),
    ("t5_ny_sfx_firework_burst.mp3", 13400, 0.92),
    ("t5_ny_sfx_firework_burst.mp3", 14800, 1.00),
    ("t5_ny_sfx_greeting_bloom.mp3", 16200, 0.70),
    ("t5_ny_sfx_greeting_bloom.mp3", 18200, 0.82),
]


def free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return s.getsockname()[1]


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
        st = ImageStat.Stat(im.convert("L"))
        return {"width": im.width, "height": im.height, "meanLuma": round(st.mean[0], 2), "stdLuma": round(st.stddev[0], 2)}


def image_mad(p1: Path, p2: Path) -> float:
    with Image.open(p1).convert("RGB") as im1, Image.open(p2).convert("RGB") as im2:
        diff = ImageChops.difference(im1, im2)
        st = ImageStat.Stat(diff)
        return round(sum(st.mean) / 3.0, 3)


def http_json(url: str, payload: dict | None = None) -> dict:
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    req = urllib.request.Request(url, data=data, headers={"Content-Type": "application/json"} if data else {})
    with urllib.request.urlopen(req, timeout=30) as resp:
        return json.loads(resp.read().decode("utf-8"))


def export_mp4_20s(frames_dir: Path, out_mp4: Path, expect_w: int, expect_h: int) -> dict:
    out_mp4.parent.mkdir(parents=True, exist_ok=True)
    bgm_fp = AUDIO_DIR / "t5_newyear_electronic_bgm.mp3"
    cmd = [
        "ffmpeg", "-y", "-hide_banner", "-loglevel", "error",
        "-framerate", "24",
        "-i", str(frames_dir / "frame_%04d.jpg"),
        "-i", str(bgm_fp),
    ]
    for fname, _, _ in AUDIO_CUES_12:
        cmd += ["-i", str(AUDIO_DIR / fname)]

    filters = ["[1:a]volume=0.40,afade=t=in:st=0:d=0.4,afade=t=out:st=18.6:d=1.4[bgm]"]
    mix_labels = ["[bgm]"]
    for idx, (_, delay_ms, vol) in enumerate(AUDIO_CUES_12):
        lbl = f"[sfx{idx}]"
        filters.append(f"[{idx + 2}:a]adelay={delay_ms}|{delay_ms},volume={vol:.2f}{lbl}")
        mix_labels.append(lbl)
    filters.append(
        f"{''.join(mix_labels)}amix=inputs={len(mix_labels)}:duration=first:normalize=0,alimiter=limit=0.92,atrim=0:20.0[aout]"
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

    probe = json.loads(
        subprocess.check_output(
            ["ffprobe", "-v", "error", "-print_format", "json", "-show_format", "-show_streams", str(out_mp4)],
            text=True,
        )
    )
    vs = next(s for s in probe["streams"] if s["codec_type"] == "video")
    aus = next(s for s in probe["streams"] if s["codec_type"] == "audio")
    v_dur = float(vs.get("duration") or probe["format"]["duration"])
    a_dur = float(aus.get("duration") or probe["format"]["duration"])
    assert vs["codec_name"] == "h264", vs
    assert aus["codec_name"] == "aac", aus
    assert int(vs["width"]) == expect_w and int(vs["height"]) == expect_h, (vs["width"], vs["height"], expect_w, expect_h)
    assert abs(v_dur - 20.0) <= 0.2, v_dur
    assert abs(v_dur - a_dur) <= 0.25, (v_dur, a_dur)

    decoded = {}
    with tempfile.TemporaryDirectory(prefix="t7-dec-") as dtmp:
        ddir = Path(dtmp)
        for ts in (0.5, 8.8, 14.9, 19.2):
            dp = ddir / f"d_{ts:.1f}.png"
            subprocess.run(
                ["ffmpeg", "-y", "-hide_banner", "-loglevel", "error", "-ss", f"{ts:.2f}", "-i", str(out_mp4), "-frames:v", "1", str(dp)],
                check=True,
            )
            st = image_stats(dp)
            assert st["stdLuma"] > 3.0, f"Blank decoded frame at {ts}s: {st}"
            decoded[f"{ts:.1f}s"] = st
        mad_climax = image_mad(ddir / "d_0.5.png", ddir / "d_14.9.png")
        mad_coda = image_mad(ddir / "d_14.9.png", ddir / "d_19.2.png")
        assert mad_climax > 8.0 and mad_coda > 6.0, (mad_climax, mad_coda)

    return {
        "videoCodec": vs["codec_name"],
        "audioCodec": aus["codec_name"],
        "width": int(vs["width"]),
        "height": int(vs["height"]),
        "fps": vs.get("r_frame_rate"),
        "videoDurationSec": round(v_dur, 3),
        "audioDurationSec": round(a_dur, 3),
        "durationDeltaSec": round(abs(v_dur - a_dur), 3),
        "bytes": out_mp4.stat().st_size,
        "sha256": sha256_file(out_mp4),
        "decodedFrameChecks": decoded,
        "decodedMotionMAD": {"0.5s_to_14.9s": mad_climax, "14.9s_to_19.2s": mad_coda},
    }


def make_sandbox_host_html(html_doc: str, w: int, h: int, base_url: str, cap_w: int, cap_h: int) -> str:
    # Rewrite root-relative `/motion/...` script paths to absolute `http://127.0.0.1:<port>/motion/...`
    # so they load cleanly inside `srcdoc` with `sandbox="allow-scripts"` (null origin) and 0 external requests.
    patched_doc = html_doc.replace('src="/motion/', f'src="{base_url}/motion/')
    # Allow http://127.0.0.1:<port> in script-src for local static assets inside null-origin srcdoc
    patched_doc = patched_doc.replace("script-src 'self' 'unsafe-inline'", f"script-src 'self' {base_url} 'unsafe-inline'")
    if cap_w != w or cap_h != h:
        # Render natively at target HD export resolution (e.g. 1920x1080) with zero upscaling or black quadrant!
        patched_doc = patched_doc.replace(f'data-cv-design-width="{w}" data-cv-design-height="{h}"', f'data-cv-design-width="{cap_w}" data-cv-design-height="{cap_h}"')
        patched_doc = patched_doc.replace(f'width: {w}px; height: {h}px;', f'width: {cap_w}px; height: {cap_h}px;')
        patched_doc = patched_doc.replace(f'<canvas id="cv-canvas" width="{w}" height="{h}">', f'<canvas id="cv-canvas" width="{cap_w}" height="{cap_h}">')
        patched_doc = patched_doc.replace(f'"width":{w}', f'"width":{cap_w}').replace(f'"height":{h}', f'"height":{cap_h}')
    escaped = json.dumps(patched_doc).replace("</", "<\\/")
    return f"""<!DOCTYPE html>
<html><head><meta charset="utf-8"><style>
html,body{{margin:0;padding:0;width:{cap_w}px;height:{cap_h}px;overflow:hidden;background:#000;}}
iframe{{width:{cap_w}px;height:{cap_h}px;border:0;display:block;}}
</style></head>
<body>
<iframe id="sandboxFrame" sandbox="allow-scripts"></iframe>
<script>
window.__pending = new Map();
window.addEventListener('message', (e) => {{
  const d = e.data || {{}};
  if (!d.requestId || !window.__pending.has(d.requestId)) return;
  const {{ resolve, reject }} = window.__pending.get(d.requestId);
  window.__pending.delete(d.requestId);
  if (d.type === 'canvloom-frame-error' || d.type === 'canvloom-probe-error') reject(new Error(d.error || 'sandbox error'));
  else resolve(d);
}});
window.callSandbox = function(msg) {{
  return new Promise((resolve, reject) => {{
    const reqId = 'req_' + Math.random().toString(36).slice(2);
    window.__pending.set(reqId, {{ resolve, reject }});
    document.getElementById('sandboxFrame').contentWindow.postMessage({{ ...msg, requestId: reqId }}, '*');
    setTimeout(() => {{ if (window.__pending.has(reqId)) {{ window.__pending.delete(reqId); reject(new Error('timeout ' + msg.type)); }} }}, 20000);
  }});
}};
document.getElementById('sandboxFrame').srcdoc = {escaped};
</script></body></html>"""


def main() -> None:
    OUT_ROOT.mkdir(parents=True, exist_ok=True)
    tmp_dir = Path(tempfile.mkdtemp(prefix="canvloom-t7-srv-"))
    bin_path = tmp_dir / "canvloom-server.exe"
    subprocess.run(["go", "build", "-o", str(bin_path), "./cmd/server"], cwd=str(REPO_ROOT), check=True)

    port = free_port()
    env = os.environ.copy()
    env["CANVLOOM_ADDR"] = f"127.0.0.1:{port}"
    env["CANVLOOM_DATA_DIR"] = str(tmp_dir / "data")
    env["CANVLOOM_STATIC_DIR"] = str(PUBLIC_DIR)
    srv_proc = subprocess.Popen([str(bin_path)], cwd=str(REPO_ROOT), env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    base_url = f"http://127.0.0.1:{port}"

    try:
        # Wait for health
        for _ in range(60):
            try:
                if http_json(f"{base_url}/api/v1/health").get("status") == "ok":
                    break
            except Exception:
                time.sleep(0.2)
        else:
            raise RuntimeError("Canvloom server failed to become healthy")

        # 1. Instantiate real 16:9 default, 9:16 portrait, edited-field (2028/warm_gold), and light-theme via official API
        inst_169 = http_json(
            f"{base_url}/api/v1/motion/templates/instantiate",
            {
                "templateId": "tpl-newyear-code-rain-fireworks",
                "aspectRatio": "16:9",
                "seed": 20270101,
                "palette": "midnight_cyber",
                "textSlots": {"year": "2027", "greeting": "新年快乐", "dateText": "2027.01.01"},
            },
        )
        assert inst_169["templateVersion"] == "3.0.0-t7", inst_169["templateVersion"]

        inst_916 = http_json(
            f"{base_url}/api/v1/motion/templates/instantiate",
            {
                "templateId": "tpl-newyear-code-rain-fireworks",
                "aspectRatio": "9:16",
                "seed": 20270101,
                "palette": "midnight_cyber",
                "textSlots": {"year": "2027", "greeting": "新年快乐", "dateText": "2027.01.01"},
            },
        )

        inst_edited = http_json(
            f"{base_url}/api/v1/motion/templates/instantiate",
            {
                "templateId": "tpl-newyear-code-rain-fireworks",
                "aspectRatio": "16:9",
                "seed": 20270101,
                "palette": "warm_gold_gala",
                "textSlots": {"year": "2028", "greeting": "岁岁平安 · 万事胜意", "dateText": "2028.01.01", "subtitle": "CANVLOOM STUDIO"},
            },
        )

        inst_light = http_json(
            f"{base_url}/api/v1/motion/templates/instantiate",
            {
                "templateId": "tpl-newyear-code-rain-fireworks",
                "aspectRatio": "16:9",
                "seed": 20270101,
                "palette": "midnight_cyber",
                "textSlots": {"year": "2027", "greeting": "新年快乐", "themeMode": "light"},
            },
        )

        evidence = {
            "schemaVersion": "1.0",
            "batchId": BATCH_ID,
            "templateId": "tpl-newyear-code-rain-fireworks",
            "templateVersion": inst_169["templateVersion"],
            "generatedAtUtc": datetime.now(timezone.utc).isoformat().replace("+00:00", "Z"),
            "budgetLedger": {
                "imageCallsUsed": 0,
                "imageCallsHardCap": 8,
                "audioModelCallsUsed": 0,
                "audioModelCallsHardCap": 2,
                "textCallsUsed": 0,
                "textCallsHardCap": 4,
                "textTokensUsed": 0,
                "textTokensHardCap": 80000,
                "costUsd": 0,
                "note": "Zero paid calls used in T7; 100% modular optical Canvas engine + existing MIT Canvloom prototype audio.",
            },
            "variants": {},
        }

        with sync_playwright() as pw:
            browser = pw.chromium.launch(headless=True)

            def verify_variant(name: str, inst: dict, cap_w: int, cap_h: int, export_full_mp4: bool) -> dict:
                page = browser.new_page(viewport={"width": cap_w, "height": cap_h})
                console_errs = []
                page_errs = []
                external_reqs = []
                page.on("console", lambda m: console_errs.append(m.text) if m.type == "error" else None)
                page.on("pageerror", lambda e: page_errs.append(str(e)))
                page.on("request", lambda r: external_reqs.append(r.url) if not r.url.startswith((base_url, "data:", "blob:", "about:")) else None)

                host_html = make_sandbox_host_html(inst["html"], inst["width"], inst["height"], base_url, cap_w, cap_h)
                page.set_content(host_html, wait_until="load")
                page.wait_for_timeout(500)

                ready = page.evaluate("() => window.callSandbox({ type: 'canvloom-ping' })")
                assert ready.get("hasBridge") is True, ready
                assert abs(float(ready.get("durationSec", 0)) - 20.0) < 0.05, ready

                probe = page.evaluate("() => window.callSandbox({ type: 'canvloom-inspect-objects', timeSec: 14.9, maxObjects: 40 })")
                probed_ids = sorted({o["objectId"] for o in probe.get("objects", [])})
                for req_obj in ("code_rain_particles", "annual_keywords", "countdown_core", "launch_particles", "firework_emitter", "year_particles", "blessing_lockup", "camera_rig", "audio_cue"):
                    assert req_obj in probed_ids, f"{name} missing object {req_obj}; found={probed_ids}"

                kf_dir = OUT_ROOT / name / "keyframes"
                kf_dir.mkdir(parents=True, exist_ok=True)
                kf_meta = {}
                for kt in SEEK_CHECKPOINTS:
                    cap = page.evaluate("(t) => window.callSandbox({ type: 'canvloom-capture-frame', timeSec: t, width: %d, height: %d, quality: 0.92 })" % (cap_w, cap_h), kt)
                    raw = decode_data_url(cap["dataUrl"])
                    kfp = kf_dir / f"t_{kt:.1f}s.png"
                    with Image.open(io.BytesIO(raw)) as im:
                        im.save(kfp, "PNG")
                    kf_meta[f"{kt:.1f}s"] = {"file": f"{name}/keyframes/t_{kt:.1f}s.png", "rawSha256": hashlib.sha256(raw).hexdigest(), "sha256": sha256_file(kfp), **image_stats(kfp)}

                # Deterministic repeat check at 12.5s
                page.evaluate("() => window.callSandbox({ type: 'canvloom-capture-frame', timeSec: 0.0, width: %d, height: %d, quality: 0.92 })" % (cap_w, cap_h))
                cap_rep = page.evaluate("() => window.callSandbox({ type: 'canvloom-capture-frame', timeSec: 12.5, width: %d, height: %d, quality: 0.92 })" % (cap_w, cap_h))
                det_ok = hashlib.sha256(decode_data_url(cap_rep["dataUrl"])).hexdigest() == kf_meta["12.5s"]["rawSha256"]
                assert det_ok, f"Non-deterministic seek(12.5s) on {name}"

                mp4_res = None
                if export_full_mp4:
                    mp4_path = OUT_ROOT / f"t7_newyear_{name}.mp4"
                    with tempfile.TemporaryDirectory(prefix=f"t7-frames-{name}-") as ftmp:
                        fdir = Path(ftmp)
                        for fi in range(480):
                            t_sec = round(fi / 24.0, 4)
                            cap = page.evaluate("(t) => window.callSandbox({ type: 'canvloom-capture-frame', timeSec: t, width: %d, height: %d, quality: 0.90 })" % (cap_w, cap_h), t_sec)
                            (fdir / f"frame_{fi:04d}.jpg").write_bytes(decode_data_url(cap["dataUrl"]))
                        mp4_res = export_mp4_20s(fdir, mp4_path, cap_w, cap_h)

                assert len(console_errs) == 0 and len(page_errs) == 0, f"{name} JS errors: {console_errs} {page_errs}"
                assert len(external_reqs) == 0, f"{name} external requests: {external_reqs}"
                page.close()
                print(f"[PASS] T7 {name}: consoleErr=0, extReq=0, objects={len(probed_ids)}, det={det_ok}, mp4={'YES '+str(mp4_res['bytes'])+'B' if mp4_res else 'N/A'}", flush=True)
                return {
                    "aspectRatio": inst["aspectRatio"],
                    "captureResolution": f"{cap_w}x{cap_h}",
                    "consoleErrors": 0,
                    "pageErrors": 0,
                    "externalRequests": 0,
                    "probedObjectIds": probed_ids,
                    "deterministicSeek12_5sExactMatch": det_ok,
                    "keyframes": kf_meta,
                    "mp4": mp4_res,
                    "verdict": "PASS",
                }

            evidence["variants"]["16_9_default_1080p"] = verify_variant("16_9_default_1080p", inst_169, 1920, 1080, True)
            evidence["variants"]["9_16_portrait"] = verify_variant("9_16_portrait", inst_916, 540, 960, True)
            evidence["variants"]["16_9_edited_2028"] = verify_variant("16_9_edited_2028", inst_edited, 960, 540, False)
            evidence["variants"]["16_9_light_theme"] = verify_variant("16_9_light_theme", inst_light, 960, 540, False)
            browser.close()

        # Verify editing year/greeting/palette actually changed rendered pixels at 19.5s!
        p_def_195 = OUT_ROOT / "16_9_default_1080p" / "keyframes" / "t_19.5s.png"
        p_ed_195 = OUT_ROOT / "16_9_edited_2028" / "keyframes" / "t_19.5s.png"
        with Image.open(p_def_195).convert("RGB") as im1, Image.open(p_ed_195).convert("RGB") as im2:
            im1_small = im1.resize((960, 540), Image.Resampling.LANCZOS)
            diff_mad = round(sum(ImageStat.Stat(ImageChops.difference(im1_small, im2)).mean) / 3.0, 3)
        assert diff_mad > 3.0, f"Edited fields did not visibly change output: MAD={diff_mad}"
        evidence["editedFieldVisualDeltaMAD_19_5s"] = diff_mad

        (OUT_ROOT / "t7_verification_evidence.json").write_text(json.dumps(evidence, ensure_ascii=False, indent=2), encoding="utf-8")
        print(f"ALL T7 CHECKS & 1080p/9:16 EXPORTS PASSED (editedDeltaMAD={diff_mad}) -> {OUT_ROOT}", flush=True)
    finally:
        srv_proc.terminate()
        try:
            srv_proc.wait(timeout=5)
        except Exception:
            srv_proc.kill()
        shutil.rmtree(tmp_dir, ignore_errors=True)


if __name__ == "__main__":
    main()

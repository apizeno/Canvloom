#!/usr/bin/env python3
"""Zero-paid T2 real Go server + Chromium sandbox + canvoom-runtime.js + FFmpeg/FFprobe E2E.

Verifies the complete T2 production template chain with 0 text calls, 0 image calls, and 0 external calls:
  - Both flagship templates (`tpl-newyear-code-rain-fireworks`, `tpl-seaside-birthday-postcard`)
  - 16:9 and 9:16 aspect ratios
  - Default params, missing optional asset fallback, overlong text clamping, and custom verified local SQLite asset
  - Strict CSP meta tag enforcement & real sandbox="allow-scripts" execution
  - Multi-timestamp deterministic seek(t) stability & safe-area / non-clipping DOM probes
  - Real `POST /api/v1/motion/export-mp4` with `audioPlan` -> real FFmpeg filter_complex H.264 + AAC MP4
    verified via real `ffprobe` (video stream, AAC audio stream, duration match) & non-blank pixel decode
  - Honest missing-audio error (HTTP 422 `missing_audio_error`) when `requireAudio=true` & `allowSyntheticAudioFixture=false`
"""

from __future__ import annotations

import base64
import http.server
import json
import os
import re
import socket
import sqlite3
import struct
import subprocess
import sys
import tempfile
import threading
import time
import urllib.error
import urllib.request
from pathlib import Path
from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent
GSAP_JS = (ROOT / "frontend/public/motion/gsap.min.js").read_text(encoding="utf-8")
RUNTIME_JS = (ROOT / "frontend/public/motion/canvloom-runtime.js").read_text(encoding="utf-8")


def free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return int(s.getsockname()[1])


def http_json(url: str, payload: dict | None = None, method: str = "POST") -> tuple[int, dict]:
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    headers = {"Content-Type": "application/json"} if payload is not None else {}
    req = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=60) as resp:
            return resp.status, json.loads(resp.read().decode("utf-8"))
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read().decode("utf-8"))


def upload_png_asset(base_url: str) -> dict:
    # Minimal valid 1x1 PNG uploaded via real multipart POST /api/v1/assets
    png_bytes = base64.b64decode(
        "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="
    )
    boundary = "----CanvloomT2Boundary"
    body = (
        f"--{boundary}\r\n"
        f'Content-Disposition: form-data; name="file"; filename="custom_verified_logo.png"\r\n'
        f"Content-Type: image/png\r\n\r\n"
    ).encode("utf-8") + png_bytes + f"\r\n--{boundary}--\r\n".encode("utf-8")
    req = urllib.request.Request(
        f"{base_url}/api/v1/assets",
        data=body,
        headers={"Content-Type": f"multipart/form-data; boundary={boundary}"},
        method="POST",
    )
    with urllib.request.urlopen(req, timeout=30) as resp:
        return json.loads(resp.read().decode("utf-8"))


def make_wav_bytes(duration_sec: int, tag_byte: int) -> bytes:
    sample_rate = 8000
    num_samples = sample_rate * duration_sec
    data_size = num_samples * 2
    header = struct.pack(
        "<4sI4s4sIHHIIHH4sI",
        b"RIFF", 36 + data_size, b"WAVE", b"fmt ", 16, 1, 1,
        sample_rate, sample_rate * 2, 2, 16, b"data", data_size,
    )
    pcm = bytearray(data_size)
    pcm[0] = tag_byte & 0xFF
    return header + bytes(pcm)


def upload_wav_asset(base_url: str, db_path: Path, filename: str, duration_sec: int, tag_byte: int, license_str: str = "CC0-1.0") -> dict:
    wav_bytes = make_wav_bytes(duration_sec, tag_byte)
    boundary = "----CanvloomT2AudioBoundary"
    body = (
        f"--{boundary}\r\n"
        f'Content-Disposition: form-data; name="file"; filename="{filename}"\r\n'
        f"Content-Type: audio/wav\r\n\r\n"
    ).encode("utf-8") + wav_bytes + f"\r\n--{boundary}--\r\n".encode("utf-8")
    req = urllib.request.Request(
        f"{base_url}/api/v1/assets",
        data=body,
        headers={"Content-Type": f"multipart/form-data; boundary={boundary}"},
        method="POST",
    )
    with urllib.request.urlopen(req, timeout=30) as resp:
        created = json.loads(resp.read().decode("utf-8"))
    with sqlite3.connect(str(db_path)) as conn:
        conn.execute(
            "UPDATE asset_governance SET usage_class='production_asset', license=?, verified=1 WHERE asset_id=?",
            (license_str, created["id"]),
        )
        conn.commit()
    return created


def wait_health(base_url: str, timeout_sec: float = 20.0) -> None:
    deadline = time.time() + timeout_sec
    while time.time() < deadline:
        try:
            with urllib.request.urlopen(f"{base_url}/api/v1/health", timeout=2) as r:
                if r.status == 200:
                    return
        except Exception:
            time.sleep(0.25)
    raise RuntimeError(f"server did not become healthy at {base_url}")


def inline_local_scripts(html_doc: str, base_url: str) -> str:
    # Inline all local /motion/**/*.js scripts for srcdoc sandbox execution
    def _repl(match: re.Match) -> str:
        rel = match.group(1).lstrip("/")
        fp = ROOT / "frontend" / "public" / rel
        if fp.exists():
            return f"<script>{fp.read_text(encoding='utf-8')}</script>"
        return match.group(0)

    out = re.sub(r'<script\s+src="(/motion/[^"]+\.js)"\s*></script>', _repl, html_doc)
    return out


def main() -> int:
    upstream_calls = {"count": 0}

    class ZeroCallGuardHandler(http.server.BaseHTTPRequestHandler):
        def do_POST(self):
            upstream_calls["count"] += 1
            self.send_response(500)
            self.end_headers()
            self.wfile.write(b"forbidden: T2 E2E must not call upstream model")

        def log_message(self, _fmt, *_args):
            pass

    mock_port = free_port()
    mock_srv = http.server.HTTPServer(("127.0.0.1", mock_port), ZeroCallGuardHandler)
    threading.Thread(target=mock_srv.serve_forever, daemon=True).start()

    with tempfile.TemporaryDirectory(prefix="canvloom_t2_e2e_") as tmpdir:
        tmp = Path(tmpdir)
        bin_path = tmp / ("canvloom-server.exe" if os.name == "nt" else "canvloom-server")
        subprocess.run(["go", "build", "-o", str(bin_path), "./cmd/server"], cwd=str(ROOT), check=True)

        port = free_port()
        base_url = f"http://127.0.0.1:{port}"
        env = {k: v for k, v in os.environ.items() if not k.startswith("CANVLOOM_")}
        env.update(
            {
                "CANVLOOM_ENV": "test",
                "CANVLOOM_ADDR": f"127.0.0.1:{port}",
                "CANVLOOM_DATA_DIR": str(tmp / "data"),
                "CANVLOOM_DB_PATH": str(tmp / "data" / "canvloom.db"),
                "CANVLOOM_ASSETS_DIR": str(tmp / "data" / "assets"),
                "CANVLOOM_MASTER_KEY": base64.b64encode(b"0" * 32).decode("ascii"),
                "CANVLOOM_STATIC_DIR": "",
            }
        )
        srv_proc = subprocess.Popen(
            [str(bin_path)], cwd=str(ROOT), env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL
        )
        try:
            wait_health(base_url)

            # 1. Verify template registry API & T3 zero-paid selection API
            st, list_res = http_json(f"{base_url}/api/v1/motion/templates", method="GET")
            tpl_ids = {item["templateId"] for item in list_res.get("templates", [])}
            assert (
                st == 200
                and list_res["count"] >= 4
                and "tpl-newyear-code-rain-fireworks" in tpl_ids
                and "tpl-seaside-birthday-postcard" in tpl_ids
                and list_res["staticCompatibilityDefaultKept"] is True
            ), f"unexpected template list: {st} {list_res}"

            sst, sres = http_json(
                f"{base_url}/api/v1/motion/templates/select",
                {"prompt": "2027 代码雨烟花跨年倒计时", "aspectRatio": "16:9", "strictMode": True},
            )
            assert sst == 200 and sres["accepted"] is True and sres["templateId"] == "tpl-newyear-code-rain-fireworks" and sres["modelCalls"] == 0

            ust, ures = http_json(
                f"{base_url}/api/v1/motion/templates/select",
                {"mockProposalJson": json.dumps({"templateId": "tpl-unknown-999"})},
            )
            assert ust == 422 and ures["accepted"] is False

            # 2. Upload real verified production_asset to SQLite
            uploaded = upload_png_asset(base_url)
            asset_url = uploaded["url"]

            long_text = "超长文本边界压力测试OverflowCheck2027" * 5
            cases = [
                ("tpl-newyear-code-rain-fireworks", "default_16_9", {"aspectRatio": "16:9", "assetSlots": {"logoUrl": asset_url}}),
                ("tpl-newyear-code-rain-fireworks", "portrait_9_16", {"aspectRatio": "9:16"}),
                ("tpl-newyear-code-rain-fireworks", "overlong_text", {"aspectRatio": "16:9", "textSlots": {"title": long_text, "greeting": long_text}}),
                ("tpl-seaside-birthday-postcard", "default_16_9", {"aspectRatio": "16:9", "assetSlots": {"photoUrl": asset_url}}),
                ("tpl-seaside-birthday-postcard", "portrait_9_16", {"aspectRatio": "9:16"}),
                ("tpl-seaside-birthday-postcard", "missing_optional_asset", {"aspectRatio": "16:9"}),
            ]

            summary = {"verdict": "PASS", "cases": {}, "exports": {}, "textCalls": 0, "imageCalls": 0, "externalProviderCalls": 0}

            with sync_playwright() as p:
                browser = p.chromium.launch()
                for tpl_id, case_name, extra in cases:
                    payload = {"templateId": tpl_id, **extra}
                    st, inst = http_json(f"{base_url}/api/v1/motion/templates/instantiate", payload)
                    assert st == 200, f"instantiate {tpl_id}/{case_name} failed: {st} {inst}"
                    assert inst["strictCspEnabled"] is True
                    assert "Content-Security-Policy" in inst["html"]
                    # T8-A02: Instantiate MUST NOT falsely claim runtime_verified before real browser probe
                    assert inst.get("runtimeVerified") is False, f"expected runtimeVerified=False before probe: {inst.get('verificationState')}"
                    assert inst.get("verificationState") == "pending_runtime_verification"
                    assert inst.get("renderStatus") == "not_rendered"
                    assert inst.get("artisticQualityStatus") == "not_evaluated"
                    w, h = int(inst["width"]), int(inst["height"])
                    doc = inline_local_scripts(inst["html"], base_url)
                    # Strip img-src 'self' only when srcdoc runs on about:blank with local data URLs, keep CSP intact!
                    doc_for_sandbox = doc.replace(asset_url, "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==")

                    do_export = case_name in ("default_16_9", "portrait_9_16")
                    export_times = [round(i * 0.5, 2) for i in range(10)] if do_export else []

                    page = browser.new_page(viewport={"width": w, "height": h})
                    js_errors: list[str] = []
                    page.on("pageerror", lambda err: js_errors.append(str(err)))
                    page.set_content("<!doctype html><html><body style='margin:0;overflow:hidden'></body></html>")

                    res = page.evaluate(
                        """async ({doc, w, h, exportTimes}) => {
                            const iframe = document.createElement('iframe');
                            iframe.setAttribute('sandbox', 'allow-scripts');
                            iframe.style.width = w + 'px';
                            iframe.style.height = h + 'px';
                            iframe.style.border = '0';
                            const readyP = new Promise((resolve, reject) => {
                                const timer = setTimeout(() => reject(new Error('ready timeout')), 10000);
                                const onMsg = (ev) => {
                                    if (ev.source === iframe.contentWindow && ev.data && ev.data.type === 'canvloom-ready') {
                                        clearTimeout(timer);
                                        window.removeEventListener('message', onMsg);
                                        resolve();
                                    }
                                };
                                window.addEventListener('message', onMsg);
                            });
                            iframe.onload = () => { try { iframe.contentWindow.postMessage({type:'canvloom-ping'}, '*'); } catch(_e) {} };
                            iframe.srcdoc = doc;
                            document.body.appendChild(iframe);
                            await readyP;

                            const captureAt = (t) => new Promise((resolve, reject) => {
                                const reqId = 'cap-' + t + '-' + Math.random().toString(36).slice(2);
                                const timer = setTimeout(() => reject(new Error('capture timeout')), 8000);
                                const onMsg = (ev) => {
                                    if (ev.source !== iframe.contentWindow || !ev.data) return;
                                    if (ev.data.type === 'canvloom-frame-data' && ev.data.requestId === reqId) {
                                        clearTimeout(timer); window.removeEventListener('message', onMsg); resolve(ev.data.dataUrl);
                                    } else if (ev.data.type === 'canvloom-frame-error' && ev.data.requestId === reqId) {
                                        clearTimeout(timer); window.removeEventListener('message', onMsg); reject(new Error(ev.data.error));
                                    }
                                };
                                window.addEventListener('message', onMsg);
                                iframe.contentWindow.postMessage({type:'canvloom-capture-frame', requestId: reqId, timeSec: t, width: w, height: h, quality: 0.85}, '*');
                            });

                            const probeAt = (t) => new Promise((resolve, reject) => {
                                const reqId = 'prb-' + t + '-' + Math.random().toString(36).slice(2);
                                const timer = setTimeout(() => reject(new Error('probe timeout')), 8000);
                                const onMsg = (ev) => {
                                    if (ev.source !== iframe.contentWindow || !ev.data) return;
                                    if (ev.data.type === 'canvloom-probe-data' && ev.data.requestId === reqId) {
                                        clearTimeout(timer); window.removeEventListener('message', onMsg); resolve(ev.data);
                                    }
                                };
                                window.addEventListener('message', onMsg);
                                iframe.contentWindow.postMessage({type:'canvloom-inspect-objects', requestId: reqId, runSessionId: 't2-e2e', timeSec: t, maxObjects: 64}, '*');
                            });

                            const f1 = await captureAt(1.2);
                            const fMid = await captureAt(6.5);
                            const f1Again = await captureAt(1.2);
                            const probes = [];
                            for (const t of [1.0, 3.5, 6.5, 8.8]) probes.push(await probeAt(t));
                            const frames = [];
                            for (const t of exportTimes) frames.push(await captureAt(t));
                            iframe.remove();
                            return { seekStable: f1 === f1Again, framesDiffer: f1 !== fMid, probes, frames };
                        }""",
                        {"doc": doc_for_sandbox, "w": w, "h": h, "exportTimes": export_times},
                    )
                    page.close()

                    assert len(js_errors) == 0, f"{tpl_id}/{case_name} JS errors: {js_errors}"
                    assert res["seekStable"], f"{tpl_id}/{case_name} seek unstable"
                    assert res["framesDiffer"], f"{tpl_id}/{case_name} frames static"

                    for pr in res["probes"]:
                        for obj in pr.get("objects", []):
                            if not obj.get("visible") or obj.get("hiddenByAncestor") or float(obj.get("effectiveOpacity", 0)) < 0.1:
                                continue
                            oid = obj.get("objectId", "")
                            role = (obj.get("role") or "").lower()
                            if role == "background" or oid in ("obj-fx-canvas", "obj-seaside-waves", "obj-photo-collage"):
                                continue
                            assert not obj.get("clipped"), f"{tpl_id}/{case_name} clipped {oid} at t={pr['timeSec']}"
                            bb = obj.get("bbox", {})
                            if obj.get("text"):
                                assert float(bb["x"]) >= 0.02 and float(bb["y"]) >= 0.02 and float(bb["x"]) + float(bb["width"]) <= 0.98 and float(bb["y"]) + float(bb["height"]) <= 0.98, (
                                    f"{tpl_id}/{case_name} safe-area violation on {oid} at t={pr['timeSec']} op={obj.get('effectiveOpacity')} bb={bb}"
                                )

                    summary["cases"][f"{tpl_id}/{case_name}"] = {
                        "version": inst["templateVersion"],
                        "aspectRatio": inst["aspectRatio"],
                        "seekStable": True,
                        "jsErrors": 0,
                        "fallbackUsed": inst["fallbackUsed"],
                    }

                    if do_export:
                        # Export with real FFmpeg filter_complex using the template's authoritative audioPlan
                        est, eres = http_json(
                            f"{base_url}/api/v1/motion/export-mp4",
                            {
                                "frames": res["frames"],
                                "fps": 2,
                                "title": f"{tpl_id}_{case_name}",
                                "audioPlan": inst["audioPlan"],
                                "allowSyntheticAudioFixture": True,
                            },
                        )
                        assert est == 201 and eres["audioStatus"] in (
                            "mixed_licensed_bgm_with_licensed_sfx",
                            "mixed_licensed_audio",
                            "mixed_synthetic_test_fixture",
                        ), f"export failed: {est} {eres}"
                        probe = eres["exportProbe"]
                        assert probe["verified"] is True and probe["hasAudioStream"] is True
                        assert probe["audioCodec"] == "aac" and probe["durationConsistentOk"] is True
                        assert probe.get("exportToleranceMode") == "template_strict_0.15s"
                        assert float(probe.get("durationDeltaSec", 99)) <= 0.15
                        assert eres.get("exportEvidenceStatus") == "verified_passed"

                        # Download MP4 and verify non-blank decoded pixels via ffmpeg
                        with urllib.request.urlopen(f"{base_url}{eres['url']}", timeout=30) as r:
                            mp4_bytes = r.read()
                        mp4_path = tmp / f"{tpl_id}_{case_name}.mp4"
                        mp4_path.write_bytes(mp4_bytes)
                        raw_rgb = subprocess.check_output(
                            ["ffmpeg", "-v", "error", "-i", str(mp4_path), "-vf", "select=eq(n\\,4),scale=96:54", "-vframes", "1", "-f", "rawvideo", "-pix_fmt", "rgb24", "pipe:1"]
                        )
                        mean = sum(raw_rgb) / len(raw_rgb)
                        mad = sum(abs(b - mean) for b in raw_rgb) / len(raw_rgb)
                        assert mad > 1.5, f"exported MP4 blank (mad={mad:.3f})"

                        summary["exports"][f"{tpl_id}/{case_name}"] = {
                            "audioStatus": eres["audioStatus"],
                            "width": probe["width"],
                            "height": probe["height"],
                            "videoCodec": probe["videoCodec"],
                            "audioCodec": probe["audioCodec"],
                            "durationDeltaSec": probe["durationDeltaSec"],
                            "exportToleranceMode": probe.get("exportToleranceMode"),
                            "licensedSfxCount": eres.get("licensedSfxCount", 0),
                            "syntheticSfxCount": eres.get("syntheticSfxCount", 0),
                            "audioFixtureTags": eres.get("audioFixtureTags") or [],
                            "exportEvidenceStatus": eres.get("exportEvidenceStatus"),
                            "rgbMad": round(mad, 3),
                        }

                        # Also verify honest missing-audio error (HTTP 422) on synthetic placeholder & real licensed BGM+SFX mixing
                        if tpl_id == "tpl-newyear-code-rain-fireworks" and case_name == "default_16_9":
                            synth_only_plan = {
                                "bgmSlot": {
                                    "assetId": "e2e-synth-bgm", "kind": "bgm", "event": "bgm_bed",
                                    "timeSec": 0, "durationSec": 5.0, "fadeInSec": 0.2, "fadeOutSec": 0.2,
                                    "volumeDb": -12, "placeholderKind": "synthetic_test_tone",
                                    "license": "synthetic_test_fixture_only", "sha256": "placeholder",
                                },
                                "sfxCues": [],
                            }
                            mst, mres = http_json(
                                f"{base_url}/api/v1/motion/export-mp4",
                                {
                                    "frames": res["frames"],
                                    "fps": 2,
                                    "title": "missing_audio_check",
                                    "audioPlan": synth_only_plan,
                                    "allowSyntheticAudioFixture": False,
                                    "requireAudio": True,
                                },
                            )
                            assert mst == 422 and mres["audioStatus"] == "audio_missing", f"expected 422 audio_missing, got {mst} {mres}"
                            summary["missingAudioErrorVerified"] = True

                            # Real licensed BGM + 2 Real licensed SFX cues at distinct timeSec -> mixed_licensed_bgm_with_licensed_sfx
                            db_path = tmp / "data" / "canvloom.db"
                            bgm_wav = upload_wav_asset(base_url, db_path, "e2e_bgm.wav", 5, 11)
                            sfx1_wav = upload_wav_asset(base_url, db_path, "e2e_sfx1.wav", 1, 22)
                            sfx2_wav = upload_wav_asset(base_url, db_path, "e2e_sfx2.wav", 1, 33)
                            real_audio_plan = {
                                "bgmSlot": {
                                    "assetId": bgm_wav["id"], "kind": "bgm", "event": "bgm_bed",
                                    "timeSec": 0, "durationSec": 5.0, "fadeInSec": 0.2, "fadeOutSec": 0.3,
                                    "volumeDb": -10, "placeholderKind": "licensed_asset",
                                    "license": "CC0-1.0", "sha256": bgm_wav["sha256"],
                                },
                                "sfxCues": [
                                    {
                                        "assetId": sfx1_wav["id"], "kind": "sfx", "cueId": "e2e-sfx-1", "event": "countdown_tick",
                                        "timeSec": 1.0, "durationSec": 0.5, "fadeInSec": 0.05, "fadeOutSec": 0.05,
                                        "volumeDb": -4, "placeholderKind": "licensed_asset",
                                        "license": "CC0-1.0", "sha256": sfx1_wav["sha256"],
                                    },
                                    {
                                        "assetId": sfx2_wav["id"], "kind": "sfx", "cueId": "e2e-sfx-2", "event": "firework_burst",
                                        "timeSec": 3.2, "durationSec": 0.6, "fadeInSec": 0.05, "fadeOutSec": 0.08,
                                        "volumeDb": -3, "placeholderKind": "licensed_asset",
                                        "license": "CC0-1.0", "sha256": sfx2_wav["sha256"],
                                    },
                                ],
                            }
                            lst, lres = http_json(
                                f"{base_url}/api/v1/motion/export-mp4",
                                {
                                    "frames": res["frames"],
                                    "fps": 2,
                                    "title": "real_licensed_bgm_and_sfx",
                                    "audioPlan": real_audio_plan,
                                    "allowSyntheticAudioFixture": False,
                                    "requireAudio": True,
                                },
                            )
                            assert lst == 201 and lres["audioStatus"] == "mixed_licensed_bgm_with_licensed_sfx", f"real BGM+SFX export failed: {lst} {lres}"
                            assert lres["licensedBgmCount"] == 1 and lres["licensedSfxCount"] == 2 and lres["syntheticSfxCount"] == 0
                            assert not lres.get("audioFixtureTags"), f"licensed export must not have fixture tags: {lres}"
                            lprobe = lres["exportProbe"]
                            assert lprobe["verified"] is True and lprobe["hasAudioStream"] is True and lprobe["audioCodec"] == "aac" and lprobe["durationConsistentOk"] is True
                            assert lres["exportEvidenceStatus"] == "verified_passed"
                            with urllib.request.urlopen(f"{base_url}{lres['url']}", timeout=30) as lr:
                                assert len(lr.read()) > 1024
                            summary["exports"]["real_licensed_bgm_plus_sfx"] = {
                                "audioStatus": lres["audioStatus"],
                                "licensedBgmCount": lres["licensedBgmCount"],
                                "licensedSfxCount": lres["licensedSfxCount"],
                                "syntheticSfxCount": lres["syntheticSfxCount"],
                                "audioFixtureTags": lres.get("audioFixtureTags") or [],
                                "audioCodec": lprobe["audioCodec"],
                                "durationDeltaSec": lprobe["durationDeltaSec"],
                                "exportEvidenceStatus": lres["exportEvidenceStatus"],
                            }

                            # Real licensed BGM + explicit opt-in synthetic SFX -> mixed_licensed_bgm_with_synthetic_sfx
                            mixed_plan = {
                                "bgmSlot": real_audio_plan["bgmSlot"],
                                "sfxCues": [
                                    {
                                        "assetId": "e2e-synth-sfx-1", "kind": "sfx", "cueId": "e2e-synth-1", "event": "spark",
                                        "timeSec": 1.5, "durationSec": 0.25, "volumeDb": -4,
                                        "placeholderKind": "synthetic_test_tone", "license": "synthetic_test_fixture_only", "sha256": "placeholder",
                                    }
                                ],
                            }
                            xst, xres = http_json(
                                f"{base_url}/api/v1/motion/export-mp4",
                                {
                                    "frames": res["frames"],
                                    "fps": 2,
                                    "title": "real_bgm_plus_explicit_synth_sfx",
                                    "audioPlan": mixed_plan,
                                    "allowSyntheticAudioFixture": True,
                                    "requireAudio": True,
                                },
                            )
                            assert xst == 201 and xres["audioStatus"] == "mixed_licensed_bgm_with_synthetic_sfx", f"mixed BGM+synth SFX failed: {xst} {xres}"
                            assert xres["licensedBgmCount"] == 1 and xres["syntheticSfxCount"] == 1
                            assert "synthetic_test_fixture" in xres.get("audioFixtureTags", [])
                            summary["exports"]["real_bgm_plus_explicit_synth_sfx"] = {
                                "audioStatus": xres["audioStatus"],
                                "licensedBgmCount": xres["licensedBgmCount"],
                                "syntheticSfxCount": xres["syntheticSfxCount"],
                                "audioFixtureTags": xres.get("audioFixtureTags", []),
                                "exportEvidenceStatus": xres["exportEvidenceStatus"],
                            }

                            # Also verify real audio governance fail-closed (non-audio / ungoverned asset rejected 422, 0 MP4 saved)
                            _, assets_before = http_json(f"{base_url}/api/v1/assets", method="GET")
                            gst, gres = http_json(
                                f"{base_url}/api/v1/motion/export-mp4",
                                {
                                    "frames": res["frames"],
                                    "fps": 2,
                                    "title": "bad_audio_gov_check",
                                    "audioAssetId": uploaded["id"],  # image asset without audio MIME/license -> MUST reject 422!
                                },
                            )
                            assert gst == 422 and gres["code"] == "audio_governance_rejected", f"expected 422 audio_governance_rejected, got {gst} {gres}"
                            _, assets_after = http_json(f"{base_url}/api/v1/assets", method="GET")
                            assert len(assets_after) == len(assets_before), "rejected audio export must NOT persist an MP4 asset!"
                            summary["audioGovernanceFailClosedVerified"] = True

                            # T3: Audio Plan declared SHA-256 mismatch -> 422 audio_sha256_mismatch, 0 MP4 saved
                            bad_sha_plan = json.loads(json.dumps(real_audio_plan))
                            bad_sha_plan["sfxCues"][0]["sha256"] = "0000000000000000000000000000000000000000000000000000000000000000"
                            shast, shares = http_json(
                                f"{base_url}/api/v1/motion/export-mp4",
                                {
                                    "frames": res["frames"],
                                    "fps": 2,
                                    "title": "bad_sha256_audio_plan",
                                    "audioPlan": bad_sha_plan,
                                    "allowSyntheticAudioFixture": False,
                                    "requireAudio": True,
                                },
                            )
                            assert shast == 422 and shares["code"] == "audio_sha256_mismatch", f"expected 422 audio_sha256_mismatch, got {shast} {shares}"
                            _, assets_after_sha = http_json(f"{base_url}/api/v1/assets", method="GET")
                            assert len(assets_after_sha) == len(assets_before), "SHA-256 mismatch export must NOT persist an MP4 asset!"
                            summary["audioSha256MismatchFailClosedVerified"] = True

                            # P1-01 / T8-A02: Use REAL Chromium sandbox probes returned by res["probes"]
                            # (never empty or hand-fabricated objects[]). Fail explicitly if probes/objects are empty.
                            real_probes = res.get("probes")
                            assert isinstance(real_probes, list) and len(real_probes) >= 1, f"missing real Chromium probes: {res.keys()}"
                            probe_session_id = ""
                            cleaned_probes = []
                            for pr in real_probes:
                                assert isinstance(pr, dict), f"malformed probe entry: {pr}"
                                objs = pr.get("objects")
                                assert isinstance(objs, list) and len(objs) > 0, f"real Chromium probe returned empty objects[] at t={pr.get('timeSec')}"
                                assert pr.get("requestId"), f"probe missing requestId: {pr}"
                                assert pr.get("runSessionId"), f"probe missing runSessionId: {pr}"
                                assert int(pr.get("viewportWidth", 0)) > 0 and int(pr.get("viewportHeight", 0)) > 0, f"probe invalid viewport: {pr}"
                                probe_session_id = str(pr["runSessionId"])
                                cleaned_probes.append({
                                    "requestId": pr["requestId"],
                                    "runSessionId": pr["runSessionId"],
                                    "timeSec": pr["timeSec"],
                                    "viewportWidth": pr["viewportWidth"],
                                    "viewportHeight": pr["viewportHeight"],
                                    "objects": objs,
                                    "unregisteredLandmarks": pr.get("unregisteredLandmarks") or [],
                                })

                            # Negative API gate check on separate fresh instance: empty objects[] MUST fail
                            neg_st, neg_inst = http_json(
                                f"{base_url}/api/v1/motion/templates/instantiate",
                                {"templateId": tpl_id, "aspectRatio": "16:9"},
                            )
                            assert neg_st == 200
                            empty_vst, empty_vres = http_json(
                                f"{base_url}/api/v1/motion/runs/{neg_inst['runId']}/patch/verify",
                                {
                                    "revisionId": neg_inst["revisionId"],
                                    "htmlSha256": neg_inst["htmlSha256"],
                                    "specSha256": neg_inst["specSha256"],
                                    "action": "verify",
                                    "runSessionId": "t2-e2e-empty-neg",
                                    "afterProbes": [{
                                        "requestId": "req-empty-neg",
                                        "runSessionId": "t2-e2e-empty-neg",
                                        "timeSec": 1.0,
                                        "viewportWidth": w,
                                        "viewportHeight": h,
                                        "objects": [],
                                    }],
                                },
                            )
                            assert empty_vst == 200 and empty_vres.get("runtimeVerified") is False and empty_vres.get("verificationState") == "runtime_verification_failed", (
                                f"empty objects[] probe MUST be rejected, got {empty_vst} {empty_vres}"
                            )

                            # Positive real-Chromium probe verification on current instance
                            run_id = inst["runId"]
                            rev0_id = inst["revisionId"]
                            rev0_html_sha = inst["htmlSha256"]
                            rev0_spec_sha = inst["specSha256"]
                            vst, vres = http_json(
                                f"{base_url}/api/v1/motion/runs/{run_id}/patch/verify",
                                {
                                    "revisionId": rev0_id,
                                    "htmlSha256": rev0_html_sha,
                                    "specSha256": rev0_spec_sha,
                                    "action": "verify",
                                    "runSessionId": probe_session_id,
                                    "afterProbes": cleaned_probes,
                                },
                            )
                            assert vst == 200 and vres.get("runtimeVerified") is True and vres.get("verificationState") == "runtime_verified", f"T8-A02 real Chromium probe verify failed: {vst} {vres}"
                            assert vres.get("visualQualityVerified") is False

                            # Patch rev-000 -> rev-001 resets to pending_runtime_verification & rejects stale rev-000 hashes
                            editable_obj = next(
                                (it["objectId"] for it in inst.get("objectBindingReport", {}).get("items", []) if it.get("status") == "unique_bound" and it.get("hasTextSlot")),
                                None,
                            )
                            if editable_obj:
                                pst, pres = http_json(
                                    f"{base_url}/api/v1/motion/runs/{run_id}/patch",
                                    {
                                        "baseRevisionId": rev0_id,
                                        "baseHtmlSha256": rev0_html_sha,
                                        "baseSpecSha256": rev0_spec_sha,
                                        "source": "user_edit",
                                        "ops": [{"op": "set_text", "objectId": editable_obj, "text": "2028 年度数字记忆"}],
                                    },
                                )
                                assert pst == 200 and pres.get("applied") is True and pres.get("runtimeVerified") is False
                                assert pres.get("verificationState") == "pending_runtime_verification"
                                stale_st, _ = http_json(
                                    f"{base_url}/api/v1/motion/runs/{run_id}/patch/verify",
                                    {
                                        "revisionId": pres["revisionId"],
                                        "htmlSha256": rev0_html_sha,
                                        "specSha256": rev0_spec_sha,
                                        "action": "verify",
                                        "runSessionId": probe_session_id,
                                        "afterProbes": cleaned_probes,
                                    },
                                )
                                assert stale_st == 409, f"stale rev-000 hash must be rejected 409, got {stale_st}"
                            summary["t8a02ChromiumRuntimeStateVerified"] = True
                            summary["t8a02RealProbeObjectCounts"] = [len(p["objects"]) for p in cleaned_probes]

                browser.close()

            assert upstream_calls["count"] == 0, f"upstream mock called {upstream_calls['count']} times"
            print(json.dumps(summary, indent=2, ensure_ascii=False))
            return 0
        finally:
            srv_proc.terminate()
            try:
                srv_proc.wait(timeout=5)
            except Exception:
                srv_proc.kill()
            mock_srv.shutdown()


if __name__ == "__main__":
    sys.exit(main())

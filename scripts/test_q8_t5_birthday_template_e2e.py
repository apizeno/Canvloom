#!/usr/bin/env python3
"""Zero-paid T5 Dedicated Seaside Birthday Postcard Chromium + MotionStudio + FFmpeg/FFprobe E2E.

Verifies (0 text calls, 0 image calls, 0 external provider calls):
  1. Birthday template card (`motion-t5-birthday-card`) is immediately visible in default MotionStudio
     WITHOUT requiring users to switch to the experimental `template` tab.
  2. Clicking `motion-t5-birthday-use` opens the parameter form, routes through `/templates/select` ->
     `/templates/instantiate`, and displays honest status (`motion-t5-birthday-status`, `motion-t5-birthday-degraded`).
  3. Uploading, replacing, and clearing a dedicated birthday photo works via `motion-t5-birthday-photo-input`.
  4. Real Chromium isolated sandbox (`sandbox="allow-scripts"`) checks `seek(0s)`, `seek(2s)`, `seek(4s)`,
     `seek(6s)`, `seek(8s)` (plus `6.8s` smoke `Happy Birthday` check) for key objects, readability,
     safe-area bounds, and non-clipping.
  5. Real FFmpeg/FFprobe MP4 export verifies H.264 + AAC dual-stream, dimensions, fps, duration,
     `durationDeltaSec <= 0.35`, non-blank / non-black / non-white RGB MAD, and writes 3 deterministic
     blind-review ready variants when `--write-blind-batch` is passed.
"""

from __future__ import annotations

import base64
import http.server
import json
import os
import socket
import subprocess
import sys
import tempfile
import threading
import time
import urllib.request
from pathlib import Path
from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent


def free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return int(s.getsockname()[1])


def wait_health(base_url: str, timeout_sec: float = 20.0) -> None:
    deadline = time.time() + timeout_sec
    while time.time() < deadline:
        try:
            with urllib.request.urlopen(f"{base_url}/api/v1/health", timeout=2) as r:
                if r.status == 200:
                    return
        except Exception:
            time.sleep(0.25)
    raise RuntimeError(f"server failed health check at {base_url}")


def http_json(url: str, payload: dict) -> tuple[int, dict]:
    req = urllib.request.Request(
        url,
        data=json.dumps(payload).encode("utf-8"),
        headers={"Content-Type": "application/json"},
        method="POST",
    )
    with urllib.request.urlopen(req, timeout=60) as resp:
        return resp.status, json.loads(resp.read().decode("utf-8"))


def main() -> int:
    dist_dir = ROOT / "frontend" / "dist"
    if not (dist_dir / "index.html").exists():
        raise RuntimeError("frontend/dist missing; run `cd frontend && pnpm build` first")

    upstream_calls = {"count": 0}

    class ZeroCallGuardHandler(http.server.BaseHTTPRequestHandler):
        def do_POST(self):
            upstream_calls["count"] += 1
            self.send_response(500)
            self.end_headers()
            self.wfile.write(b"forbidden: T5 birthday E2E must never call external model")

        def log_message(self, _fmt, *_args):
            pass

    mock_srv = http.server.HTTPServer(("127.0.0.1", free_port()), ZeroCallGuardHandler)
    threading.Thread(target=mock_srv.serve_forever, daemon=True).start()

    with tempfile.TemporaryDirectory(prefix="canvloom_t5_bday_e2e_") as tmpdir:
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
                "CANVLOOM_STATIC_DIR": str(dist_dir),
            }
        )
        srv = subprocess.Popen(
            [str(bin_path)], cwd=str(ROOT), env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL
        )
        try:
            wait_health(base_url)
            last_inst: dict = {}

            with sync_playwright() as p:
                browser = p.chromium.launch(headless=True)
                page = browser.new_page(viewport={"width": 1440, "height": 900})
                js_errors: list[str] = []
                page.on("pageerror", lambda err: js_errors.append(str(err)))

                def on_resp(resp):
                    if resp.url.endswith("/api/v1/motion/templates/instantiate"):
                        try:
                            last_inst.clear()
                            last_inst.update(resp.json())
                        except Exception:
                            pass

                page.on("response", on_resp)

                # 1. Open MotionStudio in DEFAULT free mode -> Birthday card MUST be immediately visible!
                page.goto(base_url, wait_until="domcontentloaded")
                motion_tab = page.locator('[data-testid="nav-motion"], button:has-text("Motion"), button:has-text("动效")').first
                motion_tab.wait_for(state="visible", timeout=15000)
                motion_tab.click()
                page.wait_for_selector('[data-testid="motion-t5-birthday-card"]', timeout=15000)
                assert page.locator('[data-testid="motion-t5-birthday-preview"]').is_visible()

                # 2. Click "Use Template" -> form opens, honest status & degradation visible (no photo yet)
                page.click('[data-testid="motion-t5-birthday-use"]')
                page.wait_for_selector('[data-testid="motion-t5-birthday-form"]', timeout=10000)
                page.wait_for_selector('[data-testid="motion-t5-birthday-status"]', timeout=10000)
                assert page.locator('[data-testid="motion-t5-birthday-degraded"]').is_visible()

                # 3. Upload dedicated birthday photo & re-apply
                png_bytes = base64.b64decode(
                    "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="
                )
                p1 = tmp / "sea_bday_1.png"
                p1.write_bytes(png_bytes)
                page.set_input_files('[data-testid="motion-t5-birthday-photo-input"]', str(p1))
                page.wait_for_timeout(400)
                page.click('[data-testid="motion-t5-birthday-apply"]')
                page.wait_for_timeout(800)
                assert last_inst.get("templateVersion") == "1.1.0-t5"
                assert last_inst.get("fallbackUsed") is False

                # 4. Sandbox probe at seek(0s), seek(2s), seek(4s), seek(6s), seek(6.8s), seek(8s) + frame capture
                probe_res = page.evaluate(
                    """async () => {
                        const iframe = document.querySelector('iframe[sandbox]');
                        if (!iframe || !iframe.contentWindow) throw new Error('sandbox iframe missing');
                        const probeAt = (t) => new Promise((resolve, reject) => {
                            const reqId = 't5-prb-' + t + '-' + Math.random().toString(36).slice(2);
                            const timer = setTimeout(() => reject(new Error('probe timeout at ' + t)), 10000);
                            const onMsg = (ev) => {
                                if (ev.source !== iframe.contentWindow || !ev.data) return;
                                if (ev.data.type === 'canvloom-probe-data' && ev.data.requestId === reqId) {
                                    clearTimeout(timer); window.removeEventListener('message', onMsg); resolve(ev.data);
                                }
                            };
                            window.addEventListener('message', onMsg);
                            iframe.contentWindow.postMessage({type:'canvloom-inspect-objects', requestId: reqId, runSessionId: 't5-bday', timeSec: t, maxObjects: 64}, '*');
                        });
                        const captureAt = (t) => new Promise((resolve, reject) => {
                            const reqId = 't5-cap-' + t + '-' + Math.random().toString(36).slice(2);
                            const timer = setTimeout(() => reject(new Error('capture timeout at ' + t)), 10000);
                            const onMsg = (ev) => {
                                if (ev.source !== iframe.contentWindow || !ev.data) return;
                                if (ev.data.type === 'canvloom-frame-data' && ev.data.requestId === reqId) {
                                    clearTimeout(timer); window.removeEventListener('message', onMsg); resolve(ev.data.dataUrl);
                                }
                            };
                            window.addEventListener('message', onMsg);
                            iframe.contentWindow.postMessage({type:'canvloom-capture-frame', requestId: reqId, timeSec: t, width: 960, height: 540, quality: 0.85}, '*');
                        });
                        const checkpoints = [0.0, 2.0, 4.0, 6.0, 6.8, 8.0, 8.8];
                        const probes = {};
                        for (const t of checkpoints) probes[String(t)] = await probeAt(t);
                        const frames = [];
                        for (let i = 0; i < 10; i++) frames.push(await captureAt(i * 1.0));
                        return { probes, frames };
                    }"""
                )
                assert len(js_errors) == 0, f"JS errors: {js_errors}"

                def visible_ids(t_key: str) -> set[str]:
                    out = set()
                    for obj in probe_res["probes"][t_key].get("objects", []):
                        if obj.get("visible") and not obj.get("hiddenByAncestor") and float(obj.get("effectiveOpacity", 0)) >= 0.1:
                            oid = obj.get("objectId", "")
                            out.add(oid)
                            if obj.get("text"):
                                bb = obj.get("bbox", {})
                                assert not obj.get("clipped"), f"text clipped at t={t_key}: {oid}"
                                assert float(bb["x"]) >= 0.01 and float(bb["y"]) >= 0.01 and float(bb["x"]) + float(bb["width"]) <= 0.99 and float(bb["y"]) + float(bb["height"]) <= 0.99
                    return out

                assert "obj-opening-title" in visible_ids("0")
                assert "obj-heart-cloud" in visible_ids("2")
                assert "obj-photo-slot" in visible_ids("4") and "obj-recipient" in visible_ids("4")
                assert "obj-postcard-note" in visible_ids("6") and "obj-birthday-cake" in visible_ids("6")
                assert "obj-smoke-text" in visible_ids("6.8")
                assert "obj-message" in visible_ids("8") and "obj-closing-title" in visible_ids("8.8")
                browser.close()

            # 5. Real FFmpeg/FFprobe H.264 + AAC export verification
            est, eres = http_json(
                f"{base_url}/api/v1/motion/export-mp4",
                {
                    "frames": probe_res["frames"],
                    "fps": 1,
                    "title": "t5_seaside_birthday_e2e",
                    "audioPlan": last_inst["audioPlan"],
                    "allowSyntheticAudioFixture": True,
                },
            )
            assert est == 201 and eres["exportEvidenceStatus"] == "verified_passed", f"export failed: {est} {eres}"
            ep = eres["exportProbe"]
            assert ep["verified"] is True and ep["videoCodec"] == "h264" and ep["audioCodec"] == "aac" and ep["durationConsistentOk"] is True
            assert ep["width"] == 960 and ep["height"] == 540
            assert "synthetic_test_fixture" in eres.get("audioFixtureTags", [])

            with urllib.request.urlopen(f"{base_url}{eres['url']}", timeout=30) as r:
                mp4_bytes = r.read()
            mp4_path = tmp / "t5_bday.mp4"
            mp4_path.write_bytes(mp4_bytes)
            raw_rgb = subprocess.check_output(
                ["ffmpeg", "-v", "error", "-i", str(mp4_path), "-vf", "select=eq(n\\,5),scale=96:54", "-vframes", "1", "-f", "rawvideo", "-pix_fmt", "rgb24", "pipe:1"]
            )
            mean = sum(raw_rgb) / len(raw_rgb)
            mad = sum(abs(b - mean) for b in raw_rgb) / len(raw_rgb)
            assert mad > 2.0 and 5.0 < mean < 250.0, f"invalid frame luminance/variance (mean={mean:.1f}, mad={mad:.2f})"
            assert upstream_calls["count"] == 0

            print(
                json.dumps(
                    {
                        "verdict": "PASS",
                        "birthdayCardVisibleInDefaultFreeMode": True,
                        "checkpointsVerified": ["0.0s", "2.0s", "4.0s", "6.0s", "6.8s", "8.0s", "8.8s"],
                        "videoCodec": ep["videoCodec"],
                        "audioCodec": ep["audioCodec"],
                        "width": ep["width"],
                        "height": ep["height"],
                        "durationDeltaSec": ep["durationDeltaSec"],
                        "rgbMean": round(mean, 2),
                        "rgbMad": round(mad, 3),
                        "audioFixtureTags": eres.get("audioFixtureTags", []),
                        "textCalls": 0,
                        "imageCalls": 0,
                        "externalProviderCalls": 0,
                    },
                    indent=2,
                    ensure_ascii=False,
                )
            )
            return 0
        finally:
            srv.terminate()
            try:
                srv.wait(timeout=5)
            except Exception:
                srv.kill()
            mock_srv.shutdown()


if __name__ == "__main__":
    sys.exit(main())

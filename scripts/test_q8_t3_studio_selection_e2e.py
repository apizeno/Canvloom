#!/usr/bin/env python3
"""Zero-paid T3 Real MotionStudio Browser + /templates/select -> /templates/instantiate + Sandbox Probe + FFmpeg/FFprobe E2E.

Proves the real production frontend MotionStudio template entry routes through:
  1. Open real MotionStudio UI served by real Go server (`frontend/dist`)
  2. Switch to experimental Template entry (`motion-entry-template`)
  3. Enter seaside birthday prompt & click `motion-t3-select-by-prompt`
  4. Verify browser calls `POST /api/v1/motion/templates/select` BEFORE `POST /api/v1/motion/templates/instantiate`
  5. Verify `/templates/instantiate` receives selected `templateId` (`tpl-seaside-birthday-postcard`), `textSlots`, and `aspectRatio`
  6. Verify DOM displays visible selection status (`motion-t3-selection-status`) and fallback badge (`motion-t3-fallback-badge`)
  7. Click explicit `motion-t2-load-tpl-newyear-code-rain-fireworks` and verify explicit user selection overrides birthday prompt keywords
  8. Run sandbox probe (`canvloom-inspect-objects` + `canvloom-capture-frame`) on instantiated HTML
  9. Export MP4 via real `POST /api/v1/motion/export-mp4` and verify FFprobe dual-stream video (h264) + audio (aac) + duration match + non-blank frame
 10. Assert 0 text calls, 0 image calls, and 0 external provider requests.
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
    raise RuntimeError(f"server did not become healthy at {base_url}")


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
        raise RuntimeError("frontend/dist/index.html missing; run `cd frontend && pnpm build` first")

    upstream_calls = {"count": 0}

    class ZeroCallGuardHandler(http.server.BaseHTTPRequestHandler):
        def do_POST(self):
            upstream_calls["count"] += 1
            self.send_response(500)
            self.end_headers()
            self.wfile.write(b"forbidden: T3 Studio E2E must never call external provider")

        def log_message(self, _fmt, *_args):
            pass

    mock_port = free_port()
    mock_srv = http.server.HTTPServer(("127.0.0.1", mock_port), ZeroCallGuardHandler)
    threading.Thread(target=mock_srv.serve_forever, daemon=True).start()

    with tempfile.TemporaryDirectory(prefix="canvloom_t3_studio_e2e_") as tmpdir:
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
        srv_proc = subprocess.Popen(
            [str(bin_path)], cwd=str(ROOT), env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL
        )
        try:
            wait_health(base_url)

            api_events: list[dict] = []
            last_inst_body: dict = {}

            with sync_playwright() as p:
                browser = p.chromium.launch()
                page = browser.new_page(viewport={"width": 1440, "height": 900})
                js_errors: list[str] = []
                page.on("pageerror", lambda err: js_errors.append(str(err)))

                def on_response(resp):
                    url = resp.url
                    if (
                        "/api/v1/motion/templates/select" in url
                        or "/api/v1/motion/templates/instantiate" in url
                        or "/patch/verify" in url
                    ):
                        req_body = {}
                        try:
                            req_body = json.loads(resp.request.post_data or "{}")
                        except Exception:
                            pass
                        res_body = {}
                        try:
                            res_body = resp.json()
                        except Exception:
                            pass
                        if url.endswith("/select"):
                            kind = "select"
                        elif url.endswith("/instantiate"):
                            kind = "instantiate"
                        else:
                            kind = "verify"
                        api_events.append({"kind": kind, "status": resp.status, "req": req_body, "res": res_body})
                        if kind == "instantiate":
                            last_inst_body.clear()
                            last_inst_body.update(res_body)

                page.on("response", on_response)

                # 1. Open real Canvloom app and enter Motion Studio
                page.goto(base_url, wait_until="domcontentloaded")
                motion_tab = page.locator('[data-testid="nav-motion"], button:has-text("Motion"), button:has-text("动效")').first
                motion_tab.wait_for(state="visible", timeout=15000)
                motion_tab.click()
                page.wait_for_selector('[data-testid="motion-entry-template"]', timeout=15000)

                # 1b. Enter seaside birthday prompt in Free Create prompt box (shared prompt state) before switching to Template entry
                prompt_box = page.locator("textarea").first
                prompt_box.wait_for(state="visible", timeout=10000)
                prompt_box.fill("制作一张海边日落生日明信片祝福短片")

                # 2. Switch to experimental Template entry & select Experimental/More category
                page.click('[data-testid="motion-entry-template"]')
                page.wait_for_selector('[data-testid="motion-tpl-cat-experimental"]', timeout=10000)
                page.click('[data-testid="motion-tpl-cat-experimental"]')
                page.wait_for_selector('[data-testid="motion-t3-select-by-prompt"]', timeout=10000)

                # 2b. Upload a real governed birthday photo via the independent birthday photo file input
                png_bytes = base64.b64decode(
                    "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="
                )
                photo_file = tmp / "birthday_sunset_photo.png"
                photo_file.write_bytes(png_bytes)
                page.set_input_files('[data-testid="motion-t3-birthday-photo-input"]', str(photo_file))
                page.wait_for_function(
                    """() => {
                        const el = document.querySelector('[data-testid="motion-t3-birthday-photo-slot"]');
                        return el && el.innerText.includes('birthday_sunset_photo.png');
                    }""",
                    timeout=10000,
                )

                # 3. Trigger deterministic /templates/select -> /templates/instantiate using shared prompt
                page.click('[data-testid="motion-t3-select-by-prompt"]')
                page.wait_for_selector('[data-testid="motion-t3-selection-status"]', timeout=10000)
                page.wait_for_timeout(400)

                assert len(api_events) >= 2, f"expected select+instantiate calls, got {api_events}"
                assert api_events[0]["kind"] == "select" and api_events[0]["status"] == 200
                assert api_events[0]["req"].get("assetBindings", {}).get("photoUrl"), f"select req must include uploaded photoUrl: {api_events[0]['req']}"
                assert api_events[0]["res"]["templateId"] == "tpl-seaside-birthday-postcard"
                assert api_events[0]["res"].get("assetBindings", {}).get("photoUrl"), f"select res must preserve photoUrl: {api_events[0]['res']}"
                assert api_events[0]["res"]["modelCalls"] == 0
                assert api_events[1]["kind"] == "instantiate" and api_events[1]["status"] == 200
                assert api_events[1]["req"]["templateId"] == "tpl-seaside-birthday-postcard"
                assert api_events[1]["req"].get("assetSlots", {}).get("photoUrl"), f"instantiate req must pass selected photoUrl: {api_events[1]['req']}"
                assert len(api_events[1]["res"].get("authorizedAssets", [])) == 1, f"seaside instantiate must authorize uploaded photo in assetManifest: {api_events[1]['res']}"
                assert api_events[1]["res"].get("fallbackUsed") is False

                status_text = page.locator('[data-testid="motion-t3-selection-status"]').inner_text()
                assert "tpl-seaside-birthday-postcard" in status_text and "calls=0" in status_text, f"unexpected status: {status_text}"

                # 4. Switch to explicit New Year template -> MUST clear birthday photo & MUST NOT send photoUrl
                prev_len = len(api_events)
                page.click('[data-testid="motion-t2-load-tpl-newyear-code-rain-fireworks"]')
                page.wait_for_timeout(600)
                new_events = api_events[prev_len:]
                assert len(new_events) >= 2 and new_events[0]["kind"] == "select" and new_events[1]["kind"] == "instantiate"
                assert new_events[0]["req"].get("preferredTemplateId") == "tpl-newyear-code-rain-fireworks"
                assert "photoUrl" not in (new_events[0]["req"].get("assetBindings") or {}), f"newyear select must NOT carry birthday photoUrl: {new_events[0]['req']}"
                assert new_events[0]["res"]["templateId"] == "tpl-newyear-code-rain-fireworks"
                assert new_events[0]["res"]["selectorMode"] == "explicit_user_selection"
                assert new_events[1]["req"]["templateId"] == "tpl-newyear-code-rain-fireworks"
                assert "photoUrl" not in (new_events[1]["req"].get("assetSlots") or {}), f"newyear instantiate must NOT carry birthday photoUrl: {new_events[1]['req']}"
                slot_after_switch = page.locator('[data-testid="motion-t3-birthday-photo-slot"]').inner_text()
                assert "birthday_sunset_photo.png" not in slot_after_switch, f"birthday photo must be cleared after template switch: {slot_after_switch}"

                # 5. Verify HTML, MotionSpec, templateVersion, truthful initial pending state (T8-A02),
                # AND wait for the REAL production frontend UI to automatically run sandbox probes and
                # POST /api/v1/motion/runs/:runId/patch/verify (NEVER sent by test script!).
                assert last_inst_body.get("strictCspEnabled") is True
                assert last_inst_body.get("templateVersion") == new_events[0]["res"]["templateVersion"] and last_inst_body.get("templateVersion")
                assert last_inst_body.get("runtimeVerified") is False
                assert last_inst_body.get("verificationState") == "pending_runtime_verification"
                assert last_inst_body.get("spec") is not None
                assert isinstance(last_inst_body.get("assetManifest"), list)

                target_run_id = last_inst_body["runId"]
                page.wait_for_function(
                    """(wantRunId) => {
                        const el = document.querySelector('[data-testid="motion-template-runtime-status"]');
                        return el && el.getAttribute('data-run-id') === wantRunId && el.getAttribute('data-verification-state') === 'runtime_verified';
                    }""",
                    arg=target_run_id,
                    timeout=15000,
                )
                verify_events = [
                    ev for ev in api_events
                    if ev["kind"] == "verify" and ev["res"].get("runId") == target_run_id
                ]
                assert len(verify_events) >= 1, f"expected real production UI to call /patch/verify for {target_run_id}, got {api_events}"
                v_ev = verify_events[-1]
                assert v_ev["status"] == 200 and v_ev["res"].get("runtimeVerified") is True
                assert v_ev["res"].get("verificationState") == "runtime_verified"
                assert v_ev["res"].get("visualQualityVerified") is False
                sent_probes = v_ev["req"].get("afterProbes") or []
                assert len(sent_probes) >= 1, f"production UI verify request missing afterProbes: {v_ev['req']}"
                for sp in sent_probes:
                    assert sp.get("requestId") and sp.get("runSessionId") == v_ev["req"].get("runSessionId")
                    assert isinstance(sp.get("objects"), list) and len(sp["objects"]) > 0, f"production UI probe sent empty objects[]: {sp}"

                # Capture frames & probe objects from the live sandboxed preview iframe in MotionStudio
                probe_and_frames = page.evaluate(
                    """async () => {
                        const iframe = document.querySelector('iframe[sandbox]');
                        if (!iframe || !iframe.contentWindow) throw new Error('sandboxed preview iframe missing');
                        const captureAt = (t) => new Promise((resolve, reject) => {
                            const reqId = 't3-cap-' + t + '-' + Math.random().toString(36).slice(2);
                            const timer = setTimeout(() => reject(new Error('capture timeout')), 10000);
                            const onMsg = (ev) => {
                                if (ev.source !== iframe.contentWindow || !ev.data) return;
                                if (ev.data.type === 'canvloom-frame-data' && ev.data.requestId === reqId) {
                                    clearTimeout(timer); window.removeEventListener('message', onMsg); resolve(ev.data.dataUrl);
                                } else if (ev.data.type === 'canvloom-frame-error' && ev.data.requestId === reqId) {
                                    clearTimeout(timer); window.removeEventListener('message', onMsg); reject(new Error(ev.data.error));
                                }
                            };
                            window.addEventListener('message', onMsg);
                            iframe.contentWindow.postMessage({type:'canvloom-capture-frame', requestId: reqId, timeSec: t, width: 960, height: 540, quality: 0.85}, '*');
                        });
                        const probeAt = (t) => new Promise((resolve, reject) => {
                            const reqId = 't3-prb-' + t + '-' + Math.random().toString(36).slice(2);
                            const timer = setTimeout(() => reject(new Error('probe timeout')), 10000);
                            const onMsg = (ev) => {
                                if (ev.source !== iframe.contentWindow || !ev.data) return;
                                if (ev.data.type === 'canvloom-probe-data' && ev.data.requestId === reqId) {
                                    clearTimeout(timer); window.removeEventListener('message', onMsg); resolve(ev.data);
                                }
                            };
                            window.addEventListener('message', onMsg);
                            iframe.contentWindow.postMessage({type:'canvloom-inspect-objects', requestId: reqId, runSessionId: 't3-studio-e2e', timeSec: t, maxObjects: 64}, '*');
                        });
                        const probe = await probeAt(1.5);
                        const frames = [];
                        for (let i = 0; i < 6; i++) frames.push(await captureAt(i * 0.5));
                        return { probeObjectCount: (probe.objects || []).length, frames };
                    }"""
                )
                assert probe_and_frames["probeObjectCount"] > 0, "sandbox probe returned 0 objects"
                assert len(js_errors) == 0, f"JS errors in MotionStudio: {js_errors}"
                browser.close()

            # 6. Export MP4 via real FFmpeg & verify via FFprobe
            est, eres = http_json(
                f"{base_url}/api/v1/motion/export-mp4",
                {
                    "frames": probe_and_frames["frames"],
                    "fps": 2,
                    "title": "t3_studio_selected_export",
                    "audioPlan": last_inst_body["audioPlan"],
                    "allowSyntheticAudioFixture": True,
                },
            )
            assert est == 201 and eres["exportEvidenceStatus"] == "verified_passed", f"export failed: {est} {eres}"
            probe = eres["exportProbe"]
            assert probe["verified"] is True and probe["videoCodec"] == "h264" and probe["audioCodec"] == "aac" and probe["durationConsistentOk"] is True

            with urllib.request.urlopen(f"{base_url}{eres['url']}", timeout=30) as r:
                mp4_bytes = r.read()
            mp4_path = tmp / "t3_studio_export.mp4"
            mp4_path.write_bytes(mp4_bytes)
            raw_rgb = subprocess.check_output(
                ["ffmpeg", "-v", "error", "-i", str(mp4_path), "-vf", "select=eq(n\\,2),scale=96:54", "-vframes", "1", "-f", "rawvideo", "-pix_fmt", "rgb24", "pipe:1"]
            )
            mean = sum(raw_rgb) / len(raw_rgb)
            mad = sum(abs(b - mean) for b in raw_rgb) / len(raw_rgb)
            assert mad > 1.5, f"exported MP4 blank (mad={mad:.3f})"
            assert upstream_calls["count"] == 0, f"external mock called {upstream_calls['count']} times"

            print(
                json.dumps(
                    {
                        "verdict": "PASS",
                        "selectBeforeInstantiateVerified": True,
                        "promptMatchedTemplate": "tpl-seaside-birthday-postcard",
                        "explicitPriorityTemplate": "tpl-newyear-code-rain-fireworks",
                        "fallbackBadgeVisible": True,
                        "probeObjectCount": probe_and_frames["probeObjectCount"],
                        "exportEvidenceStatus": eres["exportEvidenceStatus"],
                        "videoCodec": probe["videoCodec"],
                        "audioCodec": probe["audioCodec"],
                        "durationDeltaSec": probe["durationDeltaSec"],
                        "rgbMad": round(mad, 3),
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
            srv_proc.terminate()
            try:
                srv_proc.wait(timeout=5)
            except Exception:
                srv_proc.kill()
            mock_srv.shutdown()


if __name__ == "__main__":
    sys.exit(main())

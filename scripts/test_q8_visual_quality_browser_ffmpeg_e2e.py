#!/usr/bin/env python3
"""Zero-paid real Go server + Playwright sandboxed iframe + SVG snapshot + FFmpeg/FFprobe
-> VisualQualityDiagnosticReport end-to-end replay test.

Verifies the complete production chain with ZERO text model calls, ZERO image model calls,
and ZERO external provider requests:
  1. Start real Go backend with temp SQLite DB + local zero-call HTTP mock upstream guard.
  2. Create manual audit run via real POST /api/v1/motion/runs/audit (enableVisualQualityDiagnostics=true).
     Assert initial exportIntegrity.evidenceStatus == "evidence_unavailable" & passed == false.
  3. Mount fixed MotionSpec HTML inside real Chromium sandbox="allow-scripts" iframe (no allow-same-origin).
  4. Collect real RuntimeProbeSnapshots via canvloom-inspect-objects across multiple timestamps.
  5. Execute real SVG snapshot captures via canvloom-capture-frame across the timeline.
  6. Call real POST /api/v1/motion/export-mp4 (real FFmpeg) and inspect output via real ffprobe + ffmpeg decode.
  7. Submit real capture + real probes + real FFmpeg/FFprobe exportEvidence to real POST /api/v1/motion/runs/:runId/critique.
  8. Assert RunReport.VisualQualityDiagnostics is produced by the server collector with exact
     collectionSources, verified_passed ExportIntegrity matching real FFprobe output, traceable
     metricTraces (sceneId/objectId/sampledTimeSec), artisticQuality=NOT_PROVEN, and 0 model calls.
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
GSAP_JS = (ROOT / "frontend/public/motion/gsap.min.js").read_text(encoding="utf-8")
RUNTIME_JS = (ROOT / "frontend/public/motion/canvloom-runtime.js").read_text(encoding="utf-8")


def free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return int(s.getsockname()[1])


def http_json(url: str, payload: dict) -> tuple[int, dict]:
    data = json.dumps(payload).encode("utf-8")
    req = urllib.request.Request(url, data=data, headers={"Content-Type": "application/json"}, method="POST")
    with urllib.request.urlopen(req, timeout=30) as resp:
        return resp.status, json.loads(resp.read().decode("utf-8"))


def http_binary(url: str, payload: dict) -> tuple[int, bytes]:
    data = json.dumps(payload).encode("utf-8")
    req = urllib.request.Request(url, data=data, headers={"Content-Type": "application/json"}, method="POST")
    with urllib.request.urlopen(req, timeout=60) as resp:
        return resp.status, resp.read()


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


def build_motion_html() -> str:
    return f"""<!doctype html>
<html><head><meta charset="utf-8">
<style>
  html, body {{
    margin: 0; width: 960px; height: 540px; overflow: hidden;
    background: #0f172a; color: #f8fafc; font-family: system-ui, sans-serif;
  }}
  #stage {{ position: relative; width: 960px; height: 540px; }}
  #headline {{
    position: absolute; left: 96px; top: 48px; width: 560px; height: 56px;
    font-size: 36px; font-weight: 700; line-height: 56px; margin: 0;
  }}
  #hero-card {{
    position: absolute; left: 240px; top: 150px; width: 480px; height: 240px;
    border-radius: 16px; background: linear-gradient(135deg, #1e3a8a, #0284c7);
    border: 2px solid #38bdf8; display: flex; align-items: center; justify-content: center;
  }}
  #cta {{
    position: absolute; left: 160px; top: 430px; width: 640px; height: 48px;
    font-size: 22px; text-align: center; color: #e0f2fe;
  }}
</style>
</head><body>
<div id="stage">
  <div data-cv-scene="s01">
    <h1 id="headline" data-cv-obj="obj-headline" data-cv-role="headline">Canvloom Lens Architecture</h1>
    <div id="hero-card" data-cv-obj="obj-hero" data-cv-role="hero_subject">
      <svg width="220" height="160" viewBox="0 0 220 160" xmlns="http://www.w3.org/2000/svg">
        <circle cx="110" cy="80" r="62" fill="#38bdf8" opacity="0.28"/>
        <circle cx="110" cy="80" r="38" fill="#0ea5e9" stroke="#e0f2fe" stroke-width="4"/>
        <rect x="96" y="66" width="28" height="28" rx="6" fill="#f8fafc"/>
      </svg>
    </div>
    <div id="cta" data-cv-obj="obj-cta" data-cv-role="callout">Deterministic Preview &amp; Export Pipeline</div>
  </div>
</div>
<script>{GSAP_JS}</script>
<script>{RUNTIME_JS}</script>
<script>
  const tl = gsap.timeline({{ paused: true }});
  tl.fromTo('#hero-card', {{ x: -40, scale: 0.94 }}, {{ x: 40, scale: 1.04, duration: 4, ease: 'none' }}, 0);
  tl.fromTo('#cta', {{ opacity: 0.85 }}, {{ opacity: 1.0, duration: 4, ease: 'none' }}, 0);
  window.CanvloomMotion.registerTimeline(tl, 4);
</script>
</body></html>"""


def main() -> int:
    upstream_calls = {"count": 0}

    class ZeroCallGuardHandler(http.server.BaseHTTPRequestHandler):
        def do_POST(self):
            upstream_calls["count"] += 1
            self.send_response(500)
            self.end_headers()
            self.wfile.write(b"forbidden: zero-paid E2E must not call upstream model")

        def log_message(self, _fmt, *_args):
            pass

    mock_port = free_port()
    mock_srv = http.server.HTTPServer(("127.0.0.1", mock_port), ZeroCallGuardHandler)
    mock_thread = threading.Thread(target=mock_srv.serve_forever, daemon=True)
    mock_thread.start()

    with tempfile.TemporaryDirectory(prefix="canvloom_vq_e2e_") as tmpdir:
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
            [str(bin_path)],
            cwd=str(ROOT),
            env=env,
            stdout=subprocess.DEVNULL,
            stderr=subprocess.DEVNULL,
        )
        try:
            wait_health(base_url)

            # 1. Register local zero-call mock provider
            st, prov = http_json(
                f"{base_url}/api/v1/providers",
                {
                    "name": "Q8 Zero-Paid Browser-FFmpeg Guard",
                    "baseUrl": f"http://127.0.0.1:{mock_port}",
                    "apiKey": "sk-zero-paid-guard",
                    "channels": [{"protocolType": "openai.chat", "baseUrlMode": "root", "timeoutMs": 5000}],
                },
            )
            assert st in (200, 201), f"create provider failed: {st} {prov}"
            prov_id = prov["id"]
            chan_id = prov["channels"][0]["id"]

            motion_spec = {
                "schemaVersion": "2.0",
                "title": "Canvloom Lens Architecture",
                "intent": {"type": "product-explainer", "objective": "Explain optical lens pipeline"},
                "canvas": {"width": 960, "height": 540, "fps": 24, "duration": 4},
                "seed": 42,
                "artDirection": {
                    "concept": "clean studio optical diagram",
                    "palette": ["#0F172A", "#F8FAFC", "#38BDF8"],
                    "typography": "sans",
                    "composition": "centered hero",
                    "motionLanguage": "linear deterministic",
                },
                "scenes": [
                    {
                        "id": "s01",
                        "start": 0,
                        "end": 4,
                        "purpose": "introduce_lens_architecture_and_cta",
                        "visual": "optical card shift",
                        "objects": [
                            {"id": "obj-headline", "label": "Headline", "role": "headline", "renderKind": "html", "lifecycle": [0, 4], "copyText": "Canvloom Lens Architecture"},
                            {"id": "obj-hero", "label": "Canvloom Lens", "role": "hero_subject", "renderKind": "svg", "lifecycle": [0, 4]},
                            {"id": "obj-cta", "label": "CTA", "role": "callout", "renderKind": "html", "lifecycle": [0, 4], "copyText": "Deterministic Preview & Export Pipeline"},
                        ],
                    }
                ],
            }
            motion_html = build_motion_html()

            # 2. Create audit run with enableVisualQualityDiagnostics=true, visionEnabled=false (0 model calls)
            st, audit = http_json(
                f"{base_url}/api/v1/motion/runs/audit",
                {
                    "currentHtml": motion_html,
                    "prompt": "Zero-paid browser-to-FFmpeg diagnostic replay",
                    "spec": motion_spec,
                    "durationSec": 4,
                    "aspectRatio": "16:9",
                    "language": "en",
                    "mode": "standard",
                    "routeMode": "manual",
                    "providerId": prov_id,
                    "channelId": chan_id,
                    "model": "text-only-zero-paid",
                    "visionEnabled": False,
                    "enableVisualQualityDiagnostics": True,
                },
            )
            assert st == 200, f"audit create failed: {st} {audit}"
            run_id = audit["runId"]
            rev_id = audit["revisionId"]
            html_sha = audit["htmlSha256"]

            # Assert initial audit (before browser/export) reports evidence_unavailable (never optimistic Passed=true!)
            init_exp = audit["runReport"]["visualQualityDiagnostics"]["exportIntegrity"]
            assert init_exp["passed"] is False, f"initial audit must not pass exportIntegrity: {init_exp}"
            assert init_exp["evidenceStatus"] == "evidence_unavailable", f"expected evidence_unavailable, got {init_exp}"

            # 3. Run real Chromium sandbox="allow-scripts" iframe -> collect real RuntimeProbes & real SVG snapshot frames
            probe_times = [0.5, 2.0, 3.5]
            export_fps = 4
            export_times = [round(i / export_fps, 3) for i in range(4 * export_fps)]

            with sync_playwright() as p:
                browser = p.chromium.launch()
                page = browser.new_page(viewport={"width": 960, "height": 540})
                page.set_content("<!doctype html><html><body style='margin:0'></body></html>")
                collected = page.evaluate(
                    """async ({doc, probeTimes, exportTimes}) => {
                        const iframe = document.createElement('iframe');
                        iframe.setAttribute('sandbox', 'allow-scripts');
                        iframe.style.width = '960px';
                        iframe.style.height = '540px';
                        iframe.style.border = '0';
                        const readyP = new Promise((resolve, reject) => {
                            const timer = setTimeout(() => reject(new Error('iframe ready timeout')), 10000);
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

                        const probes = [];
                        for (const t of probeTimes) {
                            const reqId = 'probe-' + t;
                            const snap = await new Promise((resolve, reject) => {
                                const timer = setTimeout(() => reject(new Error('probe timeout at ' + t)), 8000);
                                const onMsg = (ev) => {
                                    if (ev.source !== iframe.contentWindow || !ev.data) return;
                                    if (ev.data.type === 'canvloom-probe-data' && ev.data.requestId === reqId) {
                                        clearTimeout(timer);
                                        window.removeEventListener('message', onMsg);
                                        resolve(ev.data);
                                    } else if (ev.data.type === 'canvloom-probe-error' && ev.data.requestId === reqId) {
                                        clearTimeout(timer);
                                        window.removeEventListener('message', onMsg);
                                        reject(new Error(ev.data.error || 'probe error'));
                                    }
                                };
                                window.addEventListener('message', onMsg);
                                iframe.contentWindow.postMessage({type:'canvloom-inspect-objects', requestId: reqId, runSessionId: 'q8-e2e', timeSec: t, maxObjects: 64}, '*');
                            });
                            probes.push(snap);
                        }

                        const frames = [];
                        for (const t of exportTimes) {
                            const reqId = 'frame-' + t;
                            const fr = await new Promise((resolve, reject) => {
                                const timer = setTimeout(() => reject(new Error('capture timeout at ' + t)), 8000);
                                const onMsg = (ev) => {
                                    if (ev.source !== iframe.contentWindow || !ev.data) return;
                                    if (ev.data.type === 'canvloom-frame-data' && ev.data.requestId === reqId) {
                                        clearTimeout(timer);
                                        window.removeEventListener('message', onMsg);
                                        resolve(ev.data.dataUrl);
                                    } else if (ev.data.type === 'canvloom-frame-error' && ev.data.requestId === reqId) {
                                        clearTimeout(timer);
                                        window.removeEventListener('message', onMsg);
                                        reject(new Error(ev.data.error || 'capture error'));
                                    }
                                };
                                window.addEventListener('message', onMsg);
                                iframe.contentWindow.postMessage({type:'canvloom-capture-frame', requestId: reqId, timeSec: t, width: 960, height: 540, quality: 0.86}, '*');
                            });
                            frames.push(fr);
                        }
                        iframe.remove();
                        return {probes, frames};
                    }""",
                    {"doc": motion_html, "probeTimes": probe_times, "exportTimes": export_times},
                )
                browser.close()

            probes = collected["probes"]
            frames = collected["frames"]
            assert len(probes) == 3, f"expected 3 runtime probes, got {len(probes)}"
            assert len(frames) == 16, f"expected 16 SVG snapshot frames, got {len(frames)}"

            # 4. Call real Go POST /api/v1/motion/export-mp4 -> real FFmpeg encoding persisted as local asset
            st, exp_json = http_json(
                f"{base_url}/api/v1/motion/export-mp4",
                {"frames": frames, "fps": export_fps, "title": "q8-vq-e2e"},
            )
            assert st in (200, 201), f"export-mp4 failed: status={st} body={exp_json}"
            mp4_url = exp_json.get("url") or (exp_json.get("asset") or {}).get("url")
            if not mp4_url:
                asset_id = exp_json.get("assetId") or (exp_json.get("asset") or {}).get("id")
                assert asset_id, f"missing asset URL/ID in export-mp4 response: {exp_json}"
                mp4_url = f"/api/v1/assets/{asset_id}/content"
            with urllib.request.urlopen(f"{base_url}{mp4_url}", timeout=30) as r:
                mp4_bytes = r.read()
            assert len(mp4_bytes) > 1000, f"exported MP4 too small: {len(mp4_bytes)} bytes"
            mp4_path = tmp / "exported.mp4"
            mp4_path.write_bytes(mp4_bytes)

            # 5. Inspect real MP4 via real ffprobe + real ffmpeg pixel decode
            ffprobe_out = subprocess.check_output(
                [
                    "ffprobe",
                    "-v",
                    "error",
                    "-count_frames",
                    "-select_streams",
                    "v:0",
                    "-show_entries",
                    "stream=width,height,nb_read_frames,duration",
                    "-of",
                    "json",
                    str(mp4_path),
                ],
                text=True,
            )
            stream = json.loads(ffprobe_out)["streams"][0]
            exp_w = int(stream["width"])
            exp_h = int(stream["height"])
            exp_frames = int(stream["nb_read_frames"])
            exp_dur = float(stream["duration"])

            raw_rgb = subprocess.check_output(
                [
                    "ffmpeg",
                    "-v",
                    "error",
                    "-i",
                    str(mp4_path),
                    "-vf",
                    "select=eq(n\\,4),scale=96:54",
                    "-vframes",
                    "1",
                    "-f",
                    "rawvideo",
                    "-pix_fmt",
                    "rgb24",
                    "pipe:1",
                ]
            )
            mean = sum(raw_rgb) / len(raw_rgb)
            mad = sum(abs(b - mean) for b in raw_rgb) / len(raw_rgb)
            non_blank = mad > 1.5
            assert non_blank, f"exported MP4 frame looks blank (mad={mad:.3f})"

            # 6. Submit REAL capture, REAL runtime probes, and REAL FFmpeg/FFprobe exportEvidence to real critique API
            capture_samples = [
                {"index": 1, "timeSec": 0.5, "dataUrl": frames[2], "width": 960, "height": 540},
                {"index": 2, "timeSec": 2.0, "dataUrl": frames[8], "width": 960, "height": 540},
                {"index": 3, "timeSec": 3.5, "dataUrl": frames[14], "width": 960, "height": 540},
            ]
            export_evidence = {
                "exportViewportWidth": exp_w,
                "exportViewportHeight": exp_h,
                "svgSnapshotStatus": "ok",
                "ffmpegDecodeStatus": "ok",
                "nonBlankFrames": non_blank,
                "videoDurationSec": exp_dur,
                "expectedDurationSec": 4.0,
                "videoFrameCount": exp_frames,
                "expectedMinFrames": 12,
                "sampledTimestamps": probe_times,
            }

            st, crit = http_json(
                f"{base_url}/api/v1/motion/runs/{run_id}/critique",
                {
                    "revisionId": rev_id,
                    "htmlSha256": html_sha,
                    "runtimeLoaded": True,
                    "gsapLoaded": True,
                    "actualTimelineDuration": 4.0,
                    "capture": {"status": "succeeded", "frames": capture_samples},
                    "probeSnapshots": probes,
                    "exportEvidence": export_evidence,
                },
            )
            assert st == 200, f"critique failed: {st} {crit}"
            rep = crit["runReport"]
            vq = rep.get("visualQualityDiagnostics")
            assert vq is not None, "expected server-generated visualQualityDiagnostics"
            assert vq["diagnosticOnly"] is True
            assert vq["defaultPolicyKept"] == "static_compatibility"
            assert vq["artisticQuality"] == "NOT_PROVEN"

            sources = set(vq.get("collectionSources", []))
            for req_src in ("motion_spec", "runtime_probe", "capture_frames", "integrity_report", "export_probe"):
                assert req_src in sources, f"missing expected collectionSource {req_src} in {sources}"

            ei = vq["exportIntegrity"]
            assert ei["passed"] is True, f"expected exportIntegrity passed=True, got {ei}"
            assert ei["evidenceStatus"] == "verified_passed", f"expected verified_passed, got {ei}"
            assert ei["exportViewportWidth"] == exp_w and ei["exportViewportHeight"] == exp_h
            assert ei["videoFrameCount"] == exp_frames
            assert ei["ffmpegDecodeStatus"] == "ok" and ei["svgSnapshotStatus"] == "ok"
            assert ei["nonBlankFrames"] is True and ei["multiTimestampSubjectPresence"] is True

            comp = vq["composition"]
            assert comp["hasPrimarySubject"] is True, f"expected primary subject from real DOM probe: {comp}"
            assert comp["overlapStatus"] == "ok" and comp["safeAreaStatus"] == "ok", f"unexpected layout issue: {comp}"
            assert len(vq.get("metricTraces", [])) >= 10

            # 7. Zero-paid call invariants
            assert rep.get("totalCalls", 0) == 0
            assert rep.get("textCalls", 0) == 0
            assert rep.get("imageCalls", 0) == 0
            assert upstream_calls["count"] == 0, f"mock upstream was called {upstream_calls['count']} times!"

            print(
                json.dumps(
                    {
                        "verdict": "PASS",
                        "testType": "real_go_browser_sandbox_ffmpeg_e2e",
                        "collectionSources": sorted(sources),
                        "exportIntegrity": {
                            "evidenceStatus": ei["evidenceStatus"],
                            "passed": ei["passed"],
                            "viewport": f"{exp_w}x{exp_h}",
                            "videoFrameCount": exp_frames,
                            "videoDurationSec": exp_dur,
                            "rgbMad": round(mad, 3),
                        },
                        "composition": {
                            "hasPrimarySubject": comp["hasPrimarySubject"],
                            "subjectAreaRatio": comp["subjectAreaRatio"],
                            "contentDensity": comp["contentDensity"],
                            "metricTraceCount": len(vq["metricTraces"]),
                        },
                        "artisticQuality": vq["artisticQuality"],
                        "textCalls": 0,
                        "imageCalls": 0,
                        "externalProviderCalls": upstream_calls["count"],
                    },
                    indent=2,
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

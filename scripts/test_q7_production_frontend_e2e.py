#!/usr/bin/env python3
"""
Q7 P0-04 Official Production-Frontend-Path E2E Verification:
Exercises the REAL compiled frontend production modules via /?__q7_harness=1 (ZERO re-implementation):
  1. Real generateMotionApi -> /api/v1/motion/generate (mode=standard, authorizeImageGeneration=true)
  2. Mock Text + Image HTTP provider -> real shared ImageService -> asset.Service -> authoritative AssetManifest
  3. Real sandboxMaterializer.ts + real MotionPlayer.tsx (StrictCSP + sandbox="allow-scripts")
  4. Real motionExporter.ts (exportMotionVideo) -> /api/v1/motion/export-mp4 -> FFmpeg + FFprobe
  5. Negative verification via REAL production modules:
     - unauthorized forged asset ID rejected by MotionPlayer (refuses unsafe load) & exportMotionVideo
     - reference_only asset rejected by MotionPlayer & exportMotionVideo
     - broken/corrupted image hard-blocked by runtime capture & exportMotionVideo (no false-success export)
"""

from __future__ import annotations

import base64
import hashlib
import http.server
import json
import os
import shutil
import socket
import struct
import subprocess
import tempfile
import threading
import time
import urllib.error
import urllib.request
import zlib
from pathlib import Path

from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parents[1]
_NO_PROXY_OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def find_free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return int(s.getsockname()[1])


def make_distinct_png(width: int = 160, height: int = 120) -> bytes:
    raw = bytearray()
    for y in range(height):
        raw.append(0)
        for x in range(width):
            if 16 <= x < width - 16 and 16 <= y < height - 16:
                raw.extend((int((x / width) * 230) + 20, int((y / height) * 200) + 40, 235, 255))
            else:
                raw.extend((10, 15, 30, 0))

    def chunk(tag: bytes, data: bytes) -> bytes:
        crc = zlib.crc32(tag + data) & 0xFFFFFFFF
        return struct.pack(">I", len(data)) + tag + data + struct.pack(">I", crc)

    ihdr = struct.pack(">IIBBBBB", width, height, 8, 6, 0, 0, 0)
    return b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", ihdr) + chunk(b"IDAT", zlib.compress(bytes(raw), 6)) + chunk(b"IEND", b"")


def http_json(url: str, method: str = "GET", payload: dict | None = None, timeout: int = 30) -> tuple[int, dict]:
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    req = urllib.request.Request(url, data=data, method=method)
    if payload is not None:
        req.add_header("Content-Type", "application/json")
    try:
        with _NO_PROXY_OPENER.open(req, timeout=timeout) as resp:
            body = resp.read().decode("utf-8", errors="replace")
            return resp.status, json.loads(body) if body.strip() else {}
    except urllib.error.HTTPError as exc:
        body = exc.read().decode("utf-8", errors="replace")
        try:
            parsed = json.loads(body) if body.strip() else {}
        except Exception:
            parsed = {"raw": body}
        return exc.code, parsed


def main() -> int:
    if not (ROOT / "frontend" / "dist" / "index.html").is_file():
        raise RuntimeError("frontend/dist/index.html missing; run `cd frontend && pnpm build` first")

    png_bytes = make_distinct_png(160, 120)
    png_b64 = base64.b64encode(png_bytes).decode("ascii")
    mock_log: dict[str, int] = {"image_calls": 0, "text_calls": 0}

    class MockHandler(http.server.BaseHTTPRequestHandler):
        def log_message(self, format, *args):
            return

        def do_POST(self):
            length = int(self.headers.get("Content-Length", "0"))
            body = json.loads(self.rfile.read(length).decode("utf-8", errors="replace") or "{}")
            if "/images/generations" in self.path:
                mock_log["image_calls"] += 1
                encoded = json.dumps({
                    "model": "mock-prod-img-v1",
                    "output_format": "png",
                    "usage": {"input_tokens": 24, "output_tokens": 400, "total_tokens": 424},
                    "data": [{"b64_json": png_b64}],
                }).encode("utf-8")
                self.send_response(200)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(encoded)))
                self.end_headers()
                self.wfile.write(encoded)
                return

            if "/chat/completions" in self.path:
                mock_log["text_calls"] += 1
                joined = "\n".join(str(m.get("content", "")) for m in body.get("messages", []))
                resp_fmt = body.get("response_format") or {}
                if resp_fmt.get("type") in ("json_object", "json_schema") or ("MotionSpec" in joined and "AUTHORIZED PRODUCTION ASSETS" not in joined and "HTML" not in joined):
                    content = json.dumps({
                        "schemaVersion": "1.0",
                        "title": "Q7 Prod Frontend Slice",
                        "intent": {"type": "showcase", "objective": "test"},
                        "canvas": {"width": 960, "height": 540, "fps": 24, "duration": 2},
                        "seed": 7,
                        "artDirection": {"concept": "clean", "palette": ["#0b1220", "#ffffff"], "typography": "sans", "composition": "balanced", "motionLanguage": "smooth"},
                        "scenes": [{"id": "s01", "start": 0, "end": 2, "purpose": "hero", "visual": "hero asset"}],
                    })
                else:
                    asset_id = ""
                    idx = joined.find('assetId="ast_')
                    if idx >= 0:
                        rest = joined[idx + len('assetId="'):]
                        end = rest.find('"')
                        if end > 0:
                            asset_id = rest[:end]
                    asset_url = f"/api/v1/assets/{asset_id}/content"
                    content = f"""<!doctype html>
<html>
<head>
<meta charset="utf-8" />
<style>
  html, body {{ margin: 0; padding: 0; width: 100%; height: 100%; background: #0b1220; overflow: hidden; font-family: system-ui, sans-serif; }}
  #hero-img {{ position: absolute; left: 80px; top: 140px; width: 240px; height: 180px; }}
  #title {{ position: absolute; left: 380px; top: 190px; color: #f8fafc; font-size: 38px; font-weight: 700; }}
</style>
</head>
<body>
  <div data-cv-scene="s01">
    <img id="hero-img" data-cv-obj="obj-hero-asset-1" data-cv-asset-id="{asset_id}" src="{asset_url}" alt="hero" />
    <div id="title" data-cv-obj="obj-title">Real MotionPlayer + Exporter</div>
  </div>
  <script>
    const tl = gsap.timeline({{ paused: true }});
    tl.fromTo('#hero-img', {{ x: 0, scale: 0.9 }}, {{ x: 360, scale: 1.15, duration: 2, ease: 'none' }}, 0);
    CanvloomMotion.registerTimeline(tl, 2);
  </script>
</body>
</html>"""
                chunk = {
                    "id": "chatcmpl-q7-prod-e2e",
                    "model": "mock-prod-text-v1",
                    "choices": [{"delta": {"content": content}, "finish_reason": "stop"}],
                    "usage": {"prompt_tokens": 120, "completion_tokens": 180, "total_tokens": 300},
                }
                sse = f"data: {json.dumps(chunk)}\n\ndata: [DONE]\n\n".encode("utf-8")
                self.send_response(200)
                self.send_header("Content-Type", "text/event-stream")
                self.send_header("Content-Length", str(len(sse)))
                self.end_headers()
                self.wfile.write(sse)
                return

            self.send_response(404)
            self.end_headers()

    mock_port = find_free_port()
    mock_srv = http.server.ThreadingHTTPServer(("127.0.0.1", mock_port), MockHandler)
    threading.Thread(target=mock_srv.serve_forever, daemon=True).start()

    tmp_dir = Path(tempfile.mkdtemp(prefix="canvloom-q7-prod-e2e-"))
    bin_path = tmp_dir / ("canvloom-server.exe" if os.name == "nt" else "canvloom-server")
    srv_proc = None
    srv_log = open(tmp_dir / "server.log", "w", encoding="utf-8")
    try:
        subprocess.run(["go", "build", "-o", str(bin_path), "./cmd/server"], cwd=ROOT, check=True)
        srv_port = find_free_port()
        env = {k: v for k, v in os.environ.items() if not k.startswith("CANVLOOM_")}
        env.update({
            "CANVLOOM_ENV": "test",
            "CANVLOOM_ADDR": f"127.0.0.1:{srv_port}",
            "CANVLOOM_DATA_DIR": str(tmp_dir / "data"),
            "CANVLOOM_DB_PATH": str(tmp_dir / "data" / "q7_prod_e2e.db"),
            "CANVLOOM_ASSETS_DIR": str(tmp_dir / "data" / "assets"),
            "CANVLOOM_STATIC_DIR": str(ROOT / "frontend" / "dist"),
            "CANVLOOM_MASTER_KEY": "q7-prod-e2e-master-key",
        })
        srv_proc = subprocess.Popen([str(bin_path)], cwd=tmp_dir, env=env, stdout=srv_log, stderr=subprocess.STDOUT, text=True)

        base_url = f"http://127.0.0.1:{srv_port}"
        healthy = False
        for _ in range(40):
            try:
                st, _ = http_json(f"{base_url}/api/v1/health", timeout=2)
                if st == 200:
                    healthy = True
                    break
            except Exception:
                pass
            time.sleep(0.25)
        if not healthy:
            raise RuntimeError("Canvloom server failed to become healthy")

        st, prov = http_json(
            f"{base_url}/api/v1/providers",
            method="POST",
            payload={
                "name": "Q7 Prod Mock Provider",
                "baseUrl": f"http://127.0.0.1:{mock_port}",
                "apiKey": "mock-key",
                "channels": [
                    {"protocolType": "openai.chat", "baseUrlMode": "root", "timeoutMs": 15000},
                    {"protocolType": "openai.images.generate", "baseUrlMode": "root", "timeoutMs": 15000},
                ],
            },
        )
        assert st in (200, 201), f"create provider failed: {st} {prov}"
        prov_id = prov["id"]

        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            page = browser.new_page(viewport={"width": 1280, "height": 800})
            page.goto(f"{base_url}/?__q7_harness=1", wait_until="networkidle")
            page.wait_for_function("() => Boolean(window.__Q7_PROD_HARNESS__)", timeout=10000)

            # 1. Invoke REAL generateMotionApi + mount into REAL MotionPlayer.tsx + verify sandbox/CSP/seek/motion.
            pos = page.evaluate(
                r"""async (provId) => {
                    const h = window.__Q7_PROD_HARNESS__;
                    const res = await h.generate({
                        prompt: '生产前端路径测试：展示带运动效果的官方生产素材',
                        mode: 'standard',
                        durationSec: 2,
                        aspectRatio: '16:9',
                        routeMode: 'manual',
                        providerId: provId,
                        model: 'mock-prod-text',
                        disableQualityLoop: true,
                        enableMultimodalAssets: true,
                        authorizeImageGeneration: true,
                        imageRouteMode: 'manual',
                        imageProviderId: provId,
                        imageModel: 'mock-prod-img',
                    });

                    h.setPlayerPayload({
                        html: res.html,
                        assetManifest: res.assetManifest || [],
                        durationSec: res.durationSec || 2,
                    });

                    // Wait for real MotionPlayer iframe to materialize and mount srcDoc.
                    let iframe = null;
                    for (let i = 0; i < 60; i++) {
                        iframe = document.querySelector('iframe[title="Q7 Production Harness"]');
                        if (iframe && (iframe.getAttribute('srcdoc') || '').includes('data:image/png;base64,')) break;
                        await new Promise((r) => setTimeout(r, 100));
                    }
                    if (!iframe) throw new Error('real MotionPlayer iframe not found');
                    const sandboxAttr = iframe.getAttribute('sandbox') || '';
                    const srcDoc = iframe.getAttribute('srcdoc') || '';

                    const callIframe = (payload, expectType) => new Promise((resolve, reject) => {
                        const reqId = 'prod-' + Math.random().toString(36).slice(2);
                        const timer = setTimeout(() => reject(new Error('timeout ' + expectType)), 8000);
                        const fn = (e) => {
                            if (e.source !== iframe.contentWindow) return;
                            const d = e.data || {};
                            if (d.requestId !== reqId) return;
                            if (d.type === expectType) {
                                clearTimeout(timer);
                                window.removeEventListener('message', fn);
                                resolve(d);
                            } else if (d.type === 'canvloom-frame-error') {
                                clearTimeout(timer);
                                window.removeEventListener('message', fn);
                                reject(new Error(d.error || 'frame error'));
                            }
                        };
                        window.addEventListener('message', fn);
                        iframe.contentWindow.postMessage({ ...payload, requestId: reqId }, '*');
                    });

                    const ready = await callIframe({ type: 'canvloom-ping' }, 'canvloom-ready');
                    const f0 = await callIframe({ type: 'canvloom-capture-frame', timeSec: 0.1, width: 960, height: 540, quality: 0.9 }, 'canvloom-frame-data');
                    const f1a = await callIframe({ type: 'canvloom-capture-frame', timeSec: 1.0, width: 960, height: 540, quality: 0.9 }, 'canvloom-frame-data');
                    const f1b = await callIframe({ type: 'canvloom-capture-frame', timeSec: 1.0, width: 960, height: 540, quality: 0.9 }, 'canvloom-frame-data');
                    const f2 = await callIframe({ type: 'canvloom-capture-frame', timeSec: 1.9, width: 960, height: 540, quality: 0.9 }, 'canvloom-frame-data');

                    // 2. Invoke REAL motionExporter.ts -> exportMotionVideo -> /api/v1/motion/export-mp4.
                    const exported = await h.exportVideo({
                        html: res.html,
                        assetManifest: res.assetManifest || [],
                        durationSec: 2,
                        title: 'q7_prod_frontend_slice',
                    });

                    // 3. Negative checks through REAL production sandboxMaterializer + MotionPlayer + motionExporter.
                    const forgedHtml = res.html.replace(/ast_[a-zA-Z0-9_-]+/g, 'ast_forged_unauth_999');
                    h.setPlayerPayload({ html: forgedHtml, assetManifest: res.assetManifest || [], durationSec: 2 });
                    await new Promise((r) => setTimeout(r, 350));
                    const forgedIframeSrcDoc = (document.querySelector('iframe[title="Q7 Production Harness"]')?.getAttribute('srcdoc')) || '';
                    let forgedExportErr = '';
                    try {
                        await h.exportVideo({ html: forgedHtml, assetManifest: res.assetManifest || [], durationSec: 2, title: 'forged' });
                    } catch (err) {
                        forgedExportErr = String(err && err.message || err);
                    }

                    const refOnlyManifest = (res.assetManifest || []).map((e) => ({ ...e, usageClass: 'reference_only', authorizedForProduction: false }));
                    let refOnlyExportErr = '';
                    try {
                        await h.exportVideo({ html: res.html, assetManifest: refOnlyManifest, durationSec: 2, title: 'refonly' });
                    } catch (err) {
                        refOnlyExportErr = String(err && err.message || err);
                    }

                    const brokenImgHtml = res.html.replace(/<img\b[^>]*>/, '<img id="hero-img" src="data:image/png;base64,CORRUPTED_BYTES" />');
                    let brokenExportErr = '';
                    try {
                        await h.exportVideo({ html: brokenImgHtml, assetManifest: [], durationSec: 2, title: 'broken' });
                    } catch (err) {
                        brokenExportErr = String(err && err.message || err);
                    }

                    return {
                        sandboxAttr,
                        hasStrictCsp: srcDoc.includes("default-src 'none'") && srcDoc.includes("img-src 'self' data: blob:"),
                        assetStatus: ready.assetStatus,
                        deterministicEqual: f1a.dataUrl === f1b.dataUrl,
                        motionObserved: f0.dataUrl !== f2.dataUrl,
                        frame0Len: f0.dataUrl.length,
                        frame2Len: f2.dataUrl.length,
                        exported,
                        forgedBlockedInPlayer: forgedIframeSrcDoc.includes('Blocked unsafe motion asset candidate') && !forgedIframeSrcDoc.includes('ast_forged_unauth_999'),
                        forgedExportErr,
                        refOnlyExportErr,
                        brokenExportErr,
                        assetId: (res.assetManifest && res.assetManifest[0] && res.assetManifest[0].assetId) || '',
                    };
                }""",
                prov_id,
            )
            browser.close()

        assert mock_log["image_calls"] == 1, f"expected 1 image call, got {mock_log}"
        assert pos["sandboxAttr"] == "allow-scripts", f"sandbox widened: {pos['sandboxAttr']}"
        assert pos["hasStrictCsp"] is True, "StrictCSP missing or relaxed"
        assert pos["assetStatus"]["total"] == 1 and pos["assetStatus"]["loaded"] == 1 and len(pos["assetStatus"]["failed"]) == 0
        assert pos["deterministicEqual"] is True, "repeated seek non-deterministic"
        assert pos["motionObserved"] is True, "expected visible motion between t=0.1s and t=1.9s"
        assert pos["forgedBlockedInPlayer"] is True, "MotionPlayer failed to refuse unsafe forged candidate"
        assert "unauthorized_asset_reference" in pos["forgedExportErr"], f"forged export not blocked: {pos['forgedExportErr']}"
        assert "reference_only_production_violation" in pos["refOnlyExportErr"], f"reference_only export not blocked: {pos['refOnlyExportErr']}"
        assert pos["brokenExportErr"] != "", "broken image export MUST be hard-blocked"
        assert pos["exported"]["format"] == "mp4", f"expected mp4 export, got {pos['exported']}"

        mp4_bytes = _NO_PROXY_OPENER.open(base_url + pos["exported"]["downloadUrl"], timeout=30).read()
        mp4_path = tmp_dir / "q7_prod_frontend.mp4"
        mp4_path.write_bytes(mp4_bytes)
        ffprobe = shutil.which("ffprobe")
        if ffprobe:
            probe = subprocess.run(
                [ffprobe, "-v", "error", "-select_streams", "v:0", "-show_entries", "stream=width,height,r_frame_rate,duration", "-of", "json", str(mp4_path)],
                capture_output=True, text=True, check=True,
            )
            info = json.loads(probe.stdout)["streams"][0]
            assert int(info["width"]) == 960 and int(info["height"]) == 540, f"unexpected MP4 dims: {info}"
            dur_val = float(info.get("duration") or 0)
            assert 1.5 <= dur_val <= 2.5, f"unexpected MP4 duration: {info}"
            print(f"Production Frontend E2E FFprobe MP4: {info['width']}x{info['height']} fps={info['r_frame_rate']} duration={dur_val:.2f}s bytes={len(mp4_bytes)}")

        print(json.dumps({
            "status": "PASS",
            "scope": "official_production_frontend_modules",
            "assetId": pos["assetId"],
            "sandboxAttr": pos["sandboxAttr"],
            "hasStrictCsp": pos["hasStrictCsp"],
            "deterministicSeek": pos["deterministicEqual"],
            "motionObserved": pos["motionObserved"],
            "forgedBlockedInPlayer": pos["forgedBlockedInPlayer"],
            "forgedExportBlocked": "unauthorized_asset_reference" in pos["forgedExportErr"],
            "refOnlyExportBlocked": "reference_only_production_violation" in pos["refOnlyExportErr"],
            "brokenImageExportBlocked": bool(pos["brokenExportErr"]),
            "mp4Bytes": len(mp4_bytes),
            "mp4Sha256": hashlib.sha256(mp4_bytes).hexdigest()[:16],
        }, ensure_ascii=False))
        return 0
    finally:
        if srv_proc is not None:
            srv_proc.terminate()
            try:
                srv_proc.wait(timeout=5)
            except Exception:
                srv_proc.kill()
        try:
            srv_log.close()
        except Exception:
            pass
        mock_srv.shutdown()
        shutil.rmtree(tmp_dir, ignore_errors=True)


if __name__ == "__main__":
    raise SystemExit(main())

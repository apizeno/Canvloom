#!/usr/bin/env python3
"""
Q7 Batch 1 (M1-M2) Zero-Paid End-to-End Production-Path Verification:
  Mock Image+Text Provider -> Go /api/v1/motion/generate -> shared ImageService ->
  asset.Service (decode + transactional asset_refs 409 lock) -> authoritative AssetManifest ->
  Chromium sandbox="allow-scripts" + StrictCSP playback & deterministic seek ->
  FFmpeg /api/v1/motion/export-mp4 -> FFprobe + frame motion verification + negative diagnostics.
"""

from __future__ import annotations

import base64
import hashlib
import http.server
import io
import json
import os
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

from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parents[1]


def find_free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return int(s.getsockname()[1])


def make_distinct_png(width: int = 160, height: int = 120) -> bytes:
    """Create a valid high-contrast RGBA PNG with zero third-party deps."""
    raw = bytearray()
    for y in range(height):
        raw.append(0)  # filter type 0
        for x in range(width):
            if 20 <= x < width - 20 and 20 <= y < height - 20:
                r = int((x / max(1, width)) * 230) + 20
                g = int((y / max(1, height)) * 200) + 40
                b = 220
                a = 255
            else:
                r, g, b, a = 15, 23, 42, 0  # transparent border verifying real alpha support
            raw.extend((r, g, b, a))

    def chunk(tag: bytes, data: bytes) -> bytes:
        crc = zlib.crc32(tag + data) & 0xFFFFFFFF
        return struct.pack(">I", len(data)) + tag + data + struct.pack(">I", crc)

    ihdr = struct.pack(">IIBBBBB", width, height, 8, 6, 0, 0, 0)
    idat = zlib.compress(bytes(raw), level=6)
    return b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", ihdr) + chunk(b"IDAT", idat) + chunk(b"IEND", b"")


_NO_PROXY_OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))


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
    mock_log: dict[str, list] = {"image_requests": [], "text_requests": []}

    class MockProviderHandler(http.server.BaseHTTPRequestHandler):
        def log_message(self, format, *args):
            return

        def do_POST(self):
            length = int(self.headers.get("Content-Length", "0"))
            raw_body = self.rfile.read(length).decode("utf-8", errors="replace")
            body = json.loads(raw_body) if raw_body.strip() else {}

            if "/images/generations" in self.path:
                mock_log["image_requests"].append(body)
                resp = {
                    "model": "mock-image-v1-actual",
                    "output_format": "png",
                    "usage": {"input_tokens": 32, "output_tokens": 480, "total_tokens": 512},
                    "data": [{"b64_json": png_b64, "revised_prompt": "high-contrast hero object"}],
                }
                encoded = json.dumps(resp).encode("utf-8")
                self.send_response(200)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(encoded)))
                self.end_headers()
                self.wfile.write(encoded)
                return

            if "/chat/completions" in self.path:
                mock_log["text_requests"].append(body)
                joined = "\n".join(str(m.get("content", "")) for m in body.get("messages", []))
                resp_fmt = body.get("response_format") or {}
                if resp_fmt.get("type") in ("json_object", "json_schema") or ("MotionSpec" in joined and "AUTHORIZED PRODUCTION ASSETS" not in joined and "HTML" not in joined):
                    content = json.dumps({
                        "schemaVersion": "1.0",
                        "title": "Q7 Runtime Test",
                        "intent": {"type": "showcase", "objective": "test"},
                        "canvas": {"width": 960, "height": 540, "fps": 24, "duration": 3},
                        "seed": 42,
                        "artDirection": {"concept": "clean", "palette": ["#0b1220", "#f8fafc"], "typography": "sans", "composition": "balanced", "motionLanguage": "smooth"},
                        "scenes": [{"id": "s01", "start": 0, "end": 3, "purpose": "hero", "visual": "hero asset"}],
                    })
                else:
                    asset_id = ""
                    marker = 'assetId="ast_'
                    idx = joined.find(marker)
                    if idx >= 0:
                        rest = joined[idx + len('assetId="'):]
                        end = rest.find('"')
                        if end > 0:
                            asset_id = rest[:end]

                    asset_url = f"/api/v1/assets/{asset_id}/content" if asset_id else ""
                    content = f"""<!doctype html>
<html>
<head>
<meta charset="utf-8" />
<style>
  html, body {{ margin: 0; padding: 0; width: 100%; height: 100%; background: #0b1220; overflow: hidden; font-family: system-ui, sans-serif; }}
  #stage {{ position: relative; width: 100%; height: 100%; }}
  #hero-img {{ position: absolute; left: 80px; top: 140px; width: 220px; height: 165px; border-radius: 12px; }}
  #headline {{ position: absolute; left: 360px; top: 180px; color: #f8fafc; font-size: 40px; font-weight: 700; }}
</style>
</head>
<body>
  <div id="stage" data-cv-scene="s01">
    <img id="hero-img" data-cv-obj="obj-hero-asset-1" data-cv-asset-id="{asset_id}" src="{asset_url}" alt="hero" />
    <div id="headline" data-cv-obj="obj-title">Q7 Production Asset Motion</div>
  </div>
  <script>
    const tl = gsap.timeline({{ paused: true }});
    tl.fromTo('#hero-img', {{ x: 0, y: 0, scale: 0.85, rotation: -8 }}, {{ x: 420, y: 70, scale: 1.18, rotation: 10, duration: 3, ease: 'none' }}, 0);
    tl.fromTo('#headline', {{ opacity: 0.35, y: 20 }}, {{ opacity: 1, y: -10, duration: 3, ease: 'none' }}, 0);
    CanvloomMotion.registerTimeline(tl, 3);
  </script>
</body>
</html>"""
                chunk = {
                    "id": "chatcmpl-q7-e2e",
                    "model": "mock-text-v1-actual",
                    "choices": [{"delta": {"content": content}, "finish_reason": "stop"}],
                    "usage": {"prompt_tokens": 180, "completion_tokens": 240, "total_tokens": 420},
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
    mock_srv = http.server.ThreadingHTTPServer(("127.0.0.1", mock_port), MockProviderHandler)
    mock_thread = threading.Thread(target=mock_srv.serve_forever, daemon=True)
    mock_thread.start()

    tmp_dir = Path(tempfile.mkdtemp(prefix="canvloom-q7-e2e-"))
    bin_path = tmp_dir / ("canvloom-server.exe" if os.name == "nt" else "canvloom-server")
    srv_proc = None
    try:
        subprocess.run(
            ["go", "build", "-o", str(bin_path), "./cmd/server"],
            cwd=ROOT,
            check=True,
        )

        srv_port = find_free_port()
        env = {k: v for k, v in os.environ.items() if not k.startswith("CANVLOOM_")}
        env.update(
            {
                "CANVLOOM_ENV": "test",
                "CANVLOOM_ADDR": f"127.0.0.1:{srv_port}",
                "CANVLOOM_DATA_DIR": str(tmp_dir / "data"),
                "CANVLOOM_DB_PATH": str(tmp_dir / "data" / "q7_e2e.db"),
                "CANVLOOM_ASSETS_DIR": str(tmp_dir / "data" / "assets"),
                "CANVLOOM_STATIC_DIR": str(ROOT / "frontend" / "dist"),
                "CANVLOOM_MASTER_KEY": "q7-m1-m2-e2e-test-master-key",
            }
        )
        srv_log = open(tmp_dir / "server.log", "w", encoding="utf-8")
        srv_proc = subprocess.Popen(
            [str(bin_path)],
            cwd=tmp_dir,
            env=env,
            stdout=srv_log,
            stderr=subprocess.STDOUT,
            text=True,
        )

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
            srv_log.flush()
            out_log = (tmp_dir / "server.log").read_text(encoding="utf-8", errors="replace")[-1500:]
            raise RuntimeError(f"Canvloom server failed to become healthy (poll={srv_proc.poll()}): {out_log}")

        # 1. Register mock provider with both text and image channels.
        st, prov = http_json(
            f"{base_url}/api/v1/providers",
            method="POST",
            payload={
                "name": "Q7 Mock Provider",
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

        # 2. Call real /api/v1/motion/generate with Q7-B enabled.
        st, gen = http_json(
            f"{base_url}/api/v1/motion/generate",
            method="POST",
            payload={
                "prompt": "生成一个使用真实生产素材并沿路径移动缩放的动效",
                "mode": "standard",
                "durationSec": 3,
                "aspectRatio": "16:9",
                "routeMode": "manual",
                "providerId": prov_id,
                "model": "mock-text-v1",
                "disableQualityLoop": True,
                "enableMultimodalAssets": True,
                "authorizeImageGeneration": True,
                "imageRouteMode": "manual",
                "imageProviderId": prov_id,
                "imageModel": "mock-image-v1",
            },
            timeout=30,
        )
        assert st == 200, f"motion generate failed: {st} {gen}"
        assert len(mock_log["image_requests"]) == 1, f"expected 1 image call, got {len(mock_log['image_requests'])}"
        assert len(mock_log["text_requests"]) >= 1, "expected text model call"
        manifest = gen.get("assetManifest") or []
        assert len(manifest) == 1, f"expected 1 entry in authoritative assetManifest, got {manifest}"
        asset_id = manifest[0]["assetId"]
        assert manifest[0]["authorizedForProduction"] is True
        assert gen["assetManifestAudit"]["passed"] is True
        assert gen["q7Flags"]["activeInRun"]["multimodalAssets"] is True

        # 3. Verify 409 Conflict reference protection on DELETE.
        del_status, del_body = http_json(f"{base_url}/api/v1/assets/{asset_id}", method="DELETE")
        assert del_status == 409, f"expected 409 Conflict for active pinned asset, got {del_status} {del_body}"

        # 4. Run real Chromium sandbox playback, deterministic seek, frame capture, and MP4 export.
        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            page = browser.new_page(viewport={"width": 1280, "height": 800})
            page.goto(base_url, wait_until="domcontentloaded")

            # Materialize via trusted host origin (inlining the 3 scripts + authorized PNG -> data: URI)
            # inside strict sandbox="allow-scripts" (NO allow-same-origin, StrictCSP untouched).
            eval_result = page.evaluate(
                r"""async ({ html, manifest }) => {
                    const origin = window.location.origin;
                    let out = html;
                    // Strictly authorize against server-issued manifest
                    for (const entry of manifest) {
                        if (!entry.authorizedForProduction || entry.usageClass !== 'production_asset') continue;
                        const resp = await fetch(origin + entry.url, { credentials: 'same-origin' });
                        if (!resp.ok) throw new Error('Asset fetch failed: ' + resp.status);
                        const mime = (resp.headers.get('Content-Type') || '').split(';')[0].trim();
                        const buf = await resp.arrayBuffer();
                        const bytes = new Uint8Array(buf);
                        let bin = '';
                        for (let i = 0; i < bytes.length; i += 0x8000) {
                            bin += String.fromCharCode(...bytes.subarray(i, i + 0x8000));
                        }
                        const dataUrl = 'data:' + mime + ';base64,' + btoa(bin);
                        out = out.split(entry.url).join(dataUrl);
                    }
                    const scripts = ['/motion/gsap.min.js', '/motion/canvloom-runtime.js', '/motion/canvloom-primitives.js'];
                    for (const sp of scripts) {
                        const r = await fetch(origin + sp, { credentials: 'same-origin' });
                        const src = await r.text();
                        const tagDouble = '<script src="' + sp + '"></' + 'script>';
                        const tagSingle = "<script src='" + sp + "'></" + 'script>';
                        const inlineTag = '<script>\n' + src + '\n</' + 'script>';
                        if (out.includes(tagDouble)) {
                            out = out.split(tagDouble).join(inlineTag);
                        } else if (out.includes(tagSingle)) {
                            out = out.split(tagSingle).join(inlineTag);
                        } else {
                            out = out.replace('</head>', inlineTag + '\n</head>');
                        }
                    }

                    const iframe = document.createElement('iframe');
                    iframe.setAttribute('sandbox', 'allow-scripts');
                    iframe.style.cssText = 'position:fixed;left:0;top:0;width:960px;height:540px;border:0;';
                    document.body.appendChild(iframe);

                    await new Promise((resolve, reject) => {
                        iframe.onload = () => resolve();
                        iframe.onerror = () => reject(new Error('iframe load error'));
                        iframe.srcdoc = out;
                    });

                    const callIframe = (payload, expectType) => new Promise((resolve, reject) => {
                        const reqId = 'req-' + Math.random().toString(36).slice(2);
                        const timer = setTimeout(() => reject(new Error('timeout waiting ' + expectType)), 8000);
                        const handler = (e) => {
                            if (e.source !== iframe.contentWindow) return;
                            const d = e.data || {};
                            if (d.requestId !== reqId) return;
                            if (d.type === expectType) {
                                clearTimeout(timer);
                                window.removeEventListener('message', handler);
                                resolve(d);
                            } else if (d.type === 'canvloom-frame-error') {
                                clearTimeout(timer);
                                window.removeEventListener('message', handler);
                                reject(new Error(d.error || 'frame error'));
                            }
                        };
                        window.addEventListener('message', handler);
                        iframe.contentWindow.postMessage({ ...payload, requestId: reqId }, '*');
                    });

                    const ready = await callIframe({ type: 'canvloom-ping' }, 'canvloom-ready');
                    const seekA1 = await callIframe({ type: 'canvloom-capture-frame', timeSec: 1.5, width: 960, height: 540, quality: 0.9 }, 'canvloom-frame-data');
                    const seekA2 = await callIframe({ type: 'canvloom-capture-frame', timeSec: 1.5, width: 960, height: 540, quality: 0.9 }, 'canvloom-frame-data');

                    const frames = [];
                    const fps = 12;
                    const dur = 3;
                    const total = fps * dur;
                    for (let i = 0; i < total; i++) {
                        const t = (i / total) * dur;
                        const fr = await callIframe({ type: 'canvloom-capture-frame', timeSec: t, width: 960, height: 540, quality: 0.88 }, 'canvloom-frame-data');
                        frames.push(fr.dataUrl);
                    }
                    iframe.remove();

                    // Negative runtime check: broken image MUST be reported in assetStatus.failed
                    const brokenHtml = out.replace(/data:image\/png;base64,[A-Za-z0-9+/=]+/, 'data:image/png;base64,INVALID_DATA');
                    const badFrame = document.createElement('iframe');
                    badFrame.setAttribute('sandbox', 'allow-scripts');
                    badFrame.style.cssText = 'position:fixed;left:-9999px;top:0;width:320px;height:180px;border:0;';
                    document.body.appendChild(badFrame);
                    await new Promise((resolve) => { badFrame.onload = () => resolve(); badFrame.srcdoc = brokenHtml; });
                    const badReady = await new Promise((resolve, reject) => {
                        const reqId = 'bad-ping';
                        const timer = setTimeout(() => reject(new Error('bad ping timeout')), 8000);
                        const handler = (e) => {
                            if (e.source !== badFrame.contentWindow) return;
                            const d = e.data || {};
                            if (d.requestId === reqId && d.type === 'canvloom-ready') {
                                clearTimeout(timer);
                                window.removeEventListener('message', handler);
                                resolve(d);
                            }
                        };
                        window.addEventListener('message', handler);
                        badFrame.contentWindow.postMessage({ type: 'canvloom-ping', requestId: reqId }, '*');
                    });
                    badFrame.remove();

                    return {
                        ready,
                        deterministicEqual: seekA1.dataUrl === seekA2.dataUrl,
                        frameStart: frames[0],
                        frameMid: frames[Math.floor(frames.length / 2)],
                        frameEnd: frames[frames.length - 1],
                        frames,
                        fps,
                        badAssetFailedCount: (badReady.assetStatus && badReady.assetStatus.failed) ? badReady.assetStatus.failed.length : 0,
                    };
                }""",
                {"html": gen["html"], "manifest": manifest},
            )

            browser.close()

        assert eval_result["ready"]["hasBridge"] is True
        asset_status = eval_result["ready"]["assetStatus"]
        assert asset_status["total"] == 1 and asset_status["loaded"] == 1 and len(asset_status["failed"]) == 0, f"unexpected assetStatus: {asset_status}"
        assert eval_result["deterministicEqual"] is True, "repeated seek at same timestamp was non-deterministic"
        assert eval_result["frameStart"] != eval_result["frameEnd"], "expected visible motion between start and end frames"
        assert eval_result["badAssetFailedCount"] >= 1, "broken image MUST be reported in assetStatus.failed"

        # 5. Export real H.264 MP4 via /api/v1/motion/export-mp4 and verify with FFprobe.
        exp_st, exp_body = http_json(
            f"{base_url}/api/v1/motion/export-mp4",
            method="POST",
            payload={
                "frames": eval_result["frames"],
                "fps": eval_result["fps"],
                "title": "q7_m2_production_slice",
            },
            timeout=60,
        )
        assert exp_st in (200, 201), f"export-mp4 failed: {exp_st} {exp_body}"
        mp4_url = exp_body["url"]
        mp4_bytes = _NO_PROXY_OPENER.open(base_url + mp4_url, timeout=30).read()
        mp4_path = tmp_dir / "q7_m2_slice.mp4"
        mp4_path.write_bytes(mp4_bytes)
        assert len(mp4_bytes) > 5000, f"exported MP4 too small: {len(mp4_bytes)} bytes"

        ffprobe = shutil.which("ffprobe")
        if ffprobe:
            probe = subprocess.run(
                [
                    ffprobe, "-v", "error", "-select_streams", "v:0",
                    "-show_entries", "stream=width,height,r_frame_rate,nb_frames,duration",
                    "-of", "json", str(mp4_path),
                ],
                capture_output=True, text=True, check=True,
            )
            info = json.loads(probe.stdout)["streams"][0]
            assert int(info["width"]) == 960 and int(info["height"]) == 540, f"unexpected MP4 dimensions: {info}"
            dur_val = float(info.get("duration") or 0)
            assert 2.5 <= dur_val <= 3.5, f"unexpected MP4 duration: {info}"
            print(f"FFprobe verified MP4: {info['width']}x{info['height']} fps={info['r_frame_rate']} duration={dur_val:.2f}s bytes={len(mp4_bytes)}")

        print(
            json.dumps(
                {
                    "status": "PASS",
                    "assetId": asset_id,
                    "assetSha256": manifest[0]["sha256"][:16],
                    "imageCalls": len(mock_log["image_requests"]),
                    "assetStatus": asset_status,
                    "deterministicSeek": eval_result["deterministicEqual"],
                    "brokenImageDetected": eval_result["badAssetFailedCount"] >= 1,
                    "deletePinnedStatus": del_status,
                    "mp4Bytes": len(mp4_bytes),
                    "mp4Sha256": hashlib.sha256(mp4_bytes).hexdigest()[:16],
                },
                ensure_ascii=False,
            )
        )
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

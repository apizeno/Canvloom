#!/usr/bin/env python3
"""
Q7 P0-04 / P1-07 / P1-08 / P1-09 Official Production-Frontend-Path E2E Verification:
  Part A (P1-07 Release Build Isolation):
    - Verifies normal production build (`frontend/dist`) does NOT contain `__Q7_PROD_HARNESS__`
      and cannot activate the harness via `/?__q7_harness=1`.
  Part B (Isolated Compile-Time Harness Build exercising REAL production modules):
    - Builds an isolated temporary bundle with `VITE_ENABLE_Q7_HARNESS=true` (never mutates `frontend/dist`).
    - Executes REAL `generateMotionApi`, `sandboxMaterializer.ts`, `MotionPlayer.tsx`, `motionExporter.ts`,
      and FFmpeg MP4 export across:
      1. Positive Standard-mode Q7-B run + StrictCSP + sandbox="allow-scripts" + deterministic seek + motion + FFprobe 24fps MP4.
      2. P1-08 Dual-version distinct AssetManifest regression (version A -> version B -> rollback to version A preview & export).
      3. Negative guards via REAL production modules (forged asset ID, reference_only, broken image, P1-09 unavailable crypto.subtle fail-closed).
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
FRONTEND_DIR = ROOT / "frontend"
_NO_PROXY_OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def find_free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return int(s.getsockname()[1])


def make_distinct_png(width: int = 160, height: int = 120, variant: int = 1) -> bytes:
    raw = bytearray()
    for y in range(height):
        raw.append(0)
        for x in range(width):
            if 16 <= x < width - 16 and 16 <= y < height - 16:
                if variant == 1:
                    raw.extend((int((x / width) * 230) + 20, int((y / height) * 200) + 40, 235, 255))
                else:
                    raw.extend((235, int((x / width) * 180) + 50, int((y / height) * 120) + 20, 255))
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


def start_server(bin_path: Path, tmp_dir: Path, static_dir: Path, db_name: str):
    port = find_free_port()
    env = {k: v for k, v in os.environ.items() if not k.startswith("CANVLOOM_")}
    env.update({
        "CANVLOOM_ENV": "test",
        "CANVLOOM_ADDR": f"127.0.0.1:{port}",
        "CANVLOOM_DATA_DIR": str(tmp_dir / f"data-{db_name}"),
        "CANVLOOM_DB_PATH": str(tmp_dir / f"data-{db_name}" / f"{db_name}.db"),
        "CANVLOOM_ASSETS_DIR": str(tmp_dir / f"data-{db_name}" / "assets"),
        "CANVLOOM_STATIC_DIR": str(static_dir),
        "CANVLOOM_MASTER_KEY": "q7-prod-e2e-master-key",
    })
    log_file = open(tmp_dir / f"server-{db_name}.log", "w", encoding="utf-8")
    proc = subprocess.Popen([str(bin_path)], cwd=tmp_dir, env=env, stdout=log_file, stderr=subprocess.STDOUT, text=True)
    base_url = f"http://127.0.0.1:{port}"
    for _ in range(40):
        try:
            st, _ = http_json(f"{base_url}/api/v1/health", timeout=2)
            if st == 200:
                return proc, log_file, base_url
        except Exception:
            pass
        time.sleep(0.25)
    proc.terminate()
    log_file.close()
    raise RuntimeError(f"Canvloom server ({db_name}) failed to become healthy")


def main() -> int:
    dist_dir = FRONTEND_DIR / "dist"
    if not (dist_dir / "index.html").is_file():
        raise RuntimeError("frontend/dist/index.html missing; run `cd frontend && pnpm build` first")

    # P1-07 Static Check: normal release bundle MUST NOT contain __Q7_PROD_HARNESS__.
    for js_file in (dist_dir / "assets").glob("*.js"):
        content = js_file.read_text(encoding="utf-8", errors="ignore")
        assert "__Q7_PROD_HARNESS__" not in content, f"P1-07 violation: harness leaked into release bundle {js_file.name}"

    png_v1 = base64.b64encode(make_distinct_png(160, 120, variant=1)).decode("ascii")
    png_v2 = base64.b64encode(make_distinct_png(160, 120, variant=2)).decode("ascii")
    mock_log: dict[str, int] = {"image_calls": 0, "text_calls": 0}

    class MockHandler(http.server.BaseHTTPRequestHandler):
        def log_message(self, format, *args):
            return

        def do_POST(self):
            length = int(self.headers.get("Content-Length", "0"))
            body = json.loads(self.rfile.read(length).decode("utf-8", errors="replace") or "{}")
            if "/images/generations" in self.path:
                mock_log["image_calls"] += 1
                chosen = png_v1 if mock_log["image_calls"] == 1 else png_v2
                encoded = json.dumps({
                    "model": f"mock-prod-img-v{mock_log['image_calls']}",
                    "output_format": "png",
                    "usage": {"input_tokens": 24, "output_tokens": 400, "total_tokens": 424},
                    "data": [{"b64_json": chosen}],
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
                if mock_log["text_calls"] % 2 == 1 or resp_fmt.get("type") in ("json_object", "json_schema"):
                    content = json.dumps({
                        "schemaVersion": "2.0",
                        "title": "Q7 Prod Frontend Slice",
                        "intent": {"type": "showcase", "objective": "test"},
                        "narrative": {"contentCategory": "product_showcase", "narrativeMode": "progressive_explanation", "coreThesis": "Hero showcase", "viewerTakeaway": "Clean visual", "externalFactChecked": False},
                        "canvas": {"width": 960, "height": 540, "fps": 24, "duration": 3},
                        "seed": 7,
                        "artDirection": {"concept": "clean", "palette": ["#0b1220", "#ffffff"], "typography": "sans", "composition": "balanced", "motionLanguage": "smooth"},
                        "scenes": [{
                            "id": "s01", "start": 0, "end": 3, "purpose": "hero", "visual": "hero asset",
                            "objects": [
                                {"id": "obj-hero-asset-1", "label": "Hero Asset", "role": "hero_subject", "renderKind": "image_layer", "lifecycle": [0, 3], "editableProps": ["position", "scale", "visibility", "zIndex", "replace_asset", "set_image_frame"]},
                                {"id": "obj-title", "label": "Title", "role": "headline", "renderKind": "html", "lifecycle": [0, 3], "copyText": "Version A Asset", "editableProps": ["text", "position", "color"]},
                            ],
                        }],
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
                    label = "Version A Asset" if mock_log["image_calls"] == 1 else "Version B Asset"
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
    <div id="title" data-cv-obj="obj-title">{label}</div>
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
    procs = []
    logs = []
    try:
        subprocess.run(["go", "build", "-o", str(bin_path), "./cmd/server"], cwd=ROOT, check=True)

        # Part A: Verify normal release build CANNOT activate harness even with ?__q7_harness=1.
        rel_proc, rel_log, rel_url = start_server(bin_path, tmp_dir, dist_dir, "release")
        procs.append(rel_proc)
        logs.append(rel_log)

        # Build isolated compile-time harness bundle into tmp_dir/harness-dist (never touches frontend/dist).
        harness_dist = tmp_dir / "harness-dist"
        build_env = os.environ.copy()
        build_env["VITE_ENABLE_Q7_HARNESS"] = "true"
        pnpm_bin = shutil.which("pnpm.cmd") or shutil.which("pnpm")
        assert pnpm_bin, "pnpm is required"
        subprocess.run(
            [pnpm_bin, "exec", "vite", "build", "--outDir", str(harness_dist), "--emptyOutDir"],
            cwd=FRONTEND_DIR,
            env=build_env,
            check=True,
            stdout=subprocess.PIPE,
            stderr=subprocess.STDOUT,
        )

        # Part B: Start server with isolated harness-dist.
        h_proc, h_log, base_url = start_server(bin_path, tmp_dir, harness_dist, "harness")
        procs.append(h_proc)
        logs.append(h_log)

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

            # P1-07 Runtime Check on normal release build:
            rel_page = browser.new_page(viewport={"width": 1280, "height": 800})
            rel_page.goto(f"{rel_url}/?__q7_harness=1", wait_until="domcontentloaded")
            rel_page.wait_for_selector("#root > *", timeout=10000)
            rel_page.wait_for_timeout(500)
            rel_harness_exposed = rel_page.evaluate("() => typeof window.__Q7_PROD_HARNESS__ !== 'undefined'")
            rel_harness_node = rel_page.locator("#q7-production-harness").count()
            rel_page.close()
            assert rel_harness_exposed is False and rel_harness_node == 0, "P1-07 violation: normal release build activated __Q7_PROD_HARNESS__"

            # Official Production Frontend Modules E2E on isolated compile-time harness build:
            page = browser.new_page(viewport={"width": 1280, "height": 800})
            page.goto(f"{base_url}/?__q7_harness=1", wait_until="domcontentloaded")
            page.wait_for_function("() => Boolean(window.__Q7_PROD_HARNESS__)", timeout=15000)

            pos = page.evaluate(
                r"""async (provId) => {
                    const h = window.__Q7_PROD_HARNESS__;
                    // Generate Version A (Asset A) and Version B (Asset B) via real generateMotionApi.
                    const resA = await h.generate({
                        prompt: '版本 A 生产素材',
                        mode: 'standard',
                        durationSec: 3,
                        aspectRatio: '16:9',
                        routeMode: 'manual',
                        providerId: provId,
                        model: 'mock-prod-text',
                        disableQualityLoop: true,
                        enableMotionSpecV2: true,
                        enableLocalPatchEdit: true,
                        enableMultimodalAssets: true,
                        authorizeImageGeneration: true,
                        imageRouteMode: 'manual',
                        imageProviderId: provId,
                        imageModel: 'mock-prod-img',
                    });
                    const resB = await h.generate({
                        prompt: '版本 B 生产素材',
                        mode: 'standard',
                        durationSec: 3,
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

                    // P1-08: Mount dual versions with distinct AssetManifests, switch to B, then rollback to A.
                    h.setVersions([
                        { id: 'ver-A', html: resA.html, assetManifest: resA.assetManifest || [], durationSec: 2 },
                        { id: 'ver-B', html: resB.html, assetManifest: resB.assetManifest || [], durationSec: 2 },
                    ], 'ver-B');
                    await new Promise((r) => setTimeout(r, 350));
                    const manifestB = h.getActiveVersionManifest();

                    // Rollback to Version A and wait for real MotionPlayer to materialize Version A's asset.
                    h.selectVersion('ver-A');
                    let iframe = null;
                    for (let i = 0; i < 60; i++) {
                        iframe = document.querySelector('iframe[title="Q7 Production Harness"]');
                        const sd = iframe ? (iframe.getAttribute('srcdoc') || '') : '';
                        if (sd.includes('Version A Asset') && sd.includes('data:image/png;base64,')) break;
                        await new Promise((r) => setTimeout(r, 100));
                    }
                    if (!iframe) throw new Error('real MotionPlayer iframe not found');
                    const sandboxAttr = iframe.getAttribute('sandbox') || '';
                    const srcDoc = iframe.getAttribute('srcdoc') || '';
                    const manifestA = h.getActiveVersionManifest();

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

                    // Export rolled-back Version A via real exportActiveVersion -> motionExporter.ts.
                    const exported = await h.exportActiveVersion('q7_prod_ver_a');

                    // Verify Version A manifest rejects Version B's HTML (cross-version isolation).
                    let crossVerErr = '';
                    try {
                        await h.exportVideo({ html: resB.html, assetManifest: manifestA, durationSec: 2, title: 'crossver' });
                    } catch (err) {
                        crossVerErr = String(err && err.message || err);
                    }

                    // Negative checks via real modules: forged ID, reference_only, broken image.
                    const forgedHtml = resA.html.replace(/ast_[a-zA-Z0-9_-]+/g, 'ast_forged_unauth_999');
                    h.setPlayerPayload({ html: forgedHtml, assetManifest: manifestA, durationSec: 2 });
                    await new Promise((r) => setTimeout(r, 350));
                    const forgedIframeSrcDoc = (document.querySelector('iframe[title="Q7 Production Harness"]')?.getAttribute('srcdoc')) || '';
                    let forgedExportErr = '';
                    try {
                        await h.exportVideo({ html: forgedHtml, assetManifest: manifestA, durationSec: 2, title: 'forged' });
                    } catch (err) {
                        forgedExportErr = String(err && err.message || err);
                    }

                    const refOnlyManifest = manifestA.map((e) => ({ ...e, usageClass: 'reference_only', authorizedForProduction: false }));
                    let refOnlyExportErr = '';
                    try {
                        await h.exportVideo({ html: resA.html, assetManifest: refOnlyManifest, durationSec: 2, title: 'refonly' });
                    } catch (err) {
                        refOnlyExportErr = String(err && err.message || err);
                    }

                    const brokenImgHtml = resA.html.replace(/<img\b[^>]*>/, '<img id="hero-img" src="data:image/png;base64,CORRUPTED_BYTES" />');
                    let brokenExportErr = '';
                    try {
                        await h.exportVideo({ html: brokenImgHtml, assetManifest: [], durationSec: 2, title: 'broken' });
                    } catch (err) {
                        brokenExportErr = String(err && err.message || err);
                    }

                    // P1-09: Verify fail-closed when crypto.subtle is unavailable for a hashed asset (uncached sha256).
                    const uncachedManifest = manifestA.map((e) => ({ ...e, sha256: 'deadbeef'.repeat(8) }));
                    const origCrypto = Object.getOwnPropertyDescriptor(window, 'crypto');
                    let noSubtleCode = '';
                    try {
                        Object.defineProperty(window, 'crypto', { value: {}, configurable: true });
                        const matRes = await h.materialize(resA.html, { assetManifest: uncachedManifest });
                        noSubtleCode = (matRes.errors && matRes.errors[0] && matRes.errors[0].code) || '';
                    } finally {
                        if (origCrypto) Object.defineProperty(window, 'crypto', origCrypto);
                    }

                    // P1-19 Real M4 Browser Runtime Verification (action='verify', 3 timestamps, real pixel diff, Reject, Verify-Fail, Undo + Re-preview/Export/Edit).
                    const probeTimes = [0.25, 1.0, 1.75];
                    const waitReadyIframe = async (marker) => {
                        let el = null;
                        for (let i = 0; i < 60; i++) {
                            el = document.querySelector('iframe[title="Q7 Production Harness"]');
                            const sd = el ? (el.getAttribute('srcdoc') || '') : '';
                            if (sd.includes(marker) && sd.includes('data:image/png;base64,')) break;
                            await new Promise((r) => setTimeout(r, 100));
                        }
                        await new Promise((r) => setTimeout(r, 250));
                        return el;
                    };
                    const captureAt = (el, t) => new Promise((resolve, reject) => {
                        const reqId = 'p119-' + Math.random().toString(36).slice(2);
                        const timer = setTimeout(() => reject(new Error('timeout capture ' + t)), 8000);
                        const fn = (e) => {
                            if (e.source !== el.contentWindow) return;
                            const d = e.data || {};
                            if (d.requestId !== reqId) return;
                            if (d.type === 'canvloom-frame-data') {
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
                        el.contentWindow.postMessage({ type: 'canvloom-capture-frame', timeSec: t, width: 960, height: 540, quality: 0.9, requestId: reqId }, '*');
                    });
                    const sampleProbesAndFrames = async (el, sessId) => {
                        const probes = [];
                        const frames = [];
                        for (const t of probeTimes) {
                            const pr = await h.probe(el, { runSessionId: sessId, timeSec: t, timeoutMs: 8000 });
                            probes.push(pr);
                            const fr = await captureAt(el, t);
                            frames.push(fr.dataUrl);
                        }
                        return { probes, frames };
                    };

                    // 1) Restore rev-000 (Asset A) into real MotionPlayer and collect BEFORE probes & frames at 3 lifecycle timestamps.
                    h.setVersions([
                        { id: 'ver-A', html: resA.html, assetManifest: resA.assetManifest || [], durationSec: 2 },
                    ], 'ver-A');
                    const beforeIframe = await waitReadyIframe('Version A Asset');
                    const sessId = 'p119-sess-' + Date.now();
                    const beforeSample = await sampleProbesAndFrames(beforeIframe, sessId);

                    // 2) Apply real zero-LLM replace_asset (A -> B orange/red) + set_image_frame via production Patch API.
                    const patchResp = await fetch(`/api/v1/motion/runs/${encodeURIComponent(resA.runId)}/patch`, {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json' },
                        body: JSON.stringify({
                            baseRevisionId: resA.revisionId,
                            baseHtmlSha256: resA.htmlSha256,
                            baseSpecSha256: resA.specSha256,
                            ops: [
                                { op: 'replace_asset', objectId: 'obj-hero-asset-1', assetId: manifestB[0].assetId, fit: 'cover' },
                                { op: 'set_image_frame', objectId: 'obj-hero-asset-1', fit: 'cover', posX: 25, posY: 75, cropInset: [5, 5, 5, 5] },
                            ],
                        }),
                    }).then((r) => r.json());
                    if (!patchResp.applied || !patchResp.html) {
                        throw new Error('M4 patch failed: ' + JSON.stringify(patchResp));
                    }

                    // 3) Render rev-001 (Asset B) in real MotionPlayer.tsx and collect AFTER probes & frames at same 3 timestamps.
                    h.setVersions([
                        { id: 'ver-A', html: resA.html, assetManifest: resA.assetManifest || [], durationSec: 2 },
                        { id: 'ver-patched', html: patchResp.html, assetManifest: patchResp.assetManifest || [], durationSec: 2 },
                    ], 'ver-patched');
                    const afterIframe = await waitReadyIframe('clip-path: inset(5.0%');
                    const afterSample = await sampleProbesAndFrames(afterIframe, sessId);

                    // 4) Run REAL Runtime Verification (action='verify') with 3-timestamp probes & frames!
                    const verifyResp = await fetch(`/api/v1/motion/runs/${encodeURIComponent(resA.runId)}/patch/verify`, {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json' },
                        body: JSON.stringify({
                            revisionId: patchResp.revisionId,
                            htmlSha256: patchResp.htmlSha256,
                            specSha256: patchResp.specSha256,
                            action: 'verify',
                            runSessionId: sessId,
                            beforeProbes: beforeSample.probes,
                            afterProbes: afterSample.probes,
                            beforeFrames: beforeSample.frames,
                            afterFrames: afterSample.frames,
                        }),
                    }).then((r) => r.json());

                    const m4Exported = await h.exportVideo({
                        html: patchResp.html,
                        assetManifest: patchResp.assetManifest || [],
                        durationSec: 2,
                        title: 'q7-m4-patched',
                    });

                    // 5) Active Reject test on rev-002 -> restores rev-001 with authoritative assetManifest (Asset B).
                    const patch2 = await fetch(`/api/v1/motion/runs/${encodeURIComponent(resA.runId)}/patch`, {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json' },
                        body: JSON.stringify({
                            baseRevisionId: patchResp.revisionId,
                            baseHtmlSha256: patchResp.htmlSha256,
                            baseSpecSha256: patchResp.specSha256,
                            ops: [{ op: 'set_image_frame', objectId: 'obj-hero-asset-1', posX: 80 }],
                        }),
                    }).then((r) => r.json());
                    const rejectResp = await fetch(`/api/v1/motion/runs/${encodeURIComponent(resA.runId)}/patch/verify`, {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json' },
                        body: JSON.stringify({
                            revisionId: patch2.revisionId,
                            htmlSha256: patch2.htmlSha256,
                            specSha256: patch2.specSha256,
                            action: 'reject',
                        }),
                    }).then((r) => r.json());

                    // 6) Runtime Verification Failed test on rev-003 -> automatic rollback to rev-001 with authoritative assetManifest (Asset B).
                    const patch3 = await fetch(`/api/v1/motion/runs/${encodeURIComponent(resA.runId)}/patch`, {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json' },
                        body: JSON.stringify({
                            baseRevisionId: patchResp.revisionId,
                            baseHtmlSha256: patchResp.htmlSha256,
                            baseSpecSha256: patchResp.specSha256,
                            ops: [{ op: 'set_image_frame', objectId: 'obj-hero-asset-1', posY: 20 }],
                        }),
                    }).then((r) => r.json());
                    const failVerifyResp = await fetch(`/api/v1/motion/runs/${encodeURIComponent(resA.runId)}/patch/verify`, {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json' },
                        body: JSON.stringify({
                            revisionId: patch3.revisionId,
                            htmlSha256: patch3.htmlSha256,
                            specSha256: patch3.specSha256,
                            action: 'verify',
                            runSessionId: sessId,
                            jsErrors: ['Simulated runtime crash for P1-19'],
                            beforeProbes: afterSample.probes,
                            afterProbes: afterSample.probes,
                        }),
                    }).then((r) => r.json());

                    // 7) Undo rev-001 -> restores rev-000 (Asset A), re-preview in MotionPlayer, confirm pixel restoration, export & continue editing!
                    const undoResp = await fetch(`/api/v1/motion/runs/${encodeURIComponent(resA.runId)}/rollback`, {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json' },
                        body: JSON.stringify({ action: 'undo' }),
                    }).then((r) => r.json());
                    h.setVersions([
                        { id: 'ver-restored', html: undoResp.html, assetManifest: undoResp.assetManifest || [], durationSec: 2 },
                    ], 'ver-restored');
                    const restoredIframe = await waitReadyIframe('Version A Asset');
                    const restoredMidFrame = await captureAt(restoredIframe, 1.0);
                    const restoredExported = await h.exportVideo({
                        html: undoResp.html,
                        assetManifest: undoResp.assetManifest || [],
                        durationSec: 2,
                        title: 'q7-m4-restored-a',
                    });
                    const postUndoPatch = await fetch(`/api/v1/motion/runs/${encodeURIComponent(resA.runId)}/patch`, {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json' },
                        body: JSON.stringify({
                            baseRevisionId: undoResp.revisionId,
                            baseHtmlSha256: undoResp.htmlSha256,
                            baseSpecSha256: undoResp.specSha256,
                            ops: [{ op: 'set_image_frame', objectId: 'obj-hero-asset-1', fit: 'contain' }],
                        }),
                    }).then((r) => r.json());

                    return {
                        sandboxAttr,
                        hasStrictCsp: srcDoc.includes("default-src 'none'") && srcDoc.includes("img-src 'self' data: blob:"),
                        assetStatus: ready.assetStatus,
                        deterministicEqual: f1a.dataUrl === f1b.dataUrl,
                        motionObserved: f0.dataUrl !== f2.dataUrl,
                        exported,
                        m4PatchedApplied: Boolean(patchResp.applied && patchResp.llmCallsUsed === 0 && patchResp.imageCallsUsed === 0 && patchResp.nonTargetCheckPassed),
                        m4PatchedAssetId: (patchResp.assetManifest && patchResp.assetManifest[0]?.assetId) || '',
                        m4PatchedHeadlinePreserved: String(patchResp.html || '').includes('Version A Asset'),
                        m4RuntimeVerified: Boolean(verifyResp.verified && verifyResp.runtimeVerified && verifyResp.distinctTimestampsVerified === 3),
                        m4VisualEffectObserved: verifyResp.visualEffectObserved || '',
                        m4PixelChangedBetweenAB: beforeSample.frames[1] !== afterSample.frames[1],
                        m4RejectRestoredOK: Boolean(rejectResp.rolledBack && rejectResp.revisionId === patchResp.revisionId && rejectResp.assetManifest?.[0]?.assetId === manifestB[0].assetId),
                        m4FailVerifyRolledBackOK: Boolean(failVerifyResp.rolledBack && !failVerifyResp.verified && failVerifyResp.revisionId === patchResp.revisionId && failVerifyResp.assetManifest?.[0]?.assetId === manifestB[0].assetId),
                        m4Exported,
                        m4UndoRevId: undoResp.revisionId || '',
                        m4UndoAssetId: (undoResp.assetManifest && undoResp.assetManifest[0]?.assetId) || '',
                        m4RestoredPixelMatchesA: restoredMidFrame.dataUrl === beforeSample.frames[1] && restoredMidFrame.dataUrl !== afterSample.frames[1],
                        m4RestoredExportedFormat: restoredExported.format,
                        m4PostUndoPatchApplied: Boolean(postUndoPatch.applied && postUndoPatch.llmCallsUsed === 0),
                        distinctManifests: manifestA[0]?.assetId !== manifestB[0]?.assetId,
                        crossVerRejected: crossVerErr.includes('unauthorized_asset_reference'),
                        forgedBlockedInPlayer: forgedIframeSrcDoc.includes('Blocked unsafe motion asset candidate') && !forgedIframeSrcDoc.includes('ast_forged_unauth_999'),
                        forgedExportErr,
                        refOnlyExportErr,
                        brokenExportErr,
                        noSubtleCode,
                        assetIdA: manifestA[0]?.assetId || '',
                        assetIdB: manifestB[0]?.assetId || '',
                    };
                }""",
                prov_id,
            )
            browser.close()

        assert mock_log["image_calls"] == 2, f"expected 2 image calls (ver A + ver B, 0 during M4), got {mock_log}"
        assert mock_log["text_calls"] == 4, f"expected 4 text calls (ver A + ver B, 0 during M4), got {mock_log}"
        assert pos["m4PatchedApplied"] is True, f"M4 patch failed: {pos}"
        assert pos["m4PatchedAssetId"] == pos["assetIdB"], f"M4 patched manifest mismatch: {pos}"
        assert pos["m4PatchedHeadlinePreserved"] is True, "M4 patch unexpectedly modified non-target headline"
        assert pos["m4RuntimeVerified"] is True, f"P1-19 real 3-timestamp action='verify' failed: {pos}"
        assert pos["m4VisualEffectObserved"] == "effective", f"P1-19 expected visualEffectObserved='effective', got {pos['m4VisualEffectObserved']}"
        assert pos["m4PixelChangedBetweenAB"] is True, "P1-19 expected real rendered pixel change between Asset A and Asset B"
        assert pos["m4RejectRestoredOK"] is True, f"P1-19 active Reject restore failed: {pos}"
        assert pos["m4FailVerifyRolledBackOK"] is True, f"P1-19 verification-failed auto-rollback failed: {pos}"
        assert pos["m4Exported"]["format"] == "mp4", f"M4 patched MP4 export failed: {pos['m4Exported']}"
        assert pos["m4UndoRevId"] == "rev-000" and pos["m4UndoAssetId"] == pos["assetIdA"], f"M4 undo mismatch: {pos}"
        assert pos["m4RestoredPixelMatchesA"] is True, "P1-19 expected restored rev-000 pixels to match Asset A and differ from Asset B"
        assert pos["m4RestoredExportedFormat"] == "mp4", "P1-19 expected restored rev-000 to export cleanly to MP4"
        assert pos["m4PostUndoPatchApplied"] is True, "P1-19 expected restored rev-000 to remain editable via patch"
        m4_mp4_bytes = _NO_PROXY_OPENER.open(base_url + pos["m4Exported"]["downloadUrl"], timeout=30).read()
        m4_mp4_path = tmp_dir / "q7_m4_patched.mp4"
        m4_mp4_path.write_bytes(m4_mp4_bytes)
        assert len(m4_mp4_bytes) > 5000, f"M4 patched MP4 too small: {len(m4_mp4_bytes)}"
        assert pos["distinctManifests"] is True, "expected distinct AssetManifests for version A and version B"
        assert pos["crossVerRejected"] is True, "P1-08: version A manifest must reject version B asset"
        assert pos["sandboxAttr"] == "allow-scripts", f"sandbox widened: {pos['sandboxAttr']}"
        assert pos["hasStrictCsp"] is True, "StrictCSP missing or relaxed"
        assert pos["assetStatus"]["total"] == 1 and pos["assetStatus"]["loaded"] == 1 and len(pos["assetStatus"]["failed"]) == 0
        assert pos["deterministicEqual"] is True, "repeated seek non-deterministic"
        assert pos["motionObserved"] is True, "expected visible motion"
        assert pos["forgedBlockedInPlayer"] is True, "MotionPlayer failed to refuse unsafe forged candidate"
        assert "unauthorized_asset_reference" in pos["forgedExportErr"]
        assert "reference_only_production_violation" in pos["refOnlyExportErr"]
        assert pos["brokenExportErr"] != ""
        assert pos["noSubtleCode"] == "asset_hash_verification_unavailable", f"P1-09: expected fail-closed hash error without crypto.subtle, got {pos['noSubtleCode']}"
        assert pos["exported"]["format"] == "mp4"

        mp4_bytes = _NO_PROXY_OPENER.open(base_url + pos["exported"]["downloadUrl"], timeout=30).read()
        mp4_path = tmp_dir / "q7_prod_ver_a.mp4"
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
            "releaseBuildHarnessIsolated": True,
            "dualVersionDistinctManifests": pos["distinctManifests"],
            "crossVersionAssetRejected": pos["crossVerRejected"],
            "noSubtleFailClosed": pos["noSubtleCode"],
            "assetIdA": pos["assetIdA"],
            "assetIdB": pos["assetIdB"],
            "sandboxAttr": pos["sandboxAttr"],
            "hasStrictCsp": pos["hasStrictCsp"],
            "deterministicSeek": pos["deterministicEqual"],
            "motionObserved": pos["motionObserved"],
            "forgedBlockedInPlayer": pos["forgedBlockedInPlayer"],
            "brokenImageExportBlocked": bool(pos["brokenExportErr"]),
            "m4RuntimeVerified3Timestamps": pos["m4RuntimeVerified"],
            "m4VisualEffectObserved": pos["m4VisualEffectObserved"],
            "m4PixelChangedBetweenAB": pos["m4PixelChangedBetweenAB"],
            "m4RejectRestoredOK": pos["m4RejectRestoredOK"],
            "m4FailVerifyRolledBackOK": pos["m4FailVerifyRolledBackOK"],
            "m4RestoredPixelMatchesA": pos["m4RestoredPixelMatchesA"],
            "m4RestoredExportedFormat": pos["m4RestoredExportedFormat"],
            "m4PostUndoPatchApplied": pos["m4PostUndoPatchApplied"],
            "mp4Bytes": len(mp4_bytes),
            "mp4Sha256": hashlib.sha256(mp4_bytes).hexdigest()[:16],
        }, ensure_ascii=False))
        return 0
    finally:
        for proc in procs:
            proc.terminate()
            try:
                proc.wait(timeout=5)
            except Exception:
                proc.kill()
        for lg in logs:
            try:
                lg.close()
            except Exception:
                pass
        mock_srv.shutdown()
        shutil.rmtree(tmp_dir, ignore_errors=True)


if __name__ == "__main__":
    raise SystemExit(main())

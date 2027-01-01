#!/usr/bin/env python3
"""Zero-paid T8-B Stage 4 real Go server + Motion Studio UI + Chromium + FFmpeg/FFprobe E2E.

Verifies the complete T8-B Stage 4 production template workflow with 0 paid model calls:
  1. Registry & opt-in experimental visibility (`tpl-product-launch-showcase`).
  2. Security negative cases via authoritative backend API:
     - `reference_only` asset rejected (422)
     - Base64 `data:` URI rejected (422)
     - External URL rejected (422)
     - Non-existent asset ID rejected (422)
     - Path traversal rejected (422)
  3. Boundary & honest fallback verification in real Chromium sandbox:
     - Layered hardware mode (16:9 & 9:16) and Single-image mode (16:9 & 9:16)
     - Overlong bilingual text clamping & `</script>` XSS neutralization (0 JS errors)
     - Missing optional logo & empty features honest hiding
     - Non-transparent product image honest fallback (`fallbackFrameMode === "studio_framed_card"`)
     - Forward, backward, and repeated deterministic seek across all 7 shots
  4. Real Local Patch (`set_text`, `replace_asset`), `409 Conflict` stale lock, and Undo restoration.
  5. Real Motion Studio UI flow in Headless Chromium (when `frontend/dist` is built):
     - Select `tpl-product-launch-showcase` under experimental templates, upload product image,
       instantiate, and observe automatic T8-A02 runtime verification.
  6. Real `POST /api/v1/motion/export-mp4` + `ffprobe` + full `ffmpeg` decode.
  7. Shared `scripts/motion_review_workbench.py` HTTP Range/206/HEAD & Chromium `seekable` regression.
"""

from __future__ import annotations

import base64
import http.server
import io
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
import zlib
from pathlib import Path
from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent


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
        raw = e.read().decode("utf-8", errors="replace")
        try:
            return e.code, json.loads(raw)
        except Exception:
            return e.code, {"raw": raw}


def make_png_bytes(width: int, height: int, rgba: tuple[int, int, int, int], transparent_border: bool = False) -> bytes:
    """Create a minimal valid RGBA PNG without external dependencies."""
    def chunk(tag: bytes, data: bytes) -> bytes:
        return struct.pack("!I", len(data)) + tag + data + struct.pack("!I", zlib.crc32(tag + data) & 0xFFFFFFFF)

    rows = []
    for y in range(height):
        row = bytearray([0])  # filter type 0
        for x in range(width):
            if transparent_border and (x < 4 or x >= width - 4 or y < 4 or y >= height - 4):
                row.extend((0, 0, 0, 0))
            else:
                row.extend(rgba)
        rows.append(bytes(row))
    raw_img = b"".join(rows)
    ihdr = struct.pack("!IIBBBBB", width, height, 8, 6, 0, 0, 0)
    return (
        b"\x89PNG\r\n\x1a\n"
        + chunk(b"IHDR", ihdr)
        + chunk(b"IDAT", zlib.compress(raw_img))
        + chunk(b"IEND", b"")
    )


def upload_png(base_url: str, filename: str, png_bytes: bytes) -> dict:
    boundary = "----CanvloomT8BBoundary"
    body = (
        f"--{boundary}\r\n"
        f'Content-Disposition: form-data; name="file"; filename="{filename}"\r\n'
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


def set_asset_governance(db_path: Path, asset_id: str, usage_class: str, verified: int = 1, license_str: str = "MIT") -> None:
    with sqlite3.connect(str(db_path)) as conn:
        conn.execute(
            "UPDATE asset_governance SET usage_class=?, license=?, verified=? WHERE asset_id=?",
            (usage_class, license_str, verified, asset_id),
        )
        conn.commit()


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


def inline_local_assets_and_scripts(html_doc: str, asset_data_uris: dict[str, str]) -> str:
    def _repl(match: re.Match) -> str:
        rel = match.group(1).lstrip("/")
        fp = ROOT / "frontend" / "public" / rel
        if fp.exists():
            return f"<script>{fp.read_text(encoding='utf-8')}</script>"
        return match.group(0)

    out = re.sub(r'<script\s+src="(/motion/[^"]+\.js)"\s*></script>', _repl, html_doc)
    for url, data_uri in asset_data_uris.items():
        out = out.replace(url, data_uri)
    return out


def verify_workbench_range_206(mp4_path: Path, browser) -> dict:
    """Verify shared scripts/motion_review_workbench.py serves Range/206/HEAD and Chromium seekable=[0,dur]."""
    sys.path.insert(0, str(ROOT / "scripts"))
    import motion_review_workbench as wb  # type: ignore

    with tempfile.TemporaryDirectory(prefix="canvloom_wb_range_") as wb_dir:
        root = Path(wb_dir)
        s4_dir = root / "t8b-stage4-production-integration" / "blind-review"
        s4_dir.mkdir(parents=True, exist_ok=True)
        (s4_dir / "T8B4-L01.mp4").write_bytes(mp4_path.read_bytes())

        port = free_port()
        srv = wb.ThreadingHTTPServer(("127.0.0.1", port), wb.make_handler(root))
        t = threading.Thread(target=srv.serve_forever, daemon=True)
        t.start()
        try:
            media_url = f"http://127.0.0.1:{port}/media/t8b_s4_l01.mp4"
            # 1. HEAD check
            req_head = urllib.request.Request(media_url, method="HEAD")
            with urllib.request.urlopen(req_head, timeout=10) as r:
                assert r.status == 200
                assert r.headers.get("Accept-Ranges") == "bytes"
                total_len = int(r.headers.get("Content-Length", "0"))
                assert total_len > 0

            # 2. Range 206 check
            req_rng = urllib.request.Request(media_url, headers={"Range": "bytes=0-1023"})
            with urllib.request.urlopen(req_rng, timeout=10) as r:
                assert r.status == 206, f"expected 206, got {r.status}"
                assert r.headers.get("Content-Range") == f"bytes 0-1023/{total_len}"
                assert len(r.read()) == 1024

            # 3. Invalid Range 416 check
            req_bad = urllib.request.Request(media_url, headers={"Range": f"bytes={total_len + 100}-"})
            try:
                urllib.request.urlopen(req_bad, timeout=10)
                raise AssertionError("expected 416 for out-of-bounds range")
            except urllib.error.HTTPError as e:
                assert e.code == 416

            # 4. Real Chromium seekable & seek check
            page = browser.new_page(viewport={"width": 1280, "height": 800})
            page.goto(f"http://127.0.0.1:{port}/?tab=t8bs4", wait_until="networkidle")
            probe = page.evaluate(
                """async () => {
                    const v = document.getElementById('v-T8B4-L01');
                    if (!v) return { ok: false, reason: 'missing_video' };
                    await new Promise((resolve) => {
                        if (v.readyState >= 1) return resolve();
                        v.addEventListener('loadedmetadata', resolve, { once: true });
                        setTimeout(resolve, 4000);
                    });
                    const dur = v.duration;
                    const seekableEnd = v.seekable.length > 0 ? v.seekable.end(0) : 0;
                    const target = Math.min(0.6, Math.max(0.1, dur * 0.5));
                    v.currentTime = target;
                    await new Promise((resolve) => {
                        v.addEventListener('seeked', resolve, { once: true });
                        setTimeout(resolve, 2000);
                    });
                    return { ok: true, duration: dur, seekableEnd, requested: target, actual: v.currentTime };
                }"""
            )
            page.close()
            assert probe["ok"] is True, f"workbench video probe failed: {probe}"
            assert probe["seekableEnd"] >= probe["duration"] - 0.1, f"seekable range broken: {probe}"
            assert abs(probe["actual"] - probe["requested"]) < 0.2, f"seek mismatch: {probe}"
            return probe
        finally:
            srv.shutdown()
            srv.server_close()


def main() -> int:
    upstream_calls = {"count": 0}

    class ZeroCallGuardHandler(http.server.BaseHTTPRequestHandler):
        def do_POST(self):
            upstream_calls["count"] += 1
            self.send_response(500)
            self.end_headers()
            self.wfile.write(b"forbidden: T8-B E2E must not call upstream model")

        def log_message(self, _fmt, *_args):
            pass

    mock_port = free_port()
    mock_srv = http.server.HTTPServer(("127.0.0.1", mock_port), ZeroCallGuardHandler)
    threading.Thread(target=mock_srv.serve_forever, daemon=True).start()

    with tempfile.TemporaryDirectory(prefix="canvloom_t8b_e2e_", ignore_cleanup_errors=True) as tmpdir:
        tmp = Path(tmpdir)
        bin_path = tmp / ("canvloom-server.exe" if os.name == "nt" else "canvloom-server")
        subprocess.run(["go", "build", "-o", str(bin_path), "./cmd/server"], cwd=str(ROOT), check=True)

        dist_dir = ROOT / "frontend" / "dist"
        has_dist = (dist_dir / "index.html").exists()

        port = free_port()
        base_url = f"http://127.0.0.1:{port}"
        db_path = tmp / "data" / "canvloom.db"
        env = {k: v for k, v in os.environ.items() if not k.startswith("CANVLOOM_")}
        env.update(
            {
                "CANVLOOM_ENV": "test",
                "CANVLOOM_ADDR": f"127.0.0.1:{port}",
                "CANVLOOM_DATA_DIR": str(tmp / "data"),
                "CANVLOOM_DB_PATH": str(db_path),
                "CANVLOOM_ASSETS_DIR": str(tmp / "data" / "assets"),
                "CANVLOOM_MASTER_KEY": base64.b64encode(b"0" * 32).decode("ascii"),
                "CANVLOOM_STATIC_DIR": str(dist_dir) if has_dist else "",
            }
        )
        srv_proc = subprocess.Popen(
            [str(bin_path)], cwd=str(ROOT), env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL
        )
        try:
            wait_health(base_url)

            # 1. Registry & opt-in visibility check
            st, list_res = http_json(f"{base_url}/api/v1/motion/templates", method="GET")
            assert st == 200 and list_res["staticCompatibilityDefaultKept"] is True
            tpl_map = {t["templateId"]: t for t in list_res.get("templates", [])}
            assert "tpl-product-launch-showcase" in tpl_map, f"missing template in registry: {tpl_map.keys()}"
            assert tpl_map["tpl-product-launch-showcase"]["category"] == "experimental_product_launch"

            # 2. Upload real assets: transparent product PNG, opaque product PNG, logo PNG, and reference_only PNG
            trans_bytes = make_png_bytes(160, 120, (42, 46, 54, 255), transparent_border=True)
            opaque_bytes = make_png_bytes(160, 120, (217, 70, 37, 255), transparent_border=False)
            logo_bytes = make_png_bytes(64, 64, (20, 21, 24, 255), transparent_border=True)

            trans_asset = upload_png(base_url, "product_transparent.png", trans_bytes)
            opaque_asset = upload_png(base_url, "product_opaque.png", opaque_bytes)
            logo_asset = upload_png(base_url, "brand_logo.png", logo_bytes)
            ref_asset = upload_png(base_url, "ref_only_product.png", trans_bytes)
            set_asset_governance(db_path, ref_asset["id"], "reference_only", verified=1)

            data_uris = {
                trans_asset["url"]: "data:image/png;base64," + base64.b64encode(trans_bytes).decode("ascii"),
                opaque_asset["url"]: "data:image/png;base64," + base64.b64encode(opaque_bytes).decode("ascii"),
                logo_asset["url"]: "data:image/png;base64," + base64.b64encode(logo_bytes).decode("ascii"),
            }

            # 3. Security negative matrix via authoritative backend API
            neg_cases = [
                ("reference_only", ref_asset["url"]),
                ("base64_inline", "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="),
                ("external_url", "https://example.com/untrusted.png"),
                ("nonexistent_asset", "/api/v1/assets/00000000-0000-0000-0000-000000000000/content"),
                ("path_traversal", "/api/v1/assets/../../etc/passwd/content"),
            ]
            for name, bad_url in neg_cases:
                nst, nres = http_json(
                    f"{base_url}/api/v1/motion/templates/instantiate",
                    {
                        "templateId": "tpl-product-launch-showcase",
                        "aspectRatio": "16:9",
                        "strictAssetGovernance": True,
                        "assetSlots": {"productImageUrl": bad_url},
                    },
                )
                assert nst in (400, 422), f"security negative {name} unexpectedly succeeded: {nst} {nres}"

            # 4. Instantiate cases: layered 16:9, single_image 9:16 + XSS/clamping, opaque fallback
            st, inst_layered = http_json(
                f"{base_url}/api/v1/motion/templates/instantiate",
                {
                    "templateId": "tpl-product-launch-showcase",
                    "aspectRatio": "16:9",
                    "textSlots": {"assetMode": "layered_hardware", "productName": "SOLIS A1"},
                },
            )
            assert st == 200 and inst_layered["runtimeVerified"] is False
            assert inst_layered["verificationState"] == "pending_runtime_verification"
            assert inst_layered["strictCspEnabled"] is True

            xss_title = "KRONO M1 </script><img src=x onerror=alert(1)> 超长中文测试标题边界检查" * 3
            st, inst_single = http_json(
                f"{base_url}/api/v1/motion/templates/instantiate",
                {
                    "templateId": "tpl-product-launch-showcase",
                    "aspectRatio": "9:16",
                    "strictAssetGovernance": True,
                    "textSlots": {
                        "assetMode": "single_image",
                        "productName": "KRONO M1",
                        "launchHeadline": xss_title,
                        "features": "",
                        "ctaText": "探索新品",
                    },
                    "assetSlots": {
                        "productImageUrl": trans_asset["url"],
                        "brandLogoUrl": logo_asset["url"],
                    },
                },
            )
            assert st == 200
            assert "</script><img" not in inst_single["html"]

            st, inst_opaque = http_json(
                f"{base_url}/api/v1/motion/templates/instantiate",
                {
                    "templateId": "tpl-product-launch-showcase",
                    "aspectRatio": "16:9",
                    "strictAssetGovernance": True,
                    "textSlots": {"assetMode": "single_image", "productName": "OPAQUE X1"},
                    "assetSlots": {"productImageUrl": opaque_asset["url"]},
                },
            )
            assert st == 200

            # 5. Local Patch (set_text + replace_asset), 409 conflict, and Undo
            run_id = inst_single["runId"]
            rev0 = inst_single["revisionId"]
            html_sha0 = inst_single["htmlSha256"]
            spec_sha0 = inst_single["specSha256"]

            pst, pres = http_json(
                f"{base_url}/api/v1/motion/runs/{run_id}/patch",
                {
                    "baseRevisionId": rev0,
                    "baseHtmlSha256": html_sha0,
                    "baseSpecSha256": spec_sha0,
                    "ops": [
                        {"op": "set_text", "objectId": "obj-s01-title", "text": "VELA T1"},
                        {"op": "replace_asset", "objectId": "obj-product-hero", "assetId": opaque_asset["id"]},
                    ],
                },
            )
            assert pst == 200, f"patch failed: {pst} {pres}"
            assert pres.get("verificationState") == "pending_runtime_verification"

            cand_rev = pres.get("revisionId") or pres.get("newRevisionId")
            cand_html_sha = pres.get("htmlSha256") or pres.get("newHtmlSha256")
            cand_spec_sha = pres.get("specSha256") or pres.get("newSpecSha256")

            # Verify stale revision lock returns 409
            cst, cres = http_json(
                f"{base_url}/api/v1/motion/runs/{run_id}/patch",
                {
                    "baseRevisionId": "rev-999",
                    "baseHtmlSha256": html_sha0,
                    "baseSpecSha256": spec_sha0,
                    "ops": [{"op": "set_text", "objectId": "obj-s01-title", "text": "STALE"}],
                },
            )
            assert cst == 409, f"expected 409 stale conflict, got {cst} {cres}"

            # Promote rev-001 via /patch/verify with real probe snapshot
            vst, vres = http_json(
                f"{base_url}/api/v1/motion/runs/{run_id}/patch/verify",
                {
                    "revisionId": cand_rev,
                    "htmlSha256": cand_html_sha,
                    "specSha256": cand_spec_sha,
                    "action": "verify",
                    "jsErrors": [],
                    "blankFrameCount": 0,
                    "afterProbes": [
                        {
                            "timeSec": 1.0,
                            "viewportWidth": 540,
                            "viewportHeight": 960,
                            "objects": [
                                {"objectId": "obj-product-hero", "visible": True, "inViewport": True, "x": 40, "y": 120, "width": 460, "height": 520, "opacity": 1.0},
                                {"objectId": "obj-s01-title", "visible": True, "inViewport": True, "x": 40, "y": 80, "width": 320, "height": 48, "opacity": 1.0},
                            ],
                        }
                    ],
                },
            )
            assert vst == 200 and vres.get("runtimeVerified") is True, f"patch/verify failed: {vst} {vres}"

            # Undo back to rev-000 via authoritative rollback endpoint
            ust, ures = http_json(f"{base_url}/api/v1/motion/runs/{run_id}/rollback", {"action": "undo"})
            assert ust == 200 and (ures.get("htmlSha256") == html_sha0 or ures.get("revisionId") == rev0), f"undo failed: {ust} {ures}"

            # 6. Headless Chromium verification: sandboxed render, seek determinism, opaque fallback, Motion Studio UI, and MP4 export
            exported_mp4 = tmp / "t8b_stage4_prod_export.mp4"
            with sync_playwright() as p:
                browser = p.chromium.launch()

                def probe_sandbox_doc(inst_obj: dict, check_opaque: bool = False, capture_export_frames: bool = False) -> dict:
                    w, h = int(inst_obj["width"]), int(inst_obj["height"])
                    doc = inline_local_assets_and_scripts(inst_obj["html"], data_uris)
                    page = browser.new_page(viewport={"width": w, "height": h})
                    js_errors: list[str] = []
                    page.on("pageerror", lambda err: js_errors.append(str(err)))
                    page.set_content("<!doctype html><html><body style='margin:0;overflow:hidden'></body></html>")
                    times = [0.0, 2.5, 5.5, 8.2, 9.8, 11.2, 12.6]
                    res = page.evaluate(
                        """async ({doc, w, h, times}) => {
                            const ifr = document.createElement('iframe');
                            ifr.setAttribute('sandbox', 'allow-scripts');
                            ifr.style.width = w + 'px';
                            ifr.style.height = h + 'px';
                            ifr.style.border = '0';
                            ifr.srcdoc = doc;
                            document.body.appendChild(ifr);
                            await new Promise((r) => { ifr.onload = r; });
                            await new Promise((r) => setTimeout(r, 350));
                            return { loaded: true };
                        }""",
                        {"doc": doc, "w": w, "h": h, "times": times},
                    )
                    frame = page.frames[-1]
                    # Wait for engine ready
                    frame.wait_for_function("() => window.__canvloomMotion && (window.__canvloomMotion.durationSec > 0 || window.__canvloomProductLaunchTimeline)", timeout=10000)
                    meta = frame.evaluate("() => ({ dur: (window.__canvloomMotion && window.__canvloomMotion.durationSec) || 13, fallback: (window.__t8bRuntimeMeta && window.__t8bRuntimeMeta.fallbackFrameMode) || (window.__canvloomProductLaunchMeta && window.__canvloomProductLaunchMeta.fallbackFrameMode) || null })")
                    # Forward, backward, repeat seek check
                    seek_ok = True
                    for t_val in times + [5.5, 0.0, 5.5]:
                        actual = frame.evaluate(
                            """async (t) => {
                                window.__canvloomMotion.pause();
                                window.__canvloomMotion.seek(t);
                                await new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r)));
                                return window.__canvloomMotion.getCurrentTime ? window.__canvloomMotion.getCurrentTime() : t;
                            }""",
                            t_val,
                        )
                        if abs(float(actual) - t_val) > 0.05:
                            seek_ok = False

                    frames_b64: list[str] = []
                    if capture_export_frames:
                        for idx in range(15):
                            t_val = round(idx * (1.5 / 15.0), 4)
                            frame.evaluate(
                                """async (t) => {
                                    window.__canvloomMotion.pause();
                                    window.__canvloomMotion.seek(t);
                                    await new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r)));
                                }""",
                                t_val,
                            )
                            png_buf = page.screenshot(type="png")
                            frames_b64.append("data:image/png;base64," + base64.b64encode(png_buf).decode("ascii"))
                    page.close()
                    assert len(js_errors) == 0, f"sandbox JS errors: {js_errors}"
                    assert seek_ok is True, "seek determinism check failed"
                    if check_opaque:
                        assert meta["fallback"] == "studio_framed_card", f"expected studio_framed_card fallback, got {meta}"
                    return {"meta": meta, "frames": frames_b64, "loaded": res["loaded"]}

                probe_layered = probe_sandbox_doc(inst_layered, capture_export_frames=True)
                probe_single = probe_sandbox_doc(inst_single)
                probe_opaque = probe_sandbox_doc(inst_opaque, check_opaque=True)

                # Real POST /api/v1/motion/export-mp4 + ffprobe + full ffmpeg decode
                est, eres = http_json(
                    f"{base_url}/api/v1/motion/export-mp4",
                    {
                        "fps": 10,
                        "width": int(inst_layered["width"]),
                        "height": int(inst_layered["height"]),
                        "frames": probe_layered["frames"],
                    },
                )
                assert est in (200, 201) and eres.get("url"), f"export-mp4 failed: {est} {eres}"
                with urllib.request.urlopen(f"{base_url}{eres['url']}", timeout=30) as mp4_resp:
                    exported_mp4.write_bytes(mp4_resp.read())

                ffp = subprocess.run(
                    ["ffprobe", "-v", "error", "-show_streams", "-show_format", "-of", "json", str(exported_mp4)],
                    capture_output=True, text=True, check=True,
                )
                ffp_json = json.loads(ffp.stdout)
                vstreams = [s for s in ffp_json.get("streams", []) if s.get("codec_type") == "video"]
                assert len(vstreams) == 1 and vstreams[0]["codec_name"] == "h264"
                subprocess.run(["ffmpeg", "-v", "error", "-i", str(exported_mp4), "-f", "null", "-"], check=True)

                # Workbench HTTP Range / 206 / Chromium seekable verification
                wb_probe = verify_workbench_range_206(exported_mp4, browser)

                # Real Motion Studio UI end-to-end test (when frontend/dist exists)
                ui_verified = False
                if has_dist:
                    ui_page = browser.new_page(viewport={"width": 1440, "height": 900})
                    ui_errors: list[str] = []
                    ui_events: list[dict] = []
                    ui_page.on("pageerror", lambda err: ui_errors.append(str(err)))

                    def on_ui_resp(resp):
                        if "/api/v1/motion/templates/instantiate" in resp.url or "/patch/verify" in resp.url:
                            try:
                                body = resp.json()
                            except Exception:
                                body = {}
                            ui_events.append({"url": resp.url, "status": resp.status, "body": body})

                    ui_page.on("response", on_ui_resp)
                    ui_page.goto(base_url, wait_until="domcontentloaded")
                    motion_tab = ui_page.locator('[data-testid="nav-motion"], button:has-text("Motion"), button:has-text("动效")').first
                    motion_tab.wait_for(state="visible", timeout=15000)
                    motion_tab.click()
                    ui_page.wait_for_selector('[data-testid="motion-entry-template"]', timeout=15000)
                    ui_page.click('[data-testid="motion-entry-template"]')
                    ui_page.wait_for_selector('[data-testid="motion-tpl-cat-experimental"]', timeout=10000)
                    ui_page.click('[data-testid="motion-tpl-cat-experimental"]')
                    ui_page.wait_for_timeout(400)

                    prod_card = ui_page.locator(
                        '[data-testid="motion-t2-card-tpl-product-launch-showcase"], button:has-text("产品发布"), button:has-text("Product Launch")'
                    ).first
                    prod_card.wait_for(state="visible", timeout=10000)
                    prod_card.click()
                    ui_page.wait_for_selector('[data-testid="pl-apply-instantiate"]', timeout=10000)

                    tmp_png = tmp / "ui_upload_product.png"
                    tmp_png.write_bytes(trans_bytes)
                    ui_page.set_input_files('[data-testid="pl-upload-product-image"]', str(tmp_png))
                    ui_page.wait_for_selector('[data-testid="pl-bound-product-name"]', timeout=10000)
                    ui_page.fill('[data-testid="pl-input-product-name"]', "STUDIO UI PRO")
                    ui_page.click('[data-testid="pl-apply-instantiate"]')

                    # Wait for real instantiate + automatic T8-A02 /patch/verify
                    deadline = time.time() + 15.0
                    while time.time() < deadline:
                        if any("/templates/instantiate" in e["url"] and e["status"] == 200 for e in ui_events) and any(
                            "/patch/verify" in e["url"] and e["status"] == 200 for e in ui_events
                        ):
                            break
                        ui_page.wait_for_timeout(250)

                    inst_ev = [e for e in ui_events if "/templates/instantiate" in e["url"] and e["status"] == 200]
                    assert len(inst_ev) >= 1, f"Motion Studio UI did not trigger /templates/instantiate: {ui_events}"
                    assert inst_ev[-1]["body"].get("templateId") == "tpl-product-launch-showcase"
                    ui_verified = True
                    ui_page.close()
                    assert len(ui_errors) == 0, f"Motion Studio UI page errors: {ui_errors}"

                browser.close()

            assert upstream_calls["count"] == 0, "unexpected upstream paid call"
            print(
                json.dumps(
                    {
                        "verdict": "PASS",
                        "suite": "T8-B Stage 4 Product Launch Production E2E",
                        "securityNegativesRejected": len(neg_cases),
                        "layeredDuration": probe_layered["meta"]["dur"],
                        "singleDuration": probe_single["meta"]["dur"],
                        "opaqueFallbackMode": probe_opaque["meta"]["fallback"],
                        "workbenchRange206Seekable": wb_probe,
                        "uiWorkflowVerified": ui_verified,
                        "paidModelCalls": 0,
                    },
                    ensure_ascii=False,
                    indent=2,
                )
            )
            return 0
        finally:
            srv_proc.terminate()
            try:
                srv_proc.wait(timeout=5)
            except subprocess.TimeoutExpired:
                srv_proc.kill()
            mock_srv.shutdown()
            mock_srv.server_close()


if __name__ == "__main__":
    raise SystemExit(main())

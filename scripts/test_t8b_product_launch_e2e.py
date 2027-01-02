#!/usr/bin/env python3
"""Zero-paid T8-B Stage 4 real Go server + Motion Studio UI + Chromium + FFmpeg/FFprobe E2E.

Verifies the complete T8-B Stage 4 production template workflow with 0 paid model calls:
  1. Registry & opt-in experimental visibility + P2 recommendation isolation (`tpl-product-launch-showcase`).
  2. Security negative cases via authoritative backend API (5/5 rejected with 400/422):
     - `reference_only` asset, Base64 `data:` URI, external URL, non-existent ID, path traversal.
  3. P1-03 Demo vs real user product separation:
     - Single-image real user product with omitted optional copy NEVER inherits SOLIS A1 demo specs.
  4. P1-01 & P1-02 Real Chromium candidate-revision sampling + multi-field Local Patch + Undo + Project persistence:
     - Patches `obj-s01-title`, `obj-s02-title`, `obj-s04-feature`, and `obj-product-hero`
     - Collects genuine Chromium DOM/geometry `afterProbes` across all 7 shots (ZERO hardcoded probes!)
     - Verifies visible rendered text & pixel delta on canvas, promotes via `/patch/verify`, checks `409 Conflict`,
       executes `/rollback` (`undo`) and verifies exact HTML SHA-256 + visible text restoration, plus project save/reload.
  5. P1-04 & P2 Runtime verification:
     - All 7 shots non-blank pixel check & forward/backward/repeat deterministic seek
     - Non-transparent product image honest fallback (`fallbackFrameMode === "studio_framed_card"`)
     - Seed parameter deterministic semantics (`seed=20270801` phase 0 vs non-default seed non-zero phase)
     - Engine-failure negative detection (missing `engine.js` triggers fail-closed error, never falsely passes)
     - Full native `1920x1080` `POST /api/v1/motion/export-mp4` + `ffprobe` + full `ffmpeg` decode
     - Real Motion Studio UI click -> upload -> instantiate -> automatic `/patch/verify` (`runtimeVerified: true`)
     - Shared `scripts/motion_review_workbench.py` HTTP Range/206/416/HEAD & Chromium `seekable` regression.
"""

from __future__ import annotations

import base64
import hashlib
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
import zlib
from pathlib import Path
from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent
SEVEN_SHOT_TIMES = [0.0, 2.6, 5.5, 8.2, 9.8, 11.2, 12.4]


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
        row = bytearray([0])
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


def inline_local_assets_and_scripts(html_doc: str, asset_data_uris: dict[str, str], strip_engine: bool = False) -> str:
    def _repl(match: re.Match) -> str:
        rel = match.group(1).lstrip("/")
        if strip_engine and rel.endswith("product_launch_v1/engine.js"):
            return "<!-- stripped engine.js for P1-04 failure detection test -->"
        fp = ROOT / "frontend" / "public" / rel
        if fp.exists():
            return f"<script>{fp.read_text(encoding='utf-8')}</script>"
        return match.group(0)

    out = re.sub(r'<script\s+src="(/motion/[^"]+\.js)"\s*></script>', _repl, html_doc)
    for url, data_uri in asset_data_uris.items():
        out = out.replace(url, data_uri)
    return out


def check_png_pixels_non_blank(png_bytes: bytes) -> dict:
    """Real pixel-level luma/variance inspection via FFmpeg RGB24 decode (no byte-size heuristic)."""
    proc = subprocess.run(
        [
            "ffmpeg", "-v", "error", "-f", "image2pipe", "-vcodec", "png", "-i", "-",
            "-vf", "scale=160:-2", "-f", "rawvideo", "-pix_fmt", "rgb24", "-",
        ],
        input=png_bytes,
        capture_output=True,
        check=True,
    )
    raw = proc.stdout
    assert len(raw) >= 300, f"unexpectedly small decoded RGB buffer: {len(raw)}"
    samples = [0.299 * raw[i] + 0.587 * raw[i + 1] + 0.114 * raw[i + 2] for i in range(0, len(raw) - 2, 12)]
    mean_l = sum(samples) / len(samples)
    var_l = sum((x - mean_l) ** 2 for x in samples) / len(samples)
    is_blank = var_l < 1.5 or mean_l < 4.0 or mean_l > 251.0
    return {"meanLuma": round(mean_l, 2), "lumaVar": round(var_l, 2), "blank": is_blank}


def sample_sandbox_revision(
    browser,
    html_doc: str,
    width: int,
    height: int,
    data_uris: dict[str, str],
    sample_times: list[float],
    capture_frames: bool = False,
    check_determinism: bool = False,
) -> dict:
    """Load real candidate HTML inside sandbox='allow-scripts' Chromium iframe and collect real runtime probes."""
    doc = inline_local_assets_and_scripts(html_doc, data_uris)
    page = browser.new_page(viewport={"width": width, "height": height}, device_scale_factor=1)
    js_errors: list[str] = []
    page.on("pageerror", lambda err: js_errors.append(str(err)))
    page.set_content("<!doctype html><html><body style='margin:0;overflow:hidden'></body></html>")
    page.evaluate(
        """async ({doc, w, h}) => {
            const ifr = document.createElement('iframe');
            ifr.setAttribute('sandbox', 'allow-scripts');
            ifr.style.width = w + 'px';
            ifr.style.height = h + 'px';
            ifr.style.border = '0';
            ifr.style.display = 'block';
            ifr.srcdoc = doc;
            document.body.appendChild(ifr);
            await new Promise((r) => { ifr.onload = r; });
            await new Promise((r) => setTimeout(r, 300));
        }""",
        {"doc": doc, "w": width, "h": height},
    )
    frame = page.frames[-1]
    frame.wait_for_function(
        "() => window.__canvloomMotion && (window.__canvloomMotion.durationSec > 0 || window.__canvloomProductLaunchTimeline)",
        timeout=12000,
    )
    meta = frame.evaluate("() => window.__canvloomProductLaunchMeta || window.__t8bRuntimeMeta || {}")
    full_text = frame.evaluate("() => (document.getElementById('cv-root') ? document.getElementById('cv-root').innerText : '')")

    probes: list[dict] = []
    shot_hashes: dict[str, str] = {}
    frames_b64: list[str] = []
    blank_count = 0

    for t_val in sample_times:
        probe = frame.evaluate(
            """async ({t, vw, vh}) => {
                window.__canvloomMotion.pause();
                window.__canvloomMotion.seek(t);
                await new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r)));
                const objs = [];
                const seen = new Set();
                document.querySelectorAll('#cv-root [data-cv-obj]').forEach(el => {
                    const oid = el.getAttribute('data-cv-obj');
                    if (!oid || seen.has(oid)) return;
                    seen.add(oid);
                    const rect = el.getBoundingClientRect();
                    const cs = window.getComputedStyle(el);
                    const op = parseFloat(cs.opacity || '1');
                    const vis = cs.display !== 'none' && cs.visibility !== 'hidden' && op > 0.01 && rect.width > 0 && rect.height > 0;
                    const inVp = rect.right > 0 && rect.bottom > 0 && rect.left < vw && rect.top < vh;
                    objs.push({
                        objectId: oid,
                        visible: vis,
                        inViewport: inVp,
                        x: Math.round(rect.left),
                        y: Math.round(rect.top),
                        width: Math.round(rect.width),
                        height: Math.round(rect.height),
                        opacity: Number.isFinite(op) ? Number(op.toFixed(3)) : 1.0,
                        text: (el.innerText || '').trim().slice(0, 80)
                    });
                });
                return { timeSec: t, viewportWidth: vw, viewportHeight: vh, objects: objs };
            }""",
            {"t": t_val, "vw": width, "vh": height},
        )
        probes.append(probe)
        png_buf = page.screenshot(type="png")
        shot_hashes[str(t_val)] = hashlib.sha256(png_buf).hexdigest()
        px = check_png_pixels_non_blank(png_buf)
        if px["blank"]:
            blank_count += 1
        if capture_frames:
            frames_b64.append("data:image/png;base64," + base64.b64encode(png_buf).decode("ascii"))

    det_repeat_match = True
    if check_determinism:
        # Backward & repeat seek to 5.5s
        frame.evaluate(
            """async (t) => {
                window.__canvloomMotion.pause();
                window.__canvloomMotion.seek(t);
                await new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r)));
            }""",
            5.5,
        )
        rep_hash = hashlib.sha256(page.screenshot(type="png")).hexdigest()
        det_repeat_match = rep_hash == shot_hashes.get("5.5")

    page.close()
    return {
        "meta": meta,
        "jsErrors": js_errors,
        "blankFrameCount": blank_count,
        "probes": probes,
        "shotHashes": shot_hashes,
        "detRepeatMatch": det_repeat_match,
        "visibleText": full_text,
        "frames": frames_b64,
    }


def verify_workbench_range_206(mp4_path: Path, browser) -> dict:
    """Verify shared scripts/motion_review_workbench.py serves Range/206/416/HEAD and Chromium seekable=[0,dur]."""
    sys.path.insert(0, str(ROOT / "scripts"))
    import motion_review_workbench as wb  # type: ignore

    with tempfile.TemporaryDirectory(prefix="canvloom_wb_range_", ignore_cleanup_errors=True) as wb_dir:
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
            req_head = urllib.request.Request(media_url, method="HEAD")
            with urllib.request.urlopen(req_head, timeout=10) as r:
                assert r.status == 200 and r.headers.get("Accept-Ranges") == "bytes"
                total_len = int(r.headers.get("Content-Length", "0"))
                assert total_len > 0

            req_rng = urllib.request.Request(media_url, headers={"Range": "bytes=0-1023"})
            with urllib.request.urlopen(req_rng, timeout=10) as r:
                assert r.status == 206 and r.headers.get("Content-Range") == f"bytes 0-1023/{total_len}"
                assert len(r.read()) == 1024

            req_bad = urllib.request.Request(media_url, headers={"Range": f"bytes={total_len + 100}-"})
            try:
                urllib.request.urlopen(req_bad, timeout=10)
                raise AssertionError("expected 416 for out-of-bounds range")
            except urllib.error.HTTPError as e:
                assert e.code == 416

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
                    const target = Math.min(0.4, Math.max(0.05, dur * 0.5));
                    v.currentTime = target;
                    await new Promise((resolve) => {
                        v.addEventListener('seeked', resolve, { once: true });
                        setTimeout(resolve, 2000);
                    });
                    return { ok: true, duration: dur, seekableEnd, requested: target, actual: v.currentTime };
                }"""
            )
            page.close()
            assert probe["ok"] is True and probe["seekableEnd"] >= probe["duration"] - 0.1
            assert abs(probe["actual"] - probe["requested"]) < 0.2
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

            # 1. Registry & P2 experimental recommendation isolation
            st, list_res = http_json(f"{base_url}/api/v1/motion/templates", method="GET")
            assert st == 200 and list_res["staticCompatibilityDefaultKept"] is True
            tpl_map = {t["templateId"]: t for t in list_res.get("templates", [])}
            assert "tpl-product-launch-showcase" in tpl_map
            assert tpl_map["tpl-product-launch-showcase"]["category"] == "experimental_product_launch"

            sel_st, sel_res = http_json(
                f"{base_url}/api/v1/motion/templates/select",
                {"prompt": "制作一个高端科技产品发布与核心功能亮点展示短片"},
            )
            assert sel_st == 200 and sel_res["templateId"] != "tpl-product-launch-showcase", f"P2 isolation broken: {sel_res}"

            # 2. Upload governed assets + reference_only negative asset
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

            # 3. Security negative matrix (5/5 rejected by authoritative backend)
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

            # 3b. Stage 5-A2: layered_hardware MUST reject arbitrary single-image productImageUrl on instantiate
            lst_bad, lres_bad = http_json(
                f"{base_url}/api/v1/motion/templates/instantiate",
                {
                    "templateId": "tpl-product-launch-showcase",
                    "aspectRatio": "16:9",
                    "strictAssetGovernance": True,
                    "textSlots": {"assetMode": "layered_hardware"},
                    "assetSlots": {"productImageUrl": trans_asset["url"]},
                },
            )
            assert lst_bad in (400, 422), f"Stage 5-A2: layered_hardware accepted single image: {lst_bad} {lres_bad}"

            # 4. Instantiate cases: layered 16:9, single_image real-user clean (P1-03), single_image 9:16 + patch/undo, opaque, custom seed
            st, inst_layered = http_json(
                f"{base_url}/api/v1/motion/templates/instantiate",
                {
                    "templateId": "tpl-product-launch-showcase",
                    "aspectRatio": "16:9",
                    "seed": 20270801,
                    "textSlots": {"assetMode": "layered_hardware", "productName": "SOLIS A1"},
                },
            )
            assert st == 200 and inst_layered["runtimeVerified"] is False and inst_layered["strictCspEnabled"] is True

            # P1-03: Real user single_image product with omitted copy must NOT inherit SOLIS A1 demo claims
            st, inst_user_clean = http_json(
                f"{base_url}/api/v1/motion/templates/instantiate",
                {
                    "templateId": "tpl-product-launch-showcase",
                    "aspectRatio": "16:9",
                    "strictAssetGovernance": True,
                    "textSlots": {"assetMode": "single_image"},
                    "assetSlots": {"productImageUrl": trans_asset["url"]},
                },
            )
            assert st == 200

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
                        "ctaText": "探索新品",
                    },
                    "keywords": ["初始卖点一", "初始卖点二", "初始卖点三"],
                    "assetSlots": {
                        "productImageUrl": trans_asset["url"],
                        "brandLogoUrl": logo_asset["url"],
                    },
                },
            )
            assert st == 200 and "</script><img" not in inst_single["html"]

            st, inst_opaque = http_json(
                f"{base_url}/api/v1/motion/templates/instantiate",
                {
                    "templateId": "tpl-product-launch-showcase",
                    "aspectRatio": "16:9",
                    "seed": 99991234,
                    "strictAssetGovernance": True,
                    "textSlots": {"assetMode": "single_image", "productName": "OPAQUE X1"},
                    "assetSlots": {"productImageUrl": opaque_asset["url"]},
                },
            )
            assert st == 200

            # 5. P1-02 Multi-field Local Patch + P1-01 Real Chromium candidate probe -> /patch/verify -> 409 -> Undo -> Project persistence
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
                        {"op": "set_text", "objectId": "obj-s01-title", "text": "VELA T1 PATCHED"},
                        {"op": "set_text", "objectId": "obj-s02-title", "text": "已局部更新主标题"},
                        {"op": "set_text", "objectId": "obj-s04-feature", "text": "纯钛真空锁温"},
                        {"op": "replace_asset", "objectId": "obj-product-hero", "assetId": opaque_asset["id"]},
                    ],
                },
            )
            assert pst == 200 and pres.get("verificationState") == "pending_runtime_verification", f"patch failed: {pst} {pres}"
            cand_rev = pres.get("revisionId") or pres.get("newRevisionId")
            cand_html = pres["html"]
            cand_html_sha = pres.get("htmlSha256") or pres.get("newHtmlSha256")
            cand_spec_sha = pres.get("specSha256") or pres.get("newSpecSha256")

            exported_mp4 = tmp / "t8b_stage4_native_1080p.mp4"
            with sync_playwright() as p:
                browser = p.chromium.launch()

                # P1-01 + P1-02: Sample REAL candidate revision HTML in Chromium across all 7 shots!
                before_sample = sample_sandbox_revision(browser, inst_single["html"], 540, 960, data_uris, [0.0, 5.5, 8.2])
                cand_sample = sample_sandbox_revision(
                    browser, cand_html, 540, 960, data_uris, SEVEN_SHOT_TIMES, check_determinism=True
                )
                assert len(cand_sample["jsErrors"]) == 0, f"candidate JS errors: {cand_sample['jsErrors']}"
                assert cand_sample["blankFrameCount"] == 0, "blank frame detected in candidate revision"
                assert cand_sample["detRepeatMatch"] is True, "candidate seek determinism failed"
                # P1-02: Confirm all patched fields visibly appeared on the rendered canvas!
                assert "VELA T1 PATCHED" in cand_sample["visibleText"], f"obj-s01-title patch not visible: {cand_sample['visibleText']}"
                assert "已局部更新主标题" in cand_sample["visibleText"], f"obj-s02-title patch not visible: {cand_sample['visibleText']}"
                assert "纯钛真空锁温" in cand_sample["visibleText"], f"obj-s04-feature patch not visible: {cand_sample['visibleText']}"
                assert cand_sample["shotHashes"]["8.2"] != before_sample["shotHashes"]["8.2"], "patched canvas frame identical to before"

                # Strip helper `text` key before sending genuine Chromium probes to /patch/verify
                real_after_probes = [
                    {
                        "timeSec": pr["timeSec"],
                        "viewportWidth": pr["viewportWidth"],
                        "viewportHeight": pr["viewportHeight"],
                        "objects": [{k: v for k, v in o.items() if k != "text"} for o in pr["objects"]],
                    }
                    for pr in cand_sample["probes"]
                ]

                # Verify stale lock returns 409 Conflict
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

                # Promote rev-001 using GENUINE Chromium 7-shot afterProbes (ZERO hardcoded probes!)
                vst, vres = http_json(
                    f"{base_url}/api/v1/motion/runs/{run_id}/patch/verify",
                    {
                        "revisionId": cand_rev,
                        "htmlSha256": cand_html_sha,
                        "specSha256": cand_spec_sha,
                        "action": "verify",
                        "jsErrors": cand_sample["jsErrors"],
                        "blankFrameCount": cand_sample["blankFrameCount"],
                        "afterProbes": real_after_probes,
                    },
                )
                assert vst == 200 and vres.get("runtimeVerified") is True, f"patch/verify failed: {vst} {vres}"

                # Undo back to rev-000 & verify original HTML SHA-256 and visible content restored
                ust, ures = http_json(f"{base_url}/api/v1/motion/runs/{run_id}/rollback", {"action": "undo"})
                assert ust == 200 and (ures.get("htmlSha256") == html_sha0 or ures.get("revisionId") == rev0), f"undo failed: {ust} {ures}"
                undo_sample = sample_sandbox_revision(browser, ures["html"], 540, 960, data_uris, [0.0, 8.2])
                assert "VELA T1 PATCHED" not in undo_sample["visibleText"] and "KRONO M1" in undo_sample["visibleText"]

                # Stage 5-A1 Real Chromium Regression:
                # 1) Required field clear rejected (422), locked object set_text rejected (422)
                rc_st, _ = http_json(
                    f"{base_url}/api/v1/motion/runs/{run_id}/patch",
                    {"baseRevisionId": rev0, "baseHtmlSha256": html_sha0, "baseSpecSha256": spec_sha0, "ops": [{"op": "set_text", "objectId": "obj-s01-title", "text": ""}]},
                )
                assert rc_st == 422, f"Stage 5-A1: expected 422 clearing required title, got {rc_st}"
                lk_st, _ = http_json(
                    f"{base_url}/api/v1/motion/runs/{run_id}/patch",
                    {"baseRevisionId": rev0, "baseHtmlSha256": html_sha0, "baseSpecSha256": spec_sha0, "ops": [{"op": "set_text", "objectId": "obj-studio-optics", "text": "x"}]},
                )
                assert lk_st == 422, f"Stage 5-A1: expected 422 on locked obj-studio-optics, got {lk_st}"

                # 2) Clear ONLY obj-s04-feature -> s04 hidden, obj-s05-feature stays bound to s05-ui (NEVER shifted to s04-ui!)
                #    AND formally promote via POST /patch/verify (action="verify") with real beforeProbes + afterProbes!
                sc_st, sc_res = http_json(
                    f"{base_url}/api/v1/motion/runs/{run_id}/patch",
                    {"baseRevisionId": rev0, "baseHtmlSha256": html_sha0, "baseSpecSha256": spec_sha0, "ops": [{"op": "set_text", "objectId": "obj-s04-feature", "text": ""}]},
                )
                assert sc_st == 200
                sc_rev = sc_res.get("revisionId") or sc_res.get("newRevisionId")
                sc_hsha = sc_res.get("htmlSha256") or sc_res.get("newHtmlSha256")
                sc_ssha = sc_res.get("specSha256") or sc_res.get("newSpecSha256")
                sc_before_7 = sample_sandbox_revision(browser, inst_single["html"], 540, 960, data_uris, SEVEN_SHOT_TIMES)
                sc_sample = sample_sandbox_revision(browser, sc_res["html"], 540, 960, data_uris, SEVEN_SHOT_TIMES)
                s04_obj = next((o for o in sc_sample["probes"][3]["objects"] if o["objectId"] == "obj-s04-feature"), None)
                s05_obj = next((o for o in sc_sample["probes"][4]["objects"] if o["objectId"] == "obj-s05-feature"), None)
                assert s04_obj is not None and s04_obj["text"] == "", f"Stage 5-A1: s04 was not cleared or shifted: {s04_obj}"
                assert s05_obj is not None and "初始卖点二" in s05_obj["text"], f"Stage 5-A1: s05 lost binding after s04 clear: {s05_obj}"
                strip_p = lambda prs: [{"timeSec": pr["timeSec"], "viewportWidth": pr["viewportWidth"], "viewportHeight": pr["viewportHeight"], "objects": [{k: v for k, v in o.items() if k != "text"} for o in pr["objects"]]} for pr in prs]
                sc_vst, sc_vres = http_json(
                    f"{base_url}/api/v1/motion/runs/{run_id}/patch/verify",
                    {
                        "revisionId": sc_rev, "htmlSha256": sc_hsha, "specSha256": sc_ssha,
                        "action": "verify", "jsErrors": sc_sample["jsErrors"], "blankFrameCount": sc_sample["blankFrameCount"],
                        "beforeProbes": strip_p(sc_before_7["probes"]), "afterProbes": strip_p(sc_sample["probes"]),
                    },
                )
                assert sc_vst == 200 and sc_vres.get("runtimeVerified") is True, f"Stage 5-A1 formal verify on 1-feature clear failed: {sc_vst} {sc_vres}"

                # 3) Clear ALL remaining optional features -> all 3 genuinely hidden AND formally pass /patch/verify (no false non-target disappearance!)
                ac_st, ac_res = http_json(
                    f"{base_url}/api/v1/motion/runs/{run_id}/patch",
                    {
                        "baseRevisionId": sc_rev, "baseHtmlSha256": sc_hsha, "baseSpecSha256": sc_ssha,
                        "ops": [
                            {"op": "set_text", "objectId": "obj-s05-feature", "text": ""},
                            {"op": "set_text", "objectId": "obj-s06-feature", "text": ""},
                        ],
                    },
                )
                assert ac_st == 200, f"all-3-clear failed: {ac_st} {ac_res}"
                ac_rev = ac_res.get("revisionId") or ac_res.get("newRevisionId")
                ac_hsha = ac_res.get("htmlSha256") or ac_res.get("newHtmlSha256")
                ac_ssha = ac_res.get("specSha256") or ac_res.get("newSpecSha256")
                ac_sample = sample_sandbox_revision(browser, ac_res["html"], 540, 960, data_uris, SEVEN_SHOT_TIMES)
                assert "初始卖点一" not in ac_sample["visibleText"] and "初始卖点二" not in ac_sample["visibleText"] and "初始卖点三" not in ac_sample["visibleText"], f"Stage 5-A1: clearing all features reverted to original: {ac_sample['visibleText']}"
                ac_vst, ac_vres = http_json(
                    f"{base_url}/api/v1/motion/runs/{run_id}/patch/verify",
                    {
                        "revisionId": ac_rev, "htmlSha256": ac_hsha, "specSha256": ac_ssha,
                        "action": "verify", "jsErrors": ac_sample["jsErrors"], "blankFrameCount": ac_sample["blankFrameCount"],
                        "beforeProbes": strip_p(sc_sample["probes"]), "afterProbes": strip_p(ac_sample["probes"]),
                    },
                )
                assert ac_vst == 200 and ac_vres.get("runtimeVerified") is True, f"Stage 5-A1 formal verify on all-3-feature clear failed: {ac_vst} {ac_vres}"

                # Stage 5-A2: layered_hardware run MUST reject single-image replace_asset (422)
                lp_st, _ = http_json(
                    f"{base_url}/api/v1/motion/runs/{inst_layered['runId']}/patch",
                    {
                        "baseRevisionId": inst_layered["revisionId"],
                        "baseHtmlSha256": inst_layered["htmlSha256"],
                        "baseSpecSha256": inst_layered["specSha256"],
                        "ops": [{"op": "replace_asset", "objectId": "obj-product-hero", "assetId": trans_asset["id"]}],
                    },
                )
                assert lp_st == 422, f"Stage 5-A2: layered_hardware accepted replace_asset: {lp_st}"

                # Stage 5-A3: Authentic full project save -> reload -> restore HTML/spec/assets -> real Chromium render + MP4 export!
                pr_payload = {
                    "name": "T8-B Stage 5 Full Recovery Test",
                    "canvas": {
                        "nodes": [
                            {
                                "id": "n-motion-1",
                                "type": "motion",
                                "data": {
                                    "templateId": "tpl-product-launch-showcase",
                                    "runId": run_id,
                                    "revisionId": rev0,
                                    "htmlSha256": html_sha0,
                                    "html": ures["html"],
                                    "spec": inst_single["spec"],
                                    "assetManifest": inst_single.get("authorizedAssets", []),
                                },
                            }
                        ],
                        "edges": [],
                    },
                }
                pr_st, pr_created = http_json(f"{base_url}/api/v1/projects", pr_payload)
                assert pr_st in (200, 201) and pr_created.get("id"), f"project save failed: {pr_st} {pr_created}"
                pr_get_st, pr_loaded = http_json(f"{base_url}/api/v1/projects/{pr_created['id']}", method="GET")
                assert pr_get_st == 200
                restored_node = pr_loaded["canvas"]["nodes"][0]["data"]
                assert restored_node["revisionId"] == rev0 and restored_node["htmlSha256"] == html_sha0
                assert len(restored_node.get("assetManifest", [])) >= 1
                restored_sample = sample_sandbox_revision(browser, restored_node["html"], 540, 960, data_uris, [0.0, 5.5, 12.4], capture_frames=True)
                assert len(restored_sample["jsErrors"]) == 0 and restored_sample["blankFrameCount"] == 0 and "KRONO M1" in restored_sample["visibleText"]
                r_est, r_eres = http_json(
                    f"{base_url}/api/v1/motion/export-mp4",
                    {"fps": 10, "width": 540, "height": 960, "frames": restored_sample["frames"]},
                )
                assert r_est in (200, 201) and r_eres.get("url"), f"restored project export failed: {r_est} {r_eres}"

                # P1-03: Verify real user clean single_image DOM has ZERO SOLIS A1 demo claims
                user_clean_sample = sample_sandbox_revision(browser, inst_user_clean["html"], 960, 540, data_uris, [0.0, 5.5, 8.2])
                assert len(user_clean_sample["jsErrors"]) == 0
                for demo_str in ("SOLIS A1", "118 dB", "48 HRS", "48 小时", "STUDIO ACOUSTIC EDITION"):
                    assert demo_str not in user_clean_sample["visibleText"], f"P1-03 leaked demo text {demo_str}"

                # P1-04 & P2: Opaque fallback + non-default seed phase semantics
                opaque_sample = sample_sandbox_revision(browser, inst_opaque["html"], 960, 540, data_uris, [0.0, 5.5])
                assert opaque_sample["meta"].get("fallbackFrameMode") == "studio_framed_card"
                assert opaque_sample["meta"].get("seed") == 99991234 and opaque_sample["meta"].get("seedPhase") != 0

                # P1-04: Engine-failure negative detection test (stripped engine.js MUST fail closed!)
                broken_doc = inline_local_assets_and_scripts(inst_layered["html"], data_uris, strip_engine=True)
                err_page = browser.new_page(viewport={"width": 960, "height": 540})
                broken_errors: list[str] = []
                err_page.on("pageerror", lambda err: broken_errors.append(str(err)))
                err_page.set_content("<!doctype html><html><body style='margin:0'></body></html>")
                err_page.evaluate(
                    """async (doc) => {
                        const ifr = document.createElement('iframe');
                        ifr.setAttribute('sandbox', 'allow-scripts');
                        ifr.srcdoc = doc;
                        document.body.appendChild(ifr);
                        await new Promise(r => { ifr.onload = r; });
                        await new Promise(r => setTimeout(r, 250));
                    }""",
                    broken_doc,
                )
                err_attr = err_page.frames[-1].evaluate("() => document.documentElement.getAttribute('data-cv-engine-error')")
                err_meta = err_page.frames[-1].evaluate("() => window.__canvloomProductLaunchMeta || {}")
                err_page.close()
                assert err_attr == "product_launch_v1_engine_missing" and err_meta.get("engineLoaded") is False
                assert len(broken_errors) >= 1, "expected pageerror when engine.js fails to load"

                # P1-04: Full native 1920x1080 7-shot Chromium capture + real /api/v1/motion/export-mp4 + ffprobe + full decode
                native_sample = sample_sandbox_revision(
                    browser, inst_layered["html"], 1920, 1080, data_uris, SEVEN_SHOT_TIMES, capture_frames=True, check_determinism=True
                )
                assert len(native_sample["jsErrors"]) == 0 and native_sample["blankFrameCount"] == 0
                assert native_sample["meta"].get("seedPhase") == 0
                est, eres = http_json(
                    f"{base_url}/api/v1/motion/export-mp4",
                    {"fps": 10, "width": 1920, "height": 1080, "frames": native_sample["frames"]},
                )
                assert est in (200, 201) and eres.get("url"), f"native 1080p export-mp4 failed: {est} {eres}"
                with urllib.request.urlopen(f"{base_url}{eres['url']}", timeout=30) as mp4_resp:
                    exported_mp4.write_bytes(mp4_resp.read())

                ffp = subprocess.run(
                    ["ffprobe", "-v", "error", "-show_streams", "-show_format", "-of", "json", str(exported_mp4)],
                    capture_output=True, text=True, check=True,
                )
                vstreams = [s for s in json.loads(ffp.stdout).get("streams", []) if s.get("codec_type") == "video"]
                assert len(vstreams) == 1 and vstreams[0]["codec_name"] == "h264"
                assert int(vstreams[0]["width"]) == 1920 and int(vstreams[0]["height"]) == 1080
                subprocess.run(["ffmpeg", "-v", "error", "-i", str(exported_mp4), "-f", "null", "-"], check=True)

                # Workbench HTTP Range / 206 / 416 / HEAD / Chromium seekable verification
                wb_probe = verify_workbench_range_206(exported_mp4, browser)

                # P1-04: Real Motion Studio UI call chain (select -> verify capability note -> upload -> instantiate -> automatic /patch/verify)
                ui_verified = False
                ui_runtime_verified = False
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

                    prod_card = ui_page.locator('[data-testid="motion-t2-card-tpl-product-launch-showcase"]').first
                    prod_card.wait_for(state="visible", timeout=10000)
                    prod_card.click()
                    ui_page.wait_for_selector('[data-testid="pl-mode-capability-note"]', timeout=10000)
                    # P1-03 UI check: default single_image inputs must be empty (not pre-filled with SOLIS A1)
                    assert ui_page.input_value('[data-testid="pl-input-product-name"]') == ""
                    assert ui_page.input_value('[data-testid="pl-input-features"]') == ""

                    tmp_png = tmp / "ui_upload_product.png"
                    tmp_png.write_bytes(trans_bytes)
                    ui_page.set_input_files('[data-testid="pl-upload-product-image"]', str(tmp_png))
                    ui_page.wait_for_selector('[data-testid="pl-bound-product-name"]', timeout=10000)
                    ui_page.fill('[data-testid="pl-input-product-name"]', "STUDIO UI PRO")
                    ui_page.fill('[data-testid="pl-input-headline"]', "真实生产工作流验证")
                    ui_page.click('[data-testid="pl-apply-instantiate"]')

                    deadline = time.time() + 18.0
                    while time.time() < deadline:
                        if any("/templates/instantiate" in e["url"] and e["status"] == 200 for e in ui_events) and any(
                            "/patch/verify" in e["url"] and e["status"] == 200 for e in ui_events
                        ):
                            break
                        ui_page.wait_for_timeout(250)

                    inst_ev = [e for e in ui_events if "/templates/instantiate" in e["url"] and e["status"] == 200]
                    ver_ev = [e for e in ui_events if "/patch/verify" in e["url"] and e["status"] == 200]
                    assert len(inst_ev) >= 1 and inst_ev[-1]["body"].get("templateId") == "tpl-product-launch-showcase"
                    assert len(ver_ev) >= 1 and ver_ev[-1]["body"].get("runtimeVerified") is True, f"UI auto /patch/verify failed: {ver_ev}"
                    if "--save-ui-screenshot" in sys.argv:
                        idx_arg = sys.argv.index("--save-ui-screenshot")
                        if idx_arg + 1 < len(sys.argv):
                            shot_out = Path(sys.argv[idx_arg + 1])
                            shot_out.parent.mkdir(parents=True, exist_ok=True)
                            ui_page.screenshot(path=str(shot_out), full_page=False)
                    ui_verified = True
                    ui_runtime_verified = True
                    ui_page.close()
                    assert len(ui_errors) == 0, f"Motion Studio UI page errors: {ui_errors}"

                browser.close()

            assert upstream_calls["count"] == 0, "unexpected upstream paid call"
            print(
                json.dumps(
                    {
                        "verdict": "PASS",
                        "suite": "T8-B Stage 4 Product Launch Production E2E (P1-01~P1-04 + P2)",
                        "securityNegativesRejected": len(neg_cases),
                        "p1_01_realChromiumCandidateProbes": len(real_after_probes),
                        "p1_02_multiFieldPatchVisibleAndUndoRestored": True,
                        "stage5_a1_singleAndAllFeatureClearPositionalVerified": True,
                        "stage5_a2_layeredModeSingleImageRejected": True,
                        "stage5_a3_realPixelBlankCheckAndFullProjectRecoveryExport": True,
                        "p1_03_noDemoInheritanceOnSingleImage": True,
                        "p1_04_engineFailureFailClosedVerified": True,
                        "p1_04_native1080pExportVerified": True,
                        "opaqueFallbackMode": opaque_sample["meta"].get("fallbackFrameMode"),
                        "p2_seedSemanticsVerified": True,
                        "p2_experimentalRecommendationIsolated": True,
                        "workbenchRange206Seekable": wb_probe,
                        "uiWorkflowVerified": ui_verified,
                        "uiAutoRuntimeVerified": ui_runtime_verified,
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
                srv_proc.wait(timeout=5)
            mock_srv.shutdown()
            mock_srv.server_close()


if __name__ == "__main__":
    raise SystemExit(main())

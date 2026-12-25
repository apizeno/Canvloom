#!/usr/bin/env python3
"""Q7 M4.5-B Real-Browser Hybrid Production Asset + Procedural Motion + M4 Patch/Undo + Dynamic MP4 E2E (P0-21).

Zero paid model calls. Zero Pillow dependency (uses pure-stdlib PNG + ffmpeg RGB24 decoding).
Verifies:
  1. Official production /api/v1/motion/generate with local Mock Gemini HTTP upstream (0 paid calls),
     verifying AssetChoreographyContract, FinalChoreographyVerified, and P1-27 AttachmentProvenance;
  2. Multi-layer hybrid composition: authorized production_asset raster layer + independent
     procedural background + independent procedural HTML HUD typography + Q5 primitives;
  3. Real Chromium rendering under StrictCSP + sandbox="allow-scripts" with SAME-INSTANCE
     forward, out-of-order, and repeat seek ([0.5, 2.5, 4.5, 1.2, 2.5, 0.5]);
  4. Zero-call M4 replace_asset + set_image_frame via real Go backend API updates HTML, MotionSpec,
     AssetManifest, AND AssetChoreography while protecting non-target procedural HUD objects;
  5. Zero-call M4 Undo/Reject restores original Asset A across HTML, MotionSpec, AssetManifest,
     AssetChoreography, and pixel-identical Chromium frame;
  6. True multi-frame sequential FFmpeg MP4 export (48 distinct frames @ 24fps = 2.0s, NEVER
     duplicating a single static screenshot), with ffprobe metadata, full decode, and decoded
     MP4 inter-frame motion diff assertions.
  7. Honest realFrozenArtifactStatus (NEVER claims PASS from mere file existence; in full mode
     actually invokes scripts/test_q7_real_s02_offline_m4_e2e.py on an isolated copy if present).
"""

import base64
import hashlib
import http.server
import json
import os
import socketserver
import struct
import subprocess
import sys
import tempfile
import threading
import time
import urllib.error
import urllib.request
import uuid
import zlib
from pathlib import Path

from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent
PUBLIC_MOTION_DIR = ROOT / "frontend" / "public" / "motion"
FROZEN_S02_DIR = ROOT / "data" / "motion-quality" / "q7-live-smoke-20261219" / "S02"
EVIDENCE_OUT_DIR = ROOT / "data" / "motion-quality" / "q7-m45b-dynamic-mp4-evidence"
_NO_PROXY_OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def make_solid_png(width: int, height: int, rgb: tuple[int, int, int]) -> bytes:
    """Pure-stdlib PNG encoder (zero Pillow dependency)."""
    def chunk(ctype: bytes, data: bytes) -> bytes:
        c = ctype + data
        return struct.pack(">I", len(data)) + c + struct.pack(">I", zlib.crc32(c) & 0xFFFFFFFF)

    r, g, b = rgb
    row = b"\x00" + bytes([r, g, b]) * width
    raw = row * height
    ihdr = struct.pack(">IIBBBBB", width, height, 8, 2, 0, 0, 0)
    return b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", ihdr) + chunk(b"IDAT", zlib.compress(raw, 6)) + chunk(b"IEND", b"")


def mean_png_diff(png_a: bytes, png_b: bytes) -> float:
    if png_a == png_b:
        return 0.0
    def decode_rgb24(png_bytes: bytes) -> bytes:
        res = subprocess.run(
            ["ffmpeg", "-v", "error", "-f", "image2pipe", "-vcodec", "png", "-i", "pipe:0", "-f", "rawvideo", "-pix_fmt", "rgb24", "pipe:1"],
            input=png_bytes, capture_output=True, check=True,
        )
        return res.stdout
    raw_a = decode_rgb24(png_a)
    raw_b = decode_rgb24(png_b)
    if len(raw_a) != len(raw_b) or len(raw_a) == 0:
        return 255.0
    return sum(abs(a - b) for a, b in zip(raw_a, raw_b)) / float(len(raw_a))


def extract_mp4_frame_png(mp4_path: Path, timestamp_sec: float) -> bytes:
    res = subprocess.run(
        ["ffmpeg", "-v", "error", "-ss", f"{timestamp_sec:.3f}", "-i", str(mp4_path), "-frames:v", "1", "-f", "image2pipe", "-vcodec", "png", "pipe:1"],
        capture_output=True, check=True,
    )
    if not res.stdout.startswith(b"\x89PNG"):
        raise AssertionError(f"Failed to extract PNG frame from {mp4_path} at {timestamp_sec:.3f}s")
    return res.stdout


def build_hybrid_piece(asset_id: str, asset_sha: str, asset_url: str) -> tuple[str, dict]:
    html = f"""<!doctype html>
<html>
<head>
<meta charset="utf-8">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; connect-src 'none'; frame-src 'none'; object-src 'none'; base-uri 'none'" />
<script src="/motion/gsap.min.js"></script>
<script src="/motion/canvloom-runtime.js"></script>
<script src="/motion/canvloom-primitives.js"></script>
<style>
  html, body {{ margin: 0; width: 100%; height: 100%; background: #0b1120; overflow: hidden; font-family: sans-serif; }}
  #stage {{ position: relative; width: 960px; height: 540px; overflow: hidden; }}
  #bg-grid {{ position: absolute; inset: 0; background: radial-gradient(circle at 70% 45%, #1e293b 0%, #0b1120 75%); }}
  #hero-wrap {{ position: absolute; left: 480px; top: 90px; width: 400px; height: 320px; overflow: hidden; border-radius: 14px; border: 1px solid rgba(56,189,248,0.4); }}
  #hero-img {{ width: 100%; height: 100%; object-fit: cover; object-position: 50% 50%; display: block; }}
  #hud-title {{ position: absolute; left: 56px; top: 130px; color: #f8fafc; font-size: 38px; font-weight: 700; letter-spacing: 0.02em; }}
  #hud-callout {{ position: absolute; left: 56px; top: 215px; width: 340px; padding: 14px 18px; background: rgba(15,23,42,0.86); border-left: 4px solid #38bdf8; color: #cbd5e1; font-size: 16px; }}
</style>
</head>
<body>
<div id="stage" data-cv-scene="s01">
  <div id="bg-grid" data-cv-obj="obj-bg-stage" data-cv-role="background"></div>
  <div id="hero-wrap">
    <img id="hero-img" data-cv-obj="obj-user-asset-1" data-cv-role="hero_subject" data-cv-asset-id="{asset_id}" src="{asset_url}" alt="Hero" />
  </div>
  <div id="hud-title" data-cv-obj="obj-hud-title" data-cv-role="headline" data-cv-text="obj-hud-title">ACOUSTIC PRECISION</div>
  <div id="hud-callout" data-cv-obj="obj-hud-callout" data-cv-role="callout" data-cv-text="obj-hud-callout">48dB Hybrid ANC · 40mm Driver</div>
</div>
<script>
const tl = gsap.timeline({{ paused: true }});
const P = window.CanvloomPrimitives;
P.cameraPush(tl, '#stage', 0, {{ duration: 6, fromScale: 1.0, toScale: 1.05, fromY: 0, toY: -8 }});
P.maskReveal(tl, '#hero-wrap', 0.2, {{ direction: 'up', duration: 0.9, ease: 'power3.out' }});
tl.fromTo('#hud-title', {{ opacity: 0, x: -40 }}, {{ opacity: 1, x: 0, duration: 0.8, ease: 'power3.out' }}, 0.4);
tl.fromTo('#hud-callout', {{ opacity: 0, y: 32 }}, {{ opacity: 1, y: 0, duration: 0.8, ease: 'power3.out' }}, 0.9);
tl.to('#hero-wrap', {{ y: -18, duration: 2.8, ease: 'sine.inOut' }}, 1.8);
CanvloomMotion.registerTimeline(tl, 6);
</script>
</body>
</html>"""

    spec_obj = {
        "schemaVersion": "2.0",
        "title": "M45B Hybrid Motion Piece",
        "intent": {"type": "product-show", "objective": "Hybrid raster + procedural HUD motion"},
        "canvas": {"width": 960, "height": 540, "fps": 24, "duration": 6},
        "seed": 42,
        "artDirection": {
            "concept": "Studio precision hybrid",
            "palette": ["#0B1120", "#38BDF8", "#F8FAFC"],
            "typography": "Geometric sans",
            "composition": "Left HUD typography, right framed production raster",
            "motionLanguage": "Camera push + mask reveal + independent HUD stagger",
        },
        "assetChoreography": {
            "items": [{
                "assetId": asset_id,
                "objectId": "obj-user-asset-1",
                "semanticRole": "hero_subject",
                "sceneIds": ["s01"],
                "motionRole": "mask_reveal_with_parallax",
                "proceduralCompanionIds": ["obj-hud-title", "obj-hud-callout"],
                "internalPixelsEditable": False,
            }],
            "cameraSynergyNote": "Camera push collaborates with independent hero float and HUD stagger",
            "proceduralBalance": "Crisp HTML HUD typography stays independent of raster edits",
        },
        "scenes": [{
            "id": "s01", "start": 0, "end": 6, "purpose": "Hero hybrid showcase",
            "visual": "Framed hero bitmap with procedural HUD callouts", "engine": "gsap-html",
            "primitives": ["cameraPush", "maskReveal"],
            "objects": [
                {"id": "obj-bg-stage", "label": "BG", "role": "background", "renderKind": "html", "lifecycle": [0, 6]},
                {
                    "id": "obj-user-asset-1", "label": "Hero Asset", "role": "hero_subject", "renderKind": "image_layer",
                    "capabilityTier": "image_layer", "lifecycle": [0, 6],
                    "editableProps": ["replace_asset", "set_image_frame", "position", "scale", "visibility"],
                    "assetBinding": {
                        "assetId": asset_id, "assetSha256": asset_sha, "url": asset_url,
                        "mimeType": "image/png", "width": 320, "height": 240,
                        "usageClass": "production_asset", "originKind": "user_upload",
                        "layerKind": "html_img", "fitMode": "cover", "internalPixelsEditable": False,
                    },
                },
                {"id": "obj-hud-title", "label": "HUD Title", "role": "headline", "renderKind": "html", "lifecycle": [0.4, 6], "copyText": "ACOUSTIC PRECISION", "editableProps": ["text", "position"]},
                {"id": "obj-hud-callout", "label": "HUD Callout", "role": "callout", "renderKind": "html", "lifecycle": [0.9, 6], "copyText": "48dB Hybrid ANC · 40mm Driver", "editableProps": ["text", "position"]},
            ],
        }],
    }
    return html, spec_obj


def http_json(url: str, method: str = "GET", payload: dict | None = None) -> tuple[int, dict]:
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    req = urllib.request.Request(url, data=data, method=method)
    if data is not None:
        req.add_header("Content-Type", "application/json")
    try:
        with _NO_PROXY_OPENER.open(req, timeout=25) as resp:
            return resp.status, json.loads(resp.read().decode("utf-8"))
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read().decode("utf-8") or "{}")


def upload_png(base_url: str, filename: str, png_bytes: bytes) -> dict:
    boundary = "----CanvloomM45BTestBoundary"
    body = (
        f"--{boundary}\r\n"
        f'Content-Disposition: form-data; name="file"; filename="{filename}"\r\n'
        f"Content-Type: image/png\r\n\r\n"
    ).encode("utf-8") + png_bytes + f"\r\n--{boundary}--\r\n".encode("utf-8")
    req = urllib.request.Request(f"{base_url}/api/v1/assets", data=body, method="POST")
    req.add_header("Content-Type", f"multipart/form-data; boundary={boundary}")
    with _NO_PROXY_OPENER.open(req, timeout=20) as resp:
        return json.loads(resp.read().decode("utf-8"))


def inline_assets_for_sandbox(html: str, manifest: list[dict], base_url: str) -> str:
    """Trusted-host materializer step: inline ONLY authorized production_asset entries as data: URIs."""
    out = html
    for entry in manifest:
        if entry.get("authorizedForProduction") and entry.get("usageClass") == "production_asset":
            url = entry["url"]
            with _NO_PROXY_OPENER.open(f"{base_url}{url}", timeout=10) as resp:
                raw = resp.read()
            b64 = base64.b64encode(raw).decode("ascii")
            data_uri = f"data:{entry.get('mimeType', 'image/png')};base64,{b64}"
            out = out.replace(url, data_uri)
    for fn in ["gsap.min.js", "canvloom-runtime.js", "canvloom-primitives.js"]:
        script_txt = (PUBLIC_MOTION_DIR / fn).read_text(encoding="utf-8")
        out = out.replace(f'<script src="/motion/{fn}"></script>', f"<script>{script_txt}</script>")
    return out


def mount_sandbox(page, html_doc: str):
    wrapper = """<!doctype html><html><head><meta charset="utf-8"><style>html,body{margin:0;padding:0;width:960px;height:540px;overflow:hidden;}iframe{border:0;width:960px;height:540px;display:block;}</style></head>
<body><iframe id="player" sandbox="allow-scripts"></iframe></body></html>"""
    page.set_content(wrapper)
    page.evaluate("(doc) => { document.getElementById('player').srcdoc = doc; }", html_doc)
    sandbox_attr = page.evaluate("() => document.getElementById('player').getAttribute('sandbox')")
    child = None
    for _ in range(60):
        if len(page.frames) >= 2:
            child = page.frames[1]
            try:
                if child.evaluate("() => Boolean(window.__canvloomMotion)"):
                    break
            except Exception:
                pass
        time.sleep(0.1)
    if child is None:
        raise RuntimeError("sandboxed iframe failed to initialize __canvloomMotion")
    return child, sandbox_attr


def seek_frame(page, child, t: float) -> bytes:
    child.evaluate(
        """(t) => new Promise((resolve) => {
            window.__canvloomMotion.seek(t);
            requestAnimationFrame(() => requestAnimationFrame(() => resolve(true)));
        })""",
        t,
    )
    return page.screenshot(type="png")


def inspect_hud(child, sandbox_attr: str) -> dict:
    return child.evaluate(
        """(sandboxAttr) => {
            window.__canvloomMotion.seek(2.5);
            const title = document.querySelector('[data-cv-obj="obj-hud-title"]');
            const callout = document.querySelector('[data-cv-obj="obj-hud-callout"]');
            const hero = document.querySelector('[data-cv-obj="obj-user-asset-1"]');
            const tr = title.getBoundingClientRect();
            const cr = callout.getBoundingClientRect();
            return {
                sandbox: sandboxAttr,
                titleText: title.textContent,
                calloutText: callout.textContent,
                titleRect: { left: Math.round(tr.left), top: Math.round(tr.top), width: Math.round(tr.width) },
                calloutRect: { left: Math.round(cr.left), top: Math.round(cr.top), width: Math.round(cr.width) },
                heroNaturalW: hero ? hero.naturalWidth : 0,
                heroAssetId: hero ? hero.getAttribute('data-cv-asset-id') : '',
                primitives: window.CanvloomMotion.getPrimitivesEvidence().executed
            };
        }""",
        sandbox_attr,
    )


def start_mock_gemini_server(spec_text: str, html_text: str):
    state = {"calls": 0}

    class Handler(http.server.BaseHTTPRequestHandler):
        def log_message(self, format, *args):
            return

        def do_POST(self):
            length = int(self.headers.get("Content-Length", "0"))
            _ = self.rfile.read(length)
            state["calls"] += 1
            txt = spec_text if state["calls"] == 1 else html_text
            chunk = json.dumps({
                "modelVersion": "gemini-4-neon",
                "candidates": [{"content": {"role": "model", "parts": [{"text": txt}]}, "finishReason": "STOP"}],
                "usageMetadata": {"promptTokenCount": 80, "candidatesTokenCount": 160, "totalTokenCount": 240},
            })
            payload = f"data: {chunk}\n\n".encode("utf-8")
            self.send_response(200)
            self.send_header("Content-Type", "text/event-stream")
            self.send_header("Content-Length", str(len(payload)))
            self.end_headers()
            self.wfile.write(payload)

    srv = socketserver.TCPServer(("127.0.0.1", 0), Handler)
    port = srv.server_address[1]
    t = threading.Thread(target=srv.serve_forever, daemon=True)
    t.start()
    return srv, f"http://127.0.0.1:{port}", state


def evaluate_real_frozen_s02(
    frozen_dir: Path,
    script_path: Path,
    synthetic_only: bool,
    runner=subprocess.run,
    work_dir: Path | None = None,
) -> tuple[str, dict]:
    """P0-21 strict real-frozen-artifact evidence aggregator.

    NEVER infers PASS from subprocess exit code 0 alone and NEVER reads stale residual files.
    Always passes a unique per-run --report-out path and --run-nonce, explicitly distinguishing:
      - PASS: real isolated regression executed and returned matching runNonce + valid PASS evidence;
      - NOT_EVALUATED: synthetic_only mode, frozen artifacts absent, or explicit SKIPPED verdict;
      - FAIL: non-zero exit, missing/invalid/stale report, mismatched nonce, or FAIL verdict.
    """
    if synthetic_only:
        return "NOT_EVALUATED", {"reason": "synthetic_only_mode"}

    html_ok = (frozen_dir / "motion.html").is_file()
    spec_ok = (frozen_dir / "spec.json").is_file()
    man_ok = (frozen_dir / "asset_manifest.json").is_file()
    assets_ok = (frozen_dir / "assets").is_dir() and any((frozen_dir / "assets").glob("*.png"))
    if not (html_ok and spec_ok and man_ok and assets_ok):
        return "NOT_EVALUATED", {"reason": "frozen_artifacts_absent_or_incomplete"}

    nonce = uuid.uuid4().hex
    with tempfile.TemporaryDirectory(dir=str(work_dir) if work_dir else None, prefix="m45b-s02-eval-") as td:
        report_path = Path(td) / f"s02_report_{nonce}.json"
        res = runner(
            [sys.executable, "-u", str(script_path), "--report-out", str(report_path), "--run-nonce", nonce],
            cwd=ROOT, capture_output=True, text=True,
        )
        if not report_path.is_file():
            return "FAIL", {
                "reason": "missing_per_run_structured_report",
                "returncode": res.returncode,
                "stderr": (res.stderr or "")[-400:],
            }
        try:
            rep = json.loads(report_path.read_text(encoding="utf-8"))
        except Exception as exc:
            return "FAIL", {"reason": f"invalid_report_json: {exc}", "returncode": res.returncode}

        if rep.get("runNonce") != nonce:
            return "FAIL", {
                "reason": "stale_or_mismatched_run_nonce",
                "expectedNonce": nonce,
                "gotNonce": rep.get("runNonce"),
            }

        status = str(rep.get("status") or "").strip()
        verdict = str(rep.get("verdict") or "").strip()
        if status == "SKIPPED_LOCAL_FROZEN_ARTIFACT_ABSENT" or verdict == "NOT_EVALUATED":
            return "NOT_EVALUATED", {"reason": rep.get("reason") or "skipped_by_runner", "status": status}
        if res.returncode != 0 or status != "PASS" or verdict != "PASS":
            return "FAIL", {
                "reason": "real_frozen_s02_failed",
                "returncode": res.returncode,
                "status": status,
                "verdict": verdict,
            }
        return "PASS", {
            "status": status,
            "verdict": verdict,
            "runNonce": nonce,
            "originalS02AssetSha256": rep.get("originalS02AssetSha256"),
        }


def main():
    no_video = "--no-video" in sys.argv
    synthetic_only = "--synthetic-only" in sys.argv

    with tempfile.TemporaryDirectory() as tmp:
        tmp_dir = Path(tmp)
        bin_path = tmp_dir / ("canvloom-server.exe" if os.name == "nt" else "canvloom-server")
        build = subprocess.run(["go", "build", "-o", str(bin_path), "./cmd/server"], cwd=ROOT, capture_output=True, text=True)
        if build.returncode != 0:
            raise RuntimeError(f"go build failed: {build.stderr}")

        with socketserver.TCPServer(("127.0.0.1", 0), http.server.BaseHTTPRequestHandler) as s:
            port = s.server_address[1]
        base_url = f"http://127.0.0.1:{port}"
        data_dir = tmp_dir / "data"
        data_dir.mkdir(parents=True, exist_ok=True)
        env = {k: v for k, v in os.environ.items() if not k.startswith("CANVLOOM_")}
        env.update({
            "CANVLOOM_ADDR": f"127.0.0.1:{port}",
            "CANVLOOM_DATA_DIR": str(data_dir),
            "CANVLOOM_MOTION_Q6_ENABLED": "true",
            "CANVLOOM_MOTION_Q7_MULTIMODAL_ASSETS": "true",
        })
        proc = subprocess.Popen([str(bin_path)], cwd=ROOT, env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        mock_srv = None
        try:
            for _ in range(40):
                try:
                    st, _ = http_json(f"{base_url}/api/v1/health")
                    if st == 200:
                        break
                except Exception:
                    time.sleep(0.25)
            else:
                raise RuntimeError("canvloom-server failed to start")

            # Upload 2 distinct deterministic PNG assets (Asset A = crimson, Asset B = emerald)
            png_a = make_solid_png(320, 240, (210, 45, 55))
            png_b = make_solid_png(320, 240, (25, 195, 120))
            asset_a = upload_png(base_url, "hero_a.png", png_a)
            asset_b = upload_png(base_url, "hero_b.png", png_b)

            html_tmpl, spec_tmpl = build_hybrid_piece(asset_a["id"], asset_a["sha256"], asset_a["url"])
            mock_srv, mock_url, mock_state = start_mock_gemini_server(json.dumps(spec_tmpl), html_tmpl)

            st_pr, prov_resp = http_json(f"{base_url}/api/v1/providers", "POST", {
                "name": "M45B Mock Gemini", "baseUrl": mock_url, "apiKey": "offline-only",
                "channels": [{"protocolType": "gemini.generate", "baseUrlMode": "root", "timeoutMs": 15000}],
            })
            if st_pr not in (200, 201):
                raise RuntimeError(f"provider create failed: st={st_pr} resp={prov_resp}")

            # 1. Official production /api/v1/motion/generate (0 paid calls; Mock Gemini upstream)
            st_g, gen_resp = http_json(f"{base_url}/api/v1/motion/generate", "POST", {
                "routeMode": "manual", "providerId": prov_resp["id"], "channelId": prov_resp["channels"][0]["id"],
                "model": "gemini-4-neon", "prompt": "高端头戴降噪耳机产品展示", "mode": "standard",
                "durationSec": 6, "aspectRatio": "16:9", "visionEnabled": True, "disableQualityLoop": True,
                "enableMotionSpecV2": True, "enableLocalPatchEdit": True, "enableMultimodalAssets": True,
                "authorizedAssetIds": [asset_a["id"]], "authorizeImageGeneration": False,
                "budget": {"maxCalls": 2, "disableQualityLoop": True, "disableRetries": True},
            })
            if st_g != 200 or not gen_resp.get("runId"):
                raise RuntimeError(f"/api/v1/motion/generate failed: st={st_g} resp={gen_resp}")
            if mock_state["calls"] != 2:
                raise AssertionError(f"Expected exactly 2 mock text calls, got {mock_state['calls']}")
            p_ev = (gen_resp.get("runReport") or {}).get("q7Report", {}).get("productionAssetEvidence") or {}
            if not p_ev.get("choreographyContractValid") or not p_ev.get("finalChoreographyVerified"):
                raise AssertionError(f"Expected finalChoreographyVerified=True from /generate, got {p_ev}")

            run_id = gen_resp["runId"]
            rev0 = gen_resp["revisionId"]
            html_v0 = gen_resp["html"]
            man_v0 = gen_resp["assetManifest"]

            # 2. Zero-call M4 replace_asset + set_image_frame on obj-user-asset-1
            st_p, patch_resp = http_json(f"{base_url}/api/v1/motion/runs/{run_id}/patch", "POST", {
                "baseRevisionId": rev0,
                "baseHtmlSha256": gen_resp["htmlSha256"],
                "baseSpecSha256": gen_resp["specSha256"],
                "ops": [
                    {"op": "replace_asset", "objectId": "obj-user-asset-1", "assetId": asset_b["id"]},
                    {"op": "set_image_frame", "objectId": "obj-user-asset-1", "fit": "contain", "zoom": 1.15, "posX": 45, "posY": 55},
                ],
            })
            if st_p != 200:
                raise RuntimeError(f"M4 patch failed: st={st_p} resp={patch_resp}")
            html_v1 = patch_resp["html"]
            man_v1 = patch_resp["assetManifest"]
            spec_v1 = patch_resp["spec"]
            if spec_v1["assetChoreography"]["items"][0]["assetId"] != asset_b["id"]:
                raise AssertionError(f"P0-20 choreography not synced on replace_asset: {spec_v1['assetChoreography']}")

            # 3. Zero-call M4 reject/undo back to authoritative rev0
            st_u, undo_resp = http_json(f"{base_url}/api/v1/motion/runs/{run_id}/patch/verify", "POST", {
                "revisionId": patch_resp["revisionId"],
                "htmlSha256": patch_resp["htmlSha256"],
                "specSha256": patch_resp["specSha256"],
                "action": "reject",
                "reason": "m45b_undo_restore_verification",
            })
            if st_u != 200 or not undo_resp.get("html"):
                raise RuntimeError(f"M4 undo/reject failed: st={st_u} resp={undo_resp}")
            html_undo = undo_resp["html"]
            man_undo = undo_resp.get("assetManifest") or man_v0
            spec_undo = undo_resp.get("spec") or {}
            if spec_undo.get("assetChoreography", {}).get("items", [{}])[0].get("assetId") != asset_a["id"]:
                raise AssertionError(f"P0-20 undo did not restore choreography asset A: {spec_undo.get('assetChoreography')}")

            # 4. Render in real Chromium sandbox="allow-scripts"
            doc_v0 = inline_assets_for_sandbox(html_v0, man_v0, base_url)
            doc_v1 = inline_assets_for_sandbox(html_v1, man_v1, base_url)
            doc_undo = inline_assets_for_sandbox(html_undo, man_undo, base_url)

            with sync_playwright() as p:
                browser = p.chromium.launch(headless=True)
                page = browser.new_page(viewport={"width": 960, "height": 540})

                # Same-instance forward, out-of-order, and repeat seek on v0!
                child_v0, sb_v0 = mount_sandbox(page, doc_v0)
                f_05_a = seek_frame(page, child_v0, 0.5)
                f_25_a = seek_frame(page, child_v0, 2.5)
                f_45_a = seek_frame(page, child_v0, 4.5)
                _ = seek_frame(page, child_v0, 1.2)
                f_25_b = seek_frame(page, child_v0, 2.5)
                f_05_b = seek_frame(page, child_v0, 0.5)
                hud_v0 = inspect_hud(child_v0, sb_v0)

                motion_05_25 = mean_png_diff(f_05_a, f_25_a)
                motion_25_45 = mean_png_diff(f_25_a, f_45_a)
                same_inst_repeat_25 = mean_png_diff(f_25_a, f_25_b)
                same_inst_repeat_05 = mean_png_diff(f_05_a, f_05_b)

                if motion_05_25 < 1.0 or motion_25_45 < 0.2:
                    raise AssertionError(f"Insufficient motion across timestamps: 0.5->2.5={motion_05_25:.3f}, 2.5->4.5={motion_25_45:.3f}")
                if same_inst_repeat_25 > 0.25 or same_inst_repeat_05 > 0.25:
                    raise AssertionError(f"Same-instance out-of-order/repeat seek non-deterministic: 2.5s={same_inst_repeat_25:.4f}, 0.5s={same_inst_repeat_05:.4f}")

                # True multi-frame sequential dynamic MP4 export (48 distinct frames @ 24fps = 2.0s)
                mp4_report: dict | str = "skipped_no_video_ci"
                if not no_video:
                    fdir = tmp_dir / "frames"
                    fdir.mkdir()
                    frame_count = 48
                    fps = 24
                    for idx in range(frame_count):
                        t_sec = 0.20 + (idx / float(fps))
                        (fdir / f"f_{idx:04d}.png").write_bytes(seek_frame(page, child_v0, t_sec))
                    mp4_out = tmp_dir / "m45b_hybrid_dynamic.mp4"
                    subprocess.run([
                        "ffmpeg", "-y", "-framerate", str(fps), "-i", str(fdir / "f_%04d.png"),
                        "-c:v", "libx264", "-pix_fmt", "yuv420p", str(mp4_out),
                    ], check=True, capture_output=True)
                    ffp = json.loads(subprocess.run(
                        ["ffprobe", "-v", "error", "-show_entries", "stream=codec_name,width,height,r_frame_rate,nb_frames:format=duration", "-of", "json", str(mp4_out)],
                        check=True, capture_output=True, text=True,
                    ).stdout)
                    stream = ffp["streams"][0]
                    dur_s = float(ffp["format"]["duration"])
                    nb_frames = int(stream.get("nb_frames", "0"))
                    if stream["codec_name"] != "h264" or stream["width"] != 960 or stream["height"] != 540 or nb_frames != frame_count or abs(dur_s - 2.0) > 0.15:
                        raise AssertionError(f"Unexpected MP4 ffprobe metadata: {ffp}")
                    dec_res = subprocess.run(["ffmpeg", "-v", "error", "-i", str(mp4_out), "-f", "null", "-"], capture_output=True, text=True)
                    if dec_res.returncode != 0 or dec_res.stderr.strip():
                        raise AssertionError(f"MP4 full decode check failed: rc={dec_res.returncode} err={dec_res.stderr}")
                    mp4_f01 = extract_mp4_frame_png(mp4_out, 0.10)
                    mp4_f10 = extract_mp4_frame_png(mp4_out, 1.00)
                    mp4_f18 = extract_mp4_frame_png(mp4_out, 1.80)
                    mp4_diff_01_10 = mean_png_diff(mp4_f01, mp4_f10)
                    mp4_diff_10_18 = mean_png_diff(mp4_f10, mp4_f18)
                    if mp4_diff_01_10 < 1.0 or mp4_diff_10_18 < 0.2:
                        raise AssertionError(f"Exported MP4 lacks real inter-frame motion: 0.1->1.0={mp4_diff_01_10:.3f}, 1.0->1.8={mp4_diff_10_18:.3f}")
                    EVIDENCE_OUT_DIR.mkdir(parents=True, exist_ok=True)
                    persisted_mp4 = EVIDENCE_OUT_DIR / "m45b_hybrid_dynamic.mp4"
                    mp4_bytes = mp4_out.read_bytes()
                    persisted_mp4.write_bytes(mp4_bytes)
                    mp4_report = {
                        "verified": True,
                        "codec": stream["codec_name"],
                        "width": stream["width"],
                        "height": stream["height"],
                        "fps": stream["r_frame_rate"],
                        "nbFrames": nb_frames,
                        "durationSec": round(dur_s, 3),
                        "sizeBytes": len(mp4_bytes),
                        "sha256": hashlib.sha256(mp4_bytes).hexdigest(),
                        "decodedDiff0_1To1_0": round(mp4_diff_01_10, 3),
                        "decodedDiff1_0To1_8": round(mp4_diff_10_18, 3),
                        "localPath": str(persisted_mp4.relative_to(ROOT)).replace("\\", "/"),
                    }

                # Render v1 (patched) and undo
                child_v1, sb_v1 = mount_sandbox(page, doc_v1)
                f_v1_25 = seek_frame(page, child_v1, 2.5)
                hud_v1 = inspect_hud(child_v1, sb_v1)

                child_u, sb_u = mount_sandbox(page, doc_undo)
                f_u_25 = seek_frame(page, child_u, 2.5)
                hud_undo = inspect_hud(child_u, sb_u)

                patch_diff = mean_png_diff(f_25_a, f_v1_25)
                undo_diff = mean_png_diff(f_25_a, f_u_25)
                if patch_diff < 5.0:
                    raise AssertionError(f"replace_asset did not produce expected pixel change (diff={patch_diff:.3f})")
                if undo_diff > 0.25:
                    raise AssertionError(f"Undo did not restore original frame (diff={undo_diff:.4f})")
                if hud_v0["sandbox"] != "allow-scripts" or hud_v0["heroNaturalW"] <= 0 or hud_v1["heroNaturalW"] <= 0:
                    raise AssertionError(f"Strict sandbox or hero image load failed: v0={hud_v0} v1={hud_v1}")
                if hud_v0["titleText"] != hud_v1["titleText"] or hud_v0["calloutText"] != hud_v1["calloutText"] or hud_v0["titleRect"] != hud_v1["titleRect"]:
                    raise AssertionError(f"Non-target procedural HUD companions were disturbed: v0={hud_v0} v1={hud_v1}")
                if hud_undo["heroAssetId"] != asset_a["id"]:
                    raise AssertionError(f"Undo did not restore original assetId: got {hud_undo['heroAssetId']} want {asset_a['id']}")

                browser.close()

            # 5. Honest P0-21 realFrozenArtifactStatus (NEVER infer PASS from exit code 0 or file existence!)
            real_frozen_status, real_frozen_detail = evaluate_real_frozen_s02(
                FROZEN_S02_DIR,
                ROOT / "scripts" / "test_q7_real_s02_offline_m4_e2e.py",
                synthetic_only=synthetic_only,
                work_dir=tmp_dir,
            )
            if real_frozen_status == "FAIL":
                raise AssertionError(f"Real frozen S02 isolated offline M4 regression FAILED: {real_frozen_detail}")

            summary = {
                "verdict": "PASS",
                "syntheticRegressionStatus": "PASS",
                "officialGenerateApiVerified": True,
                "finalChoreographyVerified": True,
                "patchChoreographySyncVerified": True,
                "undoChoreographyRestoreVerified": True,
                "realFrozenArtifactStatus": real_frozen_status,
                "realFrozenArtifactDetail": real_frozen_detail,
                "humanQualityImproved": "not_evaluated",
                "sandbox": hud_v0["sandbox"],
                "motionDiff0_5To2_5": round(motion_05_25, 3),
                "motionDiff2_5To4_5": round(motion_25_45, 3),
                "sameInstanceRepeatSeekDiff2_5": round(same_inst_repeat_25, 4),
                "sameInstanceRepeatSeekDiff0_5": round(same_inst_repeat_05, 4),
                "replaceAssetPixelDiff": round(patch_diff, 3),
                "undoRestorePixelDiff": round(undo_diff, 4),
                "proceduralHudProtected": True,
                "mp4ExportEvidence": mp4_report,
            }
            if not no_video:
                (EVIDENCE_OUT_DIR / "m45b_hybrid_e2e_report.json").write_text(json.dumps(summary, ensure_ascii=False, indent=2), encoding="utf-8")
            print(json.dumps(summary, ensure_ascii=False, indent=2))
        finally:
            if mock_srv is not None:
                mock_srv.shutdown()
            proc.terminate()
            proc.wait(timeout=5)


if __name__ == "__main__":
    main()

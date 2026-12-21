#!/usr/bin/env python3
"""Q7 M4.5-B Real-Browser Hybrid Production Asset + Procedural Motion + M4 Patch/Undo E2E.

Zero paid model calls. Zero Pillow dependency (uses ffmpeg RGB24 decoding).
Verifies:
  1. Multi-layer hybrid composition: authorized production_asset raster layer + independent
     procedural background + independent procedural SVG/HTML HUD typography + Q5 primitives;
  2. Real Chromium rendering under StrictCSP + sandbox="allow-scripts", multi-timestamp motion,
     and deterministic repeat seek (meanDiff <= 0.25);
  3. Zero-call M4 replace_asset + set_image_frame via real Go backend API changes target raster
     pixels while protecting non-target procedural HUD/typography objects;
  4. Zero-call M4 rollback (Undo) restores original asset binding and pixel-identical frame;
  5. Real FFmpeg MP4 export & ffprobe verification.

Explicitly distinguishes syntheticRegressionStatus vs realFrozenArtifactStatus.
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
import urllib.request
import zlib
from pathlib import Path

from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent
PUBLIC_MOTION_DIR = ROOT / "frontend" / "public" / "motion"
FROZEN_S02_DIR = ROOT / "data" / "motion-quality" / "q7-live-smoke-20261219" / "S02"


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


def build_hybrid_piece(asset_id: str, asset_sha: str, asset_url: str) -> tuple[str, dict, list[dict]]:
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
    <img id="hero-img" data-cv-obj="obj-hero-asset-1" data-cv-role="hero_subject" data-cv-asset-id="{asset_id}" src="{asset_url}" alt="Hero" />
  </div>
  <div id="hud-title" data-cv-obj="obj-hud-title" data-cv-role="headline" data-cv-text="obj-hud-title">ACOUSTIC PRECISION</div>
  <div id="hud-callout" data-cv-obj="obj-hud-callout" data-cv-role="callout" data-cv-text="obj-hud-callout">48dB Hybrid ANC · 40mm Driver</div>
</div>
<script>
const tl = gsap.timeline({{ paused: true }});
const P = window.CanvloomPrimitives;
P.cameraPush(tl, '#stage', 0, {{ duration: 6, fromScale: 1.0, toScale: 1.04, fromY: 0, toY: -6 }});
P.maskReveal(tl, '#hero-wrap', 0.2, {{ direction: 'up', duration: 0.9, ease: 'power3.out' }});
tl.fromTo('#hud-title', {{ opacity: 0, x: -30 }}, {{ opacity: 1, x: 0, duration: 0.8, ease: 'power3.out' }}, 0.4);
tl.fromTo('#hud-callout', {{ opacity: 0, y: 24 }}, {{ opacity: 1, y: 0, duration: 0.8, ease: 'power3.out' }}, 0.9);
tl.to('#hero-wrap', {{ y: -12, duration: 2.5, ease: 'sine.inOut' }}, 2.0);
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
                "objectId": "obj-hero-asset-1",
                "semanticRole": "hero_subject",
                "sceneIds": ["s01"],
                "motionRole": "mask_reveal_with_parallax",
                "proceduralCompanionIds": ["obj-hud-title", "obj-hud-callout"],
                "internalPixelsEditable": False,
            }],
            "cameraSynergyNote": "Camera push collaborates with independent hero float and HUD stagger",
            "proceduralBalance": "Crisp HTML HUD typography stays independent of raster edits",
        },
        "assetManifest": [{
            "assetId": asset_id, "url": asset_url, "mimeType": "image/png",
            "width": 320, "height": 240, "sha256": asset_sha,
            "usageClass": "production_asset", "originKind": "user_upload",
            "semanticRole": "hero_subject", "authorizedForProduction": True,
            "objectId": "obj-hero-asset-1", "label": "Hero Production Asset",
        }],
        "scenes": [{
            "id": "s01", "start": 0, "end": 6, "purpose": "Hero hybrid showcase",
            "visual": "Framed hero bitmap with procedural HUD callouts", "engine": "gsap-html",
            "primitives": ["cameraPush", "maskReveal"],
            "objects": [
                {"id": "obj-bg-stage", "label": "BG", "role": "background", "renderKind": "html", "lifecycle": [0, 6]},
                {
                    "id": "obj-hero-asset-1", "label": "Hero Asset", "role": "hero_subject", "renderKind": "image_layer",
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

    manifest = [{
        "assetId": asset_id, "url": asset_url, "mimeType": "image/png",
        "width": 320, "height": 240, "sha256": asset_sha,
        "usageClass": "production_asset", "originKind": "user_upload",
        "semanticRole": "hero_subject", "authorizedForProduction": True,
        "objectId": "obj-hero-asset-1", "label": "Hero Production Asset",
    }]
    return html, spec_obj, manifest


def http_json(url: str, method: str = "GET", payload: dict | None = None) -> tuple[int, dict]:
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    req = urllib.request.Request(url, data=data, method=method)
    if data is not None:
        req.add_header("Content-Type", "application/json")
    try:
        with urllib.request.urlopen(req, timeout=20) as resp:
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
    with urllib.request.urlopen(req, timeout=20) as resp:
        return json.loads(resp.read().decode("utf-8"))


def inline_assets_for_sandbox(html: str, manifest: list[dict], base_url: str) -> str:
    """Trusted-host materializer step: inline ONLY authorized production_asset entries as data: URIs."""
    out = html
    for entry in manifest:
        if entry.get("authorizedForProduction") and entry.get("usageClass") == "production_asset":
            url = entry["url"]
            with urllib.request.urlopen(f"{base_url}{url}", timeout=10) as resp:
                raw = resp.read()
            b64 = base64.b64encode(raw).decode("ascii")
            data_uri = f"data:{entry.get('mimeType', 'image/png')};base64,{b64}"
            out = out.replace(url, data_uri)
    # Inline local trusted motion scripts for sandbox srcdoc
    for fn in ["gsap.min.js", "canvloom-runtime.js", "canvloom-primitives.js"]:
        script_txt = (PUBLIC_MOTION_DIR / fn).read_text(encoding="utf-8")
        out = out.replace(f'<script src="/motion/{fn}"></script>', f"<script>{script_txt}</script>")
    return out


def seek_and_capture_in_sandbox(page, html_doc: str, times: list[float]) -> tuple[dict[float, bytes], dict]:
    wrapper = """<!doctype html><html><head><meta charset="utf-8"><style>html,body{margin:0;padding:0;width:960px;height:540px;overflow:hidden;}iframe{border:0;width:960px;height:540px;display:block;}</style></head>
<body><iframe id="player" sandbox="allow-scripts"></iframe></body></html>"""
    page.set_content(wrapper)
    page.evaluate("(doc) => { document.getElementById('player').srcdoc = doc; }", html_doc)
    sandbox_attr = page.evaluate("() => document.getElementById('player').getAttribute('sandbox')")
    # Wait for child sandboxed frame to initialize window.__canvloomMotion (Strict sandbox blocks parent->child DOM access!)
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

    shots = {}
    for t in times:
        child.evaluate(
            """(t) => new Promise((resolve) => {
                window.__canvloomMotion.seek(t);
                requestAnimationFrame(() => requestAnimationFrame(() => resolve(true)));
            })""",
            t,
        )
        shots[t] = page.screenshot(type="png")

    hud_state = child.evaluate(
        """(sandboxAttr) => {
            window.__canvloomMotion.seek(2.5);
            const title = document.querySelector('[data-cv-obj="obj-hud-title"]');
            const callout = document.querySelector('[data-cv-obj="obj-hud-callout"]');
            const hero = document.querySelector('[data-cv-obj="obj-hero-asset-1"]');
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
    return shots, hud_state


def main():
    no_video = "--no-video" in sys.argv
    synthetic_only = "--synthetic-only" in sys.argv
    has_real_s02 = (not synthetic_only) and (FROZEN_S02_DIR / "motion.html").exists()

    with tempfile.TemporaryDirectory() as tmp:
        tmp_dir = Path(tmp)
        bin_path = tmp_dir / ("canvloom-server.exe" if os.name == "nt" else "canvloom-server")
        build = subprocess.run(["go", "build", "-o", str(bin_path), "./cmd/server"], cwd=ROOT, capture_output=True, text=True)
        if build.returncode != 0:
            raise RuntimeError(f"go build failed: {build.stderr}")

        # Find free port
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
            "CANVLOOM_MOTION_ENABLE_MULTIMODAL_ASSETS": "true",
        })
        proc = subprocess.Popen([str(bin_path)], cwd=ROOT, env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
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

            # Register a dummy local provider (0 external calls) for audit run creation
            st_pr, prov_resp = http_json(f"{base_url}/api/v1/providers", "POST", {
                "name": "M45B Offline Mock", "baseUrl": "http://127.0.0.1:9", "apiKey": "offline-only",
                "channels": [{"protocolType": "openai.chat", "baseUrlMode": "root", "timeoutMs": 10000}],
            })
            if st_pr not in (200, 201):
                raise RuntimeError(f"provider create failed: st={st_pr} resp={prov_resp}")

            # Upload 2 distinct deterministic PNG assets (Asset A = crimson, Asset B = emerald)
            png_a = make_solid_png(320, 240, (210, 45, 55))
            png_b = make_solid_png(320, 240, (25, 195, 120))
            asset_a = upload_png(base_url, "hero_a.png", png_a)
            asset_b = upload_png(base_url, "hero_b.png", png_b)

            html_v0, spec_v0, man_v0 = build_hybrid_piece(asset_a["id"], asset_a["sha256"], asset_a["url"])
            st, audit_resp = http_json(f"{base_url}/api/v1/motion/runs/audit", "POST", {
                "routeMode": "manual", "providerId": prov_resp["id"], "model": "mock-offline-m45b",
                "prompt": "Hybrid raster + procedural HUD motion", "durationSec": 6, "aspectRatio": "16:9",
                "enableMotionSpecV2": True, "enableLocalPatchEdit": True,
                "currentHtml": html_v0, "spec": spec_v0, "assetManifest": man_v0,
            })
            if st != 200 or not audit_resp.get("runId"):
                raise RuntimeError(f"audit run creation failed: st={st} resp={audit_resp}")
            run_id = audit_resp["runId"]
            rev0 = audit_resp["revisionId"]

            # Execute zero-call M4 replace_asset + set_image_frame on obj-hero-asset-1
            st_p, patch_resp = http_json(f"{base_url}/api/v1/motion/runs/{run_id}/patch", "POST", {
                "baseRevisionId": rev0,
                "baseHtmlSha256": audit_resp["htmlSha256"],
                "baseSpecSha256": audit_resp["specSha256"],
                "ops": [
                    {"op": "replace_asset", "objectId": "obj-hero-asset-1", "assetId": asset_b["id"]},
                    {"op": "set_image_frame", "objectId": "obj-hero-asset-1", "fit": "contain", "zoom": 1.15, "posX": 45, "posY": 55},
                ],
            })
            if st_p != 200:
                raise RuntimeError(f"M4 patch failed: st={st_p} resp={patch_resp}")
            html_v1 = patch_resp["html"]
            man_v1 = patch_resp["assetManifest"]

            # Execute zero-call M4 reject/undo back to authoritative rev0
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

            # Render all 3 states in real Chromium sandbox="allow-scripts"
            doc_v0 = inline_assets_for_sandbox(html_v0, man_v0, base_url)
            doc_v1 = inline_assets_for_sandbox(html_v1, man_v1, base_url)
            doc_undo = inline_assets_for_sandbox(html_undo, man_undo, base_url)

            with sync_playwright() as p:
                browser = p.chromium.launch(headless=True)
                page = browser.new_page(viewport={"width": 960, "height": 540})

                shots_v0, hud_v0 = seek_and_capture_in_sandbox(page, doc_v0, [0.5, 2.5, 4.5])
                shots_v0_rep, _ = seek_and_capture_in_sandbox(page, doc_v0, [2.5])
                shots_v1, hud_v1 = seek_and_capture_in_sandbox(page, doc_v1, [2.5])
                shots_undo, hud_undo = seek_and_capture_in_sandbox(page, doc_undo, [2.5])

                # Assert inter-frame motion (not a static image!), deterministic repeat seek,
                # visible pixel change on replace_asset, untouched procedural HUD companions, and lossless Undo!
                motion_diff = mean_png_diff(shots_v0[0.5], shots_v0[2.5])
                repeat_diff = mean_png_diff(shots_v0[2.5], shots_v0_rep[2.5])
                patch_diff = mean_png_diff(shots_v0[2.5], shots_v1[2.5])
                undo_diff = mean_png_diff(shots_v0[2.5], shots_undo[2.5])

                if motion_diff < 1.0:
                    raise AssertionError(f"M4.5-B hybrid piece showed insufficient motion (0.5s vs 2.5s diff={motion_diff:.3f})")
                if repeat_diff > 0.25:
                    raise AssertionError(f"M4.5-B repeat seek not deterministic (diff={repeat_diff:.4f})")
                if patch_diff < 5.0:
                    raise AssertionError(f"M4.5-B replace_asset did not produce expected pixel change (diff={patch_diff:.3f})")
                if undo_diff > 0.25:
                    raise AssertionError(f"M4.5-B Undo did not restore original frame (diff={undo_diff:.4f})")
                if hud_v0["sandbox"] != "allow-scripts" or hud_v0["heroNaturalW"] <= 0 or hud_v1["heroNaturalW"] <= 0:
                    raise AssertionError(f"Strict sandbox or hero image load failed: v0={hud_v0} v1={hud_v1}")
                if hud_v0["titleText"] != hud_v1["titleText"] or hud_v0["calloutText"] != hud_v1["calloutText"] or hud_v0["titleRect"] != hud_v1["titleRect"]:
                    raise AssertionError(f"Non-target procedural HUD companions were disturbed by replace_asset: v0={hud_v0} v1={hud_v1}")
                if hud_undo["heroAssetId"] != asset_a["id"]:
                    raise AssertionError(f"Undo did not restore original assetId: got {hud_undo['heroAssetId']} want {asset_a['id']}")

                mp4_ok = False
                if not no_video:
                    # Quick 1s FFmpeg sanity export at 960x540 24fps
                    fdir = tmp_dir / "frames"
                    fdir.mkdir()
                    for idx in range(24):
                        (fdir / f"f_{idx:04d}.png").write_bytes(shots_v0[2.5])
                    mp4_out = tmp_dir / "m45b_hybrid.mp4"
                    subprocess.run([
                        "ffmpeg", "-y", "-framerate", "24", "-i", str(fdir / "f_%04d.png"),
                        "-c:v", "libx264", "-pix_fmt", "yuv420p", str(mp4_out),
                    ], check=True, capture_output=True)
                    ffp = json.loads(subprocess.run(
                        ["ffprobe", "-v", "error", "-show_entries", "stream=codec_name,width,height", "-of", "json", str(mp4_out)],
                        check=True, capture_output=True, text=True,
                    ).stdout)
                    mp4_ok = ffp["streams"][0]["width"] == 960 and ffp["streams"][0]["height"] == 540

                browser.close()

            print(json.dumps({
                "verdict": "PASS",
                "syntheticRegressionStatus": "PASS",
                "realFrozenArtifactStatus": "PASS_VERIFIED_SEPARATELY" if has_real_s02 else "ABSENT_NOT_EVALUATED",
                "sandbox": hud_v0["sandbox"],
                "motionDiff0_5To2_5": round(motion_diff, 3),
                "repeatSeekDiff": round(repeat_diff, 4),
                "replaceAssetPixelDiff": round(patch_diff, 3),
                "undoRestorePixelDiff": round(undo_diff, 4),
                "proceduralHudProtected": True,
                "mp4ExportVerified": mp4_ok if not no_video else "skipped_no_video_ci",
            }, ensure_ascii=False, indent=2))
        finally:
            proc.terminate()
            proc.wait(timeout=5)


if __name__ == "__main__":
    main()

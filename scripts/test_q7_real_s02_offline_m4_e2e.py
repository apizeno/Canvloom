#!/usr/bin/env python3
"""P0-14 Real S02 Offline Isolated Browser + M4 + FFmpeg E2E Regression (0 Paid Calls).

Reads the frozen first-round real S02 artifacts (motion.html, spec.json, asset_manifest.json,
and the real 1672x941 gpt-image-2-codex PNG) in strictly READ-ONLY mode, imports the real PNG
into an isolated temporary Canvloom instance, replays the exact real S02 Spec + HTML through
production /api/v1/motion/generate (triggering P0-14 ReconcileProductionAssetObjects), and
verifies the full zero-LLM M4 cycle:
  reconcile -> replace_asset -> set_image_frame -> 3-timestamp action='verify' -> FFmpeg MP4 -> undo -> FFmpeg MP4.

In CI where local gitignored data/ artifacts are absent, exits 0 with explicit SKIPPED status
(never conflating skipped real-artifact regression with passed Mock regression).
"""

from __future__ import annotations

import argparse
import http.server
import json
import os
import shutil
import subprocess
import sys
import tempfile
import threading
import uuid
from pathlib import Path
from typing import Any

from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "scripts"))

import run_q7_live_smoke as smoke  # noqa: E402

FROZEN_S02_DIR = ROOT / "data" / "motion-quality" / "q7-live-smoke-20261219" / "S02"
OUT_EVIDENCE_DIR = ROOT / "data" / "motion-quality" / "q7-real-s02-offline-m4-evidence"


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="P0-14 Real S02 Offline Isolated M4 E2E")
    parser.add_argument("--report-out", default="", help="Optional per-run unique JSON report output path (P0-21)")
    parser.add_argument("--run-nonce", default="", help="Optional per-run nonce echoed into report JSON (P0-21)")
    args = parser.parse_args(argv)
    run_nonce = args.run_nonce.strip() or uuid.uuid4().hex
    report_out_path = Path(args.report_out).resolve() if args.report_out.strip() else None

    def write_per_run_report(payload: dict[str, Any]) -> None:
        if report_out_path is not None:
            report_out_path.parent.mkdir(parents=True, exist_ok=True)
            smoke.atomic_write_json(report_out_path, payload)

    html_path = FROZEN_S02_DIR / "motion.html"
    spec_path = FROZEN_S02_DIR / "spec.json"
    manifest_path = FROZEN_S02_DIR / "asset_manifest.json"
    asset_files = list((FROZEN_S02_DIR / "assets").glob("*.png")) if (FROZEN_S02_DIR / "assets").is_dir() else []

    if not (html_path.is_file() and spec_path.is_file() and manifest_path.is_file() and asset_files):
        skip_payload = {
            "status": "SKIPPED_LOCAL_FROZEN_ARTIFACT_ABSENT",
            "verdict": "NOT_EVALUATED",
            "runNonce": run_nonce,
            "reason": f"Frozen real S02 artifacts not present under {FROZEN_S02_DIR} (expected in CI)",
        }
        write_per_run_report(skip_payload)
        print(json.dumps(skip_payload, ensure_ascii=False))
        return 0

    real_html = html_path.read_text(encoding="utf-8")
    real_spec_raw = spec_path.read_text(encoding="utf-8")
    real_manifest = json.loads(manifest_path.read_text(encoding="utf-8"))
    orig_asset_id = real_manifest[0]["assetId"]
    real_png_bytes = asset_files[0].read_bytes()

    if OUT_EVIDENCE_DIR.exists():
        shutil.rmtree(OUT_EVIDENCE_DIR)
    OUT_EVIDENCE_DIR.mkdir(parents=True, exist_ok=True)

    tmp_work = Path(tempfile.mkdtemp(prefix="canvloom-q7-real-s02-m4-"))
    bin_path = tmp_work / ("canvloom-server.exe" if os.name == "nt" else "canvloom-server")
    print("[Real-S02-Offline-M4] Building Go server binary...")
    subprocess.run(["go", "build", "-o", str(bin_path), "./cmd/server"], cwd=ROOT, check=True)
    print("[Real-S02-Offline-M4] Building isolated Q7ProductionHarness bundle...")
    harness_dist = smoke.build_harness_dist(tmp_work / "harness-dist")

    mock_server = None
    server_proc = None
    server_log = None
    try:
        data_dir = tmp_work / "iso-data"
        data_dir.mkdir(parents=True, exist_ok=True)
        server_proc, server_log, base_url = smoke.start_canvloom_server(
            bin_path, data_dir, harness_dist, OUT_EVIDENCE_DIR / "server.log", enable_q7_env=True
        )

        # Strip injected runtime/CSP wrapper if present so orchestrator wraps cleanly as fresh LLM output
        import base64
        import re
        clean_real_html = re.sub(r"<meta http-equiv=\"Content-Security-Policy\"[^>]*>\s*", "", real_html)
        clean_real_html = re.sub(r"<script src=\"/motion/[^\"]+\"></script>\s*", "", clean_real_html)
        real_png_b64 = base64.b64encode(real_png_bytes).decode("ascii")

        replay_calls = {"n": 0, "img": 0}

        class ReplayHandler(http.server.BaseHTTPRequestHandler):
            def log_message(self, format, *args):
                return

            def do_POST(self):
                length = int(self.headers.get("Content-Length", "0"))
                raw_body = self.rfile.read(length).decode("utf-8", errors="replace")
                if "/images/generations" in self.path:
                    replay_calls["img"] += 1
                    out = json.dumps({
                        "model": "gpt-image-2-codex-offline-replay",
                        "output_format": "png",
                        "usage": {"input_tokens": 125, "output_tokens": 515, "total_tokens": 640},
                        "data": [{"b64_json": real_png_b64}],
                    }).encode("utf-8")
                    self.send_response(200)
                    self.send_header("Content-Type", "application/json")
                    self.send_header("Content-Length", str(len(out)))
                    self.end_headers()
                    self.wfile.write(out)
                    return

                replay_calls["n"] += 1
                # Call 1 = Planning -> return EXACT frozen real S02 spec.json (which omits obj-hero-asset-1!)
                # Call 2 = Implementing -> return EXACT frozen real S02 motion.html with the local temp assetId
                if replay_calls["n"] == 1:
                    content = real_spec_raw
                else:
                    body = json.loads(raw_body or "{}")
                    joined = "\n".join(str(m.get("content", "")) for m in body.get("messages", []))
                    local_aid = orig_asset_id
                    m_aid = re.search(r'assetId="(ast_[^"]+)"', joined)
                    if m_aid:
                        local_aid = m_aid.group(1)
                    content = clean_real_html.replace(orig_asset_id, local_aid)
                chunk = json.dumps({
                    "id": "chatcmpl-real-s02-replay",
                    "model": "offline-replay-real-s02",
                    "choices": [{"delta": {"content": content}, "finish_reason": "stop"}],
                    "usage": {"prompt_tokens": 100, "completion_tokens": 200, "total_tokens": 300},
                })
                raw = f"data: {chunk}\n\ndata: [DONE]\n\n".encode("utf-8")
                self.send_response(200)
                self.send_header("Content-Type", "text/event-stream")
                self.send_header("Content-Length", str(len(raw)))
                self.end_headers()
                self.wfile.write(raw)

        mock_server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), ReplayHandler)
        mock_port = int(mock_server.server_address[1])
        threading.Thread(target=mock_server.serve_forever, daemon=True).start()

        st_p, prov = smoke.http_json(
            f"{base_url}/api/v1/providers",
            method="POST",
            payload={
                "name": "Offline Real S02 Replay",
                "baseUrl": f"http://127.0.0.1:{mock_port}",
                "apiKey": "offline-key",
                "channels": [
                    {"protocolType": "openai.chat", "baseUrlMode": "root", "timeoutMs": 30000},
                    {"protocolType": "openai.images.generate", "baseUrlMode": "root", "timeoutMs": 30000},
                ],
            },
        )
        assert st_p in (200, 201), f"create replay provider failed: {st_p} {prov}"

        # Replay real S02 through exact Q7-B path (local offline replay of frozen 1672x941 PNG, 0 paid calls)
        st_g, gen_resp = smoke.http_json(
            f"{base_url}/api/v1/motion/generate",
            method="POST",
            payload={
                "prompt": smoke.PROMPTS["S02"],
                "aspectRatio": "16:9",
                "durationSec": 8,
                "language": "zh",
                "mode": "standard",
                "routeMode": "manual",
                "providerId": prov["id"],
                "model": "offline-replay-real-s02",
                "disableQualityLoop": True,
                "enableMotionSpecV2": True,
                "enableLocalPatchEdit": True,
                "enableMultimodalAssets": True,
                "authorizeImageGeneration": True,
                "maxImageCalls": 1,
                "imageRouteMode": "manual",
                "imageProviderId": prov["id"],
                "imageModel": "gpt-image-2-codex-offline-replay",
            },
            timeout=60,
        )
        assert st_g == 200, f"replay generate failed ({st_g}): {gen_resp}"
        smoke.atomic_write_json(OUT_EVIDENCE_DIR / "reconciled_generate_response.json", gen_resp)

        # Verify P0-14 conservative reconciliation on real S02!
        q7_rep = gen_resp.get("q7Report") or {}
        prod_ev = q7_rep.get("productionAssetEvidence") or {}
        assert prod_ev.get("plannedInSpec") is False, f"Expected real S02 Spec plannedInSpec=False, got {prod_ev}"
        assert prod_ev.get("reconciledIntoSpec") is True, f"Expected P0-14 reconciliation on real S02, got {prod_ev}"
        assert prod_ev.get("editableImageLayerReady") is True, f"Expected editableImageLayerReady=True, got {prod_ev}"
        assert prod_ev.get("editableImageLayerObjectId") == "obj-hero-asset-1", prod_ev
        assert "conservative props [replace_asset, set_image_frame]" in (prod_ev.get("reconciliationDegradedNote") or ""), prod_ev

        # Verify browser render (BEFORE) + full M4 cycle (replace_asset + set_image_frame + 3-timestamp verify + FFmpeg + undo)
        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            page = browser.new_page(viewport={"width": 1280, "height": 800})
            page.goto(f"{base_url}/?__q7_harness=1", wait_until="domcontentloaded")
            page.wait_for_function("() => Boolean(window.__Q7_PROD_HARNESS__)", timeout=20000)

            orig_dir = OUT_EVIDENCE_DIR / "before_original"
            orig_dir.mkdir(parents=True, exist_ok=True)
            print("[Real-S02-Offline-M4] Rendering BEFORE original real S02 + exporting MP4...")
            before_render = smoke.render_and_export_in_browser(
                base_url, page, gen_resp["html"], gen_resp.get("assetManifest") or [], 8, orig_dir, "RealS02_Original", "original.mp4"
            )
            assert before_render["renderStatus"] == "VALID", f"BEFORE render invalid: {before_render}"

            print("[Real-S02-Offline-M4] Executing zero-LLM M4 cycle (replace_asset + set_image_frame + 3-ts verify + MP4 + undo)...")
            m4_res = smoke.run_m4_edit_on_s02(
                base_url,
                page,
                gen_resp,
                orig_dir,
                OUT_EVIDENCE_DIR / "m4_cycle",
                frame_zoom=1.0,
                probe_times=[0.9, 1.8, 3.2],
            )
            browser.close()

        summary: dict[str, Any] = {
            "status": m4_res["status"],
            "verdict": "PASS" if m4_res["status"] == "PASS" else "FAIL",
            "runNonce": run_nonce,
            "frozenSourceDir": str(FROZEN_S02_DIR),
            "originalS02AssetSha256": smoke.sha256_bytes(real_png_bytes),
            "reconciliation": {
                "plannedInSpec": prod_ev.get("plannedInSpec"),
                "reconciledIntoSpec": prod_ev.get("reconciledIntoSpec"),
                "editableImageLayerReady": prod_ev.get("editableImageLayerReady"),
                "editableImageLayerObjectId": prod_ev.get("editableImageLayerObjectId"),
                "reconciliationDegradedNote": prod_ev.get("reconciliationDegradedNote"),
            },
            "beforeMp4": before_render["mp4"],
            "beforeRepeatSeekDiff": before_render["repeatSeekDiffAt3_2s"],
            "m4": m4_res,
            "paidModelCalls": 0,
        }
        smoke.atomic_write_json(OUT_EVIDENCE_DIR / "real_s02_offline_m4_summary.json", summary)
        write_per_run_report(summary)
        print(json.dumps({
            "status": summary["status"],
            "targetObjectId": m4_res.get("targetObjectId"),
            "verifyRolledBack": m4_res.get("verifyRolledBack"),
            "pixelDiffOrigVsPatchedAt3_2s": m4_res.get("pixelDiffOrigVsPatchedAt3_2s"),
            "pixelDiffOrigVsUndoAt3_2s": m4_res.get("pixelDiffOrigVsUndoAt3_2s"),
            "beforeMp4Sha256": before_render["mp4"].get("sha256"),
            "patchedMp4Sha256": (m4_res.get("patchedRender") or {}).get("mp4", {}).get("sha256"),
            "undoMp4Sha256": (m4_res.get("undoRender") or {}).get("mp4", {}).get("sha256"),
            "evidenceDir": str(OUT_EVIDENCE_DIR),
        }, ensure_ascii=False, indent=2))
        assert m4_res["status"] == "PASS", f"Real S02 offline M4 cycle did not pass: {m4_res}"
        return 0
    finally:
        if server_proc is not None:
            server_proc.terminate()
            try:
                server_proc.wait(timeout=5)
            except Exception:
                server_proc.kill()
        if server_log is not None:
            server_log.close()
        if mock_server is not None:
            mock_server.shutdown()
            mock_server.server_close()
        shutil.rmtree(tmp_work, ignore_errors=True)


if __name__ == "__main__":
    raise SystemExit(main())

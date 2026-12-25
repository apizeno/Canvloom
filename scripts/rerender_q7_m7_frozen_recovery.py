#!/usr/bin/env python3
"""Canvloom Q7 — Zero-Paid Offline Re-Render Recovery for Frozen M7 Samples.

Reads untouched frozen HTML, MotionSpec, and AssetManifest from:
  data/motion-quality/q7-m7-live-20261221/
and re-renders A1, A2, B1, B2, C1, C2 through the P0-29 fixed production
render chain (Q7ProductionHarness -> sandboxMaterializer -> canvloom-runtime.js
-> canvloom-three-bridge.js -> motionExporter.ts -> FFmpeg) with P0-30 validity
gates (real deterministic seek, viewport geometry audit, WebGL runtime check).

Zero paid model calls. Never modifies frozen source HTML or original scores.
C3 remains NOT_RENDERED honestly because no accepted HTML exists.
"""

from __future__ import annotations

import json
import os
import shutil
import subprocess
import sys
import tempfile
from datetime import datetime, timezone
from pathlib import Path

from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "scripts"))

from run_q7_m7_live_eval import (  # noqa: E402
    _NO_PROXY_OPENER,
    build_harness_dist,
    evaluate_runtime_validity,
    ffprobe_and_keyframes,
    sha256_file,
    start_server,
)

FROZEN_ROOT = ROOT / "data" / "motion-quality" / "q7-m7-live-20261221"
RECOVERY_ROOT = ROOT / "data" / "motion-quality" / "q7-m7-render-recovery"


def main() -> int:
    if not FROZEN_ROOT.is_dir():
        raise RuntimeError(f"Missing frozen M7 directory: {FROZEN_ROOT}")
    RECOVERY_ROOT.mkdir(parents=True, exist_ok=True)

    tmp_work = Path(tempfile.mkdtemp(prefix="canvloom-m7-recovery-"))
    server_proc = None
    server_log = None
    try:
        bin_path = tmp_work / ("canvloom-server.exe" if os.name == "nt" else "canvloom-server")
        subprocess.run(["go", "build", "-o", str(bin_path), "./cmd/server"], cwd=ROOT, check=True)
        harness_dist = build_harness_dist(tmp_work / "harness-dist")
        server_proc, server_log, base_url = start_server(
            bin_path, ROOT / "data", harness_dist, RECOVERY_ROOT / "server.log", live_mode=True
        )

        samples = [
            ("A1", "A", "Q7-OFF", False),
            ("A2", "A", "Q7-A_native_styleframe_reuse", False),
            ("B1", "B", "Q7-OFF", False),
            ("B2", "B", "Q7-B_production_asset_reuse", False),
            ("C1", "C", "Q7-OFF", False),
            ("C2", "C", "M45C1_three_hybrid_autonomous", True),
            ("C3", "C", "M45C2_three_plus_real_blender_glb", True),
        ]

        summary_items: list[dict] = []
        with sync_playwright() as p:
            browser = p.chromium.launch(
                headless=True,
                args=["--use-gl=angle", "--use-angle=swiftshader", "--enable-unsafe-swiftshader"],
            )
            page = browser.new_context(viewport={"width": 1280, "height": 800}).new_page()
            page.goto(f"{base_url}/?__q7_harness=1", wait_until="networkidle")

            for sid, grp, cond, expect_three in samples:
                src_dir = FROZEN_ROOT / sid
                out_dir = RECOVERY_ROOT / sid
                out_dir.mkdir(parents=True, exist_ok=True)
                html_path = src_dir / "motion.html"
                orig_mp4 = src_dir / "export.mp4"
                manifest_path = src_dir / "asset_manifest.json"

                if not html_path.is_file():
                    rec = {
                        "sampleId": sid,
                        "group": grp,
                        "condition": cond,
                        "renderStatus": "NOT_RENDERED",
                        "reason": "no_frozen_html_from_original_run",
                        "originalMp4Sha256": None,
                        "recoveredMp4Sha256": None,
                    }
                    (out_dir / "recovery_evidence.json").write_text(json.dumps(rec, indent=2, ensure_ascii=False), encoding="utf-8")
                    summary_items.append(rec)
                    print(f"[recovery] {sid}: NOT_RENDERED (no frozen HTML)", flush=True)
                    continue

                html_str = html_path.read_text(encoding="utf-8")
                manifest = json.loads(manifest_path.read_text(encoding="utf-8")) if manifest_path.is_file() else []
                orig_sha = sha256_file(orig_mp4) if orig_mp4.is_file() else None

                print(f"[recovery] Re-rendering frozen {sid} ({cond})...", flush=True)
                rt_raw = page.evaluate(
                    """async (a) => await window.__Q7_PROD_HARNESS__.verifyRuntimeAndSeek({
                        html: a.html, assetManifest: a.manifest, durationSec: 8, width: 960, height: 540
                    })""",
                    {"html": html_str, "manifest": manifest},
                )
                rt_val = evaluate_runtime_validity(rt_raw, 960, 540, expect_three=expect_three)

                exp = page.evaluate(
                    """async (a) => await window.__Q7_PROD_HARNESS__.exportVideo({
                        html: a.html, assetManifest: a.manifest, durationSec: 8, title: a.title
                    })""",
                    {"html": html_str, "manifest": manifest, "title": f"m7_recovery_{sid}"},
                )
                mp4_bytes = _NO_PROXY_OPENER.open(f"{base_url}{exp['downloadUrl']}", timeout=60).read()
                rec_mp4 = out_dir / "recovered.mp4"
                rec_mp4.write_bytes(mp4_bytes)
                mp4_meta = ffprobe_and_keyframes(rec_mp4, out_dir / "keyframes", duration_sec=8.0)

                rec = {
                    "sampleId": sid,
                    "group": grp,
                    "condition": cond,
                    "frozenHtmlSha256": sha256_file(html_path),
                    "originalMp4Sha256": orig_sha,
                    "recoveredMp4Sha256": mp4_meta["sha256"],
                    "renderStatus": "RENDERED_OK" if (mp4_meta["validRender"] and rt_val["passed"]) else "INVALID_RENDER",
                    "viewportState": rt_raw.get("viewportState"),
                    "runtimeValidity": rt_val,
                    "mp4": mp4_meta,
                }
                (out_dir / "recovery_evidence.json").write_text(json.dumps(rec, indent=2, ensure_ascii=False), encoding="utf-8")
                summary_items.append(rec)
                vp = rt_raw.get("viewportState") or {}
                print(
                    f"[recovery] {sid}: status={rec['renderStatus']} vpMode={vp.get('mode')} "
                    f"scale={vp.get('scaleX')} seek={rt_val['deterministicSeekStatus']} "
                    f"geom={rt_val['geometryStatus']} three={rt_val['threeRuntimeStatus']}",
                    flush=True,
                )

            browser.close()

        manifest_out = {
            "schemaVersion": "1.0",
            "batchId": "q7-m7-render-recovery",
            "sourceBatchId": "q7-m7-live-20261221",
            "completedAtUtc": datetime.now(timezone.utc).isoformat(),
            "paidModelCallsUsed": 0,
            "frozenHtmlModified": False,
            "items": summary_items,
        }
        (RECOVERY_ROOT / "recovery_manifest.json").write_text(json.dumps(manifest_out, indent=2, ensure_ascii=False), encoding="utf-8")
        print(json.dumps(manifest_out, indent=2, ensure_ascii=False))
        return 0
    finally:
        if server_proc:
            server_proc.terminate()
            try:
                server_proc.wait(timeout=5)
            except Exception:
                server_proc.kill()
        if server_log:
            server_log.close()
        shutil.rmtree(tmp_work, ignore_errors=True)


if __name__ == "__main__":
    raise SystemExit(main())

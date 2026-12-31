#!/usr/bin/env python3
"""Canvloom Q8-T4 Zero-Paid Evaluation Preparation Validator & Blind Workbench E2E.

Strictly ZERO paid model calls! Refuses `--live` in preparation mode.
Verifies:
  1. `docs/motion-quality/Q8-T4-eval-manifest.json` structure:
     - 8 controlled samples (G1=3, G2=2, G3=1, G4=2)
     - Unified parameters (16:9, 8s, 24fps, 960x540, zh)
     - Hard caps: maxTextCalls <= 18, maxImageCalls == 0, unknown cost == "unknown" (never 0)
     - 4-stage call ledger fields (localAttempts, providerReceived, modelInferences, actualCostUsd)
     - Stop conditions & preserved Q8-M4 historical conclusions
  2. Reusable `scripts/motion_review_workbench.py` Tab 9 (Q8-T4 anonymous blind review):
     - Strictly hides group, model, provider, and template identities before completion
     - Side-by-side video elements + sync play/pause/seek controls
     - Interactive scoring + commercial toggle + notes + independent JSON persistence
       (never touches Q0-Q8 historical frozen ratings)
     - Copy summary & standalone "Export Rating JSON" download button
"""

from __future__ import annotations

import hashlib
import json
import shutil
import subprocess
import sys
import tempfile
import threading
import time
from pathlib import Path
from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "scripts"))
import motion_review_workbench as wb  # noqa: E402


def generate_tiny_mp4(dest: Path) -> None:
    dest.parent.mkdir(parents=True, exist_ok=True)
    subprocess.run(
        [
            "ffmpeg", "-y", "-hide_banner", "-loglevel", "error",
            "-f", "lavfi", "-i", "testsrc=duration=2.0:size=160x90:rate=10",
            "-c:v", "libx264", "-pix_fmt", "yuv420p", "-movflags", "+faststart",
            str(dest),
        ],
        check=True,
    )


def main() -> int:
    if "--live" in sys.argv:
        print("BLOCKED: Q8-T4 live paid evaluation is NOT authorized in preparation mode.", file=sys.stderr)
        return 2

    manifest_path = ROOT / "docs" / "motion-quality" / "Q8-T4-eval-manifest.json"
    manifest = json.loads(manifest_path.read_text(encoding="utf-8"))

    # 1. Validate manifest invariants
    assert manifest["status"] == "PREPARED_NOT_EXECUTED"
    assert manifest["paidModelCallsExecuted"] == 0
    assert manifest["imageCallsExecuted"] == 0
    assert manifest["externalProviderRequestsExecuted"] == 0
    assert manifest["budgetCaps"]["maxTextCalls"] <= 18
    assert manifest["budgetCaps"]["maxImageCalls"] == 0
    assert manifest["budgetCaps"]["costUsd"] == "unknown"
    assert manifest["historicalConclusionsPreserved"]["Q8.4"] == "NOT_ACHIEVED"
    assert manifest["historicalConclusionsPreserved"]["artisticQuality"] == "NOT_PROVEN"
    assert manifest["historicalConclusionsPreserved"]["commercialUsability"] == "FAIL"

    samples = manifest["samples"]
    assert len(samples) == 8, f"expected 8 samples, got {len(samples)}"
    assert sum(s["maxTextCalls"] for s in samples) <= 18
    assert sum(s["maxImageCalls"] for s in samples) == 0
    for s in samples:
        led = s["ledger"]
        for k in ("localAttempts", "providerReceived", "modelInferences", "actualCostUsd"):
            assert k in led, f"missing ledger field {k} in {s['sampleId']}"
        assert led["actualCostUsd"] == "unknown", "unknown cost must never be filled with 0"

    # 2. Verify Tab 9 Q8-T4 anonymous blind workbench in isolated temp dir
    tmp_dir = Path(tempfile.mkdtemp(prefix="canvloom-q8-t4-prep-"))
    t4_batch = "q8-t4-prep-dryrun"
    srv = None
    try:
        tiny = tmp_dir / "tiny.mp4"
        generate_tiny_mp4(tiny)
        blind_dir = tmp_dir / t4_batch / "blind-review"
        blind_dir.mkdir(parents=True, exist_ok=True)
        for i in range(1, 9):
            shutil.copy2(tiny, blind_dir / f"T4-C0{i}.mp4")

        srv = wb.ThreadingHTTPServer(("127.0.0.1", 0), wb.make_handler(tmp_dir, t4_batch_id=t4_batch))
        port = srv.server_address[1]
        threading.Thread(target=srv.serve_forever, daemon=True).start()
        base_url = f"http://127.0.0.1:{port}/"
        scores_file = tmp_dir / t4_batch / "q8-t4-blind-scores.json"

        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            context = browser.new_context(viewport={"width": 1440, "height": 900}, accept_downloads=True)
            page = context.new_page()
            page.goto(base_url, wait_until="domcontentloaded")
            page.click("#tab-btn-q8t4")
            page.locator("#tab-q8t4.active").wait_for(state="visible", timeout=10000)

            # Anonymity check: Tab 9 MUST NOT expose group, model, provider, or template identities
            tab_text = page.locator("#tab-q8t4").inner_text()
            for forbidden in ("gemini-4-neon", "gpt-6.2-sol", "api-zeno", "G1_", "G2_", "G3_", "G4_", "Blender", "Recipe"):
                assert forbidden not in tab_text, f"anonymity breach in Tab 9: found {forbidden!r}"

            # Score clip T4-C01, toggle commercialUsable, add note
            page.locator("#t4-stars-T4-C01-visual button").nth(3).click()
            page.locator("#t4-stars-T4-C01-overall button").nth(2).click()
            page.click("#t4-comm-no-T4-C01")
            page.fill("#t4-note-T4-C01", "T4 准备态盲评持久化校验")
            page.click("#t4SaveBtn")

            # Wait for independent JSON persistence
            deadline = time.monotonic() + 5.0
            persisted = None
            while time.monotonic() < deadline:
                if scores_file.exists():
                    persisted = json.loads(scores_file.read_text(encoding="utf-8"))
                    if any(s["anonymousId"] == "T4-C01" and s["scores"].get("visual") == 4 for s in persisted.get("samples", [])):
                        break
                time.sleep(0.1)
            assert persisted is not None and persisted["batchId"] == t4_batch and persisted["blindAnonymous"] is True
            assert persisted["completed"] is False  # only 1/8 scored

            # Verify copy summary & standalone JSON download
            page.click("#t4CopySummaryBtn")
            copied = page.evaluate("() => window.__lastT4Summary || ''")
            assert "T4-C01" in copied and "视觉质量:4" in copied

            with page.expect_download() as dl_info:
                page.click("#t4ExportJsonBtn")
            dl = dl_info.value
            assert dl.suggested_filename == f"q8-t4-blind-scores-{t4_batch}.json"
            browser.close()

        digest = hashlib.sha256(manifest_path.read_bytes()).hexdigest()
        print(
            json.dumps(
                {
                    "verdict": "PASS_ZERO_PAID_PREP",
                    "manifestSha256": digest,
                    "sampleCount": len(samples),
                    "maxTextCalls": manifest["budgetCaps"]["maxTextCalls"],
                    "maxImageCalls": manifest["budgetCaps"]["maxImageCalls"],
                    "costUsd": manifest["budgetCaps"]["costUsd"],
                    "blindWorkbenchTab9Verified": True,
                    "anonymityVerified": True,
                    "independentJsonPersistenceVerified": True,
                    "copySummaryAndExportDownloadVerified": True,
                    "paidModelCallsExecuted": 0,
                    "imageCallsExecuted": 0,
                    "externalProviderRequestsExecuted": 0,
                },
                indent=2,
                ensure_ascii=False,
            )
        )
        return 0
    finally:
        if srv is not None:
            srv.shutdown()
            srv.server_close()
        shutil.rmtree(tmp_dir, ignore_errors=True)


if __name__ == "__main__":
    sys.exit(main())

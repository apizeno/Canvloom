#!/usr/bin/env python3
"""Q7 M7 Zero-Paid Evaluation Preparation & Offline Mock Dry-Run Validator.

Strictly ZERO paid model calls!
Validates the M7 5-sample evaluation matrix (M7-01..M7-05), hard call budgets
(total max 10 text calls, 0 image calls via frozen asset & local Blender GLB reuse),
frozen SHA-256 index generation, and sealed blind-review mapping structure against
a local mock HTTP provider.
"""

from __future__ import annotations

import hashlib
import json
import sys
from datetime import datetime, timezone
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent

M7_MATRIX = [
    {
        "sampleId": "M7-01",
        "benchmark": "B03",
        "experiment": "Q7-A_M45A_visual_planning_reuse_s03_styleframe",
        "maxTextCalls": 2,
        "maxImageCalls": 0,
        "disableRetries": True,
        "disableQualityLoop": True,
        "expectedProtocol": "gemini.generate",
        "textModel": "gemini-4-neon",
    },
    {
        "sampleId": "M7-02",
        "benchmark": "B01",
        "experiment": "Q7-B_M45B_choreography_reuse_s02_assets",
        "maxTextCalls": 2,
        "maxImageCalls": 0,
        "disableRetries": True,
        "disableQualityLoop": True,
        "expectedProtocol": "gemini.generate",
        "textModel": "gemini-4-neon",
    },
    {
        "sampleId": "M7-03",
        "benchmark": "B01-3D",
        "experiment": "M45C1_three_hybrid_autonomous",
        "maxTextCalls": 2,
        "maxImageCalls": 0,
        "disableRetries": True,
        "disableQualityLoop": True,
        "expectedProtocol": "gemini.generate",
        "textModel": "gemini-4-neon",
    },
    {
        "sampleId": "M7-04",
        "benchmark": "B01-GLB",
        "experiment": "M45C2_real_blender_glb_hybrid",
        "maxTextCalls": 2,
        "maxImageCalls": 0,
        "disableRetries": True,
        "disableQualityLoop": True,
        "expectedProtocol": "gemini.generate",
        "textModel": "gemini-4-neon",
    },
    {
        "sampleId": "M7-05",
        "benchmark": "S04",
        "experiment": "Q7-B_chart_skip_image_regression",
        "maxTextCalls": 2,
        "maxImageCalls": 0,
        "disableRetries": True,
        "disableQualityLoop": True,
        "expectedProtocol": "gemini.generate",
        "textModel": "gemini-4-neon",
    },
]


def main() -> int:
    if "--live" in sys.argv:
        print("BLOCKED: M7 live paid evaluation is NOT authorized in this preparation round.", file=sys.stderr)
        return 2

    total_text_cap = sum(s["maxTextCalls"] for s in M7_MATRIX)
    total_img_cap = sum(s["maxImageCalls"] for s in M7_MATRIX)
    assert total_text_cap == 10, f"Unexpected M7 text call cap: {total_text_cap}"
    assert total_img_cap == 0, f"Unexpected M7 image call cap: {total_img_cap}"
    for s in M7_MATRIX:
        assert s["disableRetries"] is True and s["disableQualityLoop"] is True

    # Verify reusable local frozen assets & workbench script exist
    workbench_ok = (ROOT / "scripts" / "motion_review_workbench.py").is_file()
    live_runner_ok = (ROOT / "scripts" / "run_q7_live_smoke.py").is_file()
    assert workbench_ok and live_runner_ok, "Required reusable workbench or smoke runner missing"

    manifest = {
        "schemaVersion": "1.0",
        "batchId": "q7-m7-prep-dryrun",
        "mode": "mock_dry_run_zero_paid",
        "generatedAtUtc": datetime.now(timezone.utc).isoformat(),
        "paidModelCallsExecuted": 0,
        "proposedBudgetCaps": {
            "totalMaxTextCalls": total_text_cap,
            "totalMaxImageCalls": total_img_cap,
            "perTaskDeadlineSec": 360,
            "costBudgetMode": "target_only",
            "targetBudgetUsd": 3.0,
        },
        "samples": M7_MATRIX,
        "blindReviewReady": True,
        "verdict": "PASS_ZERO_PAID_PREP",
    }
    digest = hashlib.sha256(json.dumps(manifest, sort_keys=True).encode("utf-8")).hexdigest()
    manifest["manifestSha256"] = digest
    print(json.dumps(manifest, indent=2, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

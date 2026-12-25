#!/usr/bin/env python3
"""Zero-paid unit tests for P0-21 real-frozen-artifact evidence aggregation.

Verifies that evaluate_real_frozen_s02() NEVER infers PASS from exit code 0 alone and
explicitly separates PASS, NOT_EVALUATED, and FAIL (including stale/missing report rejection).
"""

import json
import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "scripts"))

from test_q7_m45b_hybrid_motion_e2e import evaluate_real_frozen_s02  # noqa: E402


def _make_fake_frozen_dir(base: Path) -> Path:
    d = base / "S02"
    (d / "assets").mkdir(parents=True, exist_ok=True)
    (d / "motion.html").write_text("<html></html>", encoding="utf-8")
    (d / "spec.json").write_text("{}", encoding="utf-8")
    (d / "asset_manifest.json").write_text("[]", encoding="utf-8")
    (d / "assets" / "hero.png").write_bytes(b"\x89PNG\r\n\x1a\n")
    return d


def _parse_flag(cmd: list[str], flag: str) -> str:
    idx = cmd.index(flag)
    return cmd[idx + 1]


def main() -> int:
    with tempfile.TemporaryDirectory() as td:
        tmp = Path(td)
        frozen = _make_fake_frozen_dir(tmp)
        dummy_script = tmp / "dummy.py"

        # 1. PASS: exit 0 + per-run report with matching nonce & PASS status/verdict -> PASS
        def runner_pass(cmd, **kwargs):
            out = Path(_parse_flag(cmd, "--report-out"))
            nonce = _parse_flag(cmd, "--run-nonce")
            out.write_text(json.dumps({"status": "PASS", "verdict": "PASS", "runNonce": nonce}), encoding="utf-8")
            return subprocess.CompletedProcess(cmd, 0, "", "")

        st, det = evaluate_real_frozen_s02(frozen, dummy_script, synthetic_only=False, runner=runner_pass, work_dir=tmp)
        assert st == "PASS", f"expected PASS, got {st} ({det})"

        # 2. SKIP with exit 0 -> MUST map to NOT_EVALUATED (NEVER PASS!)
        def runner_skip(cmd, **kwargs):
            out = Path(_parse_flag(cmd, "--report-out"))
            nonce = _parse_flag(cmd, "--run-nonce")
            out.write_text(json.dumps({
                "status": "SKIPPED_LOCAL_FROZEN_ARTIFACT_ABSENT",
                "verdict": "NOT_EVALUATED",
                "runNonce": nonce,
            }), encoding="utf-8")
            return subprocess.CompletedProcess(cmd, 0, "", "")

        st, det = evaluate_real_frozen_s02(frozen, dummy_script, synthetic_only=False, runner=runner_skip, work_dir=tmp)
        assert st == "NOT_EVALUATED", f"exit 0 SKIP must map to NOT_EVALUATED, got {st} ({det})"

        # 3. Synthetic-only or absent frozen dir -> NOT_EVALUATED
        st, _ = evaluate_real_frozen_s02(frozen, dummy_script, synthetic_only=True, runner=runner_pass, work_dir=tmp)
        assert st == "NOT_EVALUATED", f"synthetic_only must be NOT_EVALUATED, got {st}"
        st, _ = evaluate_real_frozen_s02(tmp / "nonexistent", dummy_script, synthetic_only=False, runner=runner_pass, work_dir=tmp)
        assert st == "NOT_EVALUATED", f"absent dir must be NOT_EVALUATED, got {st}"

        # 4. FAIL: non-zero exit code even if report says PASS -> FAIL
        def runner_nonzero(cmd, **kwargs):
            out = Path(_parse_flag(cmd, "--report-out"))
            nonce = _parse_flag(cmd, "--run-nonce")
            out.write_text(json.dumps({"status": "PASS", "verdict": "PASS", "runNonce": nonce}), encoding="utf-8")
            return subprocess.CompletedProcess(cmd, 1, "", "boom")

        st, _ = evaluate_real_frozen_s02(frozen, dummy_script, synthetic_only=False, runner=runner_nonzero, work_dir=tmp)
        assert st == "FAIL", f"non-zero exit must be FAIL, got {st}"

        # 5. FAIL: exit 0 with missing per-run report -> FAIL (prevents stale/residual file spoofing)
        def runner_no_report(cmd, **kwargs):
            return subprocess.CompletedProcess(cmd, 0, "ok", "")

        st, _ = evaluate_real_frozen_s02(frozen, dummy_script, synthetic_only=False, runner=runner_no_report, work_dir=tmp)
        assert st == "FAIL", f"missing per-run report with exit 0 must be FAIL, got {st}"

        # 6. FAIL: exit 0 with mismatched/stale runNonce -> FAIL
        def runner_stale_nonce(cmd, **kwargs):
            out = Path(_parse_flag(cmd, "--report-out"))
            out.write_text(json.dumps({"status": "PASS", "verdict": "PASS", "runNonce": "stale-old-nonce"}), encoding="utf-8")
            return subprocess.CompletedProcess(cmd, 0, "", "")

        st, _ = evaluate_real_frozen_s02(frozen, dummy_script, synthetic_only=False, runner=runner_stale_nonce, work_dir=tmp)
        assert st == "FAIL", f"stale nonce must be FAIL, got {st}"

    print("PASS: All P0-21 evidence aggregation unit tests passed (PASS / NOT_EVALUATED / FAIL / stale-nonce).")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

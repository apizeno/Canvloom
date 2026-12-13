#!/usr/bin/env python3
"""Offline regression checks for the tracked Motion Q0 deliverables."""

from __future__ import annotations

import json
import re
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]


def read(relative: str) -> str:
    return (ROOT / relative).read_text(encoding="utf-8")


def main() -> int:
    benchmark = json.loads(read("docs/benchmarks/motion_q0.json"))
    assert benchmark["baselineCommit"] == "95592a3403943779755f6af807ec2935e3f146df"
    assert [task["id"] for task in benchmark["tasks"]] == [f"B{i:02d}" for i in range(1, 11)]
    assert all(task["initialSamples"] == 3 for task in benchmark["tasks"][:3])

    report = json.loads(read("docs/motion-quality/Q0-workbench-regression.json"))
    assert len(report["samples"]) == 8
    assert all(sample["render"]["status"] == "succeeded" for sample in report["samples"])
    assert all(sample["render"]["keyframes"] for sample in report["samples"])
    assert report["environment"]["baselineRuntimeMatch"]["gsap.min.js"] is True
    assert report["environment"]["baselineRuntimeMatch"]["canvloom-primitives.js"] is True

    exporter = read("frontend/src/features/motion/motionExporter.ts")
    runtime = read("frontend/public/motion/canvloom-runtime.js")
    assert "iframe.setAttribute('sandbox', 'allow-scripts')" in exporter
    assert not re.search(r"sandbox.{0,40}allow-same-origin", exporter)
    assert "TRUSTED_MOTION_SCRIPTS" in exporter
    assert "setTimeout(finish, 120)" in runtime
    assert "URL.createObjectURL" not in runtime, "opaque-origin capture must not use blob: URLs"
    assert (ROOT / "scripts/test_motion_render_scenarios.py").is_file()

    tracked_report = read("docs/motion-quality/Q0-baseline.md")
    q0_status = re.search(r"Q0[^\n]{0,80}\b(PASS|FAIL|BLOCKED|NOT RUN|EXPERIMENTAL)\b", tracked_report, re.IGNORECASE)
    assert q0_status, "Q0 report must declare an explicit status"
    assert "B01～B03" in tracked_report
    assert not re.search(r"(?i)(authorization:\s*bearer\s+\S+|sk-[a-z0-9]{12,})", tracked_report)

    ignored = ROOT / "data" / "motion-quality" / "q0-archive-540p24"
    assert not ignored.exists() or not any(path.is_relative_to(ROOT / ".git") for path in ignored.rglob("*"))
    print("Motion Q0 tracked-deliverable checks: OK")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

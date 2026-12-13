#!/usr/bin/env python3
"""Check tracked engineering handoff and repository boundary files."""

from __future__ import annotations

import re
import subprocess
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]

REQUIRED_FILES = (
    "AGENTS.md", "CONTRIBUTING.md", ".editorconfig", ".env.example",
    "SECURITY.md", "CODE_OF_CONDUCT.md", "CHANGELOG.md", "ROADMAP.md",
    "Makefile", "docs/development-status.md",
    "docs/engineering/agent-handoff.md",
    "docs/engineering/architecture-overview.md",
    "docs/engineering/engineering-readiness-report.md",
    "docs/roadmap/Canvloom_Engineering_and_Open_Source_Readiness_Roadmap.md",
    "docs/roadmap/Canvloom_Motion_Agent_2.5_Quality_Enhancement_Roadmap.md",
    "scripts/README.md", "scripts/e2e_smoke.py",
    "scripts/test_engineering_readiness.py",
    ".github/pull_request_template.md", ".github/ISSUE_TEMPLATE/bug_report.md",
    ".github/ISSUE_TEMPLATE/feature_request.md",
)


def text(relative: str) -> str:
    return (ROOT / relative).read_text(encoding="utf-8")


def main() -> int:
    missing = [path for path in REQUIRED_FILES if not (ROOT / path).is_file()]
    assert not missing, f"missing engineering files: {missing}"

    status = text("docs/development-status.md")
    handoff = text("docs/engineering/agent-handoff.md")
    q0_status = re.search(r"Q0[\s\S]{0,180}\b(PASS|FAIL|BLOCKED|NOT RUN|EXPERIMENTAL)\b", status, re.IGNORECASE)
    assert q0_status, "development status must declare an explicit Q0 state"
    assert "B01-B03 九次独立真实模型生成" in handoff
    assert "motion-m8-quality-baseline" in handoff

    makefile = text("Makefile")
    for target in ("test", "typecheck", "build", "check", "e2e", "motion-q0"):
        assert re.search(rf"^{target}:", makefile, re.MULTILINE), target

    ignored = text(".gitignore")
    for pattern in ("/data/", "*.mp4", "*.webm", "*.log", ".env"):
        assert pattern in ignored, pattern

    config = text("internal/config/config.go")
    env_example = text(".env.example")
    for key in re.findall(r'getEnv\("(CANVLOOM_[A-Z0-9_]+)"', config):
        assert key in env_example, f"missing config example: {key}"

    tag_result = subprocess.run(
        ["git", "rev-parse", "motion-m8-quality-baseline"], cwd=ROOT,
        text=True, capture_output=True, check=False,
    )
    if tag_result.returncode != 0:
        raise AssertionError("motion-m8-quality-baseline tag is unavailable in this checkout")
    tag = tag_result.stdout.strip()
    assert tag == "95592a3403943779755f6af807ec2935e3f146df"

    tracked = subprocess.check_output(["git", "ls-files"], cwd=ROOT, text=True).splitlines()
    secret_pattern = re.compile(
        r"(?i)(sk-[a-z0-9]{16,}|ghp_[a-z0-9]{20,}|AIza[a-z0-9_-]{20,}|BEGIN (RSA|OPENSSH|EC) PRIVATE KEY)"
    )
    for relative in tracked:
        path = ROOT / relative
        if path.is_file() and path.stat().st_size < 2_000_000:
            assert not secret_pattern.search(path.read_text(encoding="utf-8", errors="ignore")), relative

    print("Engineering readiness tracked-file checks: PASS")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

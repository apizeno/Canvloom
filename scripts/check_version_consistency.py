#!/usr/bin/env python3
"""
Canvloom Unified Version Consistency Checker.

Verifies that the repository root VERSION file is the single source of truth
and that no drifted or duplicate hardcoded versions exist across:
  - VERSION (single source of truth)
  - version_embed.go (Go //go:embed VERSION)
  - internal/version/version.go (no duplicate hardcoded version string)
  - frontend/package.json
  - deploy/Dockerfile (no hardcoded ARG APP_VERSION=<semver>)
  - docs/development-status.md

Optional --release-tag vX.Y.Z mode additionally validates that a release tag
matches v<VERSION> without blocking normal development commits.
"""

from __future__ import annotations

import argparse
import json
import re
import sys
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent
SEMVER_RE = re.compile(r"^\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?$")


def main() -> int:
    parser = argparse.ArgumentParser(description="Verify Canvloom single-source version consistency.")
    parser.add_argument("--release-tag", default=None, help="Optional release tag (e.g. v0.5.0) to validate before publishing")
    args = parser.parse_args()

    errors: list[str] = []

    version_file = REPO_ROOT / "VERSION"
    if not version_file.exists():
        print("FAIL: root VERSION file is missing", file=sys.stderr)
        return 1
    canonical = version_file.read_text(encoding="utf-8").strip()
    if not SEMVER_RE.match(canonical):
        errors.append(f"VERSION contains invalid SemVer: {canonical!r}")

    # 1. version_embed.go embeds VERSION
    embed_path = REPO_ROOT / "version_embed.go"
    if not embed_path.exists() or "//go:embed VERSION" not in embed_path.read_text(encoding="utf-8"):
        errors.append("version_embed.go missing or does not contain //go:embed VERSION")

    # 2. internal/version/version.go must NOT hardcode a separate version string
    go_ver_path = REPO_ROOT / "internal" / "version" / "version.go"
    go_src = go_ver_path.read_text(encoding="utf-8")
    if re.search(r'Version\s*=\s*"\d+\.\d+\.\d+', go_src):
        errors.append("internal/version/version.go must not hardcode a duplicate SemVer (use embedded VERSION)")

    # 3. deploy/Dockerfile must NOT hardcode ARG APP_VERSION=<semver>
    df_src = (REPO_ROOT / "deploy" / "Dockerfile").read_text(encoding="utf-8")
    if re.search(r"ARG\s+APP_VERSION=\d+\.\d+\.\d+", df_src):
        errors.append("deploy/Dockerfile must not hardcode ARG APP_VERSION=<semver>")

    # 4. frontend/package.json
    pkg = json.loads((REPO_ROOT / "frontend" / "package.json").read_text(encoding="utf-8"))
    fe_ver = str(pkg.get("version") or "").strip()
    if fe_ver != canonical:
        errors.append(f"frontend/package.json version ({fe_ver}) != VERSION ({canonical})")

    # 5. docs/development-status.md
    status_src = (REPO_ROOT / "docs" / "development-status.md").read_text(encoding="utf-8")
    ms = re.search(r"Product version:\s*`([^`]+)`", status_src)
    doc_ver = ms.group(1) if ms else ""
    if doc_ver != canonical:
        errors.append(f"docs/development-status.md Product version ({doc_ver}) != VERSION ({canonical})")

    # 6. Optional pre-release tag validation
    if args.release_tag:
        expected_tag = f"v{canonical}"
        if args.release_tag.strip() != expected_tag:
            errors.append(f"--release-tag ({args.release_tag.strip()}) != expected tag ({expected_tag})")

    if errors:
        for e in errors:
            print(f"FAIL: {e}", file=sys.stderr)
        return 1

    print(f"PASS: Single-source VERSION ({canonical}) verified across Go embed, Dockerfile, frontend/package.json, and docs.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

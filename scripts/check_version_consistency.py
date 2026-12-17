#!/usr/bin/env python3
"""
Canvloom Unified Version Consistency Checker.

Verifies that all canonical version declarations stay synchronized with the
repository root VERSION file:
  - VERSION (single source of truth)
  - frontend/package.json
  - internal/version/version.go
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
    parser = argparse.ArgumentParser(description="Verify Canvloom version consistency across backend, frontend, and docs.")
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

    # 1. frontend/package.json
    pkg_path = REPO_ROOT / "frontend" / "package.json"
    pkg = json.loads(pkg_path.read_text(encoding="utf-8"))
    fe_ver = str(pkg.get("version") or "").strip()
    if fe_ver != canonical:
        errors.append(f"frontend/package.json version ({fe_ver}) != VERSION ({canonical})")

    # 2. internal/version/version.go
    go_ver_path = REPO_ROOT / "internal" / "version" / "version.go"
    go_src = go_ver_path.read_text(encoding="utf-8")
    m = re.search(r'Version\s*=\s*"([^"]+)"', go_src)
    go_ver = m.group(1) if m else ""
    if go_ver != canonical:
        errors.append(f"internal/version/version.go Version ({go_ver}) != VERSION ({canonical})")

    # 3. docs/development-status.md
    status_path = REPO_ROOT / "docs" / "development-status.md"
    status_src = status_path.read_text(encoding="utf-8")
    ms = re.search(r"Product version:\s*`([^`]+)`", status_src)
    doc_ver = ms.group(1) if ms else ""
    if doc_ver != canonical:
        errors.append(f"docs/development-status.md Product version ({doc_ver}) != VERSION ({canonical})")

    # 4. Optional pre-release tag validation
    if args.release_tag:
        expected_tag = f"v{canonical}"
        if args.release_tag.strip() != expected_tag:
            errors.append(f"--release-tag ({args.release_tag.strip()}) != expected tag ({expected_tag})")

    if errors:
        for e in errors:
            print(f"FAIL: {e}", file=sys.stderr)
        return 1

    print(f"PASS: Version consistency verified across VERSION, frontend/package.json, internal/version/version.go, and docs/development-status.md ({canonical}).")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

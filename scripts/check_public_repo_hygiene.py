#!/usr/bin/env python3
"""
Canvloom Public Repository Privacy & Hygiene Gate (Zero Paid Calls).

Scans Git-tracked files (and optional extra files via --extra-file) for:
  - P0: Real credentials / API keys / tokens / private keys
  - P1: Maintainer private provider/channel/model UUIDs, private base URLs,
        personal OS user directories / Windows absolute paths, private DB files
  - Never prints raw secret values — only reports file, line number, and category.

Supports exact allowlisting for legitimate open-source docs, sponsor areas,
test fixtures, and explicitly frozen historical evidence indexes.
"""

from __future__ import annotations

import argparse
import json
import re
import subprocess
import sys
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent

BINARY_EXTS = {
    ".png", ".jpg", ".jpeg", ".webp", ".gif", ".ico", ".svg",
    ".mp3", ".wav", ".ogg", ".mp4", ".webm", ".mov",
    ".woff", ".woff2", ".ttf", ".eot", ".glb", ".gltf", ".bin", ".zip", ".gz",
}

FORBIDDEN_TRACKED_FILES = (
    re.compile(r"(^|/)\.env$", re.I),
    re.compile(r"\.(db|sqlite|sqlite3)$", re.I),
    re.compile(r"(^|/)(\.local|docs/private|data/private)/", re.I),
    re.compile(r"unblinding_map_SECRET\.json$", re.I),
)

# Patterns (never print matched values!)
PATTERNS: list[tuple[str, str, re.Pattern[str]]] = [
    ("P0_secret_api_key", "P0", re.compile(r"\b(?:sk-[A-Za-z0-9_-]{16,}|ghp_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|AIza[0-9A-Za-z_-]{30,})\b")),
    ("P0_private_key_block", "P0", re.compile(r"-----BEGIN (?:RSA |EC |OPENSSH |DSA )?PRIVATE KEY-----")),
    ("P1_private_provider_uuid", "P1", re.compile(r"\bprov_[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b", re.I)),
    ("P1_private_channel_uuid", "P1", re.compile(r"\bchan_[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b", re.I)),
    ("P1_private_model_uuid", "P1", re.compile(r"\bmdl_[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b", re.I)),
    ("P1_private_base_url", "P1", re.compile(r"https?://(?:[a-z0-9-]+\.)*apiway\.top\b", re.I)),
    ("P1_windows_user_path", "P1", re.compile(r"[A-Za-z]:\\Users\\[^\\\s\"'`<>]+")),
    ("P1_macos_user_path", "P1", re.compile(r"/Users/(?!example|user|dev|runner)[A-Za-z0-9._-]+/")),
]

# Exact allowlisted files/lines for synthetic test fixtures or self-test patterns
ALLOWLIST_FILES = {
    "scripts/check_public_repo_hygiene.py",
    "scripts/test_public_repo_hygiene.py",
}

# Frozen historical Q0-Q5 SHA-256 baseline indexes protected by immutable-evidence rules
# (flagged as informational in --audit mode, never silently deleted without maintainer sign-off)
FROZEN_HISTORICAL_EXCEPTIONS: set[str] = set()


def git_ls_files(ref: str | None = None) -> list[str]:
    if ref:
        out = subprocess.check_output(["git", "ls-tree", "-r", "--name-only", ref], cwd=str(REPO_ROOT))
    else:
        out = subprocess.check_output(["git", "ls-files"], cwd=str(REPO_ROOT))
    return [line.strip() for line in out.decode("utf-8", errors="ignore").splitlines() if line.strip()]


def read_file_text(rel_path: str, ref: str | None = None) -> str | None:
    if Path(rel_path).suffix.lower() in BINARY_EXTS:
        return None
    if ref:
        try:
            raw = subprocess.check_output(["git", "show", f"{ref}:{rel_path}"], cwd=str(REPO_ROOT), stderr=subprocess.DEVNULL)
            return raw.decode("utf-8", errors="ignore")
        except Exception:
            return None
    fp = REPO_ROOT / rel_path
    if not fp.exists() or not fp.is_file():
        return None
    try:
        return fp.read_text(encoding="utf-8", errors="ignore")
    except Exception:
        return None


def scan_text(rel_path: str, text: str) -> list[dict]:
    findings: list[dict] = []
    if rel_path in ALLOWLIST_FILES:
        return findings
    for line_no, line in enumerate(text.splitlines(), start=1):
        for cat, sev, rx in PATTERNS:
            m = rx.search(line)
            if m:
                matched = m.group(0)
                # Allow obviously synthetic placeholder UUIDs like 00000000-0000-0000-0000-000000000000
                if cat.endswith("_uuid") and "00000000-0000-0000-0000-000000000000" in line:
                    continue
                # Allow synthetic redaction unit-test fixture strings ONLY inside test files
                is_test_file = rel_path.endswith("_test.go") or Path(rel_path).name.startswith("test_")
                if cat == "P0_secret_api_key" and is_test_file and re.match(
                    r"^sk-(?:test|fake|demo|secret|live-secret|super-secret|proj-1234567890abcdef|dummy|placeholder|redact|mock)", matched, re.I
                ):
                    continue
                findings.append({"file": rel_path, "line": line_no, "category": cat, "severity": sev})
    return findings


def scan_repo(ref: str | None = None, extra_files: list[Path] | None = None) -> dict:
    files = git_ls_files(ref)
    findings: list[dict] = []
    for rel in files:
        for rx in FORBIDDEN_TRACKED_FILES:
            if rx.search(rel):
                findings.append({"file": rel, "line": 0, "category": "P1_forbidden_tracked_file", "severity": "P1"})
        txt = read_file_text(rel, ref)
        if txt is not None:
            findings.extend(scan_text(rel, txt))

    for ef in extra_files or []:
        if ef.exists() and ef.is_file():
            txt = ef.read_text(encoding="utf-8", errors="ignore")
            findings.extend(scan_text(str(ef), txt))

    p0 = sum(1 for f in findings if f["severity"] == "P0")
    p1 = sum(1 for f in findings if f["severity"] == "P1")
    by_cat: dict[str, int] = {}
    by_file: dict[str, int] = {}
    for f in findings:
        by_cat[f["category"]] = by_cat.get(f["category"], 0) + 1
        by_file[f["file"]] = by_file.get(f["file"], 0) + 1
    return {
        "ref": ref or "WORKING_TREE",
        "filesScanned": len(files) + len(extra_files or []),
        "p0Count": p0,
        "p1Count": p1,
        "totalFindings": len(findings),
        "byCategory": by_cat,
        "byFile": dict(sorted(by_file.items())),
        "findings": findings,
    }


def main() -> int:
    parser = argparse.ArgumentParser(description="Canvloom Public Repository Privacy & Hygiene Gate")
    parser.add_argument("--ref", default=None, help="Optional Git ref to audit (e.g. main)")
    parser.add_argument("--extra-file", action="append", default=[], help="Extra untracked file to check (e.g. PR body markdown)")
    parser.add_argument("--json", action="store_true", help="Output summary JSON (never prints secret values)")
    parser.add_argument("--audit-only", action="store_true", help="Print findings without non-zero exit code")
    args = parser.parse_args()

    res = scan_repo(ref=args.ref, extra_files=[Path(p) for p in args.extra_file])
    if args.json:
        summary = {k: v for k, v in res.items() if k != "findings"}
        print(json.dumps(summary, ensure_ascii=False, indent=2))
    else:
        print(f"Public Repo Hygiene ({res['ref']}): scanned={res['filesScanned']} P0={res['p0Count']} P1={res['p1Count']}")
        for f in res["findings"][:60]:
            print(f"  [{f['severity']}] {f['file']}:{f['line']} ({f['category']})")
        if len(res["findings"]) > 60:
            print(f"  ... and {len(res['findings']) - 60} more findings")

    if not args.audit_only and res["totalFindings"] > 0:
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

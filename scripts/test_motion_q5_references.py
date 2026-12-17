#!/usr/bin/env python3
"""
Q5 Reference Library 2.0 Integrity, License & Admission Gate Verification Script.
Intended to run in CI (zero paid calls):
  - Verifies index.json & all 8 candidate manifest.json schemas
  - Verifies every thumbnail, MP4 preview, keyframe, HTML, and analysis file exists & SHA-256 matches
  - Verifies zero external URLs in implementation HTMLs
  - Verifies allowed licenses & zero automated reviewer names
  - Verifies unreviewed candidates stay strictly candidate_unreviewed / pending
"""
from __future__ import annotations

import hashlib
import json
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
REFS_DIR = ROOT / "frontend" / "public" / "motion" / "references"
ALLOWED_LICENSES = {"MIT", "Apache-2.0", "CC0-1.0", "BSD-3-Clause", "ISC"}
FORBIDDEN_REVIEWERS = {"vlm", "auto", "automated", "model", "ai", "bot", "llm", "critic", "system"}
EXTERNAL_URL_RE = re.compile(r'https?://', re.IGNORECASE)


def sha256_file(path: Path) -> str:
    raw = path.read_bytes()
    if path.suffix.lower() in {".md", ".html", ".json", ".txt"}:
        raw = raw.replace(b"\r\n", b"\n")
    return hashlib.sha256(raw).hexdigest()


def main() -> int:
    idx_path = REFS_DIR / "index.json"
    if not idx_path.is_file():
        print(f"FAIL: missing {idx_path}")
        return 1
    idx = json.loads(idx_path.read_text(encoding="utf-8"))
    entries = idx.get("entries", [])
    if len(entries) < 8:
        print(f"FAIL: expected >= 8 reference entries, got {len(entries)}")
        return 1

    for item in entries:
        man_path = REFS_DIR / item["manifestPath"]
        assert man_path.is_file(), f"Missing manifest: {man_path}"
        m = json.loads(man_path.read_text(encoding="utf-8"))
        ref_id = m["id"]

        # Orthogonal kind vs maturity checks
        assert m["resourceKind"] in {"visual_reference", "executable_case"}, f"{ref_id}: bad resourceKind {m['resourceKind']}"
        assert m["maturity"] in {"candidate_unreviewed", "curated_approved", "revoked", "deprecated"}, f"{ref_id}: bad maturity"

        # Provenance & license checks
        prov = m["provenance"]
        assert prov["license"] in ALLOWED_LICENSES, f"{ref_id}: disallowed license {prov['license']}"
        assert prov["redistributionAllowed"] is True, f"{ref_id}: redistributionAllowed must be true for bundled executable_case"
        assert m["dependencies"]["externalNetworkRequired"] is False, f"{ref_id}: external network forbidden"

        # Preview & keyframe SHA-256 verification
        prev = m["preview"]
        thumb_path = REFS_DIR / prev["thumbnailPath"]
        vid_path = REFS_DIR / prev["videoPath"]
        assert thumb_path.is_file() and sha256_file(thumb_path) == prev["thumbnailSha256"], f"{ref_id}: thumbnail hash mismatch"
        assert vid_path.is_file() and sha256_file(vid_path) == prev["videoSha256"], f"{ref_id}: video hash mismatch"

        kfs = m["keyframes"]
        assert 3 <= len(kfs) <= 5, f"{ref_id}: expected 3-5 keyframes, got {len(kfs)}"
        for kf in kfs:
            kp = REFS_DIR / kf["path"]
            assert kp.is_file() and sha256_file(kp) == kf["sha256"], f"{ref_id}/{kf['id']}: keyframe hash mismatch"

        # Implementation HTML SHA-256 & zero external URL check
        impl = m["implementation"]
        html_path = REFS_DIR / impl["entryHtmlPath"]
        assert html_path.is_file() and sha256_file(html_path) == impl["entryHtmlSha256"], f"{ref_id}: HTML hash mismatch"
        html_text = html_path.read_text(encoding="utf-8")
        assert not EXTERNAL_URL_RE.search(html_text), f"{ref_id}: external http(s) URL found in HTML!"

        # Analysis files exist
        assert (REFS_DIR / m["designAnalysisPath"]).is_file(), f"{ref_id}: missing designAnalysisPath"
        assert (REFS_DIR / m["motionAnalysisPath"]).is_file(), f"{ref_id}: missing motionAnalysisPath"

        # Technical verification passed
        tv = m["technicalVerification"]
        assert tv["status"] == "passed" and tv["chromiumRendered"] and tv["seekVerified"] and tv["zeroExternalRequests"], f"{ref_id}: incomplete technicalVerification"

        # Human review anti-spoofing check
        hr = m["humanReview"]
        reviewer = (hr.get("reviewer") or "").strip().lower()
        assert reviewer not in FORBIDDEN_REVIEWERS, f"{ref_id}: automated reviewer {reviewer!r} forbidden!"
        if hr["status"] != "approved":
            assert m["maturity"] != "curated_approved", f"{ref_id}: cannot be curated_approved while humanReview={hr['status']}"

    print(f"PASS: Verified {len(entries)} Reference Library 2.0 entries (SHA-256, licenses, zero external URLs, admission gates).")
    return 0


if __name__ == "__main__":
    sys.exit(main())

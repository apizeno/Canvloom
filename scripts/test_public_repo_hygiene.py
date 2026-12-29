#!/usr/bin/env python3
"""Positive and negative unit tests for scripts/check_public_repo_hygiene.py (0 paid calls)."""

from __future__ import annotations

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import check_public_repo_hygiene as hygiene


def main() -> None:
    # 1. Negative tests: MUST catch real-looking secrets, private UUIDs, private URLs, Windows user paths
    bad_samples = [
        ("docs/leak.md", "key = " + "sk-" + "prod9876543210abcdef12345678", "P0_secret_api_key"),
        ("docs/leak.md", "providerId: prov_12345678-1234-1234-1234-123456789abc", "P1_private_provider_uuid"),
        ("docs/leak.md", "channelId: chan_12345678-1234-1234-1234-123456789abc", "P1_private_channel_uuid"),
        ("docs/leak.md", "modelId: mdl_12345678-1234-1234-1234-123456789abc", "P1_private_model_uuid"),
        ("docs/leak.md", "url = https://apiway.top/v1/chat/completions", "P1_private_base_url"),
        ("docs/leak.md", r"path = C:\Users\alice\Downloads\secret.zip", "P1_windows_user_path"),
    ]
    for path, content, expected_cat in bad_samples:
        hits = hygiene.scan_text(path, content)
        cats = [h["category"] for h in hits]
        assert expected_cat in cats, f"expected {expected_cat} for {path}, got {cats}"

    # 2. Positive tests: MUST allow legitimate open-source docs, sponsor area, placeholder UUIDs, synthetic test keys
    good_samples = [
        ("README.md", "Sponsor: api-zeno https://api-zeno.com/v1 | GitHub: https://github.com/apizeno/Canvloom"),
        ("docs/guide.md", "providerId: prov_00000000-0000-0000-0000-000000000000 | baseUrl: https://api.example.com/v1"),
        ("internal/api/router_test.go", 'apiKey := "sk-test-redaction-1234567890abcdef"'),
    ]
    for path, content in good_samples:
        hits = hygiene.scan_text(path, content)
        assert len(hits) == 0, f"unexpected false positive in {path}: {hits}"

    print("PASS: public repo hygiene positive & negative tests verified (0 false positives, 6/6 leaks caught)")


if __name__ == "__main__":
    main()

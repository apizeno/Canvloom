#!/usr/bin/env python3
"""Zero-paid fault-injection & guard tests for scripts/run_q7_live_smoke.py (P0-12, P1-20)."""

from __future__ import annotations

import http.server
import json
import subprocess
import sys
import tempfile
import threading
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "scripts"))

import run_q7_live_smoke as smoke  # noqa: E402


def test_clean_output_dir_refuses_overwrite() -> None:
    with tempfile.TemporaryDirectory() as td:
        p = Path(td)
        smoke.ensure_clean_output_dir(p)  # empty dir is allowed
        (p / "budget-ledger.json").write_text("{}", encoding="utf-8")
        try:
            smoke.ensure_clean_output_dir(p)
            raise AssertionError("Expected RuntimeError when reusing dir with budget-ledger.json")
        except RuntimeError as exc:
            assert "Refusing to reuse non-empty output directory" in str(exc)


def test_live_mode_requires_explicit_ids() -> None:
    res = subprocess.run(
        [sys.executable, str(ROOT / "scripts" / "run_q7_live_smoke.py"), "--mode", "live"],
        capture_output=True,
        text=True,
        check=False,
    )
    assert res.returncode != 0, "Expected live mode without explicit provider/channel IDs to fail"
    combined = res.stdout + res.stderr
    assert "requires explicit --provider-id" in combined, combined


def test_verify_live_route_config_fault_injection() -> None:
    providers_payload = {
        "providers": [
            {
                "id": "prov_test",
                "enabled": True,
                "channels": [
                    {"id": "ch_openai", "protocolType": "openai.chat", "enabled": True},
                    {"id": "ch_gemini", "protocolType": "gemini.generate", "enabled": True},
                    {"id": "ch_img", "protocolType": "openai.images.generate", "enabled": True},
                    {"id": "ch_disabled", "protocolType": "gemini.generate", "enabled": False},
                ],
            }
        ]
    }
    models_payload = {
        "models": [
            {"providerId": "prov_test", "channelId": "ch_gemini", "providerModelId": "gemini-4-neon", "enabled": True},
            {"providerId": "prov_test", "channelId": "ch_img", "providerModelId": "gpt-image-2", "enabled": True},
            {"providerId": "prov_test", "channelId": "ch_gemini", "providerModelId": "no-vision-model", "enabled": True, "capabilities": {"supportsVision": False}},
        ]
    }

    class Handler(http.server.BaseHTTPRequestHandler):
        def log_message(self, format, *args):
            return

        def do_GET(self):
            body = json.dumps(providers_payload if "/providers" in self.path else models_payload).encode("utf-8")
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)

    srv = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Handler)
    port = int(srv.server_address[1])
    threading.Thread(target=srv.serve_forever, daemon=True).start()
    try:
        base = f"http://127.0.0.1:{port}"
        # 1. Valid config passes
        ok = smoke.verify_live_route_config(
            base, "prov_test", "ch_gemini", "ch_img", "gemini.generate", "openai.images.generate", "gemini-4-neon", "gpt-image-2"
        )
        assert ok["textProtocol"] == "gemini.generate" and ok["imageProtocol"] == "openai.images.generate"

        # 2. Wrong text protocol rejected before any paid call
        try:
            smoke.verify_live_route_config(
                base, "prov_test", "ch_openai", "ch_img", "gemini.generate", "openai.images.generate", "gemini-4-neon", "gpt-image-2"
            )
            raise AssertionError("Expected protocol mismatch error")
        except RuntimeError as exc:
            assert "protocol mismatch" in str(exc)

        # 3. Disabled channel rejected
        try:
            smoke.verify_live_route_config(
                base, "prov_test", "ch_disabled", "ch_img", "gemini.generate", "openai.images.generate", "gemini-4-neon", "gpt-image-2"
            )
            raise AssertionError("Expected disabled channel error")
        except RuntimeError as exc:
            assert "not found/enabled" in str(exc)

        # 4. Unregistered image model rejected
        try:
            smoke.verify_live_route_config(
                base, "prov_test", "ch_gemini", "ch_img", "gemini.generate", "openai.images.generate", "gemini-4-neon", "missing-img"
            )
            raise AssertionError("Expected missing model error")
        except RuntimeError as exc:
            assert "model registry check failed" in str(exc)

        # 5. P0-15: S03 reuse-only mode passes WITHOUT image_channel_id when gemini-4-neon is bound to ch_gemini
        ok_s03 = smoke.verify_live_route_config(
            base, "prov_test", "ch_gemini", "", "gemini.generate", "openai.images.generate", "gemini-4-neon", "", s03_reuse_only=True
        )
        assert ok_s03["s03ReuseOnly"] is True and ok_s03["visionVerified"] is True

        # 6. P0-15: Non-vision model rejected in S03 reuse-only mode
        try:
            smoke.verify_live_route_config(
                base, "prov_test", "ch_gemini", "", "gemini.generate", "openai.images.generate", "no-vision-model", "", s03_reuse_only=True
            )
            raise AssertionError("Expected vision check failure")
        except RuntimeError as exc:
            assert "vision check failed" in str(exc)
    finally:
        srv.shutdown()
        srv.server_close()


def test_atomic_reservation_and_uncertain_reconciliation() -> None:
    with tempfile.TemporaryDirectory() as td:
        ledger_path = Path(td) / "budget-ledger.json"
        ledger = {
            "cumulativeTextCalls": 2,
            "cumulativeImageCalls": 0,
            "inFlightSample": None,
            "aborted": False,
            "abortReason": "",
            "samples": {},
        }
        smoke.reserve_sample_in_ledger(ledger, ledger_path, "S02", reserved_text_calls=4, reserved_image_calls=1)
        persisted = json.loads(ledger_path.read_text(encoding="utf-8"))
        assert persisted["inFlightSample"]["sampleId"] == "S02"
        assert persisted["inFlightSample"]["reservedImageCalls"] == 1

        # Simulate timeout / missing runReport -> MUST conservatively charge reserved quota and abort
        smoke.reconcile_uncertain_sample_in_ledger(
            ledger, ledger_path, "S02", reserved_text_calls=4, reserved_image_calls=1, reason="timeout"
        )
        persisted2 = json.loads(ledger_path.read_text(encoding="utf-8"))
        assert persisted2["cumulativeTextCalls"] == 6
        assert persisted2["cumulativeImageCalls"] == 1
        assert persisted2["aborted"] is True
        assert persisted2["inFlightSample"] is None


def test_extract_call_counts_reasoning_tokens_and_missing_report() -> None:
    # Missing, blank, negative, or contradictory runReport must return has_report=False (never valid 0 calls)
    for bad in [
        {"error": "502 bad gateway"},
        {"runReport": {}},
        {"runReport": {"textCalls": -1}},
        {"runReport": {"textCalls": 0, "stageReports": [{"stage": "planning"}]}},
        {"runReport": {"textCalls": 2, "imageCalls": 0}, "imageLedger": [{"status": "succeeded"}]},
        {"runReport": {"textCalls": 2, "totalInputTokens": -5}},
    ]:
        _, _, _, has_rep, err = smoke.extract_call_counts(bad)
        assert has_rep is False and err != "", f"Expected invalid runReport to be rejected: {bad}"

    # reasoningTokens properly mapped without double-counting billableOutputTokens
    t_c, i_c, tok, has_rep, err = smoke.extract_call_counts(
        {
            "runReport": {
                "textCalls": 2,
                "imageCalls": 1,
                "totalInputTokens": 1000,
                "totalOutputTokens": 2000,
                "totalBillableOutputTokens": 2500,
                "totalTokens": 3500,
                "stageReports": [
                    {"stage": "planning", "reasoningTokens": 200},
                    {"stage": "implementing", "reasoningTokens": 300},
                ],
            }
        }
    )
    assert has_rep is True and err == "" and t_c == 2 and i_c == 1
    assert tok["reasoningTokens"] == 500
    assert tok["billableOutputTokens"] == 2500
    assert tok["totalTokens"] == 3500


def test_gate2_route_caps_and_s03_verdict_guards() -> None:
    # Missing resolved route fields -> fail
    ok, err, _ = smoke.validate_resolved_route_and_caps(
        {"resolvedProviderId": "p1"}, "p1", "c1", "gemini.generate", 2, 2, 0, 0
    )
    assert ok is False and "missing resolved route" in err

    # Wrong resolved channel -> fail
    ok, err, _ = smoke.validate_resolved_route_and_caps(
        {"resolvedProviderId": "p1", "resolvedChannelId": "c_wrong", "resolvedProtocolType": "gemini.generate"},
        "p1", "c1", "gemini.generate", 2, 2, 0, 0,
    )
    assert ok is False and "resolvedChannelId" in err

    # Over-cap text calls -> fail
    ok, err, _ = smoke.validate_resolved_route_and_caps(
        {"resolvedProviderId": "p1", "resolvedChannelId": "c1", "resolvedProtocolType": "gemini.generate"},
        "p1", "c1", "gemini.generate", 3, 2, 0, 0,
    )
    assert ok is False and "exceeded cap" in err

    # S03 verdict must FAIL if styleframe was NOT actually sent to Gemini even if render is VALID
    verdict, reasons = smoke.evaluate_s03_reuse_verdict(
        200,
        {"q7Report": {"styleframeEvidence": {"reusedExistingStyleframe": True, "reusedFromAssetId": "ast_1", "sentToTextModel": False}}},
        "ast_1",
        "gemini.generate",
        {"renderStatus": "VALID"},
    )
    assert verdict == "FAIL" and any("sentToTextModel" in r for r in reasons), (verdict, reasons)

    # S03 verdict PASSES only when full reuse + Gemini attachment + VALID render hold
    verdict_ok, reasons_ok = smoke.evaluate_s03_reuse_verdict(
        200,
        {
            "q7Report": {
                "styleframeEvidence": {
                    "reusedExistingStyleframe": True,
                    "reusedFromAssetId": "ast_1",
                    "imageApiCalled": False,
                    "imageGenerated": False,
                    "reuseRefPinned": True,
                    "attachmentPrepared": True,
                    "sentToTextModel": True,
                    "providerResponded": True,
                    "attachedToTextModel": True,
                    "attachedProtocol": "gemini.generate",
                }
            }
        },
        "ast_1",
        "gemini.generate",
        {"renderStatus": "VALID"},
    )
    assert verdict_ok == "PASS" and not reasons_ok, (verdict_ok, reasons_ok)


def main() -> int:
    test_clean_output_dir_refuses_overwrite()
    test_live_mode_requires_explicit_ids()
    test_verify_live_route_config_fault_injection()
    test_atomic_reservation_and_uncertain_reconciliation()
    test_extract_call_counts_reasoning_tokens_and_missing_report()
    test_gate2_route_caps_and_s03_verdict_guards()
    print("PASS: All Q7 live smoke P0-12/P0-15/P1-20/Gate2 fault-injection guard tests passed (0 paid calls).")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

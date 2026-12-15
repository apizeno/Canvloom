#!/usr/bin/env python3
"""Offline regression checks for the tracked Motion Q0 deliverables."""

from __future__ import annotations

import importlib.util
import json
import re
import tempfile
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]


def load_benchmark_module():
    spec = importlib.util.spec_from_file_location("motion_q0_benchmark", ROOT / "scripts/motion_q0_benchmark.py")
    assert spec and spec.loader
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


class _FakeResponse:
    def __init__(self, status: int, body=None, json_error: bool = False):
        self.status = status
        self.ok = 200 <= status < 300
        self._body = body
        self._json_error = json_error

    def json(self):
        if self._json_error:
            raise ValueError("not valid json")
        return self._body


class _FakeRequestAPI:
    def __init__(self, post_fn):
        self._post_fn = post_fn

    def get(self, path: str):
        assert path == "/api/v1/usage"
        return _FakeResponse(200, {"records": []})

    def post(self, path: str, **kwargs):
        return self._post_fn(path=path, **kwargs)


class _FakeContext:
    def __init__(self, post_fn):
        self.request = _FakeRequestAPI(post_fn)


def verify_live_sample_failure_diagnostics() -> None:
    bench = load_benchmark_module()
    orig_render = bench.render

    def _forbid_render(*args, **kwargs):
        raise AssertionError("failed sample must never be passed to render()")

    bench.render = _forbid_render
    try:
        req_payload = {
            "prompt": "test",
            "mode": "standard",
            "providerId": "prov-1",
            "channelId": "chan-1",
            "model": "mock-model",
        }

        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)

            # 1. HTTP 502 structured failure response with sensitive error text and unexpected html field.
            s1_dir = root / "case-502-structured"
            s1_dir.mkdir()
            secret_url = "https://private-upstream.internal/v1/responses"
            secret_key = "sk-live-secret987654321"
            secret_bearer = "Bearer secret-jwt-token-xyz"
            structured_502 = {
                "status": "failed",
                "planningStatus": "planning_succeeded",
                "finishReason": "incomplete:max_output_tokens",
                "error": f"upstream {secret_url} failed with {secret_bearer} and {secret_key}",
                "html": "<!doctype html><html><body>Should never be rendered</body></html>",
                "technicalReport": {
                    "passed": False,
                    "score": 40,
                    "blockingIssues": [{"id": "missing-timeline", "evidence": f"missing registerTimeline at {secret_url}"}],
                },
                "runReport": {
                    "schemaVersion": "1.0",
                    "status": "failed",
                    "planningStatus": "planning_succeeded",
                    "totalCalls": 2,
                    "unknownUsageCalls": 0,
                    "totalInputTokens": 1200,
                    "totalOutputTokens": 4800,
                    "totalTokens": 6000,
                    "totalReasoningTokens": 320,
                    "truncated": True,
                    "technicalPassed": False,
                    "budgetExhausted": True,
                    "costEnforcementStatus": "post_call_enforced",
                    "costLimitExceeded": True,
                    "costOvershootUsd": 0.012,
                    "stageReports": [
                        {"stage": "planning", "attempt": 1, "status": "planning_succeeded"},
                        {"stage": "implementing", "attempt": 1, "status": "truncated"},
                    ],
                    "degradedReasons": [f"call hit {secret_url} with {secret_key}"],
                },
            }
            res1 = bench.live_sample(
                _FakeContext(lambda **_: _FakeResponse(502, structured_502)),
                "http://127.0.0.1:8080",
                root,
                s1_dir,
                req_payload,
            )
            gen1 = res1["generation"]
            assert res1["http"]["httpStatus"] == 502
            assert gen1["status"] == "failed"
            assert gen1["planningStatus"] == "planning_succeeded"
            assert gen1["finishReason"] == "incomplete:max_output_tokens"
            assert gen1["technical"]["passed"] is False
            assert gen1["runReport"]["truncated"] is True
            assert gen1["runReport"]["budgetExhausted"] is True
            assert gen1["runReport"]["costLimitExceeded"] is True
            assert len(gen1["runReport"]["stageReports"]) == 2
            assert gen1["usage"]["inputTokens"] == 1200
            assert gen1["usage"]["outputTokens"] == 4800
            assert gen1["usage"]["totalTokens"] == 6000
            assert gen1["usage"]["reasoningTokens"] == 320
            assert gen1["usage"]["estimatedCostUsd"] is None
            assert res1["render"]["status"] == "not_run"
            assert "failureDiagnostics" in res1["artifacts"]
            assert (s1_dir / "failure-diagnostics.json").is_file()
            assert not (s1_dir / "source.html").exists()
            assert not (s1_dir / "response.json").exists()

            serialized = json.dumps(res1) + (s1_dir / "failure-diagnostics.json").read_text(encoding="utf-8")
            for forbidden in (secret_url, secret_key, "secret-jwt-token-xyz", "Should never be rendered"):
                assert forbidden not in serialized, f"sensitive or unexpected payload leaked: {forbidden}"

            # 2. HTTP 502 non-JSON response -> explicit failed, unknown usage stays None.
            s2_dir = root / "case-502-nonjson"
            s2_dir.mkdir()
            res2 = bench.live_sample(
                _FakeContext(lambda **_: _FakeResponse(502, "<html>Bad Gateway</html>", json_error=True)),
                "http://127.0.0.1:8080",
                root,
                s2_dir,
                req_payload,
            )
            assert res2["generation"]["status"] == "failed"
            assert all(res2["generation"]["usage"][k] is None for k in ("inputTokens", "outputTokens", "totalTokens", "reasoningTokens", "estimatedCostUsd"))
            assert res2["render"]["status"] == "not_run"
            assert (s2_dir / "failure-diagnostics.json").is_file()

            # 3. Network failure -> explicit failed, unknown usage stays None, render not_run.
            s3_dir = root / "case-network-error"
            s3_dir.mkdir()

            def _raise_net(**_):
                raise bench.BrowserError("TLS handshake timeout")

            res3 = bench.live_sample(
                _FakeContext(_raise_net),
                "http://127.0.0.1:8080",
                root,
                s3_dir,
                req_payload,
            )
            assert res3["generation"]["status"] == "failed"
            assert all(res3["generation"]["usage"][k] is None for k in ("inputTokens", "outputTokens", "totalTokens", "reasoningTokens", "estimatedCostUsd"))
            assert res3["render"]["status"] == "not_run"
            assert not (s3_dir / "source.html").exists()
    finally:
        bench.render = orig_render


def verify_quality_loop_benchmark_integration() -> None:
    bench = load_benchmark_module()
    orig_render = bench.render
    orig_capture = bench.capture_event_aware
    rendered_htmls = []

    def _mock_render(context, origin, root, directory, html, metadata, **kwargs):
        rendered_htmls.append(html)
        return {"status": "succeeded", "keyframes": []}

    def _mock_capture(context, origin, html, metadata, mode="standard"):
        return {
            "status": "succeeded",
            "frames": [{"index": 1, "timeSec": 0.25, "sceneId": "s01", "event": "opening", "dataUrl": "data:image/jpeg;base64,YWJj", "width": 768, "height": 432}],
            "blankFrames": 0,
            "durationMs": 50,
        }

    bench.render = _mock_render
    bench.capture_event_aware = _mock_capture
    try:
        req_payload = {
            "prompt": "test",
            "mode": "standard",
            "providerId": "prov-1",
            "channelId": "chan-1",
            "model": "gpt-6.2-sol",
        }
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            s_dir = root / "case-ql-repair"
            s_dir.mkdir()

            def _fake_post(path: str, **kwargs):
                if path == "/api/v1/motion/generate":
                    return _FakeResponse(200, {
                        "status": "succeeded",
                        "runId": "qrun-1",
                        "revisionId": "rev-000",
                        "htmlSha256": "sha-v0",
                        "html": "<html>V0 DRAFT</html>",
                        "durationSec": 8,
                        "aspectRatio": "16:9",
                        "qualityLoop": {"runId": "qrun-1", "enabled": True, "maxRepairRounds": 1},
                    })
                if path == "/api/v1/motion/runs/qrun-1/critique":
                    rev_id = kwargs["data"]["revisionId"]
                    if rev_id == "rev-000":
                        return _FakeResponse(200, {
                            "status": "degraded",
                            "shouldRepair": True,
                            "critique": {
                                "evaluationStatus": "evaluated",
                                "passed": False,
                                "artisticScore": 74.0,
                                "coverage": ["visualBeauty", "creativity", "motion", "visualDetail", "rhythm", "intent", "consistency"],
                                "defects": [{"id": "d1", "type": "text_overlap", "severity": "critical", "evidence": "overlap at 2.0s"}],
                            },
                        })
                    return _FakeResponse(200, {
                        "status": "succeeded",
                        "shouldRepair": False,
                        "promoted": True,
                        "critique": {
                            "evaluationStatus": "evaluated",
                            "passed": True,
                            "artisticScore": 89.5,
                            "coverage": ["visualBeauty", "creativity", "motion", "visualDetail", "rhythm", "intent", "consistency"],
                            "defects": [],
                        },
                    })
                if path == "/api/v1/motion/runs/qrun-1/repair":
                    return _FakeResponse(200, {
                        "revisionId": "rev-001",
                        "htmlSha256": "sha-v1",
                        "eligible": True,
                        "shouldRecapture": True,
                        "html": "<html>V1 REPAIRED</html>",
                    })
                if path == "/api/v1/motion/runs/qrun-1/finalize":
                    return _FakeResponse(200, {
                        "status": "succeeded",
                        "selectedRevisionId": "rev-001",
                        "rolledBack": False,
                        "html": "<html>V1 REPAIRED</html>",
                        "runReport": {
                            "status": "succeeded",
                            "totalCalls": 5,
                            "totalInputTokens": 4200,
                            "totalOutputTokens": 3100,
                            "totalTokens": 7300,
                            "totalReasoningTokens": 450,
                            "estimatedCostUsd": 0.042,
                            "unknownUsageCalls": 0,
                            "unknownPricingCalls": 1,
                            "costEnforcementStatus": "post_call_partial_unknown_pricing",
                        },
                    })
                raise AssertionError(f"unexpected path: {path}")

            res = bench.live_sample(
                _FakeContext(_fake_post),
                "http://127.0.0.1:5173",
                root,
                s_dir,
                req_payload,
                enable_quality_loop=True,
            )
            assert res["generation"]["status"] == "succeeded"
            assert res["generation"]["totalCalls"] == 5
            assert res["generation"]["usage"]["totalTokens"] == 7300
            assert res["generation"]["usage"]["reasoningTokens"] == 450
            assert res["generation"]["usage"]["estimatedCostUsd"] == 0.042
            assert res["generation"]["usage"]["costCompleteness"] == "partial_unknown_pricing"
            assert res["qualityLoop"]["selectedRevisionId"] == "rev-001"
            assert len(res["qualityLoop"]["rounds"]) == 2
            assert len(res["qualityLoop"]["rounds"][0]["defects"]) == 1
            assert res["pairedComparison"]["draftAndFinalIdentical"] is False
            assert res["draftRender"]["status"] == "succeeded"
            assert res["timingsMs"]["initialGenerateMs"] is not None
            assert res["timingsMs"]["draftExportMs"] is not None
            assert res["timingsMs"]["finalExportMs"] is not None
            assert (s_dir / "draft.html").read_text(encoding="utf-8") == "<html>V0 DRAFT</html>"
            assert (s_dir / "source.html").read_text(encoding="utf-8") == "<html>V1 REPAIRED</html>"
            assert (s_dir / "quality-loop.json").is_file()
            # Both draft and final rendered independently (no extra LLM calls).
            assert rendered_htmls == ["<html>V0 DRAFT</html>", "<html>V1 REPAIRED</html>"]

            # Case 2: Repair network error -> resilient rollback to identical draft (single render, identical hash recorded).
            rendered_htmls.clear()
            s2_dir = root / "case-ql-repair-neterr"
            s2_dir.mkdir()

            def _fake_post_neterr(path: str, **kwargs):
                if path == "/api/v1/motion/generate":
                    return _FakeResponse(200, {
                        "status": "succeeded",
                        "runId": "qrun-2",
                        "revisionId": "rev-000",
                        "htmlSha256": "sha-v0",
                        "html": "<html>V0 ONLY</html>",
                        "durationSec": 8,
                        "aspectRatio": "16:9",
                        "qualityLoop": {"runId": "qrun-2", "enabled": True, "maxRepairRounds": 1},
                    })
                if path == "/api/v1/motion/runs/qrun-2/critique":
                    return _FakeResponse(200, {
                        "status": "degraded",
                        "shouldRepair": True,
                        "critique": {"evaluationStatus": "evaluated", "passed": False, "defects": [{"id": "d1", "severity": "critical", "evidence": "clip"}]},
                    })
                if path == "/api/v1/motion/runs/qrun-2/repair":
                    raise bench.BrowserError("simulated repair timeout")
                if path == "/api/v1/motion/runs/qrun-2/finalize":
                    return _FakeResponse(200, {
                        "status": "degraded",
                        "selectedRevisionId": "rev-000",
                        "rolledBack": True,
                        "html": "<html>V0 ONLY</html>",
                        "runReport": {"status": "degraded", "totalCalls": 3, "unknownUsageCalls": 1},
                    })
                raise AssertionError(f"unexpected path: {path}")

            res2 = bench.live_sample(
                _FakeContext(_fake_post_neterr),
                "http://127.0.0.1:5173",
                root,
                s2_dir,
                req_payload,
                enable_quality_loop=True,
            )
            assert res2["generation"]["status"] == "degraded"
            assert res2["pairedComparison"]["draftAndFinalIdentical"] is True
            assert res2["pairedComparison"]["draftHtmlSha256"] == res2["pairedComparison"]["finalHtmlSha256"]
            assert res2["generation"]["usage"]["costCompleteness"] == "unknown"
            assert rendered_htmls == ["<html>V0 ONLY</html>"]

            # Case 3: Critique + Repair both consumed tokens, then finalize raises network error ->
            # latest cumulative RunReport must be preserved (NOT dropped or reverted to draft-only),
            # completeness flagged incomplete, and evidence frame files saved with SHA-256 (no Base64 in logs).
            rendered_htmls.clear()
            s3_dir = root / "case-ql-finalize-neterr"
            s3_dir.mkdir()

            def _fake_post_finerr(path: str, **kwargs):
                if path == "/api/v1/motion/generate":
                    return _FakeResponse(200, {
                        "status": "succeeded",
                        "runId": "qrun-3",
                        "revisionId": "rev-000",
                        "htmlSha256": "sha-v0",
                        "html": "<html>V0 DRAFT 3</html>",
                        "durationSec": 8,
                        "aspectRatio": "16:9",
                        "runReport": {"status": "succeeded", "totalCalls": 2, "totalTokens": 2000, "estimatedCostUsd": 0.01},
                        "qualityLoop": {"runId": "qrun-3", "enabled": True, "maxRepairRounds": 1},
                    })
                if path == "/api/v1/motion/runs/qrun-3/critique":
                    return _FakeResponse(200, {
                        "status": "degraded",
                        "shouldRepair": True,
                        "critique": {"evaluationStatus": "evaluated", "passed": False, "defects": [{"id": "d1", "severity": "critical", "evidence": "overlap"}]},
                        "runReport": {"status": "degraded", "totalCalls": 3, "totalInputTokens": 2200, "totalOutputTokens": 1300, "totalTokens": 3500, "estimatedCostUsd": 0.018},
                    })
                if path == "/api/v1/motion/runs/qrun-3/repair":
                    return _FakeResponse(200, {
                        "revisionId": "rev-001",
                        "htmlSha256": "sha-v1",
                        "eligible": True,
                        "shouldRecapture": False,
                        "html": "<html>V1 REP 3</html>",
                        "runReport": {"status": "degraded", "totalCalls": 4, "totalInputTokens": 3600, "totalOutputTokens": 2500, "totalTokens": 6100, "estimatedCostUsd": 0.031},
                    })
                if path == "/api/v1/motion/runs/qrun-3/finalize":
                    raise bench.BrowserError("simulated finalize network failure")
                raise AssertionError(f"unexpected path: {path}")

            res3 = bench.live_sample(
                _FakeContext(_fake_post_finerr),
                "http://127.0.0.1:5173",
                root,
                s3_dir,
                req_payload,
                enable_quality_loop=True,
            )
            assert res3["generation"]["totalCalls"] == 4
            assert res3["generation"]["usage"]["totalTokens"] == 6100
            assert res3["generation"]["usage"]["estimatedCostUsd"] == 0.031
            assert res3["generation"]["usage"]["usageCompleteness"] == "incomplete_missing_final_report"
            assert res3["qualityLoop"]["statsCompleteness"] == "incomplete_finalize_failed"
            ev_frames = res3["qualityLoop"]["rounds"][0]["evidenceFrames"]
            assert len(ev_frames) == 1 and ev_frames[0]["revisionId"] == "rev-000" and ev_frames[0]["sha256"]
            assert (root / ev_frames[0]["path"]).is_file()
            ql_disk_text = (s3_dir / "quality-loop.json").read_text(encoding="utf-8")
            assert "data:image/" not in ql_disk_text

            # Case 4 (Q3-10A): Rolled-back repair candidate must persist raw HTML, SHA-256,
            # and offline render evidence (revisions/rev-001/source.html + render status) with zero extra LLM calls.
            rendered_htmls.clear()
            s4_dir = root / "case-ql-rollback-evidence"
            s4_dir.mkdir()

            def _fake_post_rollback(path: str, **kwargs):
                if path == "/api/v1/motion/generate":
                    return _FakeResponse(200, {
                        "status": "succeeded",
                        "runId": "qrun-4",
                        "revisionId": "rev-000",
                        "htmlSha256": "sha-v0",
                        "html": "<html>V0 DRAFT 4</html>",
                        "durationSec": 8,
                        "aspectRatio": "16:9",
                        "runReport": {"status": "succeeded", "totalCalls": 2, "totalTokens": 2000},
                        "qualityLoop": {"runId": "qrun-4", "enabled": True, "maxRepairRounds": 1},
                    })
                if path == "/api/v1/motion/runs/qrun-4/critique":
                    body_in = kwargs.get("data") or {}
                    if body_in.get("revisionId") == "rev-000":
                        return _FakeResponse(200, {
                            "status": "degraded",
                            "shouldRepair": True,
                            "critique": {"evaluationStatus": "evaluated", "passed": False, "defects": [{"id": "d1", "severity": "critical", "evidence": "overlap"}]},
                        })
                    return _FakeResponse(200, {
                        "status": "degraded",
                        "shouldRepair": False,
                        "promoted": False,
                        "selectedRevisionId": "rev-000",
                        "critique": {"evaluationStatus": "evaluated", "passed": False, "defects": [{"id": "d2", "severity": "critical", "evidence": "still overlap"}]},
                    })
                if path == "/api/v1/motion/runs/qrun-4/repair":
                    return _FakeResponse(200, {
                        "revisionId": "rev-001",
                        "eligible": True,
                        "shouldRecapture": True,
                        "html": "<html>V1 ROLLED BACK CANDIDATE</html>",
                        "runReport": {"status": "degraded", "totalCalls": 4, "totalTokens": 4500},
                    })
                if path == "/api/v1/motion/runs/qrun-4/finalize":
                    return _FakeResponse(200, {
                        "status": "degraded",
                        "selectedRevisionId": "rev-000",
                        "rolledBack": True,
                        "html": "<html>V0 DRAFT 4</html>",
                        "runReport": {"status": "degraded", "totalCalls": 5, "totalTokens": 5200},
                    })
                raise AssertionError(f"unexpected path: {path}")

            res4 = bench.live_sample(
                _FakeContext(_fake_post_rollback),
                "http://127.0.0.1:5173",
                root,
                s4_dir,
                req_payload,
                enable_quality_loop=True,
            )
            assert res4["qualityLoop"]["rolledBack"] is True
            cands = res4["qualityLoop"]["repairCandidates"]
            assert len(cands) == 1
            assert cands[0]["revisionId"] == "rev-001"
            assert cands[0]["htmlSha256"]
            assert (s4_dir / "revisions" / "rev-001" / "source.html").read_text(encoding="utf-8") == "<html>V1 ROLLED BACK CANDIDATE</html>"
            assert cands[0]["renderStatus"] == "succeeded"
            assert "<html>V1 ROLLED BACK CANDIDATE</html>" in rendered_htmls

            # Case 5 (Q3-10B): Systematic upstream EOF classification distinguishes EOF/5xx from normal failures
            eof_ok, eof_why = bench.is_systematic_upstream_failure({
                "http": {"httpStatus": 502, "failureReason": "upstream stream unexpected EOF"},
                "generation": {"status": "failed", "errorSummary": "unexpected EOF"},
            })
            assert eof_ok is True and "eof" in eof_why
            normal_ok, _ = bench.is_systematic_upstream_failure({
                "http": {"httpStatus": 200},
                "generation": {"status": "succeeded"},
            })
            assert normal_ok is False
    finally:
        bench.render = orig_render
        bench.capture_event_aware = orig_capture


def verify_environment_preflight() -> None:
    """Offline test ensuring preflight blocks non-Vite origins before any paid call
    and verifies separate renderOrigin vs apiBase routing with zero paid calls."""
    import motion_q0_benchmark as bench

    orig_check = bench.check_vite_capture_module
    try:
        # 1. Non-Vite origin fails immediately with 0 paid calls and never calls backend API.
        bench.check_vite_capture_module = lambda ctx, origin: (False, "Failed to fetch dynamically imported module")
        api_called = []

        class _FailIfCalledAPI:
            def get(self, path, **kw):
                api_called.append(("GET", path))
                return _FakeResponse(200, {})

            def post(self, path, **kw):
                api_called.append(("POST", path))
                return _FakeResponse(200, {})

        with tempfile.TemporaryDirectory() as tmp:
            ok, checks = bench.run_environment_preflight(
                None, _FailIfCalledAPI(), "http://127.0.0.1:8080", "http://127.0.0.1:8080", Path(tmp)
            )
            assert ok is False
            assert checks["viteCaptureModuleOk"] is False
            assert checks["paidModelCalls"] == 0
            assert api_called == [], f"backend API should not be called after Vite module check fails: {api_called}"

        # 2. Valid Vite origin + separate Go API passes audit/finalize round-trip with 0 paid calls.
        bench.check_vite_capture_module = lambda ctx, origin: (True, "")
        calls = []

        class _OkAPI:
            def get(self, path, **kw):
                calls.append(("GET", path))
                return _FakeResponse(200, {"status": "ok", "version": "0.5.0"})

            def post(self, path, **kw):
                calls.append(("POST", path))
                if path == "/api/v1/motion/runs/audit":
                    return _FakeResponse(200, {"runId": "qrun-pf", "samplingPlan": {"plannedFrames": []}})
                if path == "/api/v1/motion/runs/qrun-pf/finalize":
                    return _FakeResponse(200, {"status": "degraded"})
                raise AssertionError(f"unexpected path: {path}")

        with tempfile.TemporaryDirectory() as tmp:
            ok, checks = bench.run_environment_preflight(
                None, _OkAPI(), "http://127.0.0.1:5173", "http://127.0.0.1:8080", Path(tmp)
            )
            assert ok is True
            assert checks["renderOrigin"] == "http://127.0.0.1:5173"
            assert checks["apiBase"] == "http://127.0.0.1:8080"
            assert checks["viteCaptureModuleOk"] is True
            assert checks["qualityLoopAuditEndpointOk"] is True
            assert checks["qualityLoopFinalizeEndpointOk"] is True
            assert checks["paidModelCalls"] == 0
            assert ("POST", "/api/v1/motion/runs/audit") in calls
            assert ("POST", "/api/v1/motion/runs/qrun-pf/finalize") in calls
    finally:
        bench.check_vite_capture_module = orig_check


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
    verify_live_sample_failure_diagnostics()
    verify_quality_loop_benchmark_integration()
    verify_environment_preflight()
    print("Motion Q0 tracked-deliverable checks: OK")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

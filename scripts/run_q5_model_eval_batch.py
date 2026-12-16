#!/usr/bin/env python3
"""
Canvloom Q5 Model Comparison Batch Runner (Unified Cross-Directory Ledger).

Executes the 4 fixed G0 comparison samples in strict interleaved order across
4 independent output directories while enforcing a single unified ledger for:
  - cumulative model calls (default hard cap: 24),
  - cumulative cost / approved budget tracking (preserves 'unknown' when unpriced),
  - cross-directory consecutive systematic upstream EOF / connection reset / 5xx
    circuit breaker (default limit: 2),
  - immediate stop on model identity mismatch or configuration/environment error,
  - zero auto-retry and zero sample replacement.
"""

from __future__ import annotations

import argparse
import json
import subprocess
import sys
from datetime import datetime, timezone
from pathlib import Path
from typing import Any

REPO_ROOT = Path(__file__).resolve().parent.parent
BENCHMARK_SCRIPT = REPO_ROOT / "scripts" / "motion_q0_benchmark.py"

SYSTEMATIC_UPSTREAM_MARKERS = (
    "unexpected eof",
    "eof",
    "connection reset",
    "connection refused",
    "bad gateway",
    "service unavailable",
    "gateway timeout",
    "status 500",
    "status 502",
    "status 503",
    "status 504",
    "http 500",
    "http 502",
    "http 503",
    "http 504",
    "502 bad gateway",
    "503 service unavailable",
    "504 gateway timeout",
)


def utc_now() -> str:
    return datetime.now(timezone.utc).replace(microsecond=0).isoformat().replace("+00:00", "Z")


def has_systematic_upstream_failure(run_report: dict[str, Any], stderr_text: str) -> tuple[bool, str]:
    """Detect systematic upstream EOF / connection reset / 5xx failure in a sample run."""
    reasons: list[str] = []
    if stderr_text:
        low = stderr_text.lower()
        for marker in SYSTEMATIC_UPSTREAM_MARKERS:
            if marker in low:
                reasons.append(f"stderr:{marker}")
                break

    for item in run_report.get("results") or []:
        if not isinstance(item, dict):
            continue
        status = str(item.get("status") or "").upper()
        err = str(item.get("error") or "")
        failure_kind = str(item.get("failureKind") or "")
        combined = f"{err} {failure_kind}".lower()
        if status != "PASS":
            for marker in SYSTEMATIC_UPSTREAM_MARKERS:
                if marker in combined:
                    reasons.append(f"result:{marker}")
                    break
        # Also inspect stage-level errors if present
        meta = item.get("metadata") or {}
        if isinstance(meta, dict):
            for key in ("error", "upstreamError", "recoveryError"):
                val = str(meta.get(key) or "").lower()
                if val:
                    for marker in SYSTEMATIC_UPSTREAM_MARKERS:
                        if marker in val:
                            reasons.append(f"meta.{key}:{marker}")
                            break
    return (len(reasons) > 0, "; ".join(sorted(set(reasons))))


def detect_identity_mismatch(run_report: dict[str, Any]) -> list[str]:
    mismatches: list[str] = []
    for item in run_report.get("results") or []:
        if not isinstance(item, dict):
            continue
        audit = item.get("modelRoutingAudit") or {}
        if isinstance(audit, dict) and audit.get("identityStatus") == "mismatch":
            mismatches.append(
                f"{item.get('caseId')}: requested={audit.get('requestedModelId')} "
                f"providerModel={audit.get('providerModelId')} "
                f"returned={audit.get('providerReturnedModel')}"
            )
    return mismatches


def extract_sample_metrics(run_report: dict[str, Any]) -> dict[str, Any]:
    results = run_report.get("results") or []
    calls = 0
    prompt_tokens = 0
    completion_tokens = 0
    total_tokens = 0
    known_cost = 0.0
    cost_unknown = False
    statuses: list[str] = []
    q5_contamination = False

    for item in results:
        if not isinstance(item, dict):
            continue
        statuses.append(str(item.get("status") or "UNKNOWN"))
        meta = item.get("metadata") or {}
        if isinstance(meta, dict):
            c = meta.get("modelCalls")
            if isinstance(c, (int, float)):
                calls += int(c)
            usage = meta.get("usage") or {}
            if isinstance(usage, dict):
                prompt_tokens += int(usage.get("promptTokens") or usage.get("inputTokens") or 0)
                completion_tokens += int(usage.get("completionTokens") or usage.get("outputTokens") or 0)
                total_tokens += int(usage.get("totalTokens") or 0)
            cost = meta.get("estimatedCostUsd")
            if isinstance(cost, (int, float)) and cost > 0:
                known_cost += float(cost)
            else:
                cost_unknown = True
        if item.get("q5PrimitiveContamination") is True:
            q5_contamination = True

    if not results:
        cost_unknown = True

    return {
        "statuses": statuses,
        "modelCalls": calls,
        "promptTokens": prompt_tokens,
        "completionTokens": completion_tokens,
        "totalTokens": total_tokens,
        "estimatedCostUsd": None if cost_unknown else round(known_cost, 6),
        "costStatus": "unknown" if cost_unknown else "known",
        "q5PrimitiveContamination": q5_contamination,
    }


def build_sample_plan(gpt_model: str, gemini_model: str, batch_root: Path) -> list[dict[str, Any]]:
    return [
        {
            "order": 1,
            "sampleId": "01-b01-gpt",
            "caseId": "B01-01",
            "model": gpt_model,
            "label": "GPT-6.2-sol",
            "outDir": batch_root / "q5-model-eval-01-b01-gpt",
        },
        {
            "order": 2,
            "sampleId": "02-b01-gemini",
            "caseId": "B01-01",
            "model": gemini_model,
            "label": "Gemini 4 Neon",
            "outDir": batch_root / "q5-model-eval-02-b01-gemini",
        },
        {
            "order": 3,
            "sampleId": "03-b02-gemini",
            "caseId": "B02-01",
            "model": gemini_model,
            "label": "Gemini 4 Neon",
            "outDir": batch_root / "q5-model-eval-03-b02-gemini",
        },
        {
            "order": 4,
            "sampleId": "04-b02-gpt",
            "caseId": "B02-01",
            "model": gpt_model,
            "label": "GPT-6.2-sol",
            "outDir": batch_root / "q5-model-eval-04-b02-gpt",
        },
    ]


def build_benchmark_cmd(args: argparse.Namespace, sample: dict[str, Any]) -> list[str]:
    return [
        sys.executable,
        str(BENCHMARK_SCRIPT),
        "--api-base",
        args.api_base,
        "--frontend-base",
        args.frontend_base,
        "--cases",
        sample["caseId"],
        "--modes",
        "standard",
        "--model",
        sample["model"],
        "--out-dir",
        str(sample["outDir"]),
        "--approved-budget-usd",
        f"{args.per_sample_budget_usd:.2f}",
        "--width",
        "960",
        "--height",
        "540",
        "--fps",
        "24",
    ]


def write_ledger(path: Path, ledger: dict[str, Any]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(ledger, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")


def main() -> int:
    parser = argparse.ArgumentParser(description="Run Q5 4-sample G0 model comparison with unified ledger.")
    parser.add_argument("--api-base", required=True, help="Canvloom API base URL, e.g. http://127.0.0.1:18088")
    parser.add_argument("--frontend-base", required=True, help="Canvloom frontend base URL, e.g. http://127.0.0.1:15173")
    parser.add_argument("--gpt-model", default="gpt-6.2-sol", help="Registered GPT model ID")
    parser.add_argument("--gemini-model", required=True, help="Confirmed registered Gemini 4 Neon model ID")
    parser.add_argument(
        "--batch-root",
        default=str(REPO_ROOT / "data" / "motion-quality"),
        help="Root directory containing the 4 independent sample directories and batch-ledger.json",
    )
    parser.add_argument("--approved-budget-usd", type=float, default=10.0, help="Total approved USD budget (record only)")
    parser.add_argument("--per-sample-budget-usd", type=float, default=2.5, help="Suggested per-sample USD budget")
    parser.add_argument("--max-total-calls", type=int, default=24, help="Hard cumulative model call limit across all 4 samples")
    parser.add_argument(
        "--max-consecutive-upstream-failures",
        type=int,
        default=2,
        help="Cross-directory consecutive systematic upstream EOF/5xx failure circuit breaker",
    )
    parser.add_argument("--dry-run", action="store_true", help="Print commands and write dry-run ledger without calling models")
    args = parser.parse_args()

    batch_root = Path(args.batch_root).resolve()
    ledger_path = batch_root / "q5-model-eval-batch-ledger.json"
    plan = build_sample_plan(args.gpt_model, args.gemini_model, batch_root)

    ledger: dict[str, Any] = {
        "schemaVersion": "q5-model-eval-batch-ledger/v1",
        "startedAt": utc_now(),
        "finishedAt": None,
        "status": "RUNNING",
        "stopReason": None,
        "config": {
            "apiBase": args.api_base,
            "frontendBase": args.frontend_base,
            "gptModel": args.gpt_model,
            "geminiModel": args.gemini_model,
            "approvedBudgetUsd": args.approved_budget_usd,
            "perSampleBudgetUsd": args.per_sample_budget_usd,
            "maxTotalCalls": args.max_total_calls,
            "maxConsecutiveUpstreamFailures": args.max_consecutive_upstream_failures,
            "experimentFlags": {
                "enableTaskRouting": False,
                "enableCreativeDesign": False,
                "enableVisualReferences": False,
                "enableQ5Primitives": False,
                "qualityLoop": True,
                "mode": "standard",
            },
            "dryRun": args.dry_run,
        },
        "totals": {
            "samplesPlanned": len(plan),
            "samplesExecuted": 0,
            "totalModelCalls": 0,
            "promptTokens": 0,
            "completionTokens": 0,
            "totalTokens": 0,
            "estimatedCostUsd": None,
            "costStatus": "unknown",
            "consecutiveUpstreamFailures": 0,
            "anyQ5PrimitiveContamination": False,
        },
        "samples": [],
    }
    write_ledger(ledger_path, ledger)

    consecutive_upstream = 0
    known_cost_sum = 0.0
    any_cost_unknown = False

    for sample in plan:
        cmd = build_benchmark_cmd(args, sample)
        if args.dry_run:
            ledger["samples"].append(
                {
                    "order": sample["order"],
                    "sampleId": sample["sampleId"],
                    "caseId": sample["caseId"],
                    "model": sample["model"],
                    "outDir": str(sample["outDir"]),
                    "command": cmd,
                    "status": "DRY_RUN",
                }
            )
            continue

        remaining_calls = args.max_total_calls - ledger["totals"]["totalModelCalls"]
        if remaining_calls <= 0:
            ledger["status"] = "HALTED_CALL_BUDGET"
            ledger["stopReason"] = (
                f"Unified call budget exhausted ({ledger['totals']['totalModelCalls']}/{args.max_total_calls}) "
                f"before {sample['sampleId']}"
            )
            break

        if sample["outDir"].exists() and any(sample["outDir"].iterdir()):
            ledger["status"] = "HALTED_NONEMPTY_OUTDIR"
            ledger["stopReason"] = f"Output directory already exists and is non-empty: {sample['outDir']}"
            break

        sample_started = utc_now()
        print(f"[Q5 Batch] ({sample['order']}/{len(plan)}) Starting {sample['sampleId']} ({sample['caseId']} / {sample['model']})", flush=True)
        proc = subprocess.run(cmd, capture_output=True, text=True, cwd=str(REPO_ROOT))
        sample_finished = utc_now()

        report_path = sample["outDir"] / "run-report.json"
        run_report: dict[str, Any] = {}
        if report_path.exists():
            try:
                run_report = json.loads(report_path.read_text(encoding="utf-8"))
            except Exception as exc:
                run_report = {"parseError": str(exc)}

        metrics = extract_sample_metrics(run_report)
        upstream_fail, upstream_reason = has_systematic_upstream_failure(run_report, proc.stderr or "")
        mismatches = detect_identity_mismatch(run_report)

        if upstream_fail:
            consecutive_upstream += 1
        else:
            consecutive_upstream = 0

        ledger["totals"]["samplesExecuted"] += 1
        ledger["totals"]["totalModelCalls"] += metrics["modelCalls"]
        ledger["totals"]["promptTokens"] += metrics["promptTokens"]
        ledger["totals"]["completionTokens"] += metrics["completionTokens"]
        ledger["totals"]["totalTokens"] += metrics["totalTokens"]
        ledger["totals"]["consecutiveUpstreamFailures"] = consecutive_upstream
        if metrics["q5PrimitiveContamination"]:
            ledger["totals"]["anyQ5PrimitiveContamination"] = True

        if metrics["estimatedCostUsd"] is None:
            any_cost_unknown = True
        else:
            known_cost_sum += float(metrics["estimatedCostUsd"])

        ledger["totals"]["costStatus"] = "unknown" if any_cost_unknown else "known"
        ledger["totals"]["estimatedCostUsd"] = None if any_cost_unknown else round(known_cost_sum, 6)

        entry = {
            "order": sample["order"],
            "sampleId": sample["sampleId"],
            "caseId": sample["caseId"],
            "model": sample["model"],
            "outDir": str(sample["outDir"]),
            "reportPath": str(report_path) if report_path.exists() else None,
            "startedAt": sample_started,
            "finishedAt": sample_finished,
            "exitCode": proc.returncode,
            "metrics": metrics,
            "systematicUpstreamFailure": upstream_fail,
            "systematicUpstreamReason": upstream_reason or None,
            "identityMismatches": mismatches,
            "servedRuntimeSha256": (run_report.get("environment") or {}).get("servedRuntimeSha256")
            if isinstance(run_report, dict)
            else None,
            "stderrTail": (proc.stderr or "")[-1200:],
        }
        ledger["samples"].append(entry)
        write_ledger(ledger_path, ledger)

        if mismatches:
            ledger["status"] = "HALTED_IDENTITY_MISMATCH"
            ledger["stopReason"] = f"Upstream model identity mismatch in {sample['sampleId']}: {mismatches}"
            break

        if consecutive_upstream >= args.max_consecutive_upstream_failures:
            ledger["status"] = "HALTED_CIRCUIT_BREAKER"
            ledger["stopReason"] = (
                f"Cross-directory circuit breaker triggered after {consecutive_upstream} consecutive "
                f"systematic upstream failures (latest: {sample['sampleId']} / {upstream_reason})"
            )
            break

        if proc.returncode != 0 and not report_path.exists():
            ledger["status"] = "HALTED_ENV_OR_CONFIG_ERROR"
            ledger["stopReason"] = f"{sample['sampleId']} exited with code {proc.returncode} and produced no run-report.json"
            break

        if ledger["totals"]["totalModelCalls"] > args.max_total_calls:
            ledger["status"] = "HALTED_CALL_BUDGET"
            ledger["stopReason"] = (
                f"Unified call cap exceeded after {sample['sampleId']}: "
                f"{ledger['totals']['totalModelCalls']}/{args.max_total_calls}"
            )
            break

    if ledger["status"] == "RUNNING":
        ledger["status"] = "DRY_RUN_OK" if args.dry_run else "COMPLETED"
    ledger["finishedAt"] = utc_now()
    write_ledger(ledger_path, ledger)
    print(f"[Q5 Batch] Finished with status={ledger['status']} ledger={ledger_path}", flush=True)
    if ledger["stopReason"]:
        print(f"[Q5 Batch] Stop reason: {ledger['stopReason']}", flush=True)
    return 0 if ledger["status"] in ("COMPLETED", "DRY_RUN_OK") else 2


if __name__ == "__main__":
    raise SystemExit(main())

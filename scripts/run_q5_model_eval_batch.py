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

    for sample in run_report.get("samples") or []:
        if not isinstance(sample, dict):
            continue
        gen = sample.get("generation") or {}
        if isinstance(gen, dict):
            err = str(gen.get("error") or "")
            status = str(gen.get("status") or "").lower()
            if status in ("failed", "error", "degraded") or err:
                low = err.lower()
                for marker in SYSTEMATIC_UPSTREAM_MARKERS:
                    if marker in low:
                        reasons.append(f"generation:{marker}")
                        break
            ql = gen.get("qualityLoop") or {}
            if isinstance(ql, dict):
                ql_err = str(ql.get("error") or "").lower()
                for marker in SYSTEMATIC_UPSTREAM_MARKERS:
                    if marker in ql_err:
                        reasons.append(f"qualityLoop:{marker}")
                        break
    return (len(reasons) > 0, "; ".join(sorted(set(reasons))))


def detect_identity_mismatch(run_report: dict[str, Any]) -> list[str]:
    mismatches: list[str] = []
    for sample in run_report.get("samples") or []:
        if not isinstance(sample, dict):
            continue
        routing = sample.get("modelRouting") or {}
        if isinstance(routing, dict) and routing.get("modelIdentityStatus") == "mismatch":
            mismatches.append(
                f"{sample.get('id')}: requested={routing.get('modelRequested')} "
                f"providerModel={routing.get('providerModelId')} "
                f"returned={routing.get('modelReturned')}"
            )
    return mismatches


def extract_sample_metrics(run_report: dict[str, Any]) -> dict[str, Any]:
    samples = run_report.get("samples") or []
    calls = 0
    prompt_tokens = 0
    completion_tokens = 0
    reasoning_tokens = 0
    total_tokens = 0
    known_cost = 0.0
    cost_unknown = False
    statuses: list[str] = []
    render_statuses: list[str] = []
    q5_contamination = False
    identity_statuses: list[str] = []

    for sample in samples:
        if not isinstance(sample, dict):
            continue
        gen = sample.get("generation") or {}
        render = sample.get("render") or {}
        routing = sample.get("modelRouting") or {}
        prim_audit = sample.get("primitiveAudit") or {}

        statuses.append(str(gen.get("status") or "UNKNOWN"))
        render_statuses.append(str(render.get("status") or "UNKNOWN"))
        if isinstance(routing, dict) and routing.get("modelIdentityStatus"):
            identity_statuses.append(str(routing.get("modelIdentityStatus")))

        usage = gen.get("usage") if isinstance(gen, dict) else None
        if isinstance(usage, dict):
            c = usage.get("modelCalls") or usage.get("calls")
            if isinstance(c, (int, float)):
                calls += int(c)
            prompt_tokens += int(usage.get("promptTokens") or usage.get("inputTokens") or 0)
            completion_tokens += int(usage.get("completionTokens") or usage.get("outputTokens") or 0)
            reasoning_tokens += int(usage.get("reasoningTokens") or 0)
            total_tokens += int(usage.get("totalTokens") or 0)
            cost = usage.get("estimatedCostUsd")
            completeness = usage.get("costCompleteness")
            if isinstance(cost, (int, float)) and cost > 0 and completeness == "complete":
                known_cost += float(cost)
            else:
                cost_unknown = True
        else:
            cost_unknown = True

        # Fallback modelCalls from budget / metadata if usage omitted it
        if calls == 0 and isinstance(gen, dict):
            ql = gen.get("qualityLoop") or {}
            if isinstance(ql, dict) and isinstance(ql.get("callsUsed"), (int, float)):
                calls += int(ql["callsUsed"])

        if isinstance(prim_audit, dict) and prim_audit.get("q5PrimitiveContamination") is True:
            q5_contamination = True

    if not samples:
        cost_unknown = True

    return {
        "generationStatuses": statuses,
        "renderStatuses": render_statuses,
        "identityStatuses": identity_statuses,
        "modelCalls": calls,
        "promptTokens": prompt_tokens,
        "completionTokens": completion_tokens,
        "reasoningTokens": reasoning_tokens,
        "totalTokens": total_tokens,
        "estimatedCostUsd": None if cost_unknown else round(known_cost, 6),
        "costStatus": "unknown" if cost_unknown else "known",
        "q5PrimitiveContamination": q5_contamination,
    }


def build_sample_plan(
    gpt_model: str,
    gpt_channel: str,
    gemini_model: str,
    gemini_channel: str,
    batch_root: Path,
) -> list[dict[str, Any]]:
    return [
        {
            "order": 1,
            "sampleId": "01-b01-gpt",
            "caseId": "B01-01",
            "model": gpt_model,
            "channel": gpt_channel,
            "label": "GPT-6.2-sol",
            "outDir": batch_root / "q5-model-eval-01-b01-gpt",
        },
        {
            "order": 2,
            "sampleId": "02-b01-gemini",
            "caseId": "B01-01",
            "model": gemini_model,
            "channel": gemini_channel,
            "label": "Gemini 4 Neon",
            "outDir": batch_root / "q5-model-eval-02-b01-gemini",
        },
        {
            "order": 3,
            "sampleId": "03-b02-gemini",
            "caseId": "B02-01",
            "model": gemini_model,
            "channel": gemini_channel,
            "label": "Gemini 4 Neon",
            "outDir": batch_root / "q5-model-eval-03-b02-gemini",
        },
        {
            "order": 4,
            "sampleId": "04-b02-gpt",
            "caseId": "B02-01",
            "model": gpt_model,
            "channel": gpt_channel,
            "label": "GPT-6.2-sol",
            "outDir": batch_root / "q5-model-eval-04-b02-gpt",
        },
    ]


def build_benchmark_cmd(args: argparse.Namespace, sample: dict[str, Any]) -> list[str]:
    cmd = [
        sys.executable,
        str(BENCHMARK_SCRIPT),
        "live",
        "--out",
        str(sample["outDir"]),
        "--origin",
        args.origin,
        "--provider",
        args.provider,
        "--channel",
        sample["channel"],
        "--model",
        sample["model"],
        "--mode",
        "standard",
        "--quality-loop",
        "--disable-task-routing",
        "--disable-creative-design",
        "--disable-visual-references",
        "--disable-q5-primitives",
        "--sample-ids",
        sample["caseId"],
        "--approved-budget-usd",
        f"{args.per_sample_budget_usd:.2f}",
        "--allow-runtime-drift",
    ]
    if args.api_base:
        cmd.extend(["--api-base", args.api_base])
    return cmd


def write_ledger(path: Path, ledger: dict[str, Any]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(ledger, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")


def main() -> int:
    parser = argparse.ArgumentParser(description="Run Q5 4-sample G0 model comparison with unified ledger.")
    parser.add_argument("--origin", default="http://127.0.0.1:15173", help="Vite frontend render origin")
    parser.add_argument("--api-base", default="http://127.0.0.1:18088", help="Canvloom Go API base URL")
    parser.add_argument("--provider", required=True, help="Provider ID (e.g. prov_0bbca7e1-2b6b-48ca-9131-a0f9aee7222d)")
    parser.add_argument("--gpt-model", default="gpt-6.2-sol", help="Registered GPT model ID")
    parser.add_argument("--gpt-channel", required=True, help="Channel ID for GPT-6.2-sol")
    parser.add_argument("--gemini-model", required=True, help="Confirmed registered Gemini 4 Neon model ID")
    parser.add_argument("--gemini-channel", required=True, help="Confirmed Channel ID for Gemini 4 Neon")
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
    plan = build_sample_plan(args.gpt_model, args.gpt_channel, args.gemini_model, args.gemini_channel, batch_root)

    ledger: dict[str, Any] = {
        "schemaVersion": "q5-model-eval-batch-ledger/v1",
        "startedAt": utc_now(),
        "finishedAt": None,
        "status": "RUNNING",
        "stopReason": None,
        "config": {
            "origin": args.origin,
            "apiBase": args.api_base,
            "providerId": args.provider,
            "gptModel": args.gpt_model,
            "gptChannel": args.gpt_channel,
            "geminiModel": args.gemini_model,
            "geminiChannel": args.gemini_channel,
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
            "reasoningTokens": 0,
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
                    "channel": sample["channel"],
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
        print(
            f"[Q5 Batch] ({sample['order']}/{len(plan)}) Starting {sample['sampleId']} "
            f"({sample['caseId']} / {sample['model']} / {sample['channel']})",
            flush=True,
        )
        proc = subprocess.run(cmd, capture_output=True, text=True, cwd=str(REPO_ROOT))
        sample_finished = utc_now()

        report_path = sample["outDir"] / "report.json"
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
        ledger["totals"]["reasoningTokens"] += metrics["reasoningTokens"]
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
            "channel": sample["channel"],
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
            ledger["stopReason"] = f"{sample['sampleId']} exited with code {proc.returncode} and produced no report.json"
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

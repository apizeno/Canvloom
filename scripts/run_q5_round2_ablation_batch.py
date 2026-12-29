#!/usr/bin/env python3
"""
Canvloom Q5 Round-2 Exploratory Ablation Batch Runner (G1 Visual References & G2 Q5 Primitives).

Executes strictly 2 samples on B02-01 with gemini-4-neon (gemini.generate, 360000ms, Standard+QL, Q3/Q4 OFF)
in 2 independent directories with a unified cross-directory ledger (max 12 calls total, zero auto-retry).
Checks local Go API and Vite render server health before each sample to avoid mid-run proxy failures.
"""

from __future__ import annotations

import argparse
import json
import subprocess
import sys
import urllib.request
from datetime import datetime, timezone
from pathlib import Path
from typing import Any

REPO_ROOT = Path(__file__).resolve().parent.parent
BENCHMARK_SCRIPT = REPO_ROOT / "scripts" / "motion_q0_benchmark.py"


def utc_now() -> str:
    return datetime.now(timezone.utc).replace(microsecond=0).isoformat().replace("+00:00", "Z")


def check_url_alive(url: str, label: str) -> None:
    try:
        with urllib.request.urlopen(url, timeout=10) as resp:
            if resp.status >= 500:
                raise RuntimeError(f"{label} returned HTTP {resp.status}")
    except Exception as exc:
        raise RuntimeError(f"{label} health check failed ({url}): {exc}") from exc


def write_ledger(path: Path, ledger: dict[str, Any]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(ledger, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")


def extract_metrics(run_report: dict[str, Any]) -> dict[str, Any]:
    samples = run_report.get("samples") or []
    calls = 0
    in_tok = 0
    out_tok = 0
    tot_tok = 0
    gen_statuses: list[str] = []
    render_statuses: list[str] = []
    draft_render_statuses: list[str] = []
    identity_statuses: list[str] = []
    q5_contamination = False

    for s in samples:
        if not isinstance(s, dict):
            continue
        gen = s.get("generation") or {}
        rend = s.get("render") or {}
        dr = s.get("draftRender") or {}
        rt = s.get("modelRouting") or {}
        pa = s.get("primitiveAudit") or {}

        gen_statuses.append(str(gen.get("status") or "UNKNOWN"))
        render_statuses.append(str(rend.get("status") or "UNKNOWN"))
        draft_render_statuses.append(str(dr.get("status") or "UNKNOWN"))
        if isinstance(rt, dict) and rt.get("modelIdentityStatus"):
            identity_statuses.append(str(rt["modelIdentityStatus"]))
        tc = gen.get("totalCalls")
        if isinstance(tc, (int, float)):
            calls += int(tc)
        usage = gen.get("usage") or {}
        if isinstance(usage, dict):
            in_tok += int(usage.get("inputTokens") or 0)
            out_tok += int(usage.get("outputTokens") or 0)
            tot_tok += int(usage.get("totalTokens") or 0)
        if isinstance(pa, dict) and pa.get("q5PrimitiveContamination") is True:
            q5_contamination = True

    return {
        "generationStatuses": gen_statuses,
        "draftRenderStatuses": draft_render_statuses,
        "renderStatuses": render_statuses,
        "identityStatuses": identity_statuses,
        "modelCalls": calls,
        "inputTokens": in_tok,
        "outputTokens": out_tok,
        "totalTokens": tot_tok,
        "estimatedCostUsd": None,
        "costStatus": "unknown",
        "q5PrimitiveContamination": q5_contamination,
    }


def main() -> int:
    parser = argparse.ArgumentParser(description="Run Q5 Round-2 G1 & G2 ablation on B02-01 (gemini-4-neon).")
    parser.add_argument("--origin", default="http://127.0.0.1:15173")
    parser.add_argument("--api-base", default="http://127.0.0.1:18088")
    parser.add_argument("--provider", default=os.environ.get("CANVLOOM_EVAL_PROVIDER_ID", ""), required=False)
    parser.add_argument("--channel", default=os.environ.get("CANVLOOM_EVAL_CHANNEL_ID", ""), required=False)
    parser.add_argument("--model", default="gemini-4-neon")
    parser.add_argument("--batch-root", default=str(REPO_ROOT / "data" / "motion-quality"))
    parser.add_argument("--approved-budget-usd", type=float, default=10.0)
    parser.add_argument("--per-sample-budget-usd", type=float, default=5.0)
    parser.add_argument("--max-total-calls", type=int, default=12)
    args = parser.parse_args()

    batch_root = Path(args.batch_root).resolve()
    ledger_path = batch_root / "q5-round2-ablation-ledger.json"

    plan = [
        {
            "order": 1,
            "group": "G1",
            "label": "B02-01 · Gemini 4 Neon · G1 (Visual References ON, Q5 Primitives OFF)",
            "caseId": "B02-01",
            "outDir": batch_root / "q5-round2-b02-g1-visual-ref",
            "extraFlags": ["--enable-visual-references", "--disable-q5-primitives"],
        },
        {
            "order": 2,
            "group": "G2",
            "label": "B02-01 · Gemini 4 Neon · G2 (Visual References OFF, Q5 Primitives ON)",
            "caseId": "B02-01",
            "outDir": batch_root / "q5-round2-b02-g2-primitives",
            "extraFlags": ["--disable-visual-references", "--enable-q5-primitives"],
        },
    ]

    ledger: dict[str, Any] = {
        "schemaVersion": "q5-round2-ablation-ledger/v1",
        "startedAt": utc_now(),
        "finishedAt": None,
        "status": "RUNNING",
        "stopReason": None,
        "config": {
            "origin": args.origin,
            "apiBase": args.api_base,
            "providerId": args.provider,
            "channelId": args.channel,
            "model": args.model,
            "approvedBudgetUsd": args.approved_budget_usd,
            "perSampleBudgetUsd": args.per_sample_budget_usd,
            "maxTotalCalls": args.max_total_calls,
            "mode": "standard",
            "qualityLoop": True,
            "taskRoutingEnabled": False,
            "creativeDesignEnabled": False,
        },
        "totals": {
            "samplesPlanned": len(plan),
            "samplesExecuted": 0,
            "totalModelCalls": 0,
            "inputTokens": 0,
            "outputTokens": 0,
            "totalTokens": 0,
            "estimatedCostUsd": None,
            "costStatus": "unknown",
        },
        "samples": [],
    }
    write_ledger(ledger_path, ledger)

    for item in plan:
        # Health check both Go API and Vite render server before each sample
        check_url_alive(args.api_base + "/api/v1/models", "Canvloom Go API")
        check_url_alive(args.origin + "/", "Vite Frontend Server")

        if ledger["totals"]["totalModelCalls"] >= args.max_total_calls:
            ledger["status"] = "HALTED_CALL_BUDGET"
            ledger["stopReason"] = f"Call budget reached before {item['group']}"
            break

        if item["outDir"].exists() and any(item["outDir"].iterdir()):
            ledger["status"] = "HALTED_NONEMPTY_OUTDIR"
            ledger["stopReason"] = f"Output directory already exists: {item['outDir']}"
            break

        cmd = [
            sys.executable,
            str(BENCHMARK_SCRIPT),
            "live",
            "--out",
            str(item["outDir"]),
            "--origin",
            args.origin,
            "--api-base",
            args.api_base,
            "--provider",
            args.provider,
            "--channel",
            args.channel,
            "--model",
            args.model,
            "--mode",
            "standard",
            "--quality-loop",
            "--disable-task-routing",
            "--disable-creative-design",
            *item["extraFlags"],
            "--sample-ids",
            item["caseId"],
            "--approved-budget-usd",
            f"{args.per_sample_budget_usd:.2f}",
            "--allow-runtime-drift",
        ]

        started = utc_now()
        print(f"[Q5 Round-2] ({item['order']}/2) Starting {item['label']}", flush=True)
        proc = subprocess.run(cmd, capture_output=True, text=True, cwd=str(REPO_ROOT))
        finished = utc_now()

        report_path = item["outDir"] / "report.json"
        run_report = json.loads(report_path.read_text(encoding="utf-8")) if report_path.exists() else {}
        metrics = extract_metrics(run_report)

        ledger["totals"]["samplesExecuted"] += 1
        ledger["totals"]["totalModelCalls"] += metrics["modelCalls"]
        ledger["totals"]["inputTokens"] += metrics["inputTokens"]
        ledger["totals"]["outputTokens"] += metrics["outputTokens"]
        ledger["totals"]["totalTokens"] += metrics["totalTokens"]

        entry = {
            "order": item["order"],
            "group": item["group"],
            "caseId": item["caseId"],
            "outDir": str(item["outDir"]),
            "reportPath": str(report_path) if report_path.exists() else None,
            "startedAt": started,
            "finishedAt": finished,
            "exitCode": proc.returncode,
            "metrics": metrics,
            "servedRuntimeSha256": (run_report.get("environment") or {}).get("servedRuntimeSha256"),
            "stderrTail": (proc.stderr or "")[-1200:],
        }
        ledger["samples"].append(entry)
        write_ledger(ledger_path, ledger)

        if "mismatch" in metrics["identityStatuses"]:
            ledger["status"] = "HALTED_IDENTITY_MISMATCH"
            ledger["stopReason"] = f"Model identity mismatch in {item['group']}"
            break

        if proc.returncode != 0 and not report_path.exists():
            ledger["status"] = "HALTED_ENV_OR_CONFIG_ERROR"
            ledger["stopReason"] = f"{item['group']} failed with exit code {proc.returncode} and no report.json"
            break

    if ledger["status"] == "RUNNING":
        ledger["status"] = "COMPLETED"
    ledger["finishedAt"] = utc_now()
    write_ledger(ledger_path, ledger)
    print(f"[Q5 Round-2] Finished status={ledger['status']} ledger={ledger_path}", flush=True)
    return 0 if ledger["status"] == "COMPLETED" else 2


if __name__ == "__main__":
    raise SystemExit(main())

# Canvloom Development Status

- Current branch: `antigravity/motion-q5-references-primitives` (Q5 M1-M5 offline engineering + Round-1 4-sample model comparison unblinded + Round-2 G1/G2 B02-01 ablation executed; Draft PR #47 open, awaiting Round-2 exploratory human review & advisor analysis)
- Base main commit: `5f70e933d4bb7e7eec22e3a50e1565d7e78ddd1b` (PR #46 Q4 closeout squash-merged to `main`)
- Product version: `0.5.0`
- Current initiative: Motion Agent 2.5 Quality Enhancement — **Q5 M1-M5 Engineering Complete, Round-1 Unblinded & Round-2 Ablation Executed** (`Q5 Offline Engineering Acceptance: PASS` / `M3 Curated Cases: 6/8 formally promoted to curated_approved, C01 & C06 v1.1 revisions awaiting review` / `Q5 Round-1 Model Comparison (GPT-6.2-sol vs Gemini 4 Neon, G0, HEAD 909457c8): UNBLINDED (16/24 calls, 491,907 tokens, B02 draft 4.000 vs 2.286, Gemini final 4.143 & 4.000 with 2/2 strict usable)` / `Q5 Round-2 Ablation (B02-01 Gemini 4 Neon G1/G2): EXECUTED (7/12 calls, 106,530 tokens, cost=unknown; G1 honest no_admitted_reference_fallback due to stale frontend/dist manifest hash; G2 4 Q5 contracts injected, 0/4 called by model, QL rolled back to rev-000) — PENDING EXPLORATORY BLIND REVIEW` / `Default Strategy: Static Compatibility`; see `docs/motion-quality/Q5-round2-ablation-eval-report.md`, `docs/motion-quality/Q5-round1-model-eval-index.json`, `docs/motion-quality/Q5-round2-ablation-index.json`, and `docs/motion-quality/Q5-model-comparison-live-eval-report.md`)
- Active milestone: Q0 PASS / Q1 PASS / Q2 CLOSED / Q3 CLOSED / Q4 CLOSED / Q5 Round-1 Unblinded + Round-2 Ablation Pending Exploratory Review
- Status: Q5 Round-2 Ablation Pending Exploratory Human Review (Draft PR #47)
- Last verified at: 2026-12-16 America/Los_Angeles

## Baselines and protected history

- `motion-m8-quality-baseline` remains at `95592a3403943779755f6af807ec2935e3f146df`.
- PR #37 merged Q0 closeout at `ba7a3cedae06a587e3e6e816a67d07e6278dc888`.
- PR #38 merged E0-E8 engineering readiness at `d832015c95d759699a63e72e0175331965d166be`.
- PR #39 merged private vulnerability reporting confirmation at `6f044eed2a49caab43ae8f2ed9db27662eb1f58f`.
- PR #40 merged Q0 PASS closeout at `c95877c`.
- PR #41 merged Q1 dynamic BudgetPlanner at `f9dd401`.
- PR #42 merged Q2 QualityLoop at `6c199a760658292ba6f8a8c17fb2aea2c71d3f47`.
- PR #43 merged Q3-Q8 roadmap alignment at `85e588d2671aca4db03adbb3aba20ccfa1844da9`.
- PR #44 merged Motion Studio Style DNA UI & scrollbar fix at `61ea766953905bc36105a5a906780560ffbad974`.
- Frozen SHA-256 indexes remain intact under `docs/motion-quality/` (`Q0-live-baseline-index.json`, `Q1-live-baseline-index.json`, `Q2-live-baseline-index.json`, `Q3-live-baseline-index.json`, `Q4-live-baseline-index.json`).
- Local MP4, keyframes, archive ZIP files and test databases remain ignored under `data/`.

## Q3 Closeout Summary

- **Engineering Acceptance: `PASS`** — F01 runtime contract fix, M8 SQLite metadata migration (`00008`) & versioned sync, bilingual lexical retrieval, unified post-serialization budgeting & dedup, `RetrievalTrace`, benchmark rolled-back candidate persistence & EOF batch stop, and continuous Style DNA browser-e2e regression all verified with 5/5 CI green.
- **Quality Improvement Target: `NOT ACHIEVED`** — 4-sample controlled interleaved evaluation on Commit `3d13e20` (`gpt-6.2-sol`, `openai.responses`, 4/4 movies, 19/24 calls, 0 EOF):
  - Control (Static Compatibility + F01 fix) draft mean: **`3.714 / 5.0`** (`B01: 4.286`, `B02: 3.143`; human preference `2/2`; raw usable `1/2`, with maintainer note that B01 is not yet commercial-grade).
  - Q3 Experimental draft mean: **`1.786 / 5.0`** (`B01: 1.000`, `B02: 2.571`; human preference `0/2`; severe text overlap `2/2`, severe occlusion `2/2`).
- **Default Strategy Adjustment** — Default routing switched to **Static Compatibility** (`enableTaskRouting` is strictly experimental opt-in with global disable > request disable > explicit opt-in > default false precedence) across all generation and repair entrypoints.
- **Positive Study Case Archived** — `docs/motion-quality/cases/q3-b01-ctrl-reference-study.md` records zero-paid static analysis of the `4.286/5` B01-01 Control artifact.

## Q4 Closeout Summary

- **Q4 Offline Engineering Acceptance: `PASS`** — Q4-01～Q4-14, PR #46 5-item review closeout, and final 3 targeted fixes (excluding budget-unreviewed styleframes from automatic freeze, reserving Pro dual-styleframe consistency image slots inside `MaxFrames=12`, and B02 static blank-rejection root-cause verification + preventing unapproved SVG snippet leakage).
- **Q4 Batch 1 Quality Improvement Target: `NOT ACHIEVED`** (`668b2237`, 4/4 movies, 23/30 calls, 168,339 tokens, 0 EOF, cost=`unknown`):
  - CTRL draft mean **`3.643/5`** (`B01 Pro: 3.857`, `B02 Std: 3.429`; raw usable `1/2`, 8 calls / 61,680 tokens) vs Q4 **`2.571/5`** (`B01 Pro: 3.143`, `B02 Std Brief-only: 2.000`; raw usable `0/2`, 15 calls / 106,659 tokens).
  - **Styleframe Conditioning Mechanism: `PARTIALLY VALIDATED`** — Pack C scored `4/5` faithful preservation & `4/5` motion retention (only 2 styleframes on B01 actually attached; B02 degraded to Brief-only), showing the primary bottleneck is static LLM-authored Styleframe aesthetic quality rather than transmission.
- **Q4.4 Full Live Acceptance: `INCOMPLETE`** — B03 live pair and pure-text model verification explicitly deferred (no lowered thresholds).
- **Default Strategy**: Remains **`Static Compatibility`**; Q4 Creative Design remains **`Experimental Opt-in`**.
- **Retrospective & Case Studies**: `docs/motion-quality/Q0-Q4-quality-retrospective.md` and `docs/motion-quality/cases/q4-batch1-case-studies.md`.

## Next approved order

1. Squash-merge PR #46 (`antigravity/motion-q4-creative-design`) to `main` and verify 5/5 `main` CI green.
2. Await maintainer authorization to initialize **Q5** (Reference Library 2.0: curated visual references, real keyframes, executable composable primitives, and license-clean design patterns targeting B01/B02/B03).

## Handoff notes

Read `docs/engineering/agent-handoff.md`, `docs/motion-quality/Q4-creative-styleframe-report.md`, and `docs/motion-quality/Q0-Q4-quality-retrospective.md` before changing the repository. Keep `motion-m8-quality-baseline` immutable and preserve all frozen Q0～Q4 evidence indexes. All PR titles and bodies must be written in Simplified Chinese.

# Canvloom Development Status

- Current branch: `antigravity/motion-q8-integration` (Draft PR #51, kept `DRAFT`; Q8-M1/M2/M3 zero-paid integration & full production regression completed, awaiting independent technical advisor review & maintainer budget authorization for Q8-M4; Q8-M4/M5 NOT started)
- Base main commit: `483447d94f1366b0f562b9320a51356c3ba63eba` (PR #50 Q7 closeout Squash Merged; CI Run `51753723959` 5/5 green; local/remote Q7 branches cleaned)
- Product version: `0.5.0`
- Current initiative: Motion Agent 2.5 Quality Enhancement — **Q8 Integration, Quality Regression & Release Acceptance (M1–M3 Zero-Paid Engineering Complete on Draft PR #51)** (all Q3–Q7, `enableThreeHybrid`, and Blender extension remain default OFF under `Static Compatibility`; Q7 historical conclusions remain untouched: `humanQualityImproved=NOT_PROVEN`, `C3` real autonomous GLB `NOT_VERIFIED`, `costUsd=unknown`)
- Active milestone: Q0 PASS / Q1 PASS / Q2 CLOSED / Q3 CLOSED / Q4 CLOSED / Q5 CLOSED / Maintenance PR #48 CLOSED / Q6 CLOSED (PR #49) / Q7 CLOSED (PR #50 merged at `483447d9`, Q7 artistic quality gain `NOT_PROVEN`, C3 real GLB `NOT_VERIFIED`) / **Q8-M1/M2/M3 ZERO-PAID ENGINEERING COMPLETE ON DRAFT PR #51 (NOT READY / NOT MERGED)**
- Status: Completed Q8-M1 (`ModePolicy`, cross-model degradation, `P0-30` single-hero clipping gate + verified transient entrance positive test), Q8-M2 (three unified Studio entrypoints, Auto Style, backend-verified Q7-A `reference_only` styleframe upload/reuse governance, per-run paid image-gen authorization lifecycle + multi-channel BYOK image routing UI, `1920x1080` layout fix, real-backend Studio + MP4 E2E), and Q8-M3 (4 pre-M3 fixes, unified Q4 Creative Design + Q7-A/B `QualityRun` integration with strict fail-closed `production_asset` governance requiring existing readable governance, `usageClass=production_asset`, `verified=true`, and SHA-256 integrity, strict M8 manifest negative tests, full zero-paid production regression suite, feature-flag/rollback runbook, and Q8-M4 minimal live evaluation proposal in `docs/motion-quality/Q8-M3-engineering-acceptance-report.md`); zero paid model calls (`0` text, `0` image); artistic quality remains `NOT_PROVEN`, C3 real GLB remains `NOT_VERIFIED`, Q8-M4/M5, M9, Audio & Advanced AI 3D Modeling NOT executed; all frozen historical evidence & scores preserved untouched
- Last verified at: 2026-12-26 America/Los_Angeles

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

1. Complete independent technical advisor review of Q8-M3 engineering acceptance on Draft PR #51 (`antigravity/motion-q8-integration`, 5/5 CI green).
2. Await explicit maintainer budget & provider authorization for the Q8-M4 minimal live evaluation matrix (`docs/motion-quality/Q8-M3-engineering-acceptance-report.md` Section 6) before running any paid model calls.

## Handoff notes

Read `docs/engineering/agent-handoff.md`, `docs/motion-quality/Q6-final-closeout-acceptance-report.md`, and `docs/motion-quality/Q7-architecture-contract-addendum.md` before changing the repository. Keep `motion-m8-quality-baseline` immutable and preserve all frozen Q0～Q6 evidence indexes. All PR titles and bodies must be written in Simplified Chinese via standalone UTF-8 Markdown `--body-file`.

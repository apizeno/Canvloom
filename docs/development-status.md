# Canvloom Development Status

- Current branch: `main` (Q8 experimental engineering closeout merged via PR #51; `antigravity/motion-q8-integration` closed & cleaned after post-merge `main` CI verification)
- Product version: `0.5.0` (no version bump, no Tag, no Release)
- Default runtime policy: `Static Compatibility` (all Q3–Q7 experimental features, `enableThreeHybrid`, Blender extension, paid image authorization, and visual quality diagnostics remain default OFF)
- Active milestone: Q0 PASS / Q1 PASS / Q2 CLOSED / Q3 CLOSED / Q4 CLOSED / Q5 CLOSED / Maintenance PR #48 CLOSED / Q6 CLOSED (PR #49) / Q7 CLOSED (PR #50) / **Q8 EXPERIMENTAL ENGINEERING CLOSEOUT COMPLETED (PR #51)** — **STOPPED, AWAITING MAINTAINER & INDEPENDENT TECHNICAL ADVISOR DIRECTION FOR NEXT STAGE**
- Status: Completed Q8 experimental engineering closeout (`docs/motion-quality/Q8-final-closeout-report.md`): merged Q8-M1~M3 unified integration & fail-closed production asset governance, Canvloom brand Logo & `api-zeno` sponsor section, public repo privacy gate (`check_public_repo_hygiene.py`, `P0=0 P1=0`), zero-paid visual quality diagnostics, T1–T3 template-first engineering & dual user HTML templates faithful adaptation, MIT audio governance + FFmpeg/FFprobe fail-closed pipeline, Motion Studio IA refactor & WCAG AA contrast polish, and in-place Style DNA preview replacement for `card-product-show` & `3d-product-explainer` with static card order & zero layout jump. **All honest negative/unproven quality conclusions remain permanently frozen**: `Q8.4=NOT_ACHIEVED`, `artisticQuality=NOT_PROVEN`, `commercialUsability=FAIL`, Q8-M4 (`4/8` valid, `1.85/5`, `0/4` usable), T4 (`3.63/5` overall with Gemini `4.04/5` single-sample positive signal only, GPT `2.60/5`, true-3D EOF `INCOMPLETE / NOT_VERIFIED`), T5 (`FAIL / NOT_ACHIEVED`, `2.75/5`, `0/7` usable), T6-B0 (`FAIL / NOT_ACHIEVED`, `1.61/5`), dual user template audio (`AUDIO_QUALITY_FAIL / ENGINEERING_ONLY`, `2/5`), T7 human review (`NOT_RUN / PENDING_REVIEW`), and `costUsd=unknown`. M9, Audio & Advanced AI 3D Modeling NOT started.
- Last verified at: 2026-12-31 America/Los_Angeles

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

1. Completed maintainer-authorized **Template-First Phase T4 Controlled Live Evaluation & Blind Review Closeout** (`q8-t4-live-20261228`, executed on `65a5489a6bdf189a8ec72483aa680af7cde3de56`, archived at `2ea04be0e349615df65231c472caae9d2cc61a90` with CI Run `52257578295` 5/5 green: `7/8` valid MP4s, `18/18` cumulative text calls, `0` image calls, `233,036` tokens, `costUsd=unknown`; blind mean `3.63/5.00` overall [`gemini-4-neon` `4.04/5` with `4/5` commercial usable, single-sample positive signal `4.60/5` on `T4-G1-03` Pro + frozen `reference_only` styleframe; `gpt-6.2-sol` `2.60/5` with `0/2` commercial usable]; `T4-G2-02` Three.js+Blender GLB failed at upstream EOF so true-3D live comparison remains `INCOMPLETE / NOT_VERIFIED`; archived at `docs/motion-quality/Q8-T4-live-evaluation-report.md` & `docs/motion-quality/Q8-T4-live-baseline-index.json`; next-stage roadmap prepared at `docs/roadmap/Canvloom_T5_Model_Routing_and_Asset_First_Quality_Roadmap.md`).
2. Completed & Frozen **T5 Dual-Template Visual Remake (`v2.0.0-t5`, 20.0s, 24fps), Maintainer Blind Review (`FAIL / NOT_ACHIEVED`) & Public Repo Privacy Governance** (`1bd81b0c0f3a8f7cfaaf2a4217c508532ada6266`, CI Run `52497015063` 5/5 green) on Draft PR #51: maintainer completed 8/8 blind review of batch `q8-t5-dual-remake-20261229` with honest verdict **overall mean `2.75/5.00`, commercial usability `0/7` (1 unselected)** — Birthday remake mean `2.44/5.00` vs prototype `2.67/5.00`, New Year remake mean `3.00/5.00` vs prototype `3.00/5.00`. All original T5 videos, score JSONs, unblinding maps, ledgers, and SHA-256 indexes remain frozen untouched.
3. Completed **Review Workbench Global Export/Save Fix & T6-A New Year Code-Rain & Fireworks 3-Concept Creative Storyboards (`q8-t6a-newyear-storyboards-20261229`)**: fixed global `exportScoresJson()`/`saveScores()`/`copyMarkdown()` active-tab dispatch & HTTP 4xx/5xx/network error handling with Playwright regression (`scripts/test_workbench_export_save_regression.py`), produced 3 distinct creative concepts × 6 HD `reference_only` storyboards + 3 overviews + director scripts + music/sound design plans + Tab 11 review workbench (`docs/motion-quality/Q8-T6A-newyear-creative-storyboards-plan.md`).
4. Completed & Frozen **T6-B0 Three Real-Time 5-Second Climax Prototypes (`q8-t6b0-climax-prototypes-20261229`)**: engineering verified 3/3 PASS (0 paid calls), maintainer completed 18/18 blind ratings with honest artistic verdict **`FAIL / NOT_ACHIEVED`** (overall mean `1.61/5.00`; visual impact `1/5` across all 3 prototypes; Prototype C `2.67/5`, Prototype B `1.17/5`, Prototype A `1.00/5`).
5. Completed **T7 Modular Pre-Built New Year Template (`tpl-newyear-code-rain-fireworks v3.0.0-t7`, `q8-t7-newyear-template-20261229`, 0 paid calls)**: built 7 modular shot scripts (`S01`–`S07`) + optical glow sprite engine (`frontend/public/motion/templates/newyear_v3/`), upgraded Go `TemplateSpec` (`ShotSpec[]`, `ObjectGraph`, `TransitionGraph`, 10-field `ApplyTemplatePatch` + Undo, 12-point MIT audio plan), verified 0 JS errors / 0 external network / 11 probed objects / deterministic seek / native `1920×1080` 16:9 & `9:16` 20.0s H.264+AAC MP4s (`durationDelta=0.0s`) + edited-field visual delta (`MAD=20.992`), and added Tab 13 review workbench. Report: `docs/motion-quality/Q8-T7-newyear-modular-template-acceptance-report.md`.
6. **Q8 EXPERIMENTAL ENGINEERING CLOSEOUT COMPLETED (PR #51)**: Merged verified engineering work into `main` with `VERSION=0.5.0` and `Static Compatibility` default policy; all honest negative/unproven artistic quality verdicts remain frozen (`Q8.4=NOT_ACHIEVED`, `artisticQuality=NOT_PROVEN`, `commercialUsability=FAIL`, T5/T6-B0 `FAIL`, `AUDIO_QUALITY_FAIL / ENGINEERING_ONLY`, T7 `NOT_RUN`). **STOP & WAIT**: Do not start T8, M9, Audio, or Advanced AI 3D Modeling until the maintainer and independent technical advisor issue explicit next-stage instructions.
7. **Independent Infrastructure Planning Registered — Canvloom Local AI Runtime (`L0`–`L6`)**: Formal architecture & roadmap finalized at `docs/roadmap/Canvloom_Local_AI_Runtime_Roadmap.md` with status **`规划完成 / 待实施授权`** (L0 planning acceptance is strictly separated from L1 implementation authorization; pure documentation planning, zero production code changes, zero runtime/weight installs, zero paid API calls; does not reopen Q7/Q8 or alter existing approved R&D order or `VERSION=0.5.0`).

## Handoff notes

Read `docs/engineering/agent-handoff.md`, `docs/motion-quality/Q6-final-closeout-acceptance-report.md`, and `docs/motion-quality/Q7-architecture-contract-addendum.md` before changing the repository. Keep `motion-m8-quality-baseline` immutable and preserve all frozen Q0～Q6 evidence indexes. All PR titles and bodies must be written in Simplified Chinese via standalone UTF-8 Markdown `--body-file`.

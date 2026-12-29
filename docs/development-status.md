# Canvloom Development Status

- Current branch: `antigravity/motion-q8-integration` (Draft PR #51, kept `DRAFT`; Q8-M1/M2/M3 zero-paid engineering complete; Q8-M4 controlled 8-sample live eval archived with honest `Q8.4=NOT_ACHIEVED`, `artisticQuality=NOT_PROVEN`, `C3=VERIFIED_ENGINEERING_ONLY (visual 1.00/5 FAIL)`, plus zero-paid SVG/MotionSpec-lifecycle/Gemini-EOF diagnostics & fixes; awaiting independent technical advisor review; NO new paid evaluation authorized)
- Base main commit: `483447d94f1366b0f562b9320a51356c3ba63eba` (PR #50 Q7 closeout Squash Merged; CI Run `51753723959` 5/5 green; local/remote Q7 branches cleaned)
- Product version: `0.5.0`
- Current initiative: Motion Agent 2.5 Quality Enhancement — **Q8 Integration, Quality Regression & Release Acceptance (M1–M3 Zero-Paid Engineering Complete on Draft PR #51)** (all Q3–Q7, `enableThreeHybrid`, and Blender extension remain default OFF under `Static Compatibility`; Q7 historical conclusions remain untouched: `humanQualityImproved=NOT_PROVEN`, `C3` real autonomous GLB `NOT_VERIFIED`, `costUsd=unknown`)
- Active milestone: Q0 PASS / Q1 PASS / Q2 CLOSED / Q3 CLOSED / Q4 CLOSED / Q5 CLOSED / Maintenance PR #48 CLOSED / Q6 CLOSED (PR #49) / Q7 CLOSED (PR #50 merged at `483447d9`, Q7 artistic quality gain `NOT_PROVEN`, C3 real GLB `NOT_VERIFIED`) / **Q8-M1/M2/M3 ENGINEERING COMPLETE + Q8-M4 HONEST ARCHIVE (`Q8.4=NOT_ACHIEVED`, `artisticQuality=NOT_PROVEN`) ON DRAFT PR #51 (NOT READY / NOT MERGED)**
- Status: Completed Q8-M1/M2/M3 zero-paid integration, Canvloom Brand Logo & README api-zeno sponsor integration, maintainer-authorized Q8-M4 controlled 8-sample live evaluation (`q8-m4-live-20261226`, executed on `4207fe9f34c82be0f393ab4ea79981f71ed548ad`: `15/18` text calls, `0` image calls, `257,359` tokens, `costUsd=unknown`, `4/8` valid MP4s, blind mean `1.85/5`, commercial usability `0/4`, `Q8.4=NOT_ACHIEVED`, `artisticQuality=NOT_PROVEN`, `C3=VERIFIED_ENGINEERING_ONLY` with placeholder GLB visual `1.00/5 FAIL`), archived SHA-256 index (`docs/motion-quality/Q8-live-baseline-index.json`) & report (`docs/motion-quality/Q8-M4-live-evaluation-report.md`), tightened zero-paid production-chain replays (`77a1234a1`, CI Run `52059411128` 5/5 green; session-observed `API error ... streamGenerateContent ... EOF` classified as `external_execution_environment_error`), AND zero-paid opt-in Visual Quality Architecture + real production data collector (`docs/motion-quality/Q8-visual-quality-architecture-plan.md`, `internal/motion/critic/visual_quality_collector.go`, non-optimistic export `evidenceStatus` [`verified_passed`/`verified_failed`/`not_run`/`evidence_unavailable`], strict fail-closed `AuthorizedForProduction=false` for placeholder/test/unverified/reference_only/ungoverned assets with explicit heuristic disclosure, 11-path coverage matrix, 11-subtest Go HTTP+SQLite replay `TestQ8VisualQualityProductionReplay9Scenarios`, and real browser-sandbox-to-FFmpeg E2E `scripts/test_q8_visual_quality_browser_ffmpeg_e2e.py`, all with `0` text/`0` image/`0` external calls — engineering diagnostics PASS does NOT alter `Q8.4=NOT_ACHIEVED` or `artisticQuality=NOT_PROVEN`); all Q0–Q7 frozen evidence untouched; `Static Compatibility` remains default with Q3–Q7 default OFF; M9, Audio & Advanced AI 3D Modeling NOT executed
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

1. Completed maintainer-authorized **Template-First Phase T4 Controlled Live Evaluation & Blind Review Closeout** (`q8-t4-live-20261228`, executed on `65a5489a6bdf189a8ec72483aa680af7cde3de56`, archived at `2ea04be0e349615df65231c472caae9d2cc61a90` with CI Run `52257578295` 5/5 green: `7/8` valid MP4s, `18/18` cumulative text calls, `0` image calls, `233,036` tokens, `costUsd=unknown`; blind mean `3.63/5.00` overall [`gemini-4-neon` `4.04/5` with `4/5` commercial usable, single-sample positive signal `4.60/5` on `T4-G1-03` Pro + frozen `reference_only` styleframe; `gpt-6.2-sol` `2.60/5` with `0/2` commercial usable]; `T4-G2-02` Three.js+Blender GLB failed at upstream EOF so true-3D live comparison remains `INCOMPLETE / NOT_VERIFIED`; archived at `docs/motion-quality/Q8-T4-live-evaluation-report.md` & `docs/motion-quality/Q8-T4-live-baseline-index.json`; next-stage roadmap prepared at `docs/roadmap/Canvloom_T5_Model_Routing_and_Asset_First_Quality_Roadmap.md`).
2. Completed **T5 Dual-Template Visual Remake (`v2.0.0-t5`, 20.0s, 24fps) & Public Repo Privacy Governance** on Draft PR #51 (`antigravity/motion-q8-integration`): upgraded both `tpl-seaside-birthday-postcard` and `tpl-newyear-code-rain-fireworks` to 20.0s layered visual + procedural Canvas/SVG/GSAP remakes with 15 original MIT-licensed BGM/SFX tracks, fixed P0-01/02/03 (unified blind-review paths + unplayable guard + solo audio switch, 8 persistent 1080p 24fps MP4s in `data/motion-quality/q8-t5-dual-remake-20261229/`, MotionStudio dual-template cards + authoritative `durationSec`/`aspectRatio`/`fps`/`audioPlan` export sync), completed full-repo P0/P1 privacy audit & sanitization (`0` P0 real secrets, `36 -> 0` P1 private UUIDs in PR #51, added `scripts/check_public_repo_hygiene.py` into `engineering-docs` CI). Published `docs/motion-quality/Q8-T5-dual-template-remake-acceptance-report.md` & `docs/engineering/public-repo-privacy-governance-report.md`. Kept `DRAFT`, `VERSION=0.5.0`, `Static Compatibility` default, and preserved `Q8.4=NOT_ACHIEVED` / `artisticQuality=NOT_PROVEN` / `commercialUsability=FAIL` pending maintainer blind review.
3. Await independent technical advisor review, T5 birthday human blind review, and explicit maintainer written authorization before any next-round paid evaluation, Ready-for-Review, Merge, Version bump, Tag, or Release.

## Handoff notes

Read `docs/engineering/agent-handoff.md`, `docs/motion-quality/Q6-final-closeout-acceptance-report.md`, and `docs/motion-quality/Q7-architecture-contract-addendum.md` before changing the repository. Keep `motion-m8-quality-baseline` immutable and preserve all frozen Q0～Q6 evidence indexes. All PR titles and bodies must be written in Simplified Chinese via standalone UTF-8 Markdown `--body-file`.

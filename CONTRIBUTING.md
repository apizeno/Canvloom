# Contributing to Canvloom

Thank you for your interest in contributing to **Canvloom**!

## Development Setup

1. Fork and clone the repository:
   ```bash
   git clone https://github.com/apizeno/Canvloom.git
   cd Canvloom
   ```
2. Run backend tests:
   ```bash
   go test ./...
   ```
3. Install and build the frontend:
   ```bash
   cd frontend
   pnpm install
   pnpm build
   ```

Read `AGENTS.md` and `docs/development-status.md` before starting work. The repository uses Go, React/TypeScript, SQLite and pnpm. Docker is available for self-hosted validation.

PowerShell equivalent from the repository root:

```powershell
go test ./...
go build ./cmd/server
Set-Location frontend
pnpm install --frozen-lockfile
pnpm typecheck
pnpm build
Set-Location ..
python scripts/test_motion_q0.py
```

The optional browser smoke test needs `python -m pip install -r requirements-dev.txt` and `python -m playwright install chromium`. It starts isolated local services and does not call a provider.

## Guidelines

- **Keep secrets out of git and logs**: Never commit API keys, `.env` files, or `data/` directories. All provider credentials must go through `internal/credential`.
- **Mock upstream HTTP calls in tests**: Protocol adapters under `internal/protocol/adapters/` should include `net/http/httptest` unit tests covering normal responses, error normalization, and timeout/uncertain states.
- **Respect the theme & i18n system**: Use `--cv-*` semantic CSS variables in `frontend/src/index.css` so both Dark Mode and Apple Gray Light Mode remain consistent, and add both `zh` and `en` keys in `frontend/src/i18n/index.ts`.
- **Small, focused PRs**: Include a clear description of what changed and how it was tested.
- Keep one PR focused on one reviewable problem. Mark non-applicable checks as `N/A` and explain why.
- Do not commit `.env`, `data/`, credentials, private provider URLs, user projects, generated media or unsanitized logs.
- Changes to Motion runtime, security, credentials, migrations or protocol adapters need the relevant regression tests and a compatibility note.
- New Skills, cases, fonts, images, videos and third-party code need source, version, license and validation notes.
- Real model calls require explicit budget authorization. Mock or bundled examples must not be described as real generation.
- Preserve `motion-m8-quality-baseline` and the historical Q0 archive. Do not edit Q0 to PASS without real evidence.

## Branch, PR & Version Governance

- `main` is the long-lived primary branch. Never implement feature work directly on `main`.
- Create an isolated branch from the latest verified `main` (for example `antigravity/motion-q7-multimodal-assets`, `codex/*`, or `hotfix/*`). Do not force-push or rewrite shared history without explicit maintainer authorization.
- **Simplified Chinese PR Standard (Mandatory)**:
  - All PR titles, descriptions, change summaries, verification evidence, risks, and known limits MUST be written in **Simplified Chinese** (Conventional Commits prefixes such as `feat(motion):`, file paths, code identifiers, and technical terms may remain in English).
  - Always create and update PR bodies via standalone UTF-8 Markdown files using `gh pr create --draft --title "..." --body-file pr_body.md` and `gh pr edit <PR#> --body-file pr_body.md`. Never rely on fragile shell string concatenation that corrupts Markdown line breaks, and always verify the rendered PR body on GitHub after updating.
  - Formal PR descriptions MUST cover: (1) stage goals, (2) core architecture/code changes, (3) key engineering issues & fixes, (4) live evaluation & human review status (if executed), (5) automated tests & CI verification, (6) known limits, risks & unfinished items, and (7) final acceptance status & document index. At stage closeout, rewrite the final PR body cleanly instead of appending raw dev logs.
- **PR Merge & Branch Cleanup Workflow**:
  1. Open a Simplified Chinese **Draft PR** and pass all local automated checks.
  2. Verify all five GitHub Actions CI checks (`backend`, `frontend`, `motion-q0`, `engineering-docs`, `browser-e2e`).
  3. Complete independent technical review and address review feedback, then re-verify CI on the latest HEAD SHA.
  4. Only after explicit maintainer authorization, mark the PR Ready for Review and perform **Squash Merge** (never auto-merge).
  5. Sync local `main` and verify all five CI checks pass on the merged `main` commit.
  6. **Safe Branch Cleanup**: Before deleting a merged feature branch (`antigravity/*`, `codex/*`, `hotfix/*`), verify that the PR is merged, `main` CI is green, no unmerged unique commits remain (for Squash Merge, verify via PR merge state and diff rather than ancestor checks alone), no other active PR depends on it, and the local working tree is clean. Verify GitHub `delete_branch_on_merge`, delete the local feature branch, prune remote-tracking refs, and record the cleanup result in the final report. Never delete `main`, `motion-m8-quality-baseline`, release tags, or unmerged branches.
- Formal releases and frozen quality baselines are preserved long-term via Git Tags (`vX.Y.Z`, `motion-m8-quality-baseline`) rather than keeping merged feature branches alive.
- The repository root `VERSION` file is the single source of truth for the application version. Run `python scripts/check_version_consistency.py` (and `--release-tag vX.Y.Z` before tagging a release) to verify synchronization across `VERSION`, `frontend/package.json`, `internal/version/version.go`, and `docs/development-status.md`.

## Third-Party Dependencies, 3D Extensions, and License Compliance

- Prefer reusing well-maintained open-source libraries and standard asset formats (e.g., on-demand Three.js for browser 3D rendering, standard GLB/glTF 2.0 interchange, CC0 textures/HDRIs) instead of reinventing core engines.
- Never infer that model weights, sample assets, textures, fonts, or transitive dependencies are freely redistributable solely from a repository's top-level license. Never copy GPL source code into Canvloom's MIT core without explicit maintainer review and legal boundary isolation.
- External heavy tools such as Blender must remain optional on-demand extensions (never bundled into Canvloom's default installer or base Docker image). Any future installation or execution bridge must run via the trusted backend/host after explicit user confirmation, enforce official allowlisted sources with SHA-256 verification, and prohibit arbitrary shell commands or unreviewed Python (`bpy`) execution.
- Public repository privacy hygiene (mandatory): never commit API keys, private provider/channel/model UUIDs, private base URLs, personal OS user paths, local databases, or private evaluation ledgers. Keep private R&D artifacts in ignored `.local/`, `docs/private/`, or `data/private/` directories, and run `python scripts/check_public_repo_hygiene.py` before opening or updating any PR.

## Global Product Design Principle: Transparent R&D, Clean User Interface (Mandatory)

This long-term rule applies across all Canvloom modules (Infinite Canvas, Motion Studio, Asset Library, Model Registry, Provider Settings, and all future modules) and is automatically inherited by every contributor and AI agent:

- **Separate internal R&D transparency from end-user UI simplicity**: Preserve all real evaluation scores, governance records, internal status enums, diagnostics, and engineering acceptance reports honestly in repository docs, PRs, logs, and backend state. Present user-facing screens in clean, bilingual product language via an explicit copy-mapping layer.
- **Never expose internal engineering jargon in default user-facing copy**: Do not render R&D stage IDs (`Q0`–`Q8`, `T1`–`T6`), test scores, internal enums (`AUDIO_QUALITY_FAIL`, `ENGINEERING_ONLY`, `NOT_PROVEN`, `NOT_ACHIEVED`, `license_unknown`, `synthetic_test_fixture`), internal template/adapter versions, or raw engineering disclaimers directly in default user UI text. Technical details belong in docs, `data-*` attributes, logs, or a collapsed-by-default Developer Info section.
- **Never weaken governance to simplify UI**: Keep all real security, cost, authorization, license, and export restrictions intact on the backend, and surface concise, actionable notices wherever a user action is genuinely constrained.
- **Mandatory UI acceptance gates**: Every UI change must verify productized zh/en copy, clear information architecture, layout/interaction stability (no layout jump), computed-style WCAG AA contrast (`>= 4.5:1` normal text, `>= 3:1` large text/controls in both light and dark themes, readable typography `>= 12px`), elimination of duplicated alerts, and clear user restriction prompts.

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

## Branch & Version Governance

- `main` is the long-lived primary branch.
- `antigravity/*`, `codex/*`, and `hotfix/*` are temporary feature/maintenance/fix branches and must be cleaned up promptly after PR merge (`delete_branch_on_merge` is enabled on GitHub).
- Formal releases and frozen quality baselines are preserved long-term via Git Tags (`vX.Y.Z`, `motion-m8-quality-baseline`) rather than keeping merged feature branches alive.
- The repository root `VERSION` file is the single source of truth for the application version. Run `python scripts/check_version_consistency.py` (and `--release-tag vX.Y.Z` before tagging a release) to verify synchronization across `VERSION`, `frontend/package.json`, `internal/version/version.go`, and `docs/development-status.md`.

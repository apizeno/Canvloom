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

## Guidelines

- **Keep secrets out of git and logs**: Never commit API keys, `.env` files, or `data/` directories. All provider credentials must go through `internal/credential`.
- **Mock upstream HTTP calls in tests**: Protocol adapters under `internal/protocol/adapters/` should include `net/http/httptest` unit tests covering normal responses, error normalization, and timeout/uncertain states.
- **Respect the theme & i18n system**: Use `--cv-*` semantic CSS variables in `frontend/src/index.css` so both Dark Mode and Apple Gray Light Mode remain consistent, and add both `zh` and `en` keys in `frontend/src/i18n/index.ts`.
- **Small, focused PRs**: Include a clear description of what changed and how it was tested.

# Canvloom

> **Open Source · BYOK · Provider Agnostic · Multimodal · Local First**

**Canvloom** is an independent, open-source multimodal AI infinite canvas workbench. Bring your own API keys (BYOK), connect any compatible model provider or local inference endpoint, and create, organize, and orchestrate **Text, Image, Audio, and Video** workflows on a single infinite canvas.

---

## Key Features (v0.1.0)

- **Infinite Multimodal Canvas**: Minimalist dark & Apple-gray light theme, bilingual UI (中文 / English), Undo/Redo (`Ctrl+Z` / `Ctrl+Y`), right-click context menu, cycle-safe **Auto Layout**, and debounced auto-save with optimistic locking.
- **Four Modalities End-to-End**:
  - **Text**: OpenAI-compatible SSE streaming with optional opt-in Temperature (compatible with reasoning models).
  - **Image**: Text-to-Image (`b64_json` & `url`) with automatic local asset persistence.
  - **Audio**: Speech synthesis (TTS) with voice/format selection and inline playback.
  - **Video**: Persistent SQLite async task queue (`queued → submitting → polling → succeeded / failed / unknown / canceled`), live SSE Task Center, crash/restart recovery, and duplicate-billing protection on uncertain timeouts.
- **Provider–Protocol–Model–Route Decoupling**:
  - Multi-protocol channels per provider (`openai.chat`, `openai.images.generate`, `openai.audio.speech`, `openai.videos`) with structured URL builder (`root` / `prefix` / `custom`) and live endpoint preview.
  - Upstream model discovery (`GET /api/v1/providers/:id/models`), Model Registry with priority **AUTO Routing**, and honest Usage & Cost auditing.
- **Local-First Security & Portability**:
  - API keys encrypted locally with **AES-256-GCM** using a master key kept outside SQLite; keys are never returned to the browser or written into exports.
  - Portable `.canvloom.zip` project Export/Import (includes referenced assets, zero keys, zip-bomb & path-traversal protected).
  - Outbound SSRF guard blocking metadata IPs and non-HTTP(S) schemes; localhost binding by default.

---

## Architecture

- **Backend**: Go + Gin + SQLite (WAL, pure Go via `modernc.org/sqlite`, zero CGO) + Goose embedded migrations + SSE
- **Frontend**: React 19 + TypeScript + Vite + React Flow (`@xyflow/react`) + Tailwind CSS v4 + Zustand + TanStack Query
- **Deployment**: Single Go binary serving embedded/static frontend or Docker Compose (`deploy/docker-compose.yml`)

See [docs/design.md](docs/design.md) for the full architecture and long-term roadmap.

---

## Quick Start

### Option 1: Docker Compose (Recommended for Self-Hosting)

```bash
docker compose -f deploy/docker-compose.yml up --build -d
# Open http://127.0.0.1:8080
```

### Option 2: Local Development

**Prerequisites**: Go 1.24+ (1.26 recommended), Node.js 22+, pnpm

```bash
# 1. Start Go backend (binds to 127.0.0.1:8080 by default)
go run ./cmd/server

# 2. Start React frontend (in another terminal)
cd frontend
pnpm install
pnpm dev
# Open http://localhost:5173
```

### Environment Variables

| Variable | Default | Description |
| --- | --- | --- |
| `CANVLOOM_ADDR` | `127.0.0.1:8080` | HTTP listen address |
| `CANVLOOM_DATA_DIR` | `./data` | Directory for SQLite DB, local assets, and `.master.key` |
| `CANVLOOM_MASTER_KEY` | *(auto-generated file)* | Optional master secret for AES-256-GCM credential encryption |
| `CANVLOOM_STATIC_DIR` | *(empty)* | Path to built `frontend/dist` for single-port serving |
| `CANVLOOM_ENV` | `development` | `development` or `production` |

---

## Testing

```bash
# Backend unit & integration tests (SQLite WAL, migrations, credentials, URL builder, adapters, router, scheduler, export/import)
go test ./...

# Frontend typecheck & production build
cd frontend && pnpm build
```

---

## Contributing

Contributions are welcome! Please read [CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull request.

## License

MIT License — see [LICENSE](LICENSE).

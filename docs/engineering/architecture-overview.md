# Canvloom Architecture Overview

Canvloom keeps a Go modular monolith and a React frontend in one repository. The browser calls the Go API through Vite in development or through the embedded static directory in a production container.

## Runtime flow

```text
React Workbench
  -> API handlers and SSE
  -> Project, Asset, Provider, Model, Router, Scheduler services
  -> Protocol adapters and safe outbound HTTP
  -> User-selected providers
```

SQLite stores projects, providers, model routes, credentials references, tasks, assets, usage and Motion knowledge candidates. The credential store encrypts provider secrets with AES-256-GCM. Assets remain on the configured local data path and are referenced by IDs in project data.

## Motion flow

Motion generation enters `internal/api/motion.go`, resolves a provider route, calls `internal/motion/agent/orchestrator.go`, injects Skills and resources, validates MotionSpec, sanitizes HTML, and runs the deterministic technical check. The frontend displays the result in an iframe. Preview and export keep the iframe at `sandbox="allow-scripts"`; the trusted runtime provides timeline seek, ready and frame messages. MP4 encoding uses the existing FFmpeg API and is verified with FFprobe.

## Security boundaries

- Provider credentials are decrypted only for outbound server calls.
- Outbound URLs use the existing SSRF policy and safe HTTP client.
- Generated Motion HTML is treated as untrusted. Strict CSP and iframe sandboxing prevent host access and arbitrary network requests.
- Portable projects remove provider bindings and secrets during export.
- CI never receives real provider credentials and normal tests do not call paid models.

## Change guidance

Extend an existing service or adapter before creating a parallel abstraction. Database changes require a new migration. Long-running work must preserve cancellation, timeout, persisted status and honest failure states. Motion changes require the Q0 baseline and workbench regression evidence.

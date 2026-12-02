# Remainwith

Remainwith is being rewritten from scratch as a Cloudflare-first application.

## Target Architecture

- **Frontend:** Vue 3 + TypeScript + Bun + Vite (Cloudflare Pages)
- **Backend:** Go (primary) compiled to WebAssembly on Cloudflare Workers, Chi router
- **Data:** Cloudflare D1 (SQLite)
- **Files:** Cloudflare R2
- **Realtime:** Durable Objects + WebSockets; Cloudflare Realtime SFU for calls
- **E2EE:** Mandatory media E2EE with SFrame (Phase 8) - not claimed complete until security tests pass

## Repository Status

This repo was cleared for a full rewrite. Legacy implementation is preserved in git history. See:

- [`MIGRATION.md`](./MIGRATION.md) - phase tracker, blockers, decisions, test results
- [`docs/PROJECT_AUDIT.md`](./docs/PROJECT_AUDIT.md) - legacy audit from git history

## Development

Work is tracked phase-by-phase in `MIGRATION.md`. Each task is staged and committed.

### Planned structure

```text
frontend/      # Vue 3 + TS + Bun app
backend/       # Go application logic
workers/       # workers-go / Wrangler entry and Cloudflare bindings
migrations/    # D1 SQL migrations
docs/          # audit, architecture, deployment, migration reports
scripts/       # dev/deploy/migration helpers
```

## Rules

- No paid Cloudflare services without explicit approval.
- Do not claim media E2EE before Phase 8 security tests pass.
- Keep Go as primary backend language; TypeScript only for minimal adapters when required.

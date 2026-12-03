# Remainwith

A calm, privacy-focused place for conversations, shared rooms, and calls - being rebuilt as a Cloudflare-first app.

- **Live site**: https://remainwith.aswanidev.xyz/
- **Migration tracker**: [`MIGRATION.md`](./MIGRATION.md)

## Architecture

| Layer | Stack |
|---|---|
| Frontend | Vue 3 + TypeScript + Bun + Vite (Cloudflare Pages) |
| Backend | Go (primary) compiled to WebAssembly on Cloudflare Workers, Chi router |
| Data | Cloudflare D1 (SQLite) |
| Files | D1-backed file storage by default (`files` table, 2 MiB limit); R2 optional when dashboard-enabled |
| Realtime | Durable Objects + WebSockets; Cloudflare Realtime SFU for calls (Phase 7) |
| E2EE | SFrame/MLS planned (Phase 8) — **not claimed complete until security tests pass** |

## Repository Structure

```text
frontend/      # Vue 3 + TS + Bun app
backend/       # Go Worker API, auth, handlers, middleware
workers/       # workers-go PoC / Cloudflare bindings experiments
migrations/    # D1 SQL migrations
docs/          # audit, architecture, deployment, migration reports
scripts/       # dev/deploy/migration helpers
.github/       # CI/CD workflows
```

## Local Development

### Prerequisites
- [Bun](https://bun.sh/)
- [Go](https://go.dev/) (for backend/WASM)
- [Wrangler](https://developers.cloudflare.com/workers/wrangler/) (`npm i -g wrangler`)

### Frontend
```bash
cd frontend
bun install
bun run dev
```

### Backend (Worker)
```bash
cd backend
cp .dev.vars.example .dev.vars  # set JWT_SECRET, RESEND_* as needed
npm install
npm run dev
```

### D1 migrations
```bash
cd backend
npx wrangler d1 migrations apply remainwith-dev --local
# remote:
npx wrangler d1 migrations apply remainwith-dev --remote
```

## Deployment

GitHub Actions deploys on push to `main` (`.github/workflows/deploy.yml`): applies remote D1 migrations, deploys the backend Worker, builds and deploys the frontend to Cloudflare Pages.

Required repo secrets:
- `CLOUDFLARE_API_TOKEN` (Account: D1 Edit, Workers Scripts Edit, Cloudflare Pages Edit)
- `CLOUDFLARE_ACCOUNT_ID`

Optional repo variable:
- `VITE_API_BASE` (set only if frontend/API are not same-origin)

## Project Rules

- No paid Cloudflare services without explicit approval.
- Do not claim media E2EE before Phase 8 security tests pass.
- Keep Go as primary backend language; TypeScript only for minimal adapters where required.
- Track phase progress and blockers in [`MIGRATION.md`](./MIGRATION.md).

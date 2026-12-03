<p align="center">
  <img src="./logo.png" alt="Remainwith logo" width="140" />
</p>

<h1 align="center">Remainwith</h1>

<p align="center">
  A calm, privacy-focused place for conversations, shared rooms, and calls.
</p>

<p align="center">
  <a href="https://remainwith.aswanidev.xyz/">Live site</a> ·
  <a href="./MIGRATION.md">Migration tracker</a> ·
  <a href="./docs/INFRASTRUCTURE.md">Infrastructure</a> ·
  <a href="https://github.com/Aswanidev-vs/Remainwith/issues">Issues</a>
</p>

---

## Overview

Remainwith is being rewritten as a **Cloudflare-first** application. The v3 rewrite replaces the legacy stack with a Vue 3 frontend, a Go/WASM backend running on Cloudflare Workers, D1 for data, and Durable Objects/Realtime scaffolding for real-time features.

> **Status:** Active v3 rewrite. Legacy implementation is preserved in git history. See [`MIGRATION.md`](./MIGRATION.md) for phase-by-phase progress, blockers, and verification notes.

## Live Deployment

| Component | URL / Resource |
|---|---|
| Frontend (custom domain) | https://remainwith.aswanidev.xyz/ |
| Frontend (Pages) | https://remainwith.pages.dev (project: `remainwith`) |
| Backend Worker | https://remainwith-backend.resonant-uncharted28.workers.dev |
| D1 database | `remainwith-dev` (Cloudflare D1) |

The custom domain is served by Cloudflare Pages. Browser API requests go same-origin to `/api/*`; a Pages Function proxy (`frontend/functions/api/[[path]].ts`) forwards them to the backend Worker. This keeps auth cookies same-origin.

## Architecture

| Layer | Technology | Notes |
|---|---|---|
| Frontend | Vue 3, TypeScript, Vite, Bun, Vue Router, Pinia | Deployed to Cloudflare Pages |
| Backend | Go (primary), Chi router, compiled to WASM (`GOOS=js GOARCH=wasm`) | Runs on Cloudflare Workers via `workers-go`/Wrangler |
| Database | Cloudflare D1 (SQLite) | Migrations in `migrations/` |
| File storage | D1-backed `files` table (default) | 2 MiB upload limit; R2 optional if dashboard-enabled |
| Realtime | Durable Objects + WebSockets (scaffold) | Phase 6; deployed runtime verification pending |
| Calls | 1:1 WebRTC P2P + D1 signaling (interim) | Host/guest rooms; Cloudflare Realtime SFU planned for multi-party/TURN |
| E2EE | SFrame + MLS (planned) | **Phase 8 — no E2EE claim until mandatory security tests pass** |
| Email | Resend API (waitlist confirmation) | Best-effort send when configured |

## Key Features / Routes

### Frontend routes

| Path | Purpose | Auth |
|---|---|---|
| `/` | Landing / home | Public |
| `/login` | Sign in | Public |
| `/signup` | Create account | Public |
| `/dashboard` | User dashboard | Private |
| `/journal` | Journal | Private |
| `/groups` | Groups | Private |
| `/call` | 1:1 video call lobby/room | Private |
| `/settings` | Settings | Private |
| `*` | 404 | Public |

Private routes are guarded in the Vue router; unauthenticated users are redirected to login with a `redirect` query param.

### Backend API (main routes)

| Method | Path | Purpose |
|---|---|---|
| GET | `/api/health` | Health check |
| POST | `/api/waitlist` | Join waitlist + send confirmation email (best-effort) |
| POST | `/api/auth/signup` | Create account |
| POST | `/api/auth/login` | Login |
| POST | `/api/auth/logout` | Logout |
| GET | `/api/auth/me` | Current user (auth required) |
| GET/POST/PUT/DELETE | `/api/journals/*` | Journal CRUD (auth required) |
| GET/POST | `/api/groups/*` | Groups/messages (auth required) |
| POST | `/api/calls/create`, `/api/calls/join` | Create/join 1:1 call rooms (auth required) |
| GET | `/api/calls/{id}` | Call state/peer status (auth required) |
| POST | `/api/calls/{id}/signal` | Store WebRTC offer/answer/ICE (auth required) |
| GET | `/api/calls/{id}/signals?after=ID` | Poll peer signals (auth required) |
| POST | `/api/calls/{id}/end` | End call and clear signals (auth required) |
| POST/GET | `/api/uploads/*`, `/api/files/*` | D1-backed file storage (auth required) |
| GET | `/api/ws` | WebSocket scaffold (501 until DO adapter complete) |

## Repository Structure

```text
.
├── .github/workflows/      # CI/CD (deploy to Cloudflare)
├── backend/                # Go Worker API (Chi, handlers, middleware, auth, db)
│   ├── internal/
│   ├── build/              # WASM build output (app.wasm)
│   ├── wrangler.jsonc      # Worker config
│   └── worker.mjs          # Worker entry
├── docs/                   # Audit, infrastructure, landing blueprint, migration notes
├── e2ee/                   # Phase 8 prototype harness (not production E2EE claim)
├── frontend/               # Vue 3 + TS + Vite app
│   ├── functions/api/      # Pages Function proxy for /api/* -> backend Worker
│   ├── public/             # Static assets, icons, manifest
│   └── src/                # Pages, components, services, stores, router
├── migrations/             # D1 SQL migrations
├── scripts/                # Dev/deploy/migration helpers
├── workers/                # workers-go PoC / DO/WebSocket experiments
├── MIGRATION.md            # Phase tracker, decisions, blockers, verification
└── README.md
```

## Local Development

### Prerequisites

- [Bun](https://bun.sh/) (frontend)
- [Go](https://go.dev/) 1.22+ (backend/WASM)
- [Node.js](https://nodejs.org/) + [Wrangler](https://developers.cloudflare.com/workers/wrangler/) v4

### 1) Frontend

```bash
cd frontend
bun install
bun run dev
```

The frontend defaults to same-origin `/api`. For local dev against a different backend, set `VITE_API_BASE` (e.g. in `.env.local`).

### 2) Backend Worker

```bash
cd backend
cp .dev.vars.example .dev.vars
# Edit .dev.vars: set JWT_SECRET, and optionally RESEND_API_KEY/RESEND_FROM
npm install
npm run dev
```

`backend/.dev.vars.example`:

```env
JWT_SECRET=replace-with-32-byte-hex
APP_ENV=development
RESEND_API_KEY=re_your_resend_api_key
RESEND_FROM=Remainwith <onboarding@resend.dev>
```

### 3) D1 migrations

```bash
cd backend
# Local
npx wrangler d1 migrations apply remainwith-dev --local

# Remote
npx wrangler d1 migrations apply remainwith-dev --remote
```

### 4) Build checks

```bash
# Backend WASM
cd backend
GOOS=js GOARCH=wasm go vet ./...
GOOS=js GOARCH=wasm go build -o build/app.wasm .

# Frontend
cd frontend
bun run typecheck
bun run build
```

## Deployment

### CI/CD (GitHub Actions)

Workflow: `.github/workflows/deploy.yml`

- **Triggers**: push to `main`, or manual `workflow_dispatch`
- **Steps**: apply remote D1 migrations → deploy backend Worker → build frontend → deploy Pages

### Required GitHub repo secrets

| Secret | Purpose |
|---|---|
| `CLOUDFLARE_API_TOKEN` | Cloudflare API token with Account: D1 Edit, Workers Scripts Edit, Cloudflare Pages Edit |
| `CLOUDFLARE_ACCOUNT_ID` | Cloudflare account ID |

### Optional GitHub repo variable

| Variable | Purpose |
|---|---|
| `VITE_API_BASE` | Override API base URL. Leave unset for same-origin custom domain (`/api` proxied by Pages Function). |

### Manual deploy

```bash
# Backend
cd backend
npm install
npx wrangler d1 migrations apply remainwith-dev --remote
npx wrangler deploy

# Frontend
cd frontend
bun install
bun run build
npx wrangler pages deploy dist --project-name remainwith --branch main --commit-dirty=true
```

## Security Notes

- **Auth**: JWT in `HttpOnly` cookie (`auth_token`), `SameSite=Strict`. Signup/login currently set `Secure=false` in code (tracked in audit issue #29; deployment should enforce HTTPS).
- **CORS**: Backend reflects request Origin and allows credentials; same-origin deployment via Pages Function proxy is preferred.
- **Rate limiting**: Basic per-isolate in-memory limiter in backend (deployment-dependent effectiveness; see audit #34).
- **Calls**: signaling (SDP/ICE) is stored in D1 and polled; media is direct peer-to-peer WebRTC. No TURN relay or E2EE yet.
- **E2EE**: No production E2EE claim. Phase 8 prototype tests exist, but mandatory SFrame/MLS + real WebRTC/CF SFU security tests are not complete.
- **Security audit**: Source-first audit run `remainwith-run-1` completed; findings tracked as GitHub issues [#29-#41](https://github.com/Aswanidev-vs/Remainwith/issues?q=is%3Aissue+is%3Aopen+label%3Asecurity). 3 confirmed low, 10 needs validation.

## Known Blockers / Follow-ups

- **R2**: Cloudflare dashboard enablement blocked (code `10042`). D1-backed file storage is the default; R2 is optional.
- **Calls**: interim 1:1 P2P WebRTC works via D1 signaling; no TURN relay yet, so restrictive NATs may fail. Cloudflare Realtime SFU access/config still needed for managed TURN and multi-party calls.
- **E2EE**: Vetted RFC 9605 SFrame + MLS implementation and real WebRTC/CF SFU test environment required before any E2EE claim.
- **DO/WebSocket runtime**: Deployed Durable Object/WebSocket runtime verification pending.
- **Production cutover**: DNS/secrets/data migration and cutover checklist pending (Phase 10).
- **Security triage**: Address/validate audit issues #29-#41.

## Project Rules

- No paid Cloudflare services without explicit approval.
- Do not claim media E2EE before Phase 8 security tests pass.
- Keep Go as the primary backend language; use TypeScript only for minimal adapters where required.
- Track phase progress, decisions, and blockers in [`MIGRATION.md`](./MIGRATION.md).

## Documentation

- [`MIGRATION.md`](./MIGRATION.md) - phase tracker, decisions, blockers, verification
- [`docs/INFRASTRUCTURE.md`](./docs/INFRASTRUCTURE.md) - Cloudflare resources/bindings
- [`docs/PROJECT_AUDIT.md`](./docs/PROJECT_AUDIT.md) - legacy audit from git history
- [`docs/LANDING_BLUEPRINT.md`](./docs/LANDING_BLUEPRINT.md) - landing page design blueprint

## License

TBD.

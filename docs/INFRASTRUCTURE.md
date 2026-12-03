# Infrastructure (Phase 2)

## Target Cloudflare resources (free tier)

| Resource | Purpose | Binding/Config | Status |
|---|---|---|---|
| Workers | Go/WASM API + realtime adapters | `backend/wrangler.jsonc`, `workers/wrangler.jsonc` | Configs updated for free tier; local build/vet verified; deployed runtime verification pending |
| Pages | Vue 3 frontend | `frontend/` (`bun run build`, output `dist`) | Pages project `remainwith` created (`remainwith.pages.dev`); deployment pending |
| D1 | Primary SQL database | binding `DB`, `database_name=remainwith-dev`, `database_id=1b4a435a-4c4e-46a9-8219-5a2799b078e0` | **Created**; `migrations/0001_init.sql` **applied remotely** |
| R2 | File/object storage | binding `BUCKET` | **BLOCKED** - bucket creation failed with code `10042` "Please enable R2 through the Cloudflare Dashboard". Config placeholders only; **do not claim R2 created** |
| Durable Objects | Room/presence/realtime coordination | `workers/wrangler.jsonc` bindings `COUNTER`, `ROOM_DO`; SQLite migrations `v1`,`v2` | Configured in PoC worker; deployed verification pending |
| Realtime SFU | Audio/video forwarding | Cloudflare Realtime | Phase 7; not configured |

## Wrangler / bindings

### Backend (`backend/wrangler.jsonc`)

- `DB` -> D1 `remainwith-dev` (`1b4a435a-4c4e-46a9-8219-5a2799b078e0`), migrations dir `../migrations`
- `BUCKET` -> R2 placeholder `remainwith-dev` (**not created; dashboard enablement required**)
- `observability.enabled=true`, `head_sampling_rate=1`
- `compatibility_date=2026-12-03`, `compatibility_flags=["streams_enable_constructors"]`

### Workers PoC (`workers/wrangler.jsonc`)

- `DB` -> D1 `remainwith-dev` (`1b4a435a-4c4e-46a9-8219-5a2799b078e0`)
- `BUCKET` -> R2 placeholder `remainwith-poc` (**not created; dashboard enablement required**)
- DO bindings: `COUNTER` -> `Counter`, `ROOM_DO` -> `RoomDO`
- DO SQLite migrations: `v1` Counter, `v2` RoomDO
- `observability.enabled=true`, `head_sampling_rate=1`

## Free-tier guardrails

Verify current quotas in Cloudflare dashboard before production cutover. Do not add paid services without explicit approval.

| Service | Free-tier guardrail (verify current) | Notes |
|---|---|---|
| Workers | ~100k requests/day, 10ms CPU/invocation, 128MB memory | Keep handlers lightweight; avoid CPU-heavy crypto on hot path |
| D1 | ~5M rows read/day, 100k rows written/day, 5GB storage | Use indexes, parameterized queries, pagination |
| R2 | ~10GB storage, 1M Class A/month, 10M Class B/month | **Enable in dashboard first**; validate file size/type before upload |
| Durable Objects | ~100k requests/day, 13k GB-s/day | Use hibernation-capable patterns; keep state minimal |
| Pages | Free static hosting/build quotas | Frontend build: `bun run build`, output `dist` |

## Migrations (D1)

- Migrations live in `migrations/`.
- Backend config: `backend/wrangler.jsonc` -> `d1_databases[0].migrations_dir = "../migrations"`.
- Apply local: `./scripts/apply-migrations.sh remainwith-dev --local`
- Apply remote: `./scripts/apply-migrations.sh remainwith-dev --remote`
- Direct wrangler: `cd backend && npx wrangler d1 migrations apply remainwith-dev --remote`

## Deployment commands

### Backend worker

```bash
# Auth check
npx wrangler whoami

# Local dev
./scripts/dev-worker.sh
# or: cd backend && npm run dev

# Deploy (requires D1 configured; R2 binding will fail if bucket not created/enabled)
./scripts/deploy-worker.sh
# or: cd backend && npm run deploy
```

### Frontend (Cloudflare Pages)

Pages project: `remainwith` (`remainwith.pages.dev`).

```bash
# Build frontend
cd frontend && bun run build   # output: dist/

# Deploy
./scripts/deploy-pages.sh
# or: cd frontend && npx wrangler pages deploy dist --project-name remainwith
```

Cloudflare Pages dashboard config (if using Git integration):
- **Root directory:** `frontend`
- **Build command:** `bun run build`
- **Build output directory:** `dist`

## R2 dashboard enablement blocker

R2 bucket creation failed via Wrangler/API:

- **Error:** code `10042`, message `"Please enable R2 through the Cloudflare Dashboard"`
- **Impact:** R2 bucket bindings in `backend/wrangler.jsonc` (`remainwith-dev`) and `workers/wrangler.jsonc` (`remainwith-poc`) are **placeholders only**.
- **Required user action:** Enable R2 in Cloudflare Dashboard for account `2624a6dfe6248365c25ad85f4a9e692a` (pappy.rse@gmail.com), then create buckets:

```bash
npx wrangler r2 bucket create remainwith-dev
npx wrangler r2 bucket create remainwith-poc   # if PoC worker needs separate bucket
```

Do not mark R2 as provisioned until bucket creation succeeds.

## Local verification

```bash
# Backend (js/wasm)
cd backend && GOOS=js GOARCH=wasm go vet ./...
cd backend && GOOS=js GOARCH=wasm go build -o build/app.wasm .

# Workers PoC (js/wasm)
cd workers && GOOS=js GOARCH=wasm go vet ./...
```

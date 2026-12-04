# Infrastructure (Phase 2)

## Target Cloudflare resources (free tier)

| Resource | Purpose | Binding/Config | Status |
|---|---|---|---|
| Workers | Go/WASM API + realtime adapters | `backend/wrangler.jsonc`, `workers/wrangler.jsonc` | Configs updated for free tier; local build/vet verified; deployed runtime verification pending |
| Pages | Vue 3 frontend | `frontend/` (`bun run build`, output `dist`) | Pages project `remainwith` created; custom domain `https://remainwith.aswanidev.xyz/` (also `remainwith.pages.dev`); deployment pending |
| D1 | Primary SQL database | binding `DB`, `database_name=remainwith-dev`, `database_id=1b4a435a-4c4e-46a9-8219-5a2799b078e0` | **Created**; `migrations/0001_init.sql` **applied remotely** |
| R2 | File/object storage | binding `BUCKET` | **BLOCKED** - bucket creation failed with code `10042` "Please enable R2 through the Cloudflare Dashboard". Config placeholders only; **do not claim R2 created** |
| Durable Objects | Room/presence/realtime coordination | `backend/wrangler.jsonc` binding `CHAT_ROOM` -> `ChatRoom`; `workers/wrangler.jsonc` `COUNTER`, `ROOM_DO` | Backend chat DO local two-client test passed; deployed hibernation verification pending |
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
- Backend DO binding: `CHAT_ROOM` -> `ChatRoom` (authenticated group fanout) with D1 `DB` available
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

Pages project: `remainwith` (custom domain: `https://remainwith.aswanidev.xyz/`, also `remainwith.pages.dev`).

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

## File storage (D1 default)

R2 bucket creation was blocked on this account (code `10042`, "Please enable R2 through the Cloudflare Dashboard"). To stay on free tier without dashboard R2 enablement, file/object storage now uses D1:

- **Migration:** `migrations/0002_files.sql` creates `files` table (key, content_type, size_bytes, body BLOB, owner_id, timestamps).
- **Backend endpoints:** `POST /api/uploads` (multipart, auth), `GET /api/uploads/*` (metadata, owner), `GET /api/files/*` (content, owner).
- **Limit:** 2 MiB per upload (D1 row/DB limits apply). For larger objects, enable R2 in dashboard and add an R2-backed path.

Optional R2 enablement (only if needed later):
```bash
npx wrangler r2 bucket create remainwith-dev
# then add r2_buckets binding and implement R2-backed handler
```

## Local verification

```bash
# Backend (js/wasm)
cd backend && GOOS=js GOARCH=wasm go vet ./...
cd backend && GOOS=js GOARCH=wasm go build -o build/app.wasm .

# Workers PoC (js/wasm)
cd workers && GOOS=js GOARCH=wasm go vet ./...
```

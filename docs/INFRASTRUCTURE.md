# Infrastructure (Phase 2)

## Target Cloudflare resources (free tier)

| Resource | Purpose | Binding/Config | Status |
|---|---|---|---|
| Workers | Go/WASM API + realtime adapters | `backend/wrangler.jsonc` | Config scaffolded; not deployed |
| Pages | Vue 3 frontend | `frontend/` build output | Scaffold pending |
| D1 | Primary SQL database | binding `DB` | Migration scaffolded; not created |
| R2 | File/object storage | binding `BUCKET` | Config scaffolded; not created |
| Durable Objects | Room/presence/realtime coordination | bindings TBD (`ROOM_DO`, etc.) | PoC only; not created |
| Realtime SFU | Audio/video forwarding | Cloudflare Realtime | Phase 7; not configured |

## Environments

- **development:** local `wrangler dev`, local D1/R2 emulation where possible.
- **production:** Cloudflare deployed resources. Secrets via `wrangler secret put`.

## Wrangler / bindings (planned)

See `backend/wrangler.jsonc`. Required bindings before deploy:

- `DB` - D1 database
- `BUCKET` - R2 bucket
- `ROOM_DO` - Durable Object namespace (Phase 6)
- secrets: `JWT_SECRET`, email/provider keys as needed

## Migrations

- D1 migrations live in `migrations/`.
- Apply locally: `npx wrangler d1 migrations apply <db> --local`
- Apply remote: `npx wrangler d1 migrations apply <db> --remote` (requires auth)

## Deployment scripts

- `scripts/dev-worker.sh` - local worker dev
- `scripts/deploy-worker.sh` - deploy worker (requires auth)
- `scripts/apply-migrations.sh` - apply D1 migrations

## Free-tier guardrails

- No paid services without explicit approval.
- Monitor D1 rows/read/write, R2 storage/ops, Workers requests/CPU, DO requests/storage.
- Verify current quotas in Cloudflare dashboard before production cutover.

## Blockers

- Cloudflare account and Wrangler authentication not available in this environment.
- Actual resource creation/deploy verification cannot be completed here.

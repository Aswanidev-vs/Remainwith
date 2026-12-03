# Workers Go PoC (Phase 1)

Cloudflare Workers compatibility proof-of-concept for Remainwith rewrite.

## Stack

- Go (primary) compiled to WASM
- `github.com/syumai/workers-go` runtime
- `github.com/go-chi/chi/v5` router
- D1 via `database/sql` + `cloudflare/d1` driver
- R2 via `cloudflare/r2`
- Durable Objects via JS class + Go namespace fetch (workers-go pattern)
- WebSocket echo via `exp/cloudflare/websocket`

## Endpoints

| Method | Path | Purpose |
|---|---|---|
| GET | `/api/health` | Health check |
| GET | `/api/poc/env` | Env/binding presence notes |
| GET/POST | `/api/poc/d1` | D1 create table + param insert/query |
| GET/PUT/POST/DELETE | `/api/poc/r2/{key}` | R2 object read/write/delete |
| GET | `/api/poc/do?action=increment|decrement|` | Durable Object counter via namespace fetch |
| GET | `/api/poc/ws` | WebSocket echo (upgrade + goroutine loop) |

## Local verification (this environment)

- `go mod tidy`: OK
- `GOOS=js GOARCH=wasm go vet ./...`: OK
- `GOOS=js GOARCH=wasm go build -o build/app.wasm ./...`: OK (produced wasm; build output gitignored)

TinyGo not installed in this environment; `npm run build` uses TinyGo per template. `npm run build:go` uses standard Go wasm build.

## Deploy verification

Wrangler v4.110.0 authenticated (pappy.rse@gmail.com, account 2624a6dfe6248365c25ad85f4a9e692a).

Resources/status:
- D1 `remainwith-dev` (id `1b4a435a-4c4e-46a9-8219-5a2799b078e0`) created; migration `0001_init.sql` applied remotely.
- R2 `remainwith-poc` **NOT created** - blocked by code `10042` "Please enable R2 through the Cloudflare Dashboard". Enable R2 in dashboard, then run `npx wrangler r2 bucket create remainwith-poc`.
- DO bindings configured in `wrangler.jsonc` (Counter, RoomDO); deployed verification pending.

```bash
cd workers
npm install
# D1 already configured (remainwith-dev). Apply migrations if needed:
# npx wrangler d1 migrations apply remainwith-dev --remote
# R2 BLOCKED until dashboard enablement:
# npx wrangler r2 bucket create remainwith-poc
npx wrangler dev      # local/dev runtime
npx wrangler deploy   # deployed verification (will fail until R2 bucket exists if BUCKET binding required)
```

## Compatibility notes

- **Durable Objects in workers-go:** Go side calls DO namespace; DO class is implemented in `worker.mjs` (JS adapter). This fits the plan's "minimal TypeScript/JS Durable Object adapter only if required".
- **WebSocket:** uses `exp/cloudflare/websocket` (experimental). Handler must return immediately after upgrade; I/O runs in goroutine.
- **D1:** uses standard `database/sql` with parameterized queries; SQLite semantics apply.
- **R2:** `Put` reads body into memory (workers-go limitation noted in docs).
- **No deployed runtime proof yet:** code compiles, but Phase 1 completion criteria require deployed Cloudflare verification.

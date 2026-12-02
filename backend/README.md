# Remainwith Backend (Workers Go)

Go/WASM backend for Cloudflare Workers.

## Current scope

- Chi router + `workers.Serve`
- D1 access via `database/sql` + d1 driver
- Auth: signup/login/me/logout, JWT HS256 cookie
- Journals: list/create/update/delete (auth required)
- Placeholders: groups, websocket/DO realtime (Phase 6), uploads (Phase 5)

## Verify

```bash
cd backend
go mod tidy
GOOS=js GOARCH=wasm go vet ./...
GOOS=js GOARCH=wasm go build -o build/app.wasm .
```

Deploy requires Cloudflare account + Wrangler auth + D1/R2 resources configured in `wrangler.jsonc`.

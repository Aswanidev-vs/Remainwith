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

## Deployment status

- Wrangler v4.110.0 authenticated (pappy.rse@gmail.com, account 2624a6dfe6248365c25ad85f4a9e692a).
- D1 `remainwith-dev` (id `1b4a435a-4c4e-46a9-8219-5a2799b078e0`) created; `migrations/0001_init.sql` applied remotely.
- Pages project `remainwith` created (`remainwith.pages.dev`) for frontend.
- **R2 BLOCKED**: bucket creation failed with code `10042` "Please enable R2 through the Cloudflare Dashboard". `wrangler.jsonc` R2 binding is a placeholder only - do **not** claim R2 created until dashboard enablement and bucket creation succeed.

Deploy requires Wrangler auth + configured resources. R2 must be enabled in dashboard before creating `remainwith-dev` bucket.

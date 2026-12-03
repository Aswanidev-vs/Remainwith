# Remainwith Backend (Workers Go)

Go/WASM backend for Cloudflare Workers.

## Current scope

- Chi router + `workers.Serve`
- D1 access via `database/sql` + d1 driver
- Auth: signup/login/me/logout, JWT HS256 cookie
- Journals: list/create/update/delete (auth required)
- Uploads: D1-backed file storage (`POST /api/uploads`, `GET /api/uploads/*`, `GET /api/files/*`; 2 MiB limit)
- Placeholders: groups, websocket/DO realtime (Phase 6)

## Local development secrets

`wrangler dev` loads `backend/.dev.vars` (gitignored). Required:

```ini
JWT_SECRET=replace-with-32-byte-hex
APP_ENV=development
```

Copy from `.dev.vars.example` and generate a secret:

```bash
node -e "console.log(require('crypto').randomBytes(32).toString('hex'))"
```

Without `JWT_SECRET`, signup/login fail with `token issue failed: JWT_SECRET not configured`.
For deployed Workers, set it with `npx wrangler secret put JWT_SECRET`.

## Verify

```bash
cd backend
go mod tidy
GOOS=js GOARCH=wasm go vet ./...
GOOS=js GOARCH=wasm go build -o build/app.wasm .
```

## Deployment status

- Wrangler authenticated (pappy.rse@gmail.com, account 605004a8c501a69ff21911fb37b368a1).
- D1 `remainwith-dev` (id `1b4a435a-4c4e-46a9-8219-5a2799b078e0`) created; migrations `0001_init.sql`, `0002_files.sql` applied remotely.
- Pages project `remainwith` deployed (custom domain: `https://remainwith.aswanidev.xyz/`, also `remainwith.pages.dev`).
- Backend Worker deployed: https://remainwith-backend.resonant-uncharted28.workers.dev (`/api/health` verified).
- **File storage:** D1-backed (`files` table, 2MiB limit) by default. R2 is optional and currently blocked on dashboard enablement (code 10042); not required for current uploads/config storage.

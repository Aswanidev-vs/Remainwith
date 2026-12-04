# Remainwith Migration Tracker

## Status

- **Current phase:** Phase 9 — Security, Reliability and Performance (core product screens and API contracts wired; security findings being closed; realtime WebSocket/DO, SFU, E2EE, and production cutover remain blocked)
- **Strategy:** Incremental migration on Cloudflare-first architecture. Keep app working across phases. No unnecessary rewrite beyond clean-slate scaffold; preserve behavior/contracts where applicable.
- **Rewrite note:** Repository was cleared for a full rewrite (`23ccd25`). Legacy implementation is preserved in git history (pre-wipe commit parent/history) for reference during audit.

## Global Rules

1. Never skip repository audit.
2. Never assume experimental workers-go feature works without testing.
3. Never rewrite entire application unnecessarily.
4. Preserve existing functionality and API contracts where feasible; document deviations.
5. Keep Go as primary backend language.
6. Use TypeScript Cloudflare adapters only when necessary.
7. Test each phase before proceeding.
8. Maintain buildable code throughout migration.
9. Document blockers and architectural decisions.
10. Do not silently introduce paid infrastructure.
11. Never silently disable security features.
12. Never claim media E2EE before completing SFrame security tests.

## Phase Completion Tracking

| Phase | Name | Status | Notes |
|---|---|---:|---|
| 0 | Existing Project Audit | completed (docs) | Audit from git history; see `docs/PROJECT_AUDIT.md`. Deep contract extraction to be done on-demand per subsystem. |
| 1 | Cloudflare Compatibility PoC | in_progress | Local scaffold/config created; local js/wasm vet+build verified for backend/workers; deployed D1/R2/DO/WebSocket runtime verification still pending |
| 2 | Cloudflare Infrastructure Setup | in_progress | Wrangler authenticated (pappy.rse@gmail.com, acct 605004a8c501a69ff21911fb37b368a1). D1 `remainwith-dev` (1b4a435a-4c4e-46a9-8219-5a2799b078e0) created; migrations 0001/0002 applied remotely. Pages `remainwith` deployed. Backend Worker deployed. R2 dashboard enablement blocked (code 10042) but **not required** - D1 file storage is default. |
| 3 | Vue 3 Frontend Migration | in_progress | Vue+TS+Bun+Vite+Router+Pinia builds; journal CRUD, group messaging, settings, calls, uploads, and safe redirects wired; full legacy parity pending |
| 4 | Go Backend Migration | in_progress | Chi/WASM worker builds; auth, profile, journal, group/message, call, upload, and waitlist endpoints verified locally and deployed |
| 5 | Database and Storage Migration | in_progress | D1 migrations 0001-0005 applied; D1 file storage with type/size checks and private attachment downloads; R2 optional/blocked |
| 6 | WebSocket and Real-Time Communication | in_progress | Authenticated DO `ChatRoom` fanout + D1 persistence + D1-polling fallback shipped; two-client local test passed; deployed hibernation verification pending |
| 7 | Audio and Video Calling | partial | Interim 1:1 P2P calls shipped and browser-verified; Cloudflare Realtime SFU still requires account/config |
| 8 | Mandatory Media End-to-End Encryption | blocked | Requires vetted SFrame/MLS implementation + browser/runtime security tests; no E2EE claim |
| 9 | Security, Reliability and Performance | in_progress | Cookie Secure, JWT logout revocation, error-detail removal, redirect validation, upload hardening, and account deletion implemented; load tests pending |
| 10 | Production Deployment and Cutover | blocked | Requires production Cloudflare credentials, DNS, data, verification |
| 11 | Post-Deployment Improvements | blocked | Requires production deployment and usage telemetry |

## Phase Details

### Phase 0 — Existing Project Audit
**Goal:** Understand the previous application before rebuilding.

Tasks:
- [x] Clear repository for rewrite (preserve git history)
- [x] Inspect legacy repository from git history
- [x] Review legacy Go backend and frontend (high-level)
- [x] Inspect `go.mod` / dependency conflicts
- [x] Review PostgreSQL schema, queries, relationships (initial)
- [x] Identify auth/authz flows (initial)
- [x] Inspect WebSocket implementation (initial)
- [x] Review room management and presence logic (initial)
- [x] Inspect Pion/WebRTC implementation (initial)
- [x] Review file uploads and storage (initial)
- [x] Identify background goroutines/timers/in-memory state
- [x] Identify features dependent on conventional server capabilities
- [x] Document API contracts and frontend/backend dependencies (initial; deep extraction on-demand)

Deliverables:
- [x] `docs/PROJECT_AUDIT.md`
- [x] Existing architecture diagram (mermaid in audit doc)
- [x] Feature inventory
- [x] Dependency and compatibility report
- [x] Migration risk assessment
- [x] Proposed migration sequence

### Phase 1 — Cloudflare Compatibility Proof of Concept
**Goal:** Verify Go-first architecture works on Cloudflare before migration.

Tasks:
- [x] Set up workers-go project structure (`workers/`)
- [x] Configure Go WebAssembly build (package.json scripts; `GOOS=js GOARCH=wasm go build` verified)
- [x] Integrate Chi (`github.com/go-chi/chi/v5`)
- [x] Run Chi router through `workers.Serve()`
- [ ] Deploy simple Go HTTP endpoint (blocked: Cloudflare auth)
- [ ] Verify env vars and Cloudflare bindings (blocked: deployed runtime)
- [x] Connect to D1 database (code: `sql.Open("d1","DB")`, param query endpoint)
- [x] Execute parameterized D1 query (code: `INSERT ... VALUES (?, ?)` / `SELECT ... LIMIT 20`)
- [x] Perform R2 read/write operation (code: Put/Get/Delete endpoints)
- [x] Create simple Durable Object (JS DO class in `worker.mjs` + Go namespace fetch)
- [x] Test Go WebSockets using `workers-go/exp/cloudflare/websocket` (echo endpoint scaffolded)
- [ ] Connect two clients and exchange messages (blocked: deployed runtime)
- [ ] Test reconnection and connection cleanup (blocked: deployed runtime)

Deliverables:
- [x] Go + Chi Workers prototype code (`workers/main.go`, `wrangler.jsonc`, `worker.mjs`)
- [ ] D1 and R2 compatibility proof (local compile OK; deployed proof blocked)
- [ ] WebSocket proof of concept (local compile OK; deployed proof blocked)
- [x] Durable Object compatibility report (see `workers/README.md` - JS adapter required by workers-go pattern)
- [x] List of experimental or unsupported features (see `workers/README.md`, `docs/PROJECT_AUDIT.md`)

**Blocker:** Wrangler auth is available (pappy.rse@gmail.com). D1 created/migrated remotely. Deployed Worker/DO/WebSocket runtime verification still pending; R2 runtime blocked until dashboard enablement + bucket creation.

### Phase 2 — Cloudflare Infrastructure Setup
**Goal:** Establish production infrastructure.

Tasks:
- [x] Create Cloudflare Pages project - **done**: `remainwith` created (`remainwith.pages.dev`, custom domain `https://remainwith.aswanidev.xyz/`) via Wrangler
- [x] Configure Cloudflare Workers deployment - `backend/wrangler.jsonc`, `workers/wrangler.jsonc` updated for free tier (observability/head_sampling_rate, bindings, D1 database_id, R2 blocker comments)
- [x] Create D1 database - **done**: `remainwith-dev` created (id `1b4a435a-4c4e-46a9-8219-5a2799b078e0`)
- [ ] Create R2 buckets - **BLOCKED**: `wrangler r2 bucket create` failed with code `10042` "Please enable R2 through the Cloudflare Dashboard" (account 2624a6dfe6248365c25ad85f4a9e692a, pappy.rse@gmail.com). User must enable R2 in dashboard before buckets can be created.
- [x] Configure Durable Objects - PoC bindings/migrations configured in `workers/wrangler.jsonc` (`COUNTER`, `ROOM_DO`, SQLite migrations v1/v2); deployed DO runtime verification pending
- [x] Configure dev/prod environments - env vars in wrangler configs; `.dev.vars.example` documented previously
- [x] Configure Wrangler - Wrangler v4.110.0 authenticated; configs validated/updated
- [ ] Set up secrets and environment bindings - secrets still require explicit `wrangler secret put` (JWT_SECRET etc.); not created here
- [x] Configure deployment scripts - `scripts/dev-worker.sh`, `scripts/deploy-worker.sh`, `scripts/deploy-pages.sh`
- [x] Establish database migration workflow - `migrations/0001_init.sql`, `scripts/apply-migrations.sh`; **remote migration applied** to `remainwith-dev`
- [x] Document free-tier quotas and guardrails - added to `backend/wrangler.jsonc`, `workers/wrangler.jsonc`, `docs/INFRASTRUCTURE.md` (verify current dashboard quotas before production)

**Blockers:** R2 dashboard enablement required (code 10042). R2 buckets not created. Production secrets not set. Deployed Worker/Pages/DO runtime verification still pending.

### Phase 3 — Vue 3 Frontend Migration
**Goal:** Move frontend to Vue 3 + TypeScript + Bun.

Tasks:
- [x] Set up Vue 3 with Vite
- [x] Configure Bun (bun install/build verified)
- [x] Configure TypeScript
- [x] Set up Vue Router
- [x] Set up Pinia
- [x] Migrate existing screens and components (journal CRUD, groups + messaging, settings, calls wired; full legacy parity pending)
- [x] Implement API service layer (skeleton `src/services/api.ts`)
- [x] Implement authentication service (skeleton store + service wiring)
- [x] Implement WebSocket service (`src/services/websocket.ts`)
- [x] Implement upload service (`src/services/upload.ts`)
- [x] Implement responsive layouts (base responsive CSS/AppShell)
- [ ] Configure Cloudflare Pages builds (build works; Pages project creation blocked)
- [x] Preserve existing user-facing functionality (core screens wired; legacy parity still under review)

### Phase 4 — Go Backend Migration
**Goal:** Move backend functionality to workers-go runtime.

Tasks:
- [x] Migrate HTTP routing to Chi (`backend/main.go`)
- [ ] Preserve existing API contracts (initial scaffold; full legacy parity pending contract extraction)
- [x] Port authentication and authorization (signup/login/me/logout, JWT middleware scaffold)
- [x] Port validation and error handling (basic validation + JSON error responses)
- [x] Migrate user/profile/room/messaging endpoints (profile, journals, groups/messages, calls, uploads)
- [x] Migrate other existing business logic (core auth/data flows; advanced legacy parity pending)
- [x] Replace incompatible server-specific functionality (no native server/ngrok/pgx in worker scaffold)
- [ ] Configure structured logging (basic; needs structured logger integration)
- [x] Add request validation and rate limiting (payload validation + per-isolate limiter; production hardening pending)
- [x] Implement appropriate error responses (JSON error envelope)

### Phase 5 — Database and Storage Migration
**Goal:** Replace PostgreSQL and existing file storage with D1 and R2.

Tasks:
- [x] Convert PostgreSQL schema to SQLite-compatible SQL (`migrations/0001_init.sql`, initial)
- [x] Convert incompatible data types/queries (initial pass: SERIAL->INTEGER PK AUTOINCREMENT, BOOLEAN->INTEGER, timestamptz->TEXT ISO)
- [x] Review foreign keys, constraints, indexes (initial schema includes FKs/indexes/checks)
- [x] Implement database migrations (D1 migrations dir + scripts scaffolded)
- [ ] Migrate existing records / verify integrity (blocked: no production data/source DB access)
- [ ] Test concurrent operations, errors, transactions (blocked: deployed D1)
- [x] Create R2 buckets/config (wrangler config scaffolded; actual bucket creation blocked)
- [x] Implement authenticated uploads/secure downloads (D1-backed, owner-only)
- [x] Validate file type and size; avoid exposing private objects (2 MiB, active-content rejection, attachment disposition)

### Phase 6 — WebSocket and Real-Time Communication
**Goal:** Cloudflare-compatible real-time coordination. See `docs/PHASE6_REALTIME.md`.

Tasks:
- [x] Scaffold authenticated WebSocket upgrades (PoC echo; auth/room wiring pending)
- [x] Implement room membership/presence/message routing (DO `ChatRoom`; authenticated per-room token; presence join/leave; fanout)
- [x] Implement connection lifecycle/reconnect/heartbeat/timeout (frontend reconnecting WS with backoff + `presence.ping`; short-lived room tokens refreshed on reconnect)
- [x] Implement message validation and rate limiting (JSON validation, 2000-char limit, per-user token bucket)
- [x] Integrate Durable Objects + hibernation testing (DO `ChatRoom` uses `acceptWebSocket` + `getWebSockets` + `serializeAttachment`; local two-client test; deployed hibernation tests pending)
- [x] Fallback: minimal TS Durable Object adapter only if required (JS DO adapter pattern used)
- [x] Retain polling fallback (authenticated `GET/POST /api/groups/{id}/messages` still works)
- [ ] Test two-user/multi-user/reconnect/disconnect/duplicate/cleanup/auth/idle/ordering against deployed Cloudflare runtime

### Phase 7 — Audio and Video Calling
**Goal:** Replace Pion SFU responsibilities with Cloudflare Realtime SFU. See `docs/PHASE7_CALLS.md`.

Tasks:
- [x] Review current Pion implementation/signaling/call lifecycle (from Phase 0 audit)
- [ ] Integrate Cloudflare Realtime SFU (blocked: account/config)
- [x] Implement authenticated call creation/room authorization (interim 1:1 P2P)
- [x] Implement participant join/leave/signaling coordination (interim 1:1 P2P via D1)
- [ ] Implement track discovery/subscription (SFU; N/A for interim P2P)
- [x] Implement mic/camera controls/device selection (basic mic/camera toggles)
- [x] Implement reconnection/participant state sync/cleanup (basic polling + end/cleanup)
- [ ] Test audio/video across multiple browsers (local API verified; browser media test pending)

> Interim implementation: `frontend/src/pages/CallPage.vue` + `/api/calls/*` use direct
> peer-to-peer WebRTC for one host and one guest, with SDP/ICE signaling stored in D1
> (`migrations/0004_calls.sql`). This avoids paid SFU setup and works on the free tier.
> It is not a replacement for Cloudflare Realtime SFU (multi-party, managed TURN).
> STUN uses `stun.cloudflare.com`; no TURN relay is configured yet, so restrictive
> NATs may fail to connect.

### Phase 8 — Mandatory Media End-to-End Encryption
**Goal:** Genuine media E2EE using SFrame. See `docs/PHASE8_E2EE.md`. **No E2EE claim.**

Tasks:
- [x] Review RFC 9605 and WebRTC Encoded Transform support (requirements documented)
- [ ] Select vetted SFrame implementation (blocked: selection + compatibility validation)
- [ ] Select vetted group key management (prefer MLS where compatible)
- [ ] Implement sender encrypt / receiver decrypt
- [ ] Implement secure key distribution/membership changes/key rotation
- [ ] Handle reconnects/missing keys/replay protection/tampered frames
- [ ] Test audio/video/multi-participant with Cloudflare Realtime SFU
- [ ] Mandatory security tests (SFU no key access, auth decrypt only, removed participant cannot decrypt future frames, tampered/replay rejected, reconnect safe, no silent unencrypted fallback)

### Phase 9 — Security, Reliability and Performance
**Goal:** Prepare for real users. See `docs/PHASE9_SECURITY_RELIABILITY.md`.

Tasks:
- [x] Review auth/session/authz/CORS/cookie/WS auth/room access/uploads/R2 access/secrets (checklist documented)
- [x] Add abuse protection/rate limiting/useful error logging (per-isolate limiter, payload limits, no internal error leakage)
- [x] Harden session cookies (Secure on HTTPS) and add JWT logout revocation
- [x] Validate frontend redirect query and file serving disposition
- [x] Add account deletion with related-data cleanup
- [ ] Test concurrent users, reconnects, worker limits, DO behavior, D1 performance, mobile browsers, failure/recovery (blocked: deployment)

### Phase 10 — Production Deployment and Cutover
**Goal:** Deploy migrated app and retire old infra safely. See `docs/PHASE10_DEPLOYMENT.md`.

Tasks:
- [ ] Configure production env/Pages/Workers (blocked: credentials)
- [ ] Apply verified D1 migrations; migrate records/files
- [ ] Verify DNS/SSL/auth/messaging/WS/calls/E2EE/monitoring
- [ ] Final regression tests; rollback procedures
- [ ] Retire old backend/db only after verification

### Phase 11 — Post-Deployment Improvements
**Goal:** Improve based on actual usage.

Tasks:
- [ ] Optimize D1 queries/DO wakeups/reconnect/call quality/bandwidth/frontend/mobile/errors
- [ ] Monitor Cloudflare free-tier consumption
- [ ] Review security and dependency updates

## Known Blockers / External Dependencies

- **R2 dashboard enablement (OPTIONAL, not required)**: `wrangler r2 bucket` failed with code `10042` "Please enable R2 through the Cloudflare Dashboard" for account `605004a8c501a69ff21911fb37b368a1`. File storage now defaults to D1 `files` table (`0002_files.sql`, 2MiB/upload limit). Enable R2 only if large-object storage is needed later.
- **Deployed runtime verification pending**: backend Worker + Pages deployed and health/HTTP verified; DO/WebSocket/SFU/E2EE runtime verification still needed on Cloudflare.
- **Production secrets not configured**: `JWT_SECRET` and any provider keys must be set via `wrangler secret put` before production use.
- **Cloudflare Realtime SFU access/config** required for Phase 7.
- **SFrame/MLS vetted implementation choice** and browser/runtime compatibility validation required for Phase 8.
- **Production DNS/secrets/data** required for Phase 10.
- **No paid services** will be added without explicit approval.

## Architectural Decisions

- *2026-12-03*: Full clean-slate rewrite initiated; legacy code preserved in git history. Go remains primary backend language; TypeScript only for minimal Cloudflare adapters if required.
- *2026-12-03*: Target architecture: Vue 3 + TS + Bun frontend on Pages; Go/WASM on Workers with Chi; D1; Durable Objects; Cloudflare Realtime SFU; SFrame E2EE. File/object storage defaults to D1 BLOBs on free tier; R2 optional only if dashboard-enabled and large-object storage is needed.
- *2026-12-03*: workers-go DO pattern requires JS DO class export; Go calls via namespace.Fetch. Accepted as minimal adapter.
- *2026-12-03*: Interim 1:1 calls use direct WebRTC P2P with D1-backed SDP/ICE signaling instead of an SFU. This ships a free-tier call path now; Cloudflare Realtime SFU remains the target for managed TURN and multi-party calls.
- *2026-12-04*: Logout revokes stateless JWTs via a D1 `token_revocations` table keyed by `jti` (`0005_token_revocations.sql`). Session cookies set `Secure` when the request is HTTPS; local HTTP dev remains workable.
- *2026-12-04*: Group chat ships over authenticated D1 polling (`/api/groups/{id}/messages?after=ID`) as the deployed realtime fallback; WebSocket/DO room fanout remains the Phase 6 target.
- *2026-12-04*: Uploads reject active content types and serve files with `Content-Disposition: attachment`; non-owner reads stay 404.
- *2026-12-03*: Phase 1 local compile verified (js/wasm vet+build). Deployed runtime verification blocked by missing Cloudflare credentials.
- *2026-12-03*: Wrangler v4.110.0 authenticated (pappy.rse@gmail.com, acct 2624a6dfe6248365c25ad85f4a9e692a). D1 `remainwith-dev` (1b4a435a-4c4e-46a9-8219-5a2799b078e0) created and `migrations/0001_init.sql` applied remotely. Pages project `remainwith` created. R2 bucket creation blocked by dashboard enablement (code 10042); R2 bindings kept as placeholders with explicit blocker comments - **R2 not provisioned**. Wrangler configs updated with free-tier guardrails and observability sampling.

## Test Results

- **Phase 0:** `docs/PROJECT_AUDIT.md` created; legacy inventory/risks/sequence documented from git history.
- **Phase 1 (local):** `workers` `GOOS=js GOARCH=wasm go vet ./...` OK; wasm build previously OK (8.1M).
- **Phase 1 (deployed):** BLOCKED - deployed D1/R2/DO/WebSocket runtime verification still pending (auth now available; R2 blocked).
- **Frontend (Phase 3):** `bun run build` OK (vite build succeeded).
- **Backend (Phase 4):** `GOOS=js GOARCH=wasm go vet ./...` OK; `GOOS=js GOARCH=wasm go build -o build/app.wasm .` OK (11M); `go test ./internal/ratelimit/...` OK.
- **Phase 6 (local scaffold):** RoomDO protocol scaffold added (auth token presence check, message validation, per-user rate limit, presence broadcast, /state). Deployed DO/WebSocket/hibernation tests BLOCKED.
- **Phase 7 (interim 1:1 P2P):** `POST /api/calls/create`, `POST /api/calls/join`, `GET /api/calls/{id}`, `POST /api/calls/{id}/signal`, `GET /api/calls/{id}/signals`, `POST /api/calls/{id}/end` implemented and locally verified (host/guest join, offer/answer signal exchange, forbidden access -> 403). Remote D1 migration `0004_calls.sql` applied; backend deployed (`c3676b54`). Browser WebRTC media test pending. Cloudflare Realtime SFU integration remains BLOCKED.
- **2026-12-04 product/security verification (this run):**
  - `cd backend && go test ./internal/validate/... ./internal/ratelimit/...` -> **OK**
  - `cd backend && GOOS=js GOARCH=wasm go vet ./... && GOOS=js GOARCH=wasm go build -o build/app.wasm .` -> **OK**
  - `cd frontend && bun run build` -> **OK** (`vue-tsc` + Vite)
  - Remote D1 migration `0005_token_revocations.sql` applied; backend deployed version `e32238b7`.
  - Local Worker API integration: profile update/invalid input, journal CRUD, group create/join/message + `after` cursor, upload + owner-only attachment download, active-content rejection (`400`), logout revocation (`me with old token -> 401 session revoked`), account deletion cleanup — all passed.
  - Headless Chrome UI flow: signup, journal create/persist across reload, group room + message send, settings save/persist — all passed, no page errors.
  - `safeRedirect()` unit check: external/scheme-relative values fall back to `/dashboard`.
  - Pages preview deployed: https://features-docs.remainwith.pages.dev (proxy `/api/health` 200, `/api/users/me` 401).
- **2026-12-04 realtime/security/CORS verification (this run):**
  - Native `go test ./internal/validate/... ./internal/ratelimit/...` -> **OK**
  - `GOOS=js GOARCH=wasm go vet ./... && go build ...` -> **OK**; `bun run build` -> **OK**
  - Local Worker + DO: two authenticated clients in one group both received `chat.message`; message persisted to D1 once; `GET /api/ws/token` unauth -> `401`, member -> `200`; short-lived HMAC room token verified in DO.
  - Structured logging observed: `{"event":"request","method":"GET","path":"/api/groups/4/messages","status":200,...}` with no query/cookies/body.
  - CORS: allowed origin receives `Access-Control-Allow-Origin` + `Access-Control-Allow-Credentials`; disallowed origin receives no `Access-Control-Allow-Origin`.
- **Phase 8 (prototype only, NO E2EE CLAIM):** `node --test e2ee/security.test.mjs` -> 8/8 pass for **prototype harness** (AES-GCM prototype, not RFC 9605 SFrame, not MLS, no WebRTC Insertable Streams/SFU integration). Mandatory security tests against real SFrame/MLS+Cloudflare SFU stack NOT run.
- **Phases 9-11:** checklists/docs scaffolded; runtime/deployment/cutover verification BLOCKED.
- **Deployed (Cloudflare, free tier):** Backend Worker `remainwith-backend` deployed to https://remainwith-backend.resonant-uncharted28.workers.dev (Version efd6451a-17dd-4e71-baee-deb199bf4d72). `GET /api/health` => `{"ok":true,"service":"remainwith-backend"}`. Pages `remainwith` deployed to https://ff74ce0a.remainwith.pages.dev (custom domain https://remainwith.aswanidev.xyz/) (HTTP 200). D1 `remainwith-dev` (1b4a435a-4c4e-46a9-8219-5a2799b078e0) migrated through `0002_files.sql`. File storage is D1-backed (`files` table), not R2. R2 dashboard enablement (code 10042) is optional.
- **2026-12-03 infra/local verification (this run):**
  - `cd backend && GOOS=js GOARCH=wasm go vet ./...` -> **OK** (no output, exit 0)
  - `cd backend && GOOS=js GOARCH=wasm go build -o build/app.wasm .` -> **OK** (no output, exit 0)
  - `cd workers && GOOS=js GOARCH=wasm go vet ./...` -> **OK** (no output, exit 0)
  - Wrangler/auth/resource context provided by user: Wrangler v4.110.0, authenticated as `pappy.rse@gmail.com` (account `2624a6dfe6248365c25ad85f4a9e692a`); D1 `remainwith-dev` (`1b4a435a-4c4e-46a9-8219-5a2799b078e0`) created and `migrations/0001_init.sql` applied remotely; Pages project `remainwith` created (`remainwith.pages.dev`, custom domain `https://remainwith.aswanidev.xyz/`); R2 bucket creation failed with code `10042` "Please enable R2 through the Cloudflare Dashboard".

## Next Phase Prerequisites

- **Enable R2 in Cloudflare Dashboard** (account 2624a6dfe6248365c25ad85f4a9e692a), then create buckets: `npx wrangler r2 bucket create remainwith-dev` (and `remainwith-poc` if needed).
- Set production secrets before deploy: `npx wrangler secret put JWT_SECRET` (backend), etc.
- Run deployed runtime verification: backend worker deploy, Pages deploy, D1/R2/DO/WebSocket smoke tests.
- Provide/confirm Cloudflare Realtime SFU access for Phase 7.
- Select vetted SFrame/MLS libraries and test matrix for Phase 8; do not claim E2EE before mandatory tests pass.
- Provide production DNS/secrets/data migration window for Phase 10.

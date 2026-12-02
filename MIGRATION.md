# Remainwith Migration Tracker

## Status

- **Current phase:** Phase 1 — Cloudflare Compatibility Proof of Concept (scaffolding locally; deployment verification blocked on Cloudflare credentials)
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
| 1 | Cloudflare Compatibility PoC | in_progress | Local scaffold/config created; real deploy/binding/websocket verification requires Cloudflare account + Wrangler auth |
| 2 | Cloudflare Infrastructure Setup | in_progress | Configs/scripts/migrations scaffolded; resource creation blocked on Cloudflare account |
| 3 | Vue 3 Frontend Migration | in_progress | Vue+TS+Bun+Vite+Router+Pinia scaffold builds; feature migration ongoing |
| 4 | Go Backend Migration | pending | Can scaffold locally; Workers runtime verification needed |
| 5 | Database and Storage Migration | pending | D1/R2 require Cloudflare bindings |
| 6 | WebSocket and Real-Time Communication | pending | Durable Objects/WebSocket require deployed verification |
| 7 | Audio and Video Calling | pending | Cloudflare Realtime SFU requires account/config |
| 8 | Mandatory Media End-to-End Encryption | pending | Requires SFrame/MLS implementation + security tests |
| 9 | Security, Reliability and Performance | pending | |
| 10 | Production Deployment and Cutover | pending | Requires production credentials/DNS |
| 11 | Post-Deployment Improvements | pending | |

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

**Blocker:** Real deployment/verification requires Cloudflare account, Wrangler auth, and deployed resources.

### Phase 2 — Cloudflare Infrastructure Setup
**Goal:** Establish production infrastructure.

Tasks:
- [ ] Create Cloudflare Pages project (blocked: Cloudflare account)
- [x] Configure Cloudflare Workers deployment (scaffolded: `workers/wrangler.jsonc`, `backend/wrangler.jsonc`)
- [ ] Create D1 database (blocked: Cloudflare account)
- [ ] Create R2 buckets (blocked: Cloudflare account)
- [ ] Configure Durable Objects (PoC scaffolded; real namespace creation blocked)
- [x] Configure dev/prod environments (scaffolded: env vars, `.dev.vars.example`, wrangler vars)
- [x] Configure Wrangler (scaffolded configs)
- [x] Set up secrets and environment bindings (documented; secrets require Wrangler auth)
- [x] Configure deployment scripts (`scripts/dev-worker.sh`, `scripts/deploy-worker.sh`)
- [x] Establish database migration workflow (`migrations/`, `scripts/apply-migrations.sh`)
- [ ] Verify current free-tier quotas and limits (blocked: no dashboard access; documented guardrails)

**Blocker:** Requires Cloudflare account/credentials; no paid services without approval.

### Phase 3 — Vue 3 Frontend Migration
**Goal:** Move frontend to Vue 3 + TypeScript + Bun.

Tasks:
- [x] Set up Vue 3 with Vite
- [x] Configure Bun (bun install/build verified)
- [x] Configure TypeScript
- [x] Set up Vue Router
- [x] Set up Pinia
- [ ] Migrate existing screens and components (scaffold pages created; full legacy parity pending)
- [x] Implement API service layer (skeleton `src/services/api.ts`)
- [x] Implement authentication service (skeleton store + service wiring)
- [x] Implement WebSocket service (`src/services/websocket.ts`)
- [x] Implement upload service (`src/services/upload.ts`)
- [x] Implement responsive layouts (base responsive CSS/AppShell)
- [ ] Configure Cloudflare Pages builds (build works; Pages project creation blocked)
- [ ] Preserve existing user-facing functionality (partial scaffold only)

### Phase 4 — Go Backend Migration
**Goal:** Move backend functionality to workers-go runtime.

Tasks:
- [ ] Migrate HTTP routing to Chi
- [ ] Preserve existing API contracts
- [ ] Port authentication and authorization
- [ ] Port validation and error handling
- [ ] Migrate user/profile/room/messaging endpoints
- [ ] Migrate other existing business logic
- [ ] Replace incompatible server-specific functionality
- [ ] Configure structured logging
- [ ] Add request validation and rate limiting
- [ ] Implement appropriate error responses

### Phase 5 — Database and Storage Migration
**Goal:** Replace PostgreSQL and existing file storage with D1 and R2.

Tasks:
- [ ] Convert PostgreSQL schema to SQLite-compatible SQL
- [ ] Convert incompatible data types/queries
- [ ] Review foreign keys, constraints, indexes
- [ ] Implement database migrations
- [ ] Migrate existing records / verify integrity
- [ ] Test concurrent operations, errors, transactions
- [ ] Create R2 buckets/config
- [ ] Implement authenticated uploads/secure downloads
- [ ] Validate file type and size; avoid exposing private objects

### Phase 6 — WebSocket and Real-Time Communication
**Goal:** Cloudflare-compatible real-time coordination.

Tasks:
- [ ] Implement authenticated WebSocket upgrades
- [ ] Implement room membership/presence/message routing
- [ ] Implement connection lifecycle/reconnect/heartbeat/timeout
- [ ] Implement message validation and rate limiting
- [ ] Integrate Durable Objects + hibernation testing
- [ ] Fallback: minimal TS Durable Object adapter only if required
- [ ] Test two-user/multi-user/reconnect/disconnect/duplicate/cleanup/auth/idle/ordering

### Phase 7 — Audio and Video Calling
**Goal:** Replace Pion SFU responsibilities with Cloudflare Realtime SFU.

Tasks:
- [ ] Review current Pion implementation/signaling/call lifecycle
- [ ] Integrate Cloudflare Realtime SFU
- [ ] Implement authenticated call creation/room authorization
- [ ] Implement participant join/leave/signaling coordination
- [ ] Implement track discovery/subscription
- [ ] Implement mic/camera controls/device selection
- [ ] Implement reconnection/participant state sync/cleanup
- [ ] Test audio/video across multiple browsers

### Phase 8 — Mandatory Media End-to-End Encryption
**Goal:** Genuine media E2EE using SFrame.

Tasks:
- [ ] Review RFC 9605 and WebRTC Encoded Transform support
- [ ] Select vetted SFrame implementation
- [ ] Select vetted group key management (prefer MLS where compatible)
- [ ] Implement sender encrypt / receiver decrypt
- [ ] Implement secure key distribution/membership changes/key rotation
- [ ] Handle reconnects/missing keys/replay protection/tampered frames
- [ ] Test audio/video/multi-participant with Cloudflare Realtime SFU
- [ ] Mandatory security tests (no key access by SFU, auth decrypt only, removed participant cannot decrypt future frames, tampered/replay rejected, reconnect safe, no silent unencrypted fallback)

**Do not claim genuine E2EE until complete.**

### Phase 9 — Security, Reliability and Performance
**Goal:** Prepare for real users.

Tasks:
- [ ] Review auth/session/authz/CORS/cookie/WS auth/room access/uploads/R2 access/secrets
- [ ] Add abuse protection/rate limiting/useful error logging
- [ ] Test concurrent users, reconnects, worker limits, DO behavior, D1 performance, mobile browsers, failure/recovery

### Phase 10 — Production Deployment and Cutover
**Goal:** Deploy migrated app and retire old infra safely.

Tasks:
- [ ] Configure production env/Pages/Workers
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

- **Cloudflare account + Wrangler auth** required for real deploy/binding verification (Phases 1,2,5,6,7,10).
- **Cloudflare Realtime SFU access/config** required for Phase 7.
- **SFrame/MLS vetted implementation choice** and browser/runtime compatibility validation required for Phase 8.
- **Production DNS/secrets/data** required for Phase 10.
- **No paid services** will be added without explicit approval.

## Architectural Decisions

- *2026-12-03*: Full clean-slate rewrite initiated; legacy code preserved in git history. Go remains primary backend language; TypeScript only for minimal Cloudflare adapters if required.
- *2026-12-03*: Target architecture: Vue 3 + TS + Bun frontend on Pages; Go/WASM on Workers with Chi; D1; R2; Durable Objects; Cloudflare Realtime SFU; SFrame E2EE.

## Test Results

- **Phase 0:** `docs/PROJECT_AUDIT.md` created; legacy inventory/risks/sequence documented from git history.
- **Phase 1 (local):** `cd workers && go mod tidy` OK; `GOOS=js GOARCH=wasm go vet ./...` OK; `GOOS=js GOARCH=wasm go build -o build/app.wasm ./...` OK (8.1M wasm). 
- **Phase 1 (deployed):** BLOCKED - no Cloudflare credentials/Wrangler auth in environment; cannot verify D1/R2/DO/WebSocket runtime behavior on Cloudflare.
- **Frontend scaffold (Phase 3):** `cd frontend && bun install` OK; `bun run build` OK (vite build succeeded, dist generated).
- **Backend scaffold:** pending.

## Next Phase Prerequisites

- Complete Phase 0 audit docs and migration risk assessment before Phase 1 implementation decisions are finalized.
- Phase 1 requires Cloudflare credentials/environment for deployment verification; local scaffolding can proceed first.

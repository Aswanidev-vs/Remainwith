# PROJECT_AUDIT.md

**Audit date:** 2026-12-03  
**Source audited:** Legacy repository state preserved in git history at `23ccd25^` (pre-wipe commit `ce7f624`). The working tree was cleared for rewrite; audit performed by inspecting historical files via `git show`.

## 1. Repository / Stack Summary

| Area | Legacy implementation | Notes |
|---|---|---|
| Backend language/runtime | Go 1.25.5, native server (`net/http`, `http.ServeMux`) | `main.go` boots on `:8080`, embedded ngrok optional |
| DB | PostgreSQL via `github.com/jackc/pgx/v5/pgxpool` | DSN built from `DB_*` env vars; `sslmode=disable` hardcoded |
| Auth | JWT HS256 in `auth_token` cookie; custom `JWTMiddleware`; nosurf CSRF | `Secure:false` cookies; session_data cookie also set (HttpOnly false) |
| Frontend | Go HTML templates (`frontend/*.tmpl`, `*.html`) + static CSS/JS | Not a SPA; server-rendered templates |
| Realtime chat | Custom WebSocket hub (`internal/ws`) using `coder/websocket` | In-memory subscriber map; broadcast/user count |
| Signaling | Gorilla WebSocket signaling server (`internal/signaling`) | In-memory rooms/clients/timers |
| Media | Custom SFU (`internal/sfu`) + Pion WebRTC v4/v3 deps present | Complex: congestion control, jitter, pubsub, recorder, simulcast |
| Video API | `/api/video/create-room`, join, participants; `/ws/sfu`, `/ws/signaling` | JWT-protected |
| File/storage | `staticu002fuploads` directory present in repo tree | Needs deeper inspection for upload handlers/ownership model |
| Email/password reset | `forgot/reset password` handlers, `password_reset_tokens` table | go-mail dependency present |
| Background jobs | Goroutine ticker every 5 min cleans SFU/signaling inactive rooms | In-memory state lifecycle |

## 2. Architecture Diagram (Legacy)

```mermaid
flowchart TB
    Browser[Browser\nHTML templates + static JS/CSS]
    HTTP[Go net/http ServeMux :8080]
    Auth[JWT Cookie Auth + nosurf CSRF]
    Handlers[Handlers\npages, auth, journal, groups, interests, video API]
    WSChat[WS Chat Hub\ncoder/websocket /ws, /ws/chat]
    WSSig[Signaling Server\ngorilla/websocket /ws/signaling]
    WSSFU[Custom SFU\nPion WebRTC /ws/sfu]
    DB[(PostgreSQL\npgxpool)]
    FS[(Local filesystem\nassets/static/uploads)]
    Ngrok[Embedded ngrok optional]

    Browser -->|HTTP| HTTP
    Browser -->|WebSocket| WSChat
    Browser -->|WebSocket| WSSig
    Browser -->|WebSocket| WSSFU
    HTTP --> Auth --> Handlers
    HTTP --> WSChat
    HTTP --> WSSig
    HTTP --> WSSFU
    Handlers --> DB
    WSChat --> DB
    Handlers --> FS
    WSSFU -->|in-memory rooms/tracks| WSSFU
    Ngrok --> HTTP
```

## 3. Feature Inventory (from legacy code)

### Confirmed routes/features (main.go)
- **Public pages:** `/`, `/about`, `/campfire`, signup/login/forgot/reset password pages.
- **Auth:** signup/login/logout, JWT cookie (`auth_token`), CSRF middleware for form pages.
- **User pages (JWT):** `/dashboard`, `/journal`, `/profile/`, `/settings/`, `/campfire/chat`, `/campfire/video`.
- **Journal:** create/update/delete with CSRF + JWT.
- **Interests/onboarding:** `GET/POST /api/interests`, `GET /api/onboarding/check`.
- **Chat:** WS hub `/ws`, chat WS `/ws/chat`, chat history API `/api/chat/history`, delete `/api/chat/delete`.
- **Groups:** create/my/public/join/join-code/remove-member/delete/leave/members/regenerate-code under `/api/groups/*`.
- **Video:** room create/join/list participants APIs; signaling `/ws/signaling`; SFU `/ws/sfu`.
- **Server URL:** `/api/server-url`, env `NGROK_URL`, embedded ngrok startup.

### Data/entities observed
- `users` (id, name, email, password, email_notifications, privacy_visibility, created_at implied).
- `journal` (id, user_id, title, desc, created_at).
- `interests`, `user_interests` (seeded).
- `password_reset_tokens` (id, user_id, token_hash, expires_at).
- Group/message tables initialized by `db.InitGroupTables`, `db.InitMessageTable` (details in db/groups.go, db/messages.go - needs full extraction during implementation).
- In-memory signaling/SFU room state.

## 4. API Contracts / Frontend Dependencies (initial)

| Contract | Current shape | Migration risk |
|---|---|---|
| Auth cookie | `auth_token` JWT, `session_data` JS-readable cookie | Must preserve session semantics carefully; improve security (Secure/HttpOnly/SameSite) for prod |
| CSRF | nosurf token in templates/forms | Vue SPA will need CSRF strategy or move to token/header-based auth with proper protections |
| Template routes | Server-rendered `.tmpl` pages | Frontend rewrite to Vue SPA changes delivery; preserve user flows/routes where possible |
| WS endpoints | `/ws`, `/ws/chat`, `/ws/signaling`, `/ws/sfu` | Protocol/payload compatibility must be documented before porting |
| Video APIs | `/api/video/create-room`, `/create-room-with-id`, `/join-room`, `/participants` | Must map to Cloudflare Realtime SFU coordination model |
| Groups APIs | `/api/groups/*` | Preserve request/response JSON contracts during backend migration |

**Action required:** Extract exact request/response payloads from handlers and frontend JS/templates before Phase 4/6 changes.

## 5. Dependency and Compatibility Report

### Legacy dependencies (go.mod)
- **HTTP/runtime:** stdlib `net/http`.
- **DB:** `pgx/v5`, pgxpool - PostgreSQL-specific; incompatible with D1/SQLite without query/type migration.
- **Auth/security:** `golang-jwt/jwt/v5`, `x/crypto/bcrypt`, `justinas/nosurf`.
- **WebSockets:** `coder/websocket` and `gorilla/websocket` both used (split by subsystem).
- **Media/SFU:** `pion/webrtc/v4`, `pion/webrtc/v3` indirect, pion intercept/rtp/rtcp/sctp etc., custom SFU packages, `livekit/protocol` dependency.
- **Email:** `wneessen/go-mail`.
- **Ngrok:** `golang.ngrok.com/ngrok/v2` embedded.
- **Rate limiting:** `x/time/rate` in WS hub.

### Cloudflare Workers compatibility risks
| Component | Risk | Mitigation |
|---|---:|---|
| `net/http` server model | High | Use workers-go `workers.Serve` and compatible handler/router patterns |
| PostgreSQL/pgxpool | High | Migrate to D1 (SQLite) with explicit schema/query conversion |
| gorilla/websocket & coder/websocket on native sockets | High | Validate `workers-go/exp/cloudflare/websocket`; use DO hibernation patterns; TS adapter fallback if required |
| Pion SFU in-process | Critical | Not viable in Workers; replace with Cloudflare Realtime SFU |
| In-memory rooms/subscribers/timers | High | Move state to Durable Objects / external state; no long-lived background goroutines assumption |
| Ngrok embedded | Incompatible/irrelevant | Remove; Cloudflare provides ingress |
| Local filesystem/uploads | High | Move to R2; authenticated upload/download |
| go-mail SMTP from Workers | Medium/High | Verify Workers outbound/email constraints; consider Cloudflare Email Service or external provider adapter |
| nosurf CSRF with server templates | Medium | Rework for SPA/API auth model; keep CSRF protections appropriate to cookie auth |
| JWT in cookie with `Secure:false` | Medium | Fix for production HTTPS; review SameSite/CSRF strategy |
| Dual websocket libs / legacy protocol quirks | Medium | Define unified protocol contracts before migration |

## 6. Migration Risk Assessment

### High/Critical risks
1. **Custom SFU replacement:** Legacy has deep Pion SFU implementation (congestion/jitter/simulcast/recorder). Cloudflare Realtime SFU requires architectural redesign, not port.
2. **Realtime statefulness:** Hub/signaling/SFU use in-memory maps and goroutines; Workers/DO model requires explicit state ownership.
3. **WebSocket compatibility in Go/WASM:** workers-go websocket support is experimental; must be proven in Phase 1 before committing.
4. **DB migration correctness:** PostgreSQL-specific types/queries/`RETURNING`/`COALESCE`/timestamps/constraints need careful SQLite/D1 translation.
5. **Auth/session security model change:** Template + nosurf + cookie JWT to SPA + API needs careful threat-model review.
6. **E2EE claims:** SFrame/MLS in browser with Cloudflare SFU is complex; cannot claim E2EE before tests pass.

### Medium risks
- Email delivery/password reset flow on Workers.
- File upload migration from local/static to R2 with authz.
- Preserving group/chat behavior and message ordering semantics.
- Background cleanup jobs replaced by DO alarms/scheduled handlers.

### Low risks
- Static asset serving (Pages).
- Basic CRUD endpoints once D1 layer is abstracted.
- UI reimplementation in Vue (work volume, not technical unknown).

## 7. Proposed Migration Sequence

1. **Phase 0 (this audit):** finalize contract extraction from legacy git history as needed during rebuild.
2. **Phase 1 PoC:** prove workers-go + Chi + D1 + R2 + DO + websocket in deployed Cloudflare env; identify blockers early.
3. **Phase 2 infra:** Wrangler/env/bindings/migrations/scripts; free-tier only.
4. **Phase 3 frontend scaffold:** Vue 3+TS+Bun+Router+Pinia+Pages build; implement UI shells and service layers.
5. **Phase 4 backend scaffold:** Go/WASM handlers/services with Chi, auth, validation, rate limiting, structured errors.
6. **Phase 5 data/storage:** D1 schema/migrations, R2 uploads, data migration tooling.
7. **Phase 6 realtime:** DO-based room/presence/chat; websocket adapter/fallback if needed.
8. **Phase 7 calls:** Cloudflare Realtime SFU integration; signaling/authorization.
9. **Phase 8 E2EE:** SFrame + key management + mandatory security tests.
10. **Phase 9 hardening:** security/reliability/perf/mobile/failure tests.
11. **Phase 10 deploy/cutover:** verified production rollout with rollback.
12. **Phase 11 improve:** measured optimizations.

## 8. Evidence / Commands Used

```text
git rev-parse 23ccd25^  -> ce7f624fe4b1e67a2b23e5ce6086ff5a3e95cbff
git ls-tree --name-only 23ccd25^
git show 23ccd25^:go.mod
git show 23ccd25^:main.go
git show 23ccd25^:README.md
git show 23ccd25^:db/db.go
git show 23ccd25^:config/conn.go
git show 23ccd25^:internal/handler/jwt.go
git show 23ccd25^:internal/handler/login.go
git show 23ccd25^:internal/handler/middleware.go
git show 23ccd25^:internal/handler/context.go
git show 23ccd25^:internal/ws/hub.go
git show 23ccd25^:internal/signaling/signaling.go
```

## 9. Open Audit Items (to extract on-demand from git history)

- Full DB schema for groups/messages/interests/password reset beyond observed snippets.
- Exact WS message payloads (`internal/ws/message.go`, `internal/models/model.go`, frontend JS).
- Upload handlers, file ownership/visibility rules, `staticu002fuploads` usage.
- SFU protocol details (`internal/sfu/*`, `/ws/sfu` client contract).
- Group/chat REST payloads and authorization rules.
- Existing tests and CI configuration (none obvious at top level; verify deeper).

These are not blockers for starting Phase 1 scaffolding; extract before porting each affected subsystem.

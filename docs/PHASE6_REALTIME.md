# Phase 6 — WebSocket and Real-Time Communication (Scaffold/Design)

## Status: in_progress (authenticated DO fanout + polling fallback implemented; deployed hibernation verification pending)

## Implemented in repo
- Phase 1 PoC websocket echo endpoint using `github.com/syumai/workers-go/exp/cloudflare/websocket` (`workers/main.go`).
- Durable Object counter PoC with JS DO class (`workers/worker.mjs`) and Go namespace fetch.
- Backend scaffold has `/api/ws` placeholder (`backend/main.go`).
- **Deployed fallback:** authenticated group messaging over D1 polling (`GET /api/groups/{id}/messages?after=ID`, `POST /api/groups/{id}/messages`) wired into `frontend/src/pages/GroupsPage.vue`. This provides working group chat without waiting for DO/WebSocket runtime confirmation.
- **Realtime fanout:** `ChatRoom` Durable Object in `backend/worker.mjs`, bound as `CHAT_ROOM`. Browser gets a short-lived per-room JWT from `GET /api/ws/token`, then upgrades `/api/ws?roomId=ID&token=...`. The DO verifies HMAC JWT, checks room id, tracks presence, rate-limits, validates messages, persists `chat.message` to D1, and broadcasts. Frontend `ReconnectingWebSocket` reconnects with a fresh token; polling remains as fallback.

## Target design
- **Transport:** WebSocket upgrade in Worker; room coordination/state in Durable Objects.
- **DO responsibilities:** room membership, presence, message fanout, heartbeat/idle timeout, optional hibernation-aware state.
- **Auth:** validate JWT/session before upgrade; authorize room membership per message.
- **Protocol:** JSON envelope `{type, roomId, payload, ts, requestId}`; server rejects invalid/unauthorized messages.
- **Fallback:** if workers-go websocket/DO limitations block required behavior, add minimal TypeScript DO adapter; keep protocol/business rules in Go where possible.

## Required tests (blocked without deployment)
- Two-user and multi-user messaging.
- Reconnect/abrupt disconnect/duplicate connection handling.
- Room cleanup and idle timeout.
- Authorization failures.
- Message ordering guarantees (define per-room ordering).
- DO hibernation behavior.

## Blockers
- Deployed Cloudflare runtime verification of DO hibernation/load is still pending.
- Need to confirm ordering under real DO hibernation/load with deployed tests.

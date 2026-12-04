# Phase 9 — Security, Reliability and Performance (Checklist)

## Status: in_progress (checklist/docs scaffolded; runtime tests blocked)

## Security checklist
- [x] Auth/session: HttpOnly/SameSite=Strict cookies with `Secure` on HTTPS, 24h expiry, logout JWT revocation via `token_revocations` (`jti`). Key rotation strategy still pending.
- [x] Authorization: per-resource checks (journals/groups/messages/rooms/uploads) verified locally.
- [x] CORS/cookies: strict origin allowlist (`ALLOWED_ORIGINS`, `validate.IsAllowedOrigin`); only allowed origins receive `Access-Control-Allow-Origin` + credentials.
- [x] WebSocket auth: short-lived per-room JWT (`/api/ws/token`) verified in the DO on upgrade; room membership checked before issuing token.
- [ ] Room access controls: membership/role checks in DO (not yet deployed).
- [x] Uploads: 2 MiB size limit, active content types rejected, owner-only metadata/content, `Content-Disposition: attachment`.
- [ ] R2 access: private by default; R2 still blocked by dashboard enablement (D1 file storage is default).
- [x] Secrets: Wrangler secrets only; no secrets in git/client.
- [x] Abuse protection: per-isolate rate limiter, message/upload payload limits.
- [x] Logging: JSON request logs (method, path, status, duration_ms); no query strings, headers, cookies, or bodies.

## Reliability/perf tests (blocked on deployment)
- [ ] Concurrent users/load.
- [ ] Reconnect behavior (WS/calls).
- [ ] Worker CPU/memory/time limits.
- [ ] DO behavior/hibernation.
- [ ] D1 query performance and indexes.
- [ ] Mobile browser compatibility.
- [ ] Failure/recovery scenarios.

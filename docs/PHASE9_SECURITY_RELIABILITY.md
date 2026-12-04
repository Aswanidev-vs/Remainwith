# Phase 9 — Security, Reliability and Performance (Checklist)

## Status: in_progress (checklist/docs scaffolded; runtime tests blocked)

## Security checklist
- [x] Auth/session: HttpOnly/SameSite=Strict cookies with `Secure` on HTTPS, 24h expiry, logout JWT revocation via `token_revocations` (`jti`). Key rotation strategy still pending.
- [x] Authorization: per-resource checks (journals/groups/messages/rooms/uploads) verified locally.
- [ ] CORS/cookies: strict origin allowlist for production; current backend reflects request Origin with credentials.
- [ ] WebSocket auth: authenticate on upgrade and per sensitive action (not yet deployed).
- [ ] Room access controls: membership/role checks in DO (not yet deployed).
- [x] Uploads: 2 MiB size limit, active content types rejected, owner-only metadata/content, `Content-Disposition: attachment`.
- [ ] R2 access: private by default; R2 still blocked by dashboard enablement (D1 file storage is default).
- [x] Secrets: Wrangler secrets only; no secrets in git/client.
- [x] Abuse protection: per-isolate rate limiter, message/upload payload limits.
- [ ] Logging: structured logs; no secrets/PII leakage (basic only).

## Reliability/perf tests (blocked on deployment)
- [ ] Concurrent users/load.
- [ ] Reconnect behavior (WS/calls).
- [ ] Worker CPU/memory/time limits.
- [ ] DO behavior/hibernation.
- [ ] D1 query performance and indexes.
- [ ] Mobile browser compatibility.
- [ ] Failure/recovery scenarios.

# Phase 9 — Security, Reliability and Performance (Checklist)

## Status: in_progress (checklist/docs scaffolded; runtime tests blocked)

## Security checklist
- [ ] Auth/session: JWT secret rotation, cookie Secure/HttpOnly/SameSite, expiry, logout invalidation strategy.
- [ ] Authorization: per-resource checks (journals/groups/rooms/uploads).
- [ ] CORS/cookies: strict origin allowlist for production; no wildcard credentials.
- [ ] WebSocket auth: authenticate on upgrade and per sensitive action.
- [ ] Room access controls: membership/role checks in DO.
- [ ] Uploads: content-type/size validation, virus/malware policy if needed, signed access, no public private objects.
- [ ] R2 access: private by default; short-lived signed URLs or worker-mediated downloads.
- [ ] Secrets: Wrangler secrets only; no secrets in git/client.
- [ ] Abuse protection: rate limiting, IP/user throttles, payload size limits.
- [ ] Logging: structured logs, no secrets/PII leakage.

## Reliability/perf tests (blocked on deployment)
- [ ] Concurrent users/load.
- [ ] Reconnect behavior (WS/calls).
- [ ] Worker CPU/memory/time limits.
- [ ] DO behavior/hibernation.
- [ ] D1 query performance and indexes.
- [ ] Mobile browser compatibility.
- [ ] Failure/recovery scenarios.

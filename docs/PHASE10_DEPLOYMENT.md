# Phase 10 — Production Deployment and Cutover (Runbook/Blocked)

## Status: blocked (production credentials/DNS/data required)

## Pre-deploy
- [ ] Cloudflare account/Wrangler auth configured.
- [ ] Pages project created; build command/output configured.
- [ ] Workers deployed to staging then production.
- [ ] D1 prod DB created; migrations applied and verified.
- [ ] R2 buckets created; access policies verified.
- [ ] DO namespaces configured; migrations applied.
- [ ] Secrets set via Wrangler (JWT, email, SFU/E2EE keys as needed).
- [ ] DNS/SSL verified.

## Data migration
- [ ] Export legacy PostgreSQL data.
- [ ] Transform to D1-compatible schema.
- [ ] Import/migrate in batches; verify counts/checksums/integrity.
- [ ] Migrate R2 objects; preserve metadata/ownership.
- [ ] Keep legacy DB/files until verification complete.

## Verification
- [ ] Auth, profile, journal, groups, messaging.
- [ ] WebSocket realtime.
- [ ] Audio/video calls.
- [ ] E2EE mandatory security tests passed before claiming E2EE.
- [ ] Monitoring/error reporting.

## Rollback
- Keep legacy infrastructure available until new system verified.
- DNS rollback plan documented.
- DB migration rollback/snapshot plan documented.
- Do not delete legacy data before verified backups and cutover signoff.

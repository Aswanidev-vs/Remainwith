# E2EE Prototype (Phase 8) — NOT PRODUCTION E2EE

**Status: prototype only. NO media E2EE claim.**

This directory contains a **prototype** frame-encryption harness to exercise the Phase 8 mandatory security properties locally. It is **not** a vetted RFC 9605 SFrame implementation and **not** MLS. It uses AES-GCM via WebCrypto for automated testing of security invariants.

## What this proves
- Automated harness can verify mandatory security properties against a prototype.

## What this does NOT prove
- RFC 9605 SFrame compliance.
- MLS group key management.
- Browser WebRTC Encoded Transform integration.
- Cloudflare Realtime SFU end-to-end media protection.
- Production readiness or side-channel resistance.

## Mandatory tests mapped
- SFU forwards encrypted media without key access (simulated relay has no keys).
- Authorized recipients decrypt.
- Unauthorized participants cannot decrypt.
- Removed participants cannot decrypt future frames after key rotation.
- Tampered frames rejected.
- Replayed frames rejected.
- Reconnect does not expose old group keys improperly (simulated).
- No silent unencrypted fallback.

## Run

```bash
node --test e2ee/security.test.mjs
```

All tests must pass for the **prototype** only. Do not claim genuine E2EE until Phase 8 mandatory tests pass against the real SFrame/MLS + WebRTC + Cloudflare SFU stack.

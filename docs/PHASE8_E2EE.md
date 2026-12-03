# Phase 8 — Mandatory Media End-to-End Encryption (Design/Blocked)

## Status: blocked (implementation + security tests required; NO E2EE CLAIM)

## Requirements
- Genuine media E2EE using SFrame (RFC 9605).
- WebRTC Encoded Transform (Insertable Streams) for sender encrypt / receiver decrypt.
- Vetted group key management, preferably MLS where compatible.
- No silent unencrypted fallback.

## Planned implementation
1. **Research/selection:** pick vetted SFrame library and MLS/key-management approach compatible with browser targets and Cloudflare Realtime SFU.
2. **Key management:** per-room group keys, membership change handling, key rotation, secure distribution over authenticated channel.
3. **Media pipeline:** sender transform encrypts encoded frames; receiver transform decrypts; handle missing keys/reconnect.
4. **Safety:** replay protection, tamper rejection, explicit failure UI/state (no plaintext fallback).

## Mandatory security tests (must pass before any E2EE claim)
- [ ] SFU forwards encrypted media and has no access to media keys.
- [ ] Authorized recipients decrypt successfully.
- [ ] Unauthorized participants cannot decrypt.
- [ ] Removed participants cannot decrypt future frames after key rotation.
- [ ] Tampered frames rejected.
- [ ] Replayed frames rejected.
- [ ] Reconnect does not expose old group keys improperly.
- [ ] No silent unencrypted fallback.

## Blockers
- Vetted SFrame/MLS implementation selection and compatibility validation.
- Cloudflare Realtime SFU deployed test environment.
- Browser/device test matrix.

## Current repo state
- No E2EE implementation shipped. Do not claim media E2EE.

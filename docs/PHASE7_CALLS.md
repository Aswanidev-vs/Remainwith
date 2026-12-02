# Phase 7 — Audio and Video Calling (Design/Blocked)

## Status: blocked (Cloudflare Realtime SFU account/config required)

## Legacy baseline (from audit)
- Custom Pion SFU, signaling WS, room manager, congestion/jitter/simulcast logic in legacy Go server.
- Not portable to Workers runtime.

## Target design
- **Media forwarding:** Cloudflare Realtime SFU (no in-worker Pion SFU).
- **App control plane:** Go backend for auth, room creation/authorization, participant state, signaling coordination.
- **Client:** WebRTC + Cloudflare Realtime SDK/browser APIs as appropriate; device/mic/camera controls in Vue.
- **Security:** authenticated call creation/join; room membership checks; short-lived credentials/tokens.

## Implementation checklist (when unblocked)
- [ ] Configure Cloudflare Realtime SFU credentials/resources.
- [ ] Implement call create/join/leave endpoints with authz.
- [ ] Implement signaling/session coordination (DO or Realtime coordination model).
- [ ] Implement track discovery/subscription and participant state sync.
- [ ] Implement reconnection/cleanup.
- [ ] Cross-browser audio/video tests.

## Blockers
- Cloudflare Realtime SFU access/configuration.
- Deployed environment for end-to-end call tests.

# Phase 7 — Audio and Video Calling

## Status: interim 1:1 P2P shipped; Cloudflare Realtime SFU still blocked

## Legacy baseline (from audit)
- Custom Pion SFU, signaling WS, room manager, congestion/jitter/simulcast logic in legacy Go server.
- Not portable to Workers runtime.

## Target design
- **Media forwarding:** Cloudflare Realtime SFU (no in-worker Pion SFU).
- **App control plane:** Go backend for auth, room creation/authorization, participant state, signaling coordination.
- **Client:** WebRTC + Cloudflare Realtime SDK/browser APIs as appropriate; device/mic/camera controls in Vue.
- **Security:** authenticated call creation/join; room membership checks; short-lived credentials/tokens.

## Interim 1:1 implementation (v3)
- **Media:** direct peer-to-peer WebRTC (`RTCPeerConnection`) between one host and one guest.
- **Signaling:** SDP offer/answer and ICE candidates stored in D1 (`call_signals`) and polled by participants.
- **Rooms:** `call_rooms` with an 8-character code; host creates, guest joins, either side can end.
- **Auth:** all `/api/calls/*` routes require the existing auth cookie/JWT.
- **UI:** `/call` page with create/join lobby, local/remote video, mic/camera toggles, copy code/invite link.
- **ICE:** `stun:stun.cloudflare.com:3478` and `stun:stun.l.google.com:19302`; **no TURN relay** yet.

### Interim limitations
- Exactly two participants.
- Restrictive NAT/firewall networks may fail without TURN.
- D1 polling adds setup latency (1s interval) and writes ICE candidates to D1; media itself is P2P.
- Not E2EE in the Phase 8 sense; no SFrame/MLS yet.

## Implementation checklist
- [x] Implement call create/join/leave endpoints with authz (interim P2P).
- [x] Implement signaling/session coordination (interim D1-backed signaling).
- [ ] Configure Cloudflare Realtime SFU credentials/resources.
- [ ] Implement SFU track discovery/subscription and participant state sync.
- [ ] Add managed TURN (Cloudflare Realtime TURN) or SFU for restrictive networks.
- [ ] Cross-browser audio/video tests against deployed media path.
- [ ] Multi-party support.

## Blockers
- Cloudflare Realtime SFU access/configuration.
- Deployed browser/media test environment (API path is deployed; media test pending).

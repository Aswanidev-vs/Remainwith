package handlers

import "net/http"

// Phase 7 scaffold: Cloudflare Realtime SFU integration.
// Blocked on Cloudflare Realtime SFU account/config.

func CreateCall(w http.ResponseWriter, r *http.Request) {
	Error(w, 501, "Cloudflare Realtime SFU not configured (Phase 7 blocked)")
}

func JoinCall(w http.ResponseWriter, r *http.Request) {
	Error(w, 501, "Cloudflare Realtime SFU not configured (Phase 7 blocked)")
}

package handlers

import (
	"net/http"
	"strconv"

	"github.com/remainwith/backend/internal/auth"
	"github.com/remainwith/backend/internal/db"
	"github.com/remainwith/backend/internal/middleware"
)

// RoomToken issues a short-lived JWT for a WebSocket session in one group room.
// The browser cannot read the HttpOnly session cookie, so it requests this token
// from an authenticated HTTP endpoint and uses it only in the WS upgrade URL.
func RoomToken(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.UserFromContext(r.Context())
	if !ok {
		Error(w, 401, "unauthorized")
		return
	}
	roomID, err := strconv.ParseInt(r.URL.Query().Get("roomId"), 10, 64)
	if err != nil || roomID <= 0 {
		Error(w, 400, "invalid room id")
		return
	}
	d, err := db.OpenD1()
	if err != nil {
		Error(w, 500, "db open failed")
		return
	}
	defer d.Close()
	if !isMember(d, r.Context(), roomID, claims.UserID) {
		Error(w, 403, "forbidden")
		return
	}
	token, err := auth.IssueRoomToken(claims.UserID, roomID, claims.Name)
	if err != nil {
		Error(w, 500, "token issue failed")
		return
	}
	JSON(w, 200, map[string]any{"token": token, "expires_in": 600})
}

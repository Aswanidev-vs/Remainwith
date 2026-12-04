package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/remainwith/backend/internal/db"
	"github.com/remainwith/backend/internal/middleware"
	"github.com/remainwith/backend/internal/models"
)

// 1:1 calls use peer-to-peer WebRTC. D1 stores the room and the WebRTC
// offer/answer/ICE signals so both participants can connect without an SFU.

type callRoomInfo struct {
	ID         int64  `json:"id"`
	Code       string `json:"code"`
	Status     string `json:"status"`
	Role       string `json:"role"`
	PeerName   string `json:"peer_name,omitempty"`
	PeerJoined bool   `json:"peer_joined"`
}

type signalReq struct {
	Kind string `json:"kind"`
	Data string `json:"data"`
}

type callSignal struct {
	ID        int64  `json:"id"`
	SenderID  int64  `json:"sender_id"`
	Kind      string `json:"kind"`
	Payload   string `json:"payload"`
	CreatedAt string `json:"created_at"`
}

type callRoomRow struct {
	ID        int64
	Code      string
	HostID    int64
	GuestID   sql.NullInt64
	Status    string
	HostName  string
	GuestName string
}

func fetchCallRoom(d *sql.DB, ctx context.Context, roomID int64) (callRoomRow, error) {
	var r callRoomRow
	err := d.QueryRowContext(ctx, `
		SELECT c.id, c.code, c.host_id, c.guest_id, c.status, h.name, COALESCE(g.name, '')
		FROM call_rooms c
		JOIN users h ON h.id = c.host_id
		LEFT JOIN users g ON g.id = c.guest_id
		WHERE c.id = ?`, roomID,
	).Scan(&r.ID, &r.Code, &r.HostID, &r.GuestID, &r.Status, &r.HostName, &r.GuestName)
	return r, err
}

func callInfoFor(room callRoomRow, userID int64) (callRoomInfo, bool) {
	info := callRoomInfo{ID: room.ID, Code: room.Code, Status: room.Status}
	switch {
	case room.HostID == userID:
		info.Role = "host"
		info.PeerJoined = room.GuestID.Valid
		info.PeerName = room.GuestName
	case room.GuestID.Valid && room.GuestID.Int64 == userID:
		info.Role = "guest"
		info.PeerJoined = true
		info.PeerName = room.HostName
	default:
		return info, false
	}
	return info, true
}

func normalizeCallCode(code string) string {
	code = strings.ToUpper(strings.TrimSpace(code))
	out := make([]byte, 0, len(code))
	for i := 0; i < len(code); i++ {
		c := code[i]
		if (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			out = append(out, c)
		}
	}
	if len(out) > 8 {
		out = out[:8]
	}
	return string(out)
}

func validSignalKind(kind string) bool {
	return kind == "offer" || kind == "answer" || kind == "ice"
}

func CreateCall(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.UserFromContext(r.Context())
	d, err := db.OpenD1()
	if err != nil {
		Error(w, 500, "db open failed")
		return
	}
	defer d.Close()

	for i := 0; i < 5; i++ {
		code := strings.ToUpper(randCode(8))
		res, err := d.ExecContext(r.Context(),
			`INSERT INTO call_rooms (code, host_id) VALUES (?, ?)`, code, claims.UserID)
		if err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "unique") {
				continue
			}
			Error(w, 500, "create call failed")
			return
		}
		id, _ := res.LastInsertId()
		JSON(w, http.StatusCreated, map[string]any{
			"call": callRoomInfo{ID: id, Code: code, Status: "waiting", Role: "host"},
		})
		return
	}
	Error(w, 500, "could not allocate room code")
}

func JoinCall(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.UserFromContext(r.Context())
	var req joinCodeReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Code) == "" {
		Error(w, 400, "code required")
		return
	}
	code := normalizeCallCode(req.Code)

	d, err := db.OpenD1()
	if err != nil {
		Error(w, 500, "db open failed")
		return
	}
	defer d.Close()

	var room callRoomRow
	err = d.QueryRowContext(r.Context(), `
		SELECT c.id, c.code, c.host_id, c.guest_id, c.status, h.name, COALESCE(g.name, '')
		FROM call_rooms c
		JOIN users h ON h.id = c.host_id
		LEFT JOIN users g ON g.id = c.guest_id
		WHERE c.code = ?`, code,
	).Scan(&room.ID, &room.Code, &room.HostID, &room.GuestID, &room.Status, &room.HostName, &room.GuestName)
	if err == sql.ErrNoRows {
		Error(w, 404, "room not found")
		return
	}
	if err != nil {
		Error(w, 500, "could not load room")
		return
	}
	if room.Status == "ended" {
		Error(w, 410, "this call has ended")
		return
	}
	if room.HostID == claims.UserID {
		Error(w, 400, "you are already hosting this room")
		return
	}
	if room.GuestID.Valid && room.GuestID.Int64 != claims.UserID {
		Error(w, 409, "room is full")
		return
	}

	_, _ = d.ExecContext(r.Context(), `DELETE FROM call_signals WHERE room_id = ?`, room.ID)

	res, err := d.ExecContext(r.Context(), `
		UPDATE call_rooms
		SET guest_id = ?, status = 'active', updated_at = ?
		WHERE id = ? AND status = 'waiting' AND (guest_id IS NULL OR guest_id = ?)`,
		claims.UserID, models.NowISO(), room.ID, claims.UserID)
	if err != nil {
		Error(w, 500, "join call failed")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		var guest sql.NullInt64
		var status string
		_ = d.QueryRowContext(r.Context(), `SELECT guest_id, status FROM call_rooms WHERE id = ?`, room.ID).Scan(&guest, &status)
		if !guest.Valid || guest.Int64 != claims.UserID {
			Error(w, 409, "room is full")
			return
		}
	}

	JSON(w, 200, map[string]any{
		"call": callRoomInfo{
			ID: room.ID, Code: room.Code, Status: "active", Role: "guest",
			PeerName: room.HostName, PeerJoined: true,
		},
	})
}

func GetCall(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.UserFromContext(r.Context())
	roomID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		Error(w, 400, "invalid call id")
		return
	}
	d, err := db.OpenD1()
	if err != nil {
		Error(w, 500, "db open failed")
		return
	}
	defer d.Close()

	room, err := fetchCallRoom(d, r.Context(), roomID)
	if err == sql.ErrNoRows {
		Error(w, 404, "call not found")
		return
	}
	if err != nil {
		Error(w, 500, "could not load call")
		return
	}
	info, ok := callInfoFor(room, claims.UserID)
	if !ok {
		Error(w, 403, "forbidden")
		return
	}
	JSON(w, 200, map[string]any{"call": info})
}

func PostCallSignal(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.UserFromContext(r.Context())
	roomID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		Error(w, 400, "invalid call id")
		return
	}
	var req signalReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || !validSignalKind(req.Kind) || req.Data == "" {
		Error(w, 400, "kind (offer|answer|ice) and data required")
		return
	}
	if len(req.Data) > 256*1024 {
		Error(w, 413, "signal too large")
		return
	}

	d, err := db.OpenD1()
	if err != nil {
		Error(w, 500, "db open failed")
		return
	}
	defer d.Close()

	room, err := fetchCallRoom(d, r.Context(), roomID)
	if err == sql.ErrNoRows {
		Error(w, 404, "call not found")
		return
	}
	if err != nil {
		Error(w, 500, "could not load call")
		return
	}
	if _, ok := callInfoFor(room, claims.UserID); !ok {
		Error(w, 403, "forbidden")
		return
	}
	if room.Status == "ended" {
		Error(w, 410, "this call has ended")
		return
	}

	res, err := d.ExecContext(r.Context(),
		`INSERT INTO call_signals (room_id, sender_id, kind, payload, created_at) VALUES (?, ?, ?, ?, ?)`,
		roomID, claims.UserID, req.Kind, req.Data, models.NowISO())
	if err != nil {
		Error(w, 500, "could not store signal")
		return
	}
	id, _ := res.LastInsertId()
	JSON(w, http.StatusCreated, map[string]any{"ok": true, "id": id})
}

func ListCallSignals(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.UserFromContext(r.Context())
	roomID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		Error(w, 400, "invalid call id")
		return
	}
	after, _ := strconv.ParseInt(r.URL.Query().Get("after"), 10, 64)

	d, err := db.OpenD1()
	if err != nil {
		Error(w, 500, "db open failed")
		return
	}
	defer d.Close()

	room, err := fetchCallRoom(d, r.Context(), roomID)
	if err == sql.ErrNoRows {
		Error(w, 404, "call not found")
		return
	}
	if err != nil {
		Error(w, 500, "could not load call")
		return
	}
	if _, ok := callInfoFor(room, claims.UserID); !ok {
		Error(w, 403, "forbidden")
		return
	}

	rows, err := d.QueryContext(r.Context(), `
		SELECT id, sender_id, kind, payload, created_at
		FROM call_signals
		WHERE room_id = ? AND id > ? AND sender_id <> ?
		ORDER BY id ASC LIMIT 100`, roomID, after, claims.UserID)
	if err != nil {
		Error(w, 500, "could not load signals")
		return
	}
	defer rows.Close()

	out := []callSignal{}
	for rows.Next() {
		var s callSignal
		if err := rows.Scan(&s.ID, &s.SenderID, &s.Kind, &s.Payload, &s.CreatedAt); err != nil {
			Error(w, 500, "could not read signal")
			return
		}
		out = append(out, s)
	}
	JSON(w, 200, map[string]any{"signals": out})
}

func LeaveCall(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.UserFromContext(r.Context())
	roomID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		Error(w, 400, "invalid call id")
		return
	}
	d, err := db.OpenD1()
	if err != nil {
		Error(w, 500, "db open failed")
		return
	}
	defer d.Close()

	room, err := fetchCallRoom(d, r.Context(), roomID)
	if err == sql.ErrNoRows {
		Error(w, 404, "call not found")
		return
	}
	if err != nil {
		Error(w, 500, "could not load call")
		return
	}
	if _, ok := callInfoFor(room, claims.UserID); !ok {
		Error(w, 403, "forbidden")
		return
	}

	if room.HostID == claims.UserID {
		if _, err := d.ExecContext(r.Context(),
			`UPDATE call_rooms SET status = 'ended', updated_at = ? WHERE id = ?`,
			models.NowISO(), roomID); err != nil {
			Error(w, 500, "could not leave call")
			return
		}
	} else {
		if _, err := d.ExecContext(r.Context(),
			`UPDATE call_rooms SET guest_id = NULL, status = 'waiting', updated_at = ? WHERE id = ? AND guest_id = ?`,
			models.NowISO(), roomID, claims.UserID); err != nil {
			Error(w, 500, "could not leave call")
			return
		}
	}
	_, _ = d.ExecContext(r.Context(), `DELETE FROM call_signals WHERE room_id = ?`, roomID)
	JSON(w, 200, map[string]any{"ok": true})
}

func EndCall(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.UserFromContext(r.Context())
	roomID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		Error(w, 400, "invalid call id")
		return
	}
	d, err := db.OpenD1()
	if err != nil {
		Error(w, 500, "db open failed")
		return
	}
	defer d.Close()

	room, err := fetchCallRoom(d, r.Context(), roomID)
	if err == sql.ErrNoRows {
		Error(w, 404, "call not found")
		return
	}
	if err != nil {
		Error(w, 500, "could not load call")
		return
	}
	if _, ok := callInfoFor(room, claims.UserID); !ok {
		Error(w, 403, "forbidden")
		return
	}
	if _, err := d.ExecContext(r.Context(),
		`UPDATE call_rooms SET status = 'ended', updated_at = ? WHERE id = ?`,
		models.NowISO(), roomID); err != nil {
		Error(w, 500, "could not end call")
		return
	}
	_, _ = d.ExecContext(r.Context(), `DELETE FROM call_signals WHERE room_id = ?`, roomID)
	JSON(w, 200, map[string]any{"ok": true})
}

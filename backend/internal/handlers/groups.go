package handlers

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/remainwith/backend/internal/db"
	"github.com/remainwith/backend/internal/middleware"
	"github.com/remainwith/backend/internal/models"
)

type createGroupReq struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	IsPublic    bool   `json:"is_public"`
}
type joinCodeReq struct {
	Code string `json:"code"`
}
type messageReq struct {
	Body string `json:"body"`
	Kind string `json:"kind"`
}

func randCode(n int) string {
	b := make([]byte, (n+1)/2)
	if _, err := rand.Read(b); err != nil {
		return strings.Repeat("0", n)
	}
	return hex.EncodeToString(b)[:n]
}

func CreateGroup(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.UserFromContext(r.Context())
	var req createGroupReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		Error(w, 400, "name required")
		return
	}
	d, err := db.OpenD1()
	if err != nil {
		Error(w, 500, "db open failed")
		return
	}
	defer d.Close()
	code := strings.ToUpper(randCode(8))
	res, err := d.ExecContext(r.Context(),
		`INSERT INTO groups (name, description, is_public, join_code, owner_id) VALUES (?, ?, ?, ?, ?)`,
		req.Name, req.Description, boolToInt(req.IsPublic), code, claims.UserID,
	)
	if err != nil {
		Error(w, 500, "create group failed")
		return
	}
	id, _ := res.LastInsertId()
	_, _ = d.ExecContext(r.Context(), `INSERT OR IGNORE INTO group_members (group_id, user_id, role) VALUES (?, ?, 'owner')`, id, claims.UserID)
	JSON(w, 201, map[string]any{"group": models.Group{ID: id, Name: req.Name, Description: req.Description, IsPublic: req.IsPublic, JoinCode: code, OwnerID: claims.UserID}})
}

func MyGroups(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.UserFromContext(r.Context())
	d, err := db.OpenD1()
	if err != nil {
		Error(w, 500, "db open failed")
		return
	}
	defer d.Close()
	rows, err := d.QueryContext(r.Context(), `
		SELECT g.id,g.name,COALESCE(g.description,''),g.is_public,COALESCE(g.join_code,''),g.owner_id,g.created_at
		FROM groups g JOIN group_members m ON m.group_id=g.id WHERE m.user_id=? ORDER BY g.created_at DESC`, claims.UserID)
	if err != nil {
		Error(w, 500, "query failed")
		return
	}
	defer rows.Close()
	out := []models.Group{}
	for rows.Next() {
		var g models.Group
		var pub int
		if err := rows.Scan(&g.ID, &g.Name, &g.Description, &pub, &g.JoinCode, &g.OwnerID, &g.CreatedAt); err != nil {
			Error(w, 500, "scan failed")
			return
		}
		g.IsPublic = pub == 1
		out = append(out, g)
	}
	JSON(w, 200, map[string]any{"groups": out})
}

func JoinByCode(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.UserFromContext(r.Context())
	var req joinCodeReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, 400, "code required")
		return
	}
	code := strings.ToUpper(strings.TrimSpace(req.Code))
	if code == "" {
		Error(w, 400, "code required")
		return
	}
	d, err := db.OpenD1()
	if err != nil {
		Error(w, 500, "db open failed")
		return
	}
	defer d.Close()
	var gid int64
	err = d.QueryRowContext(r.Context(), `SELECT id FROM groups WHERE join_code = ? COLLATE NOCASE`, code).Scan(&gid)
	if err != nil {
		Error(w, 404, "group not found")
		return
	}
	_, err = d.ExecContext(r.Context(), `INSERT OR IGNORE INTO group_members (group_id, user_id, role) VALUES (?, ?, 'member')`, gid, claims.UserID)
	if err != nil {
		Error(w, 500, "join failed")
		return
	}
	JSON(w, 200, map[string]any{"ok": true, "group_id": gid})
}

func ListMessages(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.UserFromContext(r.Context())
	gid, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		Error(w, 400, "invalid group id")
		return
	}
	d, err := db.OpenD1()
	if err != nil {
		Error(w, 500, "db open failed")
		return
	}
	defer d.Close()
	if !isMember(d, r.Context(), gid, claims.UserID) {
		Error(w, 403, "forbidden")
		return
	}
	after, _ := strconv.ParseInt(r.URL.Query().Get("after"), 10, 64)
	rows, err := d.QueryContext(r.Context(), `SELECT id, group_id, sender_id, receiver_id, body, kind, created_at FROM messages WHERE group_id=? AND id>? ORDER BY id ASC LIMIT 100`, gid, after)
	if err != nil {
		Error(w, 500, "query failed")
		return
	}
	defer rows.Close()
	out := []models.Message{}
	for rows.Next() {
		var m models.Message
		if err := rows.Scan(&m.ID, &m.GroupID, &m.SenderID, &m.ReceiverID, &m.Body, &m.Kind, &m.CreatedAt); err != nil {
			Error(w, 500, "scan failed")
			return
		}
		out = append(out, m)
	}
	JSON(w, 200, map[string]any{"messages": out})
}

func CreateMessage(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.UserFromContext(r.Context())
	gid, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		Error(w, 400, "invalid group id")
		return
	}
	var req messageReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, 400, "invalid json")
		return
	}
	req.Body = strings.TrimSpace(req.Body)
	if req.Body == "" {
		Error(w, 400, "body required")
		return
	}
	if len([]rune(req.Body)) > 2000 {
		Error(w, 413, "message too long")
		return
	}
	if req.Kind == "" {
		req.Kind = "text"
	}
	if req.Kind != "text" {
		Error(w, 400, "unsupported message kind")
		return
	}
	d, err := db.OpenD1()
	if err != nil {
		Error(w, 500, "db open failed")
		return
	}
	defer d.Close()
	if !isMember(d, r.Context(), gid, claims.UserID) {
		Error(w, 403, "forbidden")
		return
	}
	now := models.NowISO()
	res, err := d.ExecContext(r.Context(), `INSERT INTO messages (group_id, sender_id, body, kind, created_at) VALUES (?, ?, ?, ?, ?)`, gid, claims.UserID, req.Body, req.Kind, now)
	if err != nil {
		Error(w, 500, "insert failed")
		return
	}
	id, _ := res.LastInsertId()
	JSON(w, 201, map[string]any{"message": models.Message{ID: id, GroupID: &gid, SenderID: claims.UserID, Body: req.Body, Kind: req.Kind, CreatedAt: now}})
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
func isMember(d *sql.DB, ctx context.Context, gid, uid int64) bool {
	var one int
	err := d.QueryRowContext(ctx, `SELECT 1 FROM group_members WHERE group_id=? AND user_id=?`, gid, uid).Scan(&one)
	return err == nil
}

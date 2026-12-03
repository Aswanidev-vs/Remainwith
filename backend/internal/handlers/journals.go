package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/remainwith/backend/internal/db"
	"github.com/remainwith/backend/internal/middleware"
	"github.com/remainwith/backend/internal/models"
)

type journalReq struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func ListJournals(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.UserFromContext(r.Context())
	d, err := db.OpenD1()
	if err != nil { Error(w, 500, "db open failed"); return }
	defer d.Close()
	rows, err := d.QueryContext(r.Context(),
		`SELECT id, user_id, title, body, created_at, updated_at FROM journals WHERE user_id = ? ORDER BY created_at DESC LIMIT 100`,
		claims.UserID,
	)
	if err != nil { Error(w, 500, "query failed"); return }
	defer rows.Close()
	var out []models.Journal
	for rows.Next() {
		var j models.Journal
		if err := rows.Scan(&j.ID, &j.UserID, &j.Title, &j.Body, &j.CreatedAt, &j.UpdatedAt); err != nil {
			Error(w, 500, "scan failed"); return
		}
		out = append(out, j)
	}
	if out == nil { out = []models.Journal{} }
	JSON(w, 200, map[string]any{"journals": out})
}

func CreateJournal(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.UserFromContext(r.Context())
	var req journalReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Title == "" || req.Body == "" {
		Error(w, 400, "title and body required"); return
	}
	d, err := db.OpenD1()
	if err != nil { Error(w, 500, "db open failed"); return }
	defer d.Close()
	now := models.NowISO()
	res, err := d.ExecContext(r.Context(),
		`INSERT INTO journals (user_id, title, body, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		claims.UserID, req.Title, req.Body, now, now,
	)
	if err != nil { Error(w, 500, "insert failed"); return }
	id, _ := res.LastInsertId()
	JSON(w, 201, map[string]any{"journal": models.Journal{ID: id, UserID: claims.UserID, Title: req.Title, Body: req.Body, CreatedAt: now, UpdatedAt: now}})
}

func UpdateJournal(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.UserFromContext(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil { Error(w, 400, "invalid id"); return }
	var req journalReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Title == "" || req.Body == "" {
		Error(w, 400, "title and body required"); return
	}
	d, err := db.OpenD1()
	if err != nil { Error(w, 500, "db open failed"); return }
	defer d.Close()
	now := models.NowISO()
	_, err = d.ExecContext(r.Context(),
		`UPDATE journals SET title=?, body=?, updated_at=? WHERE id=? AND user_id=?`,
		req.Title, req.Body, now, id, claims.UserID,
	)
	if err != nil { Error(w, 500, "update failed"); return }
	JSON(w, 200, map[string]any{"ok": true})
}

func DeleteJournal(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.UserFromContext(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil { Error(w, 400, "invalid id"); return }
	d, err := db.OpenD1()
	if err != nil { Error(w, 500, "db open failed"); return }
	defer d.Close()
	_, err = d.ExecContext(r.Context(), `DELETE FROM journals WHERE id=? AND user_id=?`, id, claims.UserID)
	if err != nil { Error(w, 500, "delete failed"); return }
	JSON(w, 200, map[string]any{"ok": true})
}

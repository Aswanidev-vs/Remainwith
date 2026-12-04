package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/syumai/workers-go"
	"github.com/syumai/workers-go/cloudflare"
	_ "github.com/syumai/workers-go/cloudflare/d1" // register d1 driver
	"github.com/syumai/workers-go/exp/cloudflare/websocket"
)

type apiError struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"service": "remainwith-worker-poc",
		"time":    time.Now().UTC().Format(time.RFC3339),
	})
}

func envHandler(w http.ResponseWriter, r *http.Request) {
	// Non-secret env/binding presence checks only.
	writeJSON(w, http.StatusOK, map[string]any{
		"hasDBBinding":      true, // verified by D1 endpoint
		"hasR2Binding":      false,
		"fileStorage":       "d1",
		"appEnv":            cloudflare.Getenv("APP_ENV"),
		"compatibilityNote": "Binding presence is best verified by real endpoint calls (D1/DO). R2 replaced by D1-backed file storage on free tier.",
	})
}

func requirePocAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expected := cloudflare.Getenv("POC_TOKEN")
		if expected == "" {
			writeJSON(w, http.StatusServiceUnavailable, apiError{Error: "POC_TOKEN not configured"})
			return
		}
		if strings.TrimSpace(r.Header.Get("Authorization")) != "Bearer "+expected {
			writeJSON(w, http.StatusUnauthorized, apiError{Error: "unauthorized"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func d1Handler(w http.ResponseWriter, r *http.Request) {
	db, err := sql.Open("d1", "DB")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Error: fmt.Sprintf("d1 open: %v", err)})
		return
	}
	defer db.Close()

	// Ensure table exists for PoC.
	_, err = db.ExecContext(r.Context(), `CREATE TABLE IF NOT EXISTS poc_notes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		body TEXT NOT NULL,
		created_at TEXT NOT NULL
	)`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Error: fmt.Sprintf("d1 create table: %v", err)})
		return
	}

	if r.Method == http.MethodPost {
		var input struct {
			Body string `json:"body"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil || strings.TrimSpace(input.Body) == "" {
			writeJSON(w, http.StatusBadRequest, apiError{Error: "invalid JSON body; expected {\"body\":\"...\"}"})
			return
		}
		now := time.Now().UTC().Format(time.RFC3339)
		res, err := db.ExecContext(r.Context(), `INSERT INTO poc_notes (body, created_at) VALUES (?, ?)`, input.Body, now)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, apiError{Error: fmt.Sprintf("d1 insert: %v", err)})
			return
		}
		id, _ := res.LastInsertId()
		writeJSON(w, http.StatusCreated, map[string]any{"id": id, "body": input.Body, "created_at": now})
		return
	}

	rows, err := db.QueryContext(r.Context(), `SELECT id, body, created_at FROM poc_notes ORDER BY id DESC LIMIT 20`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Error: fmt.Sprintf("d1 query: %v", err)})
		return
	}
	defer rows.Close()

	type note struct {
		ID        int64  `json:"id"`
		Body      string `json:"body"`
		CreatedAt string `json:"created_at"`
	}
	var notes []note
	for rows.Next() {
		var n note
		if err := rows.Scan(&n.ID, &n.Body, &n.CreatedAt); err != nil {
			writeJSON(w, http.StatusInternalServerError, apiError{Error: fmt.Sprintf("d1 scan: %v", err)})
			return
		}
		notes = append(notes, n)
	}
	if err := rows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Error: fmt.Sprintf("d1 rows: %v", err)})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"notes": notes})
}

func filesHandler(w http.ResponseWriter, r *http.Request) {
	db, err := sql.Open("d1", "DB")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Error: fmt.Sprintf("d1 open: %v", err)})
		return
	}
	defer db.Close()

	key := strings.TrimPrefix(r.URL.Path, "/api/poc/files/")
	if key == "" {
		key = "poc/hello.txt"
	}

	switch r.Method {
	case http.MethodPut, http.MethodPost:
		body, err := io.ReadAll(io.LimitReader(r.Body, 2<<20+1))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, apiError{Error: fmt.Sprintf("read body: %v", err)})
			return
		}
		if len(body) == 0 {
			body = []byte("hello from remainwith d1 file poc")
		}
		if len(body) > 2<<20 {
			writeJSON(w, http.StatusRequestEntityTooLarge, apiError{Error: "file too large (max 2MiB)"})
			return
		}
		ct := r.Header.Get("Content-Type")
		if ct == "" {
			ct = "application/octet-stream"
		}
		now := time.Now().UTC().Format(time.RFC3339Nano)
		_, err = db.ExecContext(r.Context(), `
			INSERT INTO files (key, content_type, size_bytes, body, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT(key) DO UPDATE SET content_type=excluded.content_type, size_bytes=excluded.size_bytes, body=excluded.body, updated_at=excluded.updated_at`,
			key, ct, len(body), body, now, now,
		)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, apiError{Error: fmt.Sprintf("d1 put: %v", err)})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "key": key, "bytes": len(body), "storage": "d1"})
	case http.MethodGet:
		var ct string
		var data []byte
		err := db.QueryRowContext(r.Context(), `SELECT content_type, body FROM files WHERE key = ?`, key).Scan(&ct, &data)
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusNotFound, apiError{Error: "object not found"})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, apiError{Error: fmt.Sprintf("d1 get: %v", err)})
			return
		}
		if ct == "" {
			ct = "application/octet-stream"
		}
		w.Header().Set("Content-Type", ct)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	case http.MethodDelete:
		_, err := db.ExecContext(r.Context(), `DELETE FROM files WHERE key = ?`, key)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, apiError{Error: fmt.Sprintf("d1 delete: %v", err)})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "deleted": key, "storage": "d1"})
	default:
		writeJSON(w, http.StatusMethodNotAllowed, apiError{Error: "method not allowed"})
	}
}

func doHandler(w http.ResponseWriter, r *http.Request) {
	ns, err := cloudflare.NewDurableObjectNamespace("COUNTER")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Error: fmt.Sprintf("do namespace: %v", err)})
		return
	}
	id := ns.IdFromName("poc-counter")
	obj, err := ns.Get(id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Error: fmt.Sprintf("do get: %v", err)})
		return
	}

	// Forward to DO. Use a simple internal path.
	action := r.URL.Query().Get("action")
	path := "/"
	switch action {
	case "increment", "decrement":
		path = "/" + action
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, "https://do"+path, nil)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Error: fmt.Sprintf("do req: %v", err)})
		return
	}
	res, err := obj.Fetch(req)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Error: fmt.Sprintf("do fetch: %v", err)})
		return
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Error: fmt.Sprintf("do read: %v", err)})
		return
	}
	writeJSON(w, res.StatusCode, map[string]any{"action": action, "count": strings.TrimSpace(string(body))})
}

func roomStateHandler(w http.ResponseWriter, r *http.Request) {
	ns, err := cloudflare.NewDurableObjectNamespace("ROOM_DO")
	if err != nil {
		writeJSON(w, 500, apiError{Error: err.Error()})
		return
	}
	roomID := r.URL.Query().Get("roomId")
	if roomID == "" {
		roomID = "default"
	}
	obj, err := ns.Get(ns.IdFromName(roomID))
	if err != nil {
		writeJSON(w, 500, apiError{Error: err.Error()})
		return
	}
	req, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, "https://do/state?roomId="+roomID, nil)
	res, err := obj.Fetch(req)
	if err != nil {
		writeJSON(w, 500, apiError{Error: err.Error()})
		return
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(res.StatusCode)
	_, _ = w.Write(b)
}

func wsEchoHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Upgrade(w, r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// Upgrade only sets up 101 response; handler must return immediately.
	go func(c *websocket.Conn) {
		defer c.Close(0, "")
		ctx := context.Background()
		for {
			msgType, data, err := c.ReadMessage(ctx)
			if err != nil {
				log.Println("ws echo read:", err)
				return
			}
			// Simple echo with server timestamp envelope for PoC.
			payload := map[string]any{
				"type":     "echo",
				"received": string(data),
				"serverAt": time.Now().UTC().Format(time.RFC3339Nano),
			}
			out, _ := json.Marshal(payload)
			if err := c.WriteMessage(msgType, out); err != nil {
				log.Println("ws echo write:", err)
				return
			}
		}
	}(conn)
}

func main() {
	r := chi.NewRouter()
	r.Get("/api/health", healthHandler)
	r.Route("/api/poc", func(r chi.Router) {
		r.Use(requirePocAuth)
		r.Get("/env", envHandler)
		r.Get("/d1", d1Handler)
		r.Post("/d1", d1Handler)
		r.HandleFunc("/files/*", filesHandler)
		r.Get("/do", doHandler)
		r.Get("/ws", wsEchoHandler)
		r.Get("/room/state", roomStateHandler)
	})

	// Simple index
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"name": "Remainwith Workers Go PoC",
			"endpoints": []string{
				"GET /api/health",
				"GET /api/poc/env",
				"GET/POST /api/poc/d1",
				"GET/PUT/POST/DELETE /api/poc/files/{key} (D1-backed storage)",
				"GET /api/poc/do?action=increment|decrement|",
				"GET /api/poc/ws (websocket echo)",
			},
		})
	})

	workers.Serve(r)
}

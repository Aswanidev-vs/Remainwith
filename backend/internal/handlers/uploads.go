package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/remainwith/backend/internal/db"
	"github.com/remainwith/backend/internal/middleware"
	"github.com/remainwith/backend/internal/validate"
)

const maxUploadBytes = 2 << 20 // 2 MiB; D1 row/DB limits apply on free tier

type fileMeta struct {
	Key         string `json:"key"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
	URL         string `json:"url,omitempty"`
	CreatedAt   string `json:"createdAt,omitempty"`
	UpdatedAt   string `json:"updatedAt,omitempty"`
}

func randomKey(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func sanitizeContentType(ct string) string {
	ct = strings.TrimSpace(strings.Split(ct, ";")[0])
	if ct == "" {
		return "application/octet-stream"
	}
	return ct
}

func UploadFile(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.UserFromContext(r.Context())

	if err := r.ParseMultipartForm(maxUploadBytes + 512<<10); err != nil {
		Error(w, 400, "invalid multipart form")
		return
	}
	f, fh, err := r.FormFile("file")
	if err != nil {
		Error(w, 400, "file field required")
		return
	}
	defer f.Close()

	body, err := io.ReadAll(io.LimitReader(f, maxUploadBytes+1))
	if err != nil {
		Error(w, 400, "read failed")
		return
	}
	if len(body) == 0 {
		Error(w, 400, "empty file")
		return
	}
	if int64(len(body)) > maxUploadBytes {
		Error(w, 413, fmt.Sprintf("file too large (max %d bytes)", maxUploadBytes))
		return
	}

	ct := sanitizeContentType(fh.Header.Get("Content-Type"))
	if ct == "application/octet-stream" {
		// best-effort sniff from extension
		switch strings.ToLower(path.Ext(fh.Filename)) {
		case ".txt":
			ct = "text/plain; charset=utf-8"
		case ".json":
			ct = "application/json"
		case ".png":
			ct = "image/png"
		case ".jpg", ".jpeg":
			ct = "image/jpeg"
		case ".webp":
			ct = "image/webp"
		case ".pdf":
			ct = "application/pdf"
		}
	}
	if !validate.IsSafeContentType(ct) {
		Error(w, 400, "unsupported file type")
		return
	}

	randPart, err := randomKey(16)
	if err != nil {
		Error(w, 500, "key generation failed")
		return
	}
	safeName := strings.ReplaceAll(path.Base(fh.Filename), " ", "-")
	if safeName == "." || safeName == "/" || safeName == "" {
		safeName = "upload"
	}
	key := fmt.Sprintf("u/%d/%s-%s", claims.UserID, randPart, safeName)
	now := time.Now().UTC().Format(time.RFC3339Nano)

	d, err := db.OpenD1()
	if err != nil {
		Error(w, 500, "db open failed")
		return
	}
	defer d.Close()

	_, err = d.ExecContext(r.Context(), `
		INSERT INTO files (key, content_type, size_bytes, body, owner_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		key, ct, len(body), body, claims.UserID, now, now,
	)
	if err != nil {
		Error(w, 500, "store failed")
		return
	}

	JSON(w, 201, fileMeta{
		Key:         key,
		ContentType: ct,
		Size:        int64(len(body)),
		URL:         "/api/files/" + key,
		CreatedAt:   now,
		UpdatedAt:   now,
	})
}

func GetUploadMetadata(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.UserFromContext(r.Context())
	key := chi.URLParam(r, "*")
	key = strings.TrimPrefix(key, "/")
	if key == "" {
		Error(w, 400, "key required")
		return
	}

	d, err := db.OpenD1()
	if err != nil {
		Error(w, 500, "db open failed")
		return
	}
	defer d.Close()

	var m fileMeta
	var ownerID sql.NullInt64
	err = d.QueryRowContext(r.Context(), `
		SELECT key, content_type, size_bytes, owner_id, created_at, updated_at
		FROM files WHERE key = ?`, key,
	).Scan(&m.Key, &m.ContentType, &m.Size, &ownerID, &m.CreatedAt, &m.UpdatedAt)
	if err == sql.ErrNoRows {
		Error(w, 404, "not found")
		return
	}
	if err != nil {
		Error(w, 500, "query failed")
		return
	}
	// Only owner can read metadata for now (private by default).
	if !ownerID.Valid || ownerID.Int64 != claims.UserID {
		Error(w, 404, "not found")
		return
	}
	m.URL = "/api/files/" + m.Key
	JSON(w, 200, m)
}

func ServeFile(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.UserFromContext(r.Context())
	key := chi.URLParam(r, "*")
	key = strings.TrimPrefix(key, "/")
	if key == "" {
		Error(w, 400, "key required")
		return
	}

	d, err := db.OpenD1()
	if err != nil {
		Error(w, 500, "db open failed")
		return
	}
	defer d.Close()

	var ct string
	var body []byte
	var ownerID sql.NullInt64
	err = d.QueryRowContext(r.Context(), `
		SELECT content_type, body, owner_id FROM files WHERE key = ?`, key,
	).Scan(&ct, &body, &ownerID)
	if err == sql.ErrNoRows {
		Error(w, 404, "not found")
		return
	}
	if err != nil {
		Error(w, 500, "query failed")
		return
	}
	if !ownerID.Valid || ownerID.Int64 != claims.UserID {
		Error(w, 404, "not found")
		return
	}

	w.Header().Set("Content-Type", sanitizeContentType(ct))
	w.Header().Set("Content-Disposition", "attachment; filename=\""+validate.AttachmentName(key)+"\"")
	w.Header().Set("Cache-Control", "private, max-age=0")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

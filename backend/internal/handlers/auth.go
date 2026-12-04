package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/remainwith/backend/internal/auth"
	"github.com/remainwith/backend/internal/db"
	"github.com/remainwith/backend/internal/middleware"
	"github.com/remainwith/backend/internal/models"
)

type signupReq struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}
type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func Signup(w http.ResponseWriter, r *http.Request) {
	var req signupReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if req.Name == "" || req.Email == "" || len(req.Password) < 8 {
		Error(w, http.StatusBadRequest, "name, email, and password (>=8 chars) required")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		Error(w, http.StatusInternalServerError, "failed to hash password")
		return
	}
	d, err := db.OpenD1()
	if err != nil {
		Error(w, http.StatusInternalServerError, "db open failed")
		return
	}
	defer d.Close()
	res, err := d.ExecContext(r.Context(),
		`INSERT INTO users (name, email, password_hash) VALUES (?, ?, ?)`,
		req.Name, req.Email, hash,
	)
	if err != nil {
		msg := err.Error()
		if strings.Contains(strings.ToLower(msg), "unique") {
			Error(w, http.StatusConflict, "email already registered")
			return
		}
		Error(w, http.StatusInternalServerError, "could not create user")
		return
	}
	id, _ := res.LastInsertId()
	token, err := auth.IssueToken(id, req.Email, req.Name)
	if err != nil {
		Error(w, http.StatusInternalServerError, "token issue failed")
		return
	}
	setAuthCookie(w, token, secureRequest(r))
	JSON(w, http.StatusCreated, map[string]any{
		"user": models.User{ID: id, Name: req.Name, Email: req.Email},
	})
}

func Login(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	d, err := db.OpenD1()
	if err != nil {
		Error(w, http.StatusInternalServerError, "db open failed")
		return
	}
	defer d.Close()
	var u models.User
	err = d.QueryRowContext(r.Context(),
		`SELECT id, name, email, password_hash, email_notifications, privacy_visibility, created_at, updated_at FROM users WHERE email = ?`,
		req.Email,
	).Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.EmailNotifications, &u.PrivacyVisibility, &u.CreatedAt, &u.UpdatedAt)
	if err != nil || !auth.CheckPassword(u.PasswordHash, req.Password) {
		Error(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	token, err := auth.IssueToken(u.ID, u.Email, u.Name)
	if err != nil {
		Error(w, http.StatusInternalServerError, "token issue failed")
		return
	}
	setAuthCookie(w, token, secureRequest(r))
	JSON(w, http.StatusOK, map[string]any{"user": u})
}

func Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.UserFromContext(r.Context())
	if !ok {
		Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	d, err := db.OpenD1()
	if err != nil {
		Error(w, http.StatusInternalServerError, "db open failed")
		return
	}
	defer d.Close()
	var u models.User
	err = d.QueryRowContext(r.Context(),
		`SELECT id, name, email, email_notifications, privacy_visibility, created_at, updated_at FROM users WHERE id = ?`,
		claims.UserID,
	).Scan(&u.ID, &u.Name, &u.Email, &u.EmailNotifications, &u.PrivacyVisibility, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		Error(w, http.StatusNotFound, "user not found")
		return
	}
	JSON(w, http.StatusOK, map[string]any{"user": u})
}

func secureRequest(r *http.Request) bool {
	return r.URL.Scheme == "https" || r.Header.Get("X-Forwarded-Proto") == "https"
}

func Logout(w http.ResponseWriter, r *http.Request) {
	token := middleware.TokenFromRequest(r)
	if token != "" {
		if claims, err := auth.ParseToken(token); err == nil && claims.JTI != "" {
			if d, err := db.OpenD1(); err == nil {
				now := time.Now().UTC().Format(time.RFC3339Nano)
				_, _ = d.ExecContext(r.Context(),
					`INSERT OR IGNORE INTO token_revocations (jti, user_id, expires_at) VALUES (?, ?, ?)`,
					claims.JTI, claims.UserID, claims.ExpiresAt.Time.UTC().Format(time.RFC3339Nano))
				_, _ = d.ExecContext(r.Context(), `DELETE FROM token_revocations WHERE expires_at <= ?`, now)
				_ = d.Close()
			}
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "auth_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   secureRequest(r),
	})
	JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func setAuthCookie(w http.ResponseWriter, token string, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     "auth_token",
		Value:    token,
		Path:     "/",
		MaxAge:   24 * 60 * 60,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   secure,
	})
}

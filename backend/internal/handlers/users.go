package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/remainwith/backend/internal/db"
	"github.com/remainwith/backend/internal/middleware"
	"github.com/remainwith/backend/internal/models"
)

type updateProfileReq struct {
	Name               *string `json:"name"`
	EmailNotifications *bool   `json:"email_notifications"`
	PrivacyVisibility  *string `json:"privacy_visibility"`
}

func scanUser(row interface{ Scan(...any) error }) (models.User, error) {
	var u models.User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.EmailNotifications, &u.PrivacyVisibility, &u.CreatedAt, &u.UpdatedAt)
	return u, err
}

const userSelect = `SELECT id, name, email, email_notifications, privacy_visibility, created_at, updated_at FROM users WHERE id = ?`

func GetProfile(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.UserFromContext(r.Context())
	d, err := db.OpenD1()
	if err != nil {
		Error(w, 500, "db open failed")
		return
	}
	defer d.Close()
	u, err := scanUser(d.QueryRowContext(r.Context(), userSelect, claims.UserID))
	if err == sql.ErrNoRows {
		Error(w, 404, "user not found")
		return
	}
	if err != nil {
		Error(w, 500, "query failed")
		return
	}
	JSON(w, 200, map[string]any{"user": u})
}

func UpdateProfile(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.UserFromContext(r.Context())
	var req updateProfileReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, 400, "invalid json")
		return
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" || len([]rune(name)) > 80 {
			Error(w, 400, "name must be between 1 and 80 characters")
			return
		}
		req.Name = &name
	}
	if req.PrivacyVisibility != nil {
		v := strings.ToLower(strings.TrimSpace(*req.PrivacyVisibility))
		if v != "public" && v != "private" && v != "contacts" {
			Error(w, 400, "privacy_visibility must be public, private, or contacts")
			return
		}
		req.PrivacyVisibility = &v
	}

	d, err := db.OpenD1()
	if err != nil {
		Error(w, 500, "db open failed")
		return
	}
	defer d.Close()

	sets := []string{}
	args := []any{}
	if req.Name != nil {
		sets = append(sets, "name = ?")
		args = append(args, *req.Name)
	}
	if req.EmailNotifications != nil {
		sets = append(sets, "email_notifications = ?")
		if *req.EmailNotifications {
			args = append(args, 1)
		} else {
			args = append(args, 0)
		}
	}
	if req.PrivacyVisibility != nil {
		sets = append(sets, "privacy_visibility = ?")
		args = append(args, *req.PrivacyVisibility)
	}
	if len(sets) > 0 {
		sets = append(sets, "updated_at = ?")
		args = append(args, models.NowISO(), claims.UserID)
		_, err = d.ExecContext(r.Context(), "UPDATE users SET "+strings.Join(sets, ", ")+" WHERE id = ?", args...)
		if err != nil {
			Error(w, 500, "update failed")
			return
		}
	}

	u, err := scanUser(d.QueryRowContext(r.Context(), userSelect, claims.UserID))
	if err != nil {
		Error(w, 500, "query failed")
		return
	}
	JSON(w, 200, map[string]any{"user": u})
}

func DeleteAccount(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.UserFromContext(r.Context())
	d, err := db.OpenD1()
	if err != nil {
		Error(w, 500, "db open failed")
		return
	}
	defer d.Close()

	var email string
	if err := d.QueryRowContext(r.Context(), `SELECT email FROM users WHERE id = ?`, claims.UserID).Scan(&email); err != nil {
		Error(w, 404, "user not found")
		return
	}

	statements := []struct {
		query string
		args  []any
	}{
		{`DELETE FROM call_signals WHERE sender_id = ?`, []any{claims.UserID}},
		{`DELETE FROM call_rooms WHERE host_id = ? OR guest_id = ?`, []any{claims.UserID, claims.UserID}},
		{`DELETE FROM messages WHERE sender_id = ? OR receiver_id = ?`, []any{claims.UserID, claims.UserID}},
		{`DELETE FROM group_members WHERE user_id = ?`, []any{claims.UserID}},
		{`DELETE FROM groups WHERE owner_id = ?`, []any{claims.UserID}},
		{`DELETE FROM journals WHERE user_id = ?`, []any{claims.UserID}},
		{`DELETE FROM files WHERE owner_id = ?`, []any{claims.UserID}},
		{`DELETE FROM token_revocations WHERE user_id = ?`, []any{claims.UserID}},
		{`DELETE FROM waitlist WHERE email = ?`, []any{email}},
		{`DELETE FROM password_reset_tokens WHERE user_id = ?`, []any{claims.UserID}},
		{`DELETE FROM user_interests WHERE user_id = ?`, []any{claims.UserID}},
		{`DELETE FROM users WHERE id = ?`, []any{claims.UserID}},
	}
	for _, s := range statements {
		if _, err := d.ExecContext(r.Context(), s.query, s.args...); err != nil {
			Error(w, 500, "could not delete account")
			return
		}
	}

	secure := secureRequest(r)
	http.SetCookie(w, &http.Cookie{
		Name: "auth_token", Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: secure,
	})
	JSON(w, 200, map[string]any{"ok": true})
}

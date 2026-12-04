package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/remainwith/backend/internal/auth"
	"github.com/remainwith/backend/internal/db"
)

type ctxKey string

const userClaimsKey ctxKey = "user_claims"

func WithUser(ctx context.Context, claims *auth.Claims) context.Context {
	return context.WithValue(ctx, userClaimsKey, claims)
}

func UserFromContext(ctx context.Context) (*auth.Claims, bool) {
	c, ok := ctx.Value(userClaimsKey).(*auth.Claims)
	return c, ok
}

// TokenFromRequest extracts a JWT from the session cookie or Authorization header.
func TokenFromRequest(r *http.Request) string {
	if c, err := r.Cookie("auth_token"); err == nil && c.Value != "" {
		return c.Value
	}
	h := r.Header.Get("Authorization")
	if strings.HasPrefix(strings.ToLower(h), "bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return ""
}

func isRevoked(ctx context.Context, jti string) bool {
	if jti == "" {
		return false
	}
	d, err := db.OpenD1()
	if err != nil {
		return false
	}
	defer d.Close()
	var one int
	err = d.QueryRowContext(ctx,
		`SELECT 1 FROM token_revocations WHERE jti = ? AND expires_at > ?`,
		jti, modelsNow(),
	).Scan(&one)
	return err == nil
}

func modelsNow() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func writeUnauthorized(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := TokenFromRequest(r)
		if token == "" {
			writeUnauthorized(w, "unauthorized")
			return
		}
		claims, err := auth.ParseToken(token)
		if err != nil {
			writeUnauthorized(w, "invalid token")
			return
		}
		if isRevoked(r.Context(), claims.JTI) {
			writeUnauthorized(w, "session revoked")
			return
		}
		next.ServeHTTP(w, r.WithContext(WithUser(r.Context(), claims)))
	})
}

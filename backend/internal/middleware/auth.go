package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/remainwith/backend/internal/auth"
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

func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := ""
		if c, err := r.Cookie("auth_token"); err == nil {
			token = c.Value
		}
		if token == "" {
			h := r.Header.Get("Authorization")
			if strings.HasPrefix(strings.ToLower(h), "bearer ") {
				token = strings.TrimSpace(h[7:])
			}
		}
		if token == "" {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
			return
		}
		claims, err := auth.ParseToken(token)
		if err != nil {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid token"})
			return
		}
		next.ServeHTTP(w, r.WithContext(WithUser(r.Context(), claims)))
	})
}

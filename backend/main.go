package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/syumai/workers-go"

	"github.com/remainwith/backend/internal/handlers"
	appmw "github.com/remainwith/backend/internal/middleware"
)

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	r := chi.NewRouter()
	r.Use(cors)
	r.Use(chimw.Recoverer)
	r.Use(chimw.RealIP)

	r.Get("/api/health", handlers.Health)

	r.Route("/api/auth", func(r chi.Router) {
		r.Post("/signup", handlers.Signup)
		r.Post("/login", handlers.Login)
		r.Post("/logout", handlers.Logout)
		r.With(appmw.RequireAuth).Get("/me", handlers.Me)
	})

	r.Route("/api/journals", func(r chi.Router) {
		r.Use(appmw.RequireAuth)
		r.Get("/", handlers.ListJournals)
		r.Post("/", handlers.CreateJournal)
		r.Put("/{id}", handlers.UpdateJournal)
		r.Delete("/{id}", handlers.DeleteJournal)
	})

	// Phase 4/5/6 placeholders - implemented incrementally, contracts preserved.
	r.Get("/api/groups", func(w http.ResponseWriter, r *http.Request) {
		handlers.JSON(w, 200, map[string]any{"groups": []any{}, "status": "scaffold"})
	})
	r.Get("/api/ws", func(w http.ResponseWriter, r *http.Request) {
		handlers.JSON(w, 501, map[string]any{"error": "websocket endpoint scaffolded; see Phase 6 DO adapter"})
	})

	workers.Serve(r)
}

package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/syumai/workers-go"
	"github.com/syumai/workers-go/cloudflare"

	"github.com/remainwith/backend/internal/handlers"
	appmw "github.com/remainwith/backend/internal/middleware"
	rlmw "github.com/remainwith/backend/internal/ratelimit"
	"github.com/remainwith/backend/internal/validate"
)

func cors(next http.Handler) http.Handler {
	allowlist := cloudflare.Getenv("ALLOWED_ORIGINS")
	if allowlist == "" {
		allowlist = validate.DefaultAllowedOrigins
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && validate.IsAllowedOrigin(origin, allowlist) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Vary", "Origin")
		}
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
	r.Use(appmw.Logger)

	// Basic per-isolate rate limit (production: DO/KV-backed).
	limiter := rlmw.NewRateLimiter(5, 20) // 5 req/s, burst 20
	r.Use(limiter.Middleware(func(req *http.Request) string {
		ip := req.Header.Get("CF-Connecting-IP")
		if ip == "" {
			ip = req.RemoteAddr
		}
		return ip
	}))

	r.Get("/api/health", handlers.Health)
	r.Post("/api/waitlist", handlers.JoinWaitlist)

	r.Route("/api/auth", func(r chi.Router) {
		r.Post("/signup", handlers.Signup)
		r.Post("/login", handlers.Login)
		r.Post("/logout", handlers.Logout)
		r.With(appmw.RequireAuth).Get("/me", handlers.Me)
	})

	r.Route("/api/users", func(r chi.Router) {
		r.Use(appmw.RequireAuth)
		r.Get("/me", handlers.GetProfile)
		r.Put("/me", handlers.UpdateProfile)
		r.Delete("/me", handlers.DeleteAccount)
	})

	r.Route("/api/journals", func(r chi.Router) {
		r.Use(appmw.RequireAuth)
		r.Get("/", handlers.ListJournals)
		r.Post("/", handlers.CreateJournal)
		r.Put("/{id}", handlers.UpdateJournal)
		r.Delete("/{id}", handlers.DeleteJournal)
	})

	r.Route("/api/groups", func(r chi.Router) {
		r.Use(appmw.RequireAuth)
		r.Get("/", handlers.MyGroups)
		r.Post("/", handlers.CreateGroup)
		r.Post("/join", handlers.JoinByCode)
		r.Get("/{id}/messages", handlers.ListMessages)
		r.Post("/{id}/messages", handlers.CreateMessage)
	})

	r.Route("/api/calls", func(r chi.Router) {
		r.Use(appmw.RequireAuth)
		r.Post("/create", handlers.CreateCall)
		r.Post("/join", handlers.JoinCall)
		r.Get("/{id}", handlers.GetCall)
		r.Post("/{id}/signal", handlers.PostCallSignal)
		r.Get("/{id}/signals", handlers.ListCallSignals)
		r.Post("/{id}/leave", handlers.LeaveCall)
		r.Post("/{id}/end", handlers.EndCall)
	})

	r.Route("/api/uploads", func(r chi.Router) {
		r.Use(appmw.RequireAuth)
		r.Post("/", handlers.UploadFile)
		r.Get("/*", handlers.GetUploadMetadata)
	})

	r.Route("/api/files", func(r chi.Router) {
		r.Use(appmw.RequireAuth)
		r.Get("/*", handlers.ServeFile)
	})

	r.With(appmw.RequireAuth).Get("/api/ws/token", handlers.RoomToken)

	r.Get("/api/ws", func(w http.ResponseWriter, r *http.Request) {
		handlers.JSON(w, 426, map[string]any{"error": "use a WebSocket upgrade with a token from /api/ws/token"})
	})

	workers.Serve(r)
}

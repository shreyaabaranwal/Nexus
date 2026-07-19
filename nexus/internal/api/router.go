package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/shreyaabaranwal/nexus/internal/api/handlers"
	"github.com/shreyaabaranwal/nexus/internal/api/middleware"
	"github.com/shreyaabaranwal/nexus/internal/auth"
)

// NewRouter wires the full middleware chain and route table. It's the
// single place that decides "what runs before what" — order here is
// load-bearing: RequestID must run first (so even rejected requests are
// traceable), Auth before RateLimit (limiter reads the verified key from
// context, not a raw header), and both before any handler.
func NewRouter(store auth.Store, limiter *middleware.RateLimiter) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)

	// Health check stays outside the authenticated group — uptime
	// monitors shouldn't need an API key just to confirm the service
	// is alive.
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth(store))
		r.Use(limiter.RateLimit)

		r.Route("/v1/workspaces", func(r chi.Router) {
			r.Post("/", handlers.CreateWorkspace)
			r.Get("/{workspaceID}", handlers.GetWorkspace)
			r.Delete("/{workspaceID}", handlers.DeleteWorkspace)
		})

		r.Route("/v1/workspaces/{workspaceID}/jobs", func(r chi.Router) {
			r.Post("/", handlers.CreateJob)
			r.Get("/{jobID}", handlers.GetJob)
		})

		r.Route("/v1/tasks", func(r chi.Router) {
			r.Post("/", handlers.CreateTask)
			r.Get("/{taskID}", handlers.GetTask)
		})
	})

	return r
}
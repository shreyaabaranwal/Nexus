package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/shreyaabaranwal/nexus/internal/api/handlers"
	"github.com/shreyaabaranwal/nexus/internal/api/middleware"
	"github.com/shreyaabaranwal/nexus/internal/auth"
	"github.com/shreyaabaranwal/nexus/internal/policy"
	"github.com/shreyaabaranwal/nexus/internal/runtime/exec"
	"github.com/shreyaabaranwal/nexus/internal/runtime/pool"
	websocketpkg "github.com/shreyaabaranwal/nexus/internal/websocket"
	"github.com/shreyaabaranwal/nexus/internal/workspace"
)

func NewRouter(
	store auth.Store,
	wsStore workspace.Store,
	limiter *middleware.RateLimiter,
	containerPool *pool.Manager,
	jobRunner *exec.JobRunner,
	defaultPolicy policy.Policy,
	hub *websocketpkg.Hub,
) http.Handler {
	r := chi.NewRouter()
	wsHandler := &handlers.WorkspaceHandler{Store: wsStore}
	jobHandler := &handlers.JobHandler{
	Pool:   containerPool,
	Runner: jobRunner,
	Policy: defaultPolicy,
	Hub:    hub,
	Store:  handlers.NewJobStore(),
}

	r.Use(middleware.RequestID)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth(store))
		r.Use(limiter.RateLimit)

		r.Route("/v1/workspaces", func(r chi.Router) {
			r.Post("/", wsHandler.CreateWorkspace)
			r.Get("/{workspaceID}", wsHandler.GetWorkspace)
			r.Delete("/{workspaceID}", wsHandler.DeleteWorkspace)
		})

		r.Route("/v1/workspaces/{workspaceID}/jobs", func(r chi.Router) {
			r.Post("/", jobHandler.CreateJob)
			r.Get("/{jobID}", jobHandler.GetJob)
		})

		r.Route("/v1/tasks", func(r chi.Router) {
			r.Post("/", handlers.CreateTask)
			r.Get("/{taskID}", handlers.GetTask)
		})
	})

	// WebSocket route sits OUTSIDE the authenticated group deliberately —
	// browsers can't set custom Authorization headers on a WebSocket
	// handshake. Auth for this route happens via a token query param
	// instead (see terminal.go note below). This is a known simplification;
	// production would want a short-lived signed token here, not the raw
	// API key.
	r.Get("/ws/jobs/{jobID}/terminal", func(w http.ResponseWriter, r *http.Request) {
		jobID := chi.URLParam(r, "jobID")
		websocketpkg.TerminalHandler(hub, jobID)(w, r)
	})

	return r
}
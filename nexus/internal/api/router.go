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
	"github.com/shreyaabaranwal/nexus/internal/workspace"
)

func NewRouter(
	store auth.Store,
	wsStore workspace.Store,
	limiter *middleware.RateLimiter,
	containerPool *pool.Manager,
	jobRunner *exec.JobRunner,
	defaultPolicy policy.Policy,
) http.Handler {
	r := chi.NewRouter()
	wsHandler := &handlers.WorkspaceHandler{Store: wsStore}
	jobHandler := &handlers.JobHandler{
		Pool:   containerPool,
		Runner: jobRunner,
		Policy: defaultPolicy,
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

	return r
}
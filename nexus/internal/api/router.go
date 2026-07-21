package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/shreyaabaranwal/nexus/internal/api/handlers"
	"github.com/shreyaabaranwal/nexus/internal/api/middleware"
	"github.com/shreyaabaranwal/nexus/internal/audit"
	"github.com/shreyaabaranwal/nexus/internal/auth"
	"github.com/shreyaabaranwal/nexus/internal/billing"
	"github.com/shreyaabaranwal/nexus/internal/organization"
	"github.com/shreyaabaranwal/nexus/internal/policy"
	"github.com/shreyaabaranwal/nexus/internal/runtime/exec"
	"github.com/shreyaabaranwal/nexus/internal/runtime/pool"
	"github.com/shreyaabaranwal/nexus/internal/user"
	websocketpkg "github.com/shreyaabaranwal/nexus/internal/websocket"
	"github.com/shreyaabaranwal/nexus/internal/workspace"
)

func NewRouter(
	store auth.Store,
	wsStore workspace.Store,
	orgStore organization.Store,
	userStore user.Store,
	usageStore billing.Store,
	auditStore audit.Store,
	stripeClient *billing.StripeClient,
	limiter *middleware.RateLimiter,
	containerPool *pool.Manager,
	jobRunner *exec.JobRunner,
	defaultPolicy policy.Policy,
	hub *websocketpkg.Hub,
) http.Handler {
	r := chi.NewRouter()
	wsHandler := &handlers.WorkspaceHandler{Store: wsStore, Audit: auditStore}
	orgHandler := &handlers.OrganizationHandler{Store: orgStore, Audit: auditStore, Stripe: stripeClient}
	userHandler := &handlers.UserHandler{Users: userStore, Orgs: orgStore}
	keyHandler := &handlers.APIKeyHandler{Store: store, Audit: auditStore}
	billingHandler := &handlers.BillingHandler{Usage: usageStore, Orgs: orgStore, Stripe: stripeClient}
	jobHandler := &handlers.JobHandler{
		Pool:    containerPool,
		Runner:  jobRunner,
		Policy:  defaultPolicy,
		Hub:     hub,
		Store:   handlers.NewJobStore(),
		Usage:   usageStore,
		Audit:   auditStore,
		WSStore: wsStore,
	}

	r.Use(middleware.RequestID)
	// CORS must run before any handler that a browser (not just curl)
	// will call — without it, the browser silently blocks every
	// cross-origin request from the Next.js dashboard (localhost:3000)
	// to this API (localhost:8080) before it even reaches our handlers.
	// AllowedOrigins is a specific origin, not "*" — wildcard origins
	// are rejected by browsers when AllowCredentials is true.
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))
	r.Use(middleware.Tracing("nexus-ambassador"))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	r.Handle("/metrics", promhttp.Handler())

	r.Route("/v1/auth", func(r chi.Router) {
		r.Post("/signup", userHandler.Signup)
		r.Post("/login", userHandler.Login)
	})

	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth(store))
		r.Use(limiter.RateLimit)

		r.Route("/v1/organizations", func(r chi.Router) {
			r.Post("/", orgHandler.CreateOrganization)
			r.Get("/{orgID}", orgHandler.GetOrganization)
			r.Get("/{orgID}/invoice", billingHandler.GetInvoice)
			r.Post("/{orgID}/invoice/charge", billingHandler.ChargeInvoice)
		})

		r.Route("/v1/api-keys", func(r chi.Router) {
			r.Post("/", keyHandler.CreateAPIKey)
			r.Delete("/{keyID}", keyHandler.RevokeAPIKey)
		})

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

	r.Get("/ws/jobs/{jobID}/terminal", func(w http.ResponseWriter, r *http.Request) {
		jobID := chi.URLParam(r, "jobID")
		websocketpkg.TerminalHandler(hub, jobID)(w, r)
	})

	return r
}
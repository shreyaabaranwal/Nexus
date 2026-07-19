package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/shreyaabaranwal/nexus/internal/api/middleware"
	"github.com/shreyaabaranwal/nexus/internal/auth"
	"github.com/shreyaabaranwal/nexus/internal/policy"
	"github.com/shreyaabaranwal/nexus/internal/runtime/exec"
	"github.com/shreyaabaranwal/nexus/internal/runtime/pool"
	"github.com/shreyaabaranwal/nexus/internal/websocket"
)

// JobHandler holds everything a job execution needs: somewhere to get a
// sandboxed container from, something to run commands in it, the policy
// that decides whether a given command is even allowed to run, and the
// hub that lets a connected WebSocket client watch output live.
type JobHandler struct {
	Pool   *pool.Manager
	Runner *exec.JobRunner
	Policy policy.Policy
	Hub    *websocket.Hub
}

type createJobRequest struct {
	Command []string `json:"command"`
}

// CreateJob handles POST /v1/workspaces/{workspaceID}/jobs. The flow is
// deliberately linear and fails closed at every step: auth -> RBAC ->
// policy check -> acquire container -> run -> release container. Any
// failure before "run" means the job never touches Docker at all.
func (h *JobHandler) CreateJob(w http.ResponseWriter, r *http.Request) {
	key, ok := middleware.APIKeyFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusInternalServerError, "missing authenticated key in context")
		return
	}

	if err := auth.Require(key.Role, auth.PermJobExecute); err != nil {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}

	workspaceID := chi.URLParam(r, "workspaceID")
	if workspaceID == "" {
		writeError(w, http.StatusBadRequest, "workspace id missing from path")
		return
	}

	var req createJobRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if len(req.Command) == 0 {
		writeError(w, http.StatusBadRequest, "command is required")
		return
	}

	// Policy check happens BEFORE any container is touched — a rejected
	// command should never cost a container acquisition.
	if err := policy.ValidateCommand(h.Policy, req.Command); err != nil {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), time.Duration(h.Policy.MaxExecTimeS)*time.Second)
	defer cancel()

	container, err := h.Pool.Acquire(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to acquire sandbox container")
		return
	}
	// Always release, whether the job succeeded, failed, or the handler
	// returns early — an unreleased container is a leaked resource that
	// silently shrinks the pool over time.
	defer h.Pool.Release(context.Background(), container)

	result, err := h.Runner.RunStreaming(ctx, container, exec.Job{
		ID:          middleware.FromContext(r.Context()),
		Command:     req.Command,
		TimeoutSecs: h.Policy.MaxExecTimeS,
	}, h.Hub)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "job execution failed: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, result)
}

// GetJob handles GET /v1/workspaces/{workspaceID}/jobs/{jobID}.
func (h *JobHandler) GetJob(w http.ResponseWriter, r *http.Request) {
	jobID := chi.URLParam(r, "jobID")
	if jobID == "" {
		writeError(w, http.StatusBadRequest, "job id missing from path")
		return
	}

	// TODO(phase-runtime): jobs currently run synchronously and return
	// their result immediately from CreateJob — there's no async job
	// store yet to look up by ID. Add one if/when jobs become async.
	writeError(w, http.StatusNotImplemented, "async job lookup not yet implemented")
}
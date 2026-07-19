package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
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

type JobHandler struct {
	Pool   *pool.Manager
	Runner *exec.JobRunner
	Policy policy.Policy
	Hub    *websocket.Hub
	Store  *JobStore
}

type createJobRequest struct {
	Command []string `json:"command"`
}

type createJobResponse struct {
	JobID    string `json:"job_id"`
	Status   string `json:"status"`
	WatchURL string `json:"watch_url"`
}

// CreateJob handles POST /v1/workspaces/{workspaceID}/jobs. It returns
// immediately with a job ID (async), instead of blocking until the job
// finishes. This is what makes live streaming actually usable: the
// client gets an ID it can connect a WebSocket to WHILE the job is
// still running, rather than only being able to watch a job it somehow
// already knew the ID of before creating it.
//
// Trade-off worth knowing: if the client connects to the WebSocket
// even a little late, whatever output was already produced before it
// connected is lost — Hub.Send only reaches an already-registered
// connection. The final result is still recoverable via GetJob either
// way, since JobStore captures it regardless of who was watching.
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

	if err := policy.ValidateCommand(h.Policy, req.Command); err != nil {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}

	jobID := generateJobID()
	h.Store.Create(jobID)

	// Run in the background using a fresh context (not r.Context()) —
	// the HTTP request is about to return, so its context would be
	// cancelled immediately after this handler exits, killing the job
	// before it even starts.
	go h.runJob(jobID, req.Command)

	writeJSON(w, http.StatusAccepted, createJobResponse{
		JobID:    jobID,
		Status:   string(JobStatusRunning),
		WatchURL: "/ws/jobs/" + jobID + "/terminal",
	})
}

func (h *JobHandler) runJob(jobID string, command []string) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(h.Policy.MaxExecTimeS)*time.Second)
	defer cancel()

	container, err := h.Pool.Acquire(ctx)
	if err != nil {
		h.Store.Fail(jobID, "failed to acquire sandbox container: "+err.Error())
		return
	}
	defer h.Pool.Release(context.Background(), container)

	result, err := h.Runner.RunStreaming(ctx, container, exec.Job{
		ID:          jobID,
		Command:     command,
		TimeoutSecs: h.Policy.MaxExecTimeS,
	}, h.Hub)
	if err != nil {
		h.Store.Fail(jobID, err.Error())
		return
	}

	h.Store.Complete(jobID, result)
}

// GetJob handles GET /v1/workspaces/{workspaceID}/jobs/{jobID}. Now
// genuinely implemented — it reads from JobStore instead of always
// returning 501, so a client that missed the live stream (or wants to
// poll instead of using WebSocket at all) can still get the result.
func (h *JobHandler) GetJob(w http.ResponseWriter, r *http.Request) {
	jobID := chi.URLParam(r, "jobID")
	if jobID == "" {
		writeError(w, http.StatusBadRequest, "job id missing from path")
		return
	}

	rec, ok := h.Store.Get(jobID)
	if !ok {
		writeError(w, http.StatusNotFound, "job not found")
		return
	}

	writeJSON(w, http.StatusOK, rec)
}

func generateJobID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "job_unknown"
	}
	return "job_" + hex.EncodeToString(b)
}
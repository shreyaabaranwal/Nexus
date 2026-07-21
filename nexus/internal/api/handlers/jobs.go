package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/shreyaabaranwal/nexus/internal/api/middleware"
	"github.com/shreyaabaranwal/nexus/internal/audit"
	"github.com/shreyaabaranwal/nexus/internal/auth"
	"github.com/shreyaabaranwal/nexus/internal/billing"
	"github.com/shreyaabaranwal/nexus/internal/metrics"
	"github.com/shreyaabaranwal/nexus/internal/policy"
	"github.com/shreyaabaranwal/nexus/internal/runtime/exec"
	"github.com/shreyaabaranwal/nexus/internal/runtime/pool"
	"github.com/shreyaabaranwal/nexus/internal/websocket"
	"github.com/shreyaabaranwal/nexus/internal/workspace"
)

type JobHandler struct {
	Pool    *pool.Manager
	Runner  *exec.JobRunner
	Policy  policy.Policy
	Hub     *websocket.Hub
	Store   *JobStore
	Usage   billing.Store
	Audit   audit.Store
	WSStore workspace.Store
}

type createJobRequest struct {
	Command []string `json:"command"`
}

type createJobResponse struct {
	JobID    string `json:"job_id"`
	Status   string `json:"status"`
	WatchURL string `json:"watch_url"`
}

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

	// NEW: reject job creation against a workspace that has been
	// deleted. Previously this was never checked — a workspace could be
	// deleted via DELETE /v1/workspaces/{id} and jobs could still be
	// submitted against it afterward, since NEXUS's container pool is
	// shared/reusable rather than one-container-per-workspace, so
	// nothing about job execution itself depended on workspace state.
	// This closes that gap at the API layer instead.
	sess, err := h.WSStore.GetSession(r.Context(), workspaceID)
	if err != nil {
		writeError(w, http.StatusNotFound, "workspace not found")
		return
	}
	if sess.State == workspace.StateDeleted {
		writeError(w, http.StatusConflict, "workspace has been deleted; cannot submit jobs against it")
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
		metrics.PolicyDenials.Inc()

		if auditErr := h.Audit.Record(r.Context(), audit.Event{
			ID:           generateJobID(),
			TenantID:     key.TenantID,
			ActorKeyID:   key.ID,
			Action:       audit.ActionPolicyDeny,
			ResourceType: "workspace",
			ResourceID:   workspaceID,
			Metadata:     map[string]interface{}{"command": req.Command, "reason": err.Error()},
			CreatedAt:    time.Now(),
		}); auditErr != nil {
			log.Printf("failed to record audit event for policy deny: %v", auditErr)
		}

		writeError(w, http.StatusForbidden, err.Error())
		return
	}

	jobID := generateJobID()
	h.Store.Create(jobID)

	go h.runJob(jobID, workspaceID, key.OrganizationID, key.TenantID, key.ID, req.Command)

	writeJSON(w, http.StatusAccepted, createJobResponse{
		JobID:    jobID,
		Status:   string(JobStatusRunning),
		WatchURL: "/ws/jobs/" + jobID + "/terminal",
	})
}

func (h *JobHandler) runJob(jobID, workspaceID, organizationID, tenantID, actorKeyID string, command []string) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(h.Policy.MaxExecTimeS)*time.Second)
	defer cancel()

	container, err := h.Pool.Acquire(ctx)
	if err != nil {
		h.Store.Fail(jobID, "failed to acquire sandbox container: "+err.Error())
		metrics.JobExecutions.WithLabelValues("failed").Inc()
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
		metrics.JobExecutions.WithLabelValues("failed").Inc()
		return
	}

	h.Store.Complete(jobID, result)
	metrics.JobExecutions.WithLabelValues("success").Inc()
	metrics.JobDuration.Observe(float64(result.DurationMS) / 1000.0)

	if err := h.Usage.Record(context.Background(), billing.UsageRecord{
		ID:          generateJobID(),
		TenantID:    organizationID,
		WorkspaceID: workspaceID,
		JobID:       jobID,
		DurationMS:  result.DurationMS,
		CPUSeconds:  result.CPUSeconds,
		ExitCode:    result.ExitCode,
		RecordedAt:  time.Now(),
	}); err != nil {
		log.Printf("failed to record usage for job %s: %v", jobID, err)
	}

	if err := h.Audit.Record(context.Background(), audit.Event{
		ID:           generateJobID(),
		TenantID:     tenantID,
		ActorKeyID:   actorKeyID,
		Action:       audit.ActionJobExecute,
		ResourceType: "job",
		ResourceID:   jobID,
		Metadata:     map[string]interface{}{"command": command, "exit_code": result.ExitCode, "duration_ms": result.DurationMS},
		CreatedAt:    time.Now(),
	}); err != nil {
		log.Printf("failed to record audit event for job %s: %v", jobID, err)
	}
}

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
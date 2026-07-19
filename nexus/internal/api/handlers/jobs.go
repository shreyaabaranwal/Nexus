package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/shreyaabaranwal/nexus/internal/api/middleware"
	"github.com/shreyaabaranwal/nexus/internal/auth"
)

// CreateJob handles POST /v1/workspaces/{workspaceID}/jobs.
func CreateJob(w http.ResponseWriter, r *http.Request) {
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

	// TODO(phase3): validate against policy.Cache, then hand off to
	// runtime.exec once the runtime layer exists.
	writeError(w, http.StatusNotImplemented, "job execution not yet implemented")
}

// GetJob handles GET /v1/workspaces/{workspaceID}/jobs/{jobID}. No RBAC
// check — read access is treated as available to all authenticated
// roles for now, same as GetWorkspace.
func GetJob(w http.ResponseWriter, r *http.Request) {
	jobID := chi.URLParam(r, "jobID")
	if jobID == "" {
		writeError(w, http.StatusBadRequest, "job id missing from path")
		return
	}

	// TODO(phase3): look up job status once a job store exists.
	writeError(w, http.StatusNotImplemented, "job lookup not yet implemented")
}
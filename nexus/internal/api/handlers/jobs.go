package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func CreateJob(w http.ResponseWriter, r *http.Request) {
	workspaceID := chi.URLParam(r, "workspaceID")
	if workspaceID == "" {
		writeError(w, http.StatusBadRequest, "workspace id missing from path")
		return
	}

	// TODO(phase3): validate against policy.Cache, then hand off to
	// runtime.exec once the runtime layer exists.
	writeError(w, http.StatusNotImplemented, "job execution not yet implemented")
}

func GetJob(w http.ResponseWriter, r *http.Request) {
	jobID := chi.URLParam(r, "jobID")
	if jobID == "" {
		writeError(w, http.StatusBadRequest, "job id missing from path")
		return
	}

	// TODO(phase3): look up job status once a job store exists.
	writeError(w, http.StatusNotImplemented, "job lookup not yet implemented")
}
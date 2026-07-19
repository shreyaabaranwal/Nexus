package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func CreateTask(w http.ResponseWriter, r *http.Request) {
	// TODO(phase5): route through planner.Decompose once the planner
	// layer exists. Task submission is out of scope until then.
	writeError(w, http.StatusNotImplemented, "task submission not yet implemented (planner not built)")
}

func GetTask(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "taskID")
	if taskID == "" {
		writeError(w, http.StatusBadRequest, "task id missing from path")
		return
	}

	writeError(w, http.StatusNotImplemented, "task lookup not yet implemented")
}
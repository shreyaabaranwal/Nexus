package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/shreyaabaranwal/nexus/internal/api/middleware"
	"github.com/shreyaabaranwal/nexus/internal/auth"
	"github.com/shreyaabaranwal/nexus/internal/workspace"
)

// writeJSON is a small shared helper so every handler formats responses
// the same way instead of each one hand-rolling its own w.Write calls.
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

type createWorkspaceRequest struct {
	WorkspaceID string `json:"workspace_id"`
}

// CreateWorkspace handles POST /v1/workspaces. It only creates the
// session record — it does NOT start a container. That split matters:
// starting a container is the runtime's job, triggered as a separate
// step, which is what keeps reconciler.go able to detect and recover
// from a crash that happens between "record created" and "container
// running."
func CreateWorkspace(w http.ResponseWriter, r *http.Request) {
	key, ok := middleware.APIKeyFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusInternalServerError, "missing authenticated key in context")
		return
	}

	if err := auth.Require(key.Role, auth.PermWorkspaceCreate); err != nil {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}

	var req createWorkspaceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.WorkspaceID == "" {
		writeError(w, http.StatusBadRequest, "workspace_id is required")
		return
	}

	sess := workspace.NewSession(generateID(), key.TenantID, req.WorkspaceID)

	// TODO(phase3): persist sess via a workspace.Store, once storage/postgres
	// exposes one — for now this proves the handler + session wiring works
	// end-to-end without blocking on the DB layer being finished.

	writeJSON(w, http.StatusCreated, sess)
}

// GetWorkspace handles GET /v1/workspaces/{workspaceID}. No RBAC check —
// read access is treated as available to all authenticated roles
// (admin/agent/viewer) for now. If that needs to be tightened later,
// add a PermWorkspaceRead permission and require it here.
func GetWorkspace(w http.ResponseWriter, r *http.Request) {
	workspaceID := chi.URLParam(r, "workspaceID")
	if workspaceID == "" {
		writeError(w, http.StatusBadRequest, "workspace id missing from path")
		return
	}

	// TODO(phase3): look up the real session once workspace.Store exists.
	writeError(w, http.StatusNotImplemented, "workspace lookup not yet implemented")
}

// DeleteWorkspace handles DELETE /v1/workspaces/{workspaceID}.
func DeleteWorkspace(w http.ResponseWriter, r *http.Request) {
	key, ok := middleware.APIKeyFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusInternalServerError, "missing authenticated key in context")
		return
	}

	if err := auth.Require(key.Role, auth.PermWorkspaceDelete); err != nil {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}

	workspaceID := chi.URLParam(r, "workspaceID")
	if workspaceID == "" {
		writeError(w, http.StatusBadRequest, "workspace id missing from path")
		return
	}

	// TODO(phase3): transition session to StateDeleted via workspace.Store,
	// and signal the runtime to tear down the container.
	writeError(w, http.StatusNotImplemented, "workspace deletion not yet implemented")
}

// generateID creates a random, unguessable session ID — same crypto/rand
// approach as requestid.go's generateRequestID, kept local here since
// this package doesn't share one yet. If a third place ends up needing
// this pattern, it should move to a shared internal/idgen package.
func generateID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "ws_unknown"
	}
	return "ws_" + hex.EncodeToString(b)
}
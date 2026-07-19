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

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// WorkspaceHandler holds the dependencies workspace endpoints need.
// A struct with methods (not free functions) so the store can be
// injected once at router setup instead of every handler reaching for
// a global variable.
type WorkspaceHandler struct {
	Store workspace.Store
}

type createWorkspaceRequest struct {
	WorkspaceID string `json:"workspace_id"`
}

func (h *WorkspaceHandler) CreateWorkspace(w http.ResponseWriter, r *http.Request) {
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

	if err := h.Store.CreateSession(r.Context(), sess); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to persist session")
		return
	}

	writeJSON(w, http.StatusCreated, sess)
}

func (h *WorkspaceHandler) GetWorkspace(w http.ResponseWriter, r *http.Request) {
	sessionID := chi.URLParam(r, "workspaceID")
	if sessionID == "" {
		writeError(w, http.StatusBadRequest, "workspace id missing from path")
		return
	}

	sess, err := h.Store.GetSession(r.Context(), sessionID)
	if err != nil {
		writeError(w, http.StatusNotFound, "workspace not found")
		return
	}

	writeJSON(w, http.StatusOK, sess)
}

func (h *WorkspaceHandler) DeleteWorkspace(w http.ResponseWriter, r *http.Request) {
	key, ok := middleware.APIKeyFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusInternalServerError, "missing authenticated key in context")
		return
	}

	if err := auth.Require(key.Role, auth.PermWorkspaceDelete); err != nil {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}

	sessionID := chi.URLParam(r, "workspaceID")
	if sessionID == "" {
		writeError(w, http.StatusBadRequest, "workspace id missing from path")
		return
	}

	sess, err := h.Store.GetSession(r.Context(), sessionID)
	if err != nil {
		writeError(w, http.StatusNotFound, "workspace not found")
		return
	}

	if err := sess.Transition(workspace.StateDeleted); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}

	if err := h.Store.UpdateSession(r.Context(), sess); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update session")
		return
	}

	// TODO(phase-runtime): signal the runtime to tear down the actual container.

	writeJSON(w, http.StatusOK, sess)
}

func generateID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "ws_unknown"
	}
	return "ws_" + hex.EncodeToString(b)
}
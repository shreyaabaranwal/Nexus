package handlers

import (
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

type WorkspaceHandler struct {
	Store workspace.Store
	Audit audit.Store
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

	if err := h.Audit.Record(r.Context(), audit.Event{
		ID:           generateJobID(),
		TenantID:     key.TenantID,
		ActorKeyID:   key.ID,
		Action:       audit.ActionWorkspaceCreate,
		ResourceType: "workspace",
		ResourceID:   sess.ID,
		Metadata:     map[string]interface{}{"workspace_id": req.WorkspaceID},
		CreatedAt:    time.Now(),
	}); err != nil {
		log.Printf("failed to record audit event for workspace creation: %v", err)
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

	if err := h.Audit.Record(r.Context(), audit.Event{
		ID:           generateJobID(),
		TenantID:     key.TenantID,
		ActorKeyID:   key.ID,
		Action:       audit.ActionWorkspaceDelete,
		ResourceType: "workspace",
		ResourceID:   sessionID,
		Metadata:     map[string]interface{}{},
		CreatedAt:    time.Now(),
	}); err != nil {
		log.Printf("failed to record audit event for workspace deletion: %v", err)
	}

	// NOTE: no container teardown signal here by design — NEXUS's
	// runtime uses a shared, reusable container pool (see
	// runtime/pool/manager.go) rather than one persistent container
	// per workspace. There is no dedicated container tied to this
	// workspace to tear down. What actually matters on delete is that
	// no further jobs can run against this workspace once deleted —
	// enforced in JobHandler.CreateJob, which checks session state
	// before accepting a new job.

	writeJSON(w, http.StatusOK, sess)
}

func generateID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "ws_unknown"
	}
	return "ws_" + hex.EncodeToString(b)
}
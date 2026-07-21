package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/shreyaabaranwal/nexus/internal/api/middleware"
	"github.com/shreyaabaranwal/nexus/internal/audit"
	"github.com/shreyaabaranwal/nexus/internal/auth"
)

type APIKeyHandler struct {
	Store auth.Store
	Audit audit.Store
}

type createAPIKeyRequest struct {
	Role string `json:"role"`
}

type createAPIKeyResponse struct {
	ID           string `json:"id"`
	PlaintextKey string `json:"plaintext_key"`
	Role         string `json:"role"`
	Warning      string `json:"warning"`
}

func (h *APIKeyHandler) CreateAPIKey(w http.ResponseWriter, r *http.Request) {
	key, ok := middleware.APIKeyFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusInternalServerError, "missing authenticated key in context")
		return
	}

	if err := auth.Require(key.Role, auth.PermPolicyManage); err != nil {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}

	var req createAPIKeyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	role := auth.Role(req.Role)
	if role != auth.RoleAdmin && role != auth.RoleAgent && role != auth.RoleViewer {
		writeError(w, http.StatusBadRequest, "role must be admin, agent, or viewer")
		return
	}

	plaintext, hash, err := auth.GenerateAPIKey()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to generate api key")
		return
	}

	newKey := auth.APIKey{
		ID:             generateJobID(),
		TenantID:       key.TenantID,
		OrganizationID: key.OrganizationID,
		KeyHash:        hash,
		Role:           role,
		CreatedAt:      time.Now(),
		Revoked:        false,
	}

	if err := h.Store.CreateAPIKey(r.Context(), newKey); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create api key")
		return
	}

	if err := h.Audit.Record(r.Context(), audit.Event{
		ID:           generateJobID(),
		TenantID:     key.TenantID,
		ActorKeyID:   key.ID,
		Action:       audit.ActionAPIKeyCreate,
		ResourceType: "api_key",
		ResourceID:   newKey.ID,
		Metadata:     map[string]interface{}{"role": string(role)},
		CreatedAt:    time.Now(),
	}); err != nil {
		log.Printf("failed to record audit event for api key creation: %v", err)
	}

	writeJSON(w, http.StatusCreated, createAPIKeyResponse{
		ID:           newKey.ID,
		PlaintextKey: plaintext,
		Role:         string(role),
		Warning:      "Store this key now — it will not be shown again.",
	})
}

func (h *APIKeyHandler) RevokeAPIKey(w http.ResponseWriter, r *http.Request) {
	key, ok := middleware.APIKeyFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusInternalServerError, "missing authenticated key in context")
		return
	}

	if err := auth.Require(key.Role, auth.PermPolicyManage); err != nil {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}

	keyID := chi.URLParam(r, "keyID")
	if keyID == "" {
		writeError(w, http.StatusBadRequest, "key id missing from path")
		return
	}

	if err := h.Store.RevokeAPIKey(r.Context(), keyID); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to revoke api key")
		return
	}

	if err := h.Audit.Record(r.Context(), audit.Event{
		ID:           generateJobID(),
		TenantID:     key.TenantID,
		ActorKeyID:   key.ID,
		Action:       audit.ActionAPIKeyRevoke,
		ResourceType: "api_key",
		ResourceID:   keyID,
		Metadata:     map[string]interface{}{},
		CreatedAt:    time.Now(),
	}); err != nil {
		log.Printf("failed to record audit event for api key revocation: %v", err)
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "revoked"})
}
package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/shreyaabaranwal/nexus/internal/api/middleware"
	"github.com/shreyaabaranwal/nexus/internal/auth"
)

type APIKeyHandler struct {
	Store auth.Store
}

type createAPIKeyRequest struct {
	Role string `json:"role"` // "admin" | "agent" | "viewer"
}

type createAPIKeyResponse struct {
	ID        string `json:"id"`
	PlaintextKey string `json:"plaintext_key"`
	Role      string `json:"role"`
	Warning   string `json:"warning"`
}

// CreateAPIKey handles POST /v1/api-keys. Admin-only — issuing new
// credentials is an account-level operation. The plaintext key is
// returned exactly once here; NEXUS never stores or shows it again
// after this response, matching how GitHub/Stripe-style key issuance
// works.
func (h *APIKeyHandler) CreateAPIKey(w http.ResponseWriter, r *http.Request) {
	key, ok := middleware.APIKeyFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusInternalServerError, "missing authenticated key in context")
		return
	}

	if err := auth.Require(key.Role, auth.PermPolicyManage); err != nil {
		// Reusing PermPolicyManage as the closest existing admin-level
		// permission — a dedicated PermAPIKeyManage would be cleaner,
		// but doesn't exist yet. Known simplification.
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
		ID:        generateJobID(), // reusing the same random-ID generator; naming is generic enough
		TenantID:  key.TenantID,    // new key inherits the creator's tenant
		KeyHash:   hash,
		Role:      role,
		CreatedAt: time.Now(),
		Revoked:   false,
	}

	if err := h.Store.CreateAPIKey(r.Context(), newKey); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create api key")
		return
	}

	writeJSON(w, http.StatusCreated, createAPIKeyResponse{
		ID:           newKey.ID,
		PlaintextKey: plaintext,
		Role:         string(role),
		Warning:      "Store this key now — it will not be shown again.",
	})
}

// RevokeAPIKey handles DELETE /v1/api-keys/{keyID}.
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

	writeJSON(w, http.StatusOK, map[string]string{"status": "revoked"})
}

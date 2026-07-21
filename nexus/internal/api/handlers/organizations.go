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
	"github.com/shreyaabaranwal/nexus/internal/organization"
)

type OrganizationHandler struct {
	Store organization.Store
	Audit audit.Store
}

type createOrganizationRequest struct {
	Name string `json:"name"`
}

// CreateOrganization handles POST /v1/organizations. Restricted to
// admin role — creating an organization is an account-level operation,
// not something a regular agent-scoped key should be able to do.
func (h *OrganizationHandler) CreateOrganization(w http.ResponseWriter, r *http.Request) {
	key, ok := middleware.APIKeyFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusInternalServerError, "missing authenticated key in context")
		return
	}

	if err := auth.Require(key.Role, auth.PermWorkspaceCreate); err != nil {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}

	var req createOrganizationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	org := &organization.Organization{
		ID:        generateOrgID(),
		Name:      req.Name,
		PlanTier:  organization.PlanFree,
		CreatedAt: time.Now(),
	}

	if err := h.Store.Create(r.Context(), org); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create organization")
		return
	}

	if err := h.Audit.Record(r.Context(), audit.Event{
		ID:           generateJobID(),
		TenantID:     key.TenantID,
		ActorKeyID:   key.ID,
		Action:       audit.ActionOrgCreate,
		ResourceType: "organization",
		ResourceID:   org.ID,
		Metadata:     map[string]interface{}{"name": org.Name},
		CreatedAt:    time.Now(),
	}); err != nil {
		log.Printf("failed to record audit event for org creation: %v", err)
	}

	writeJSON(w, http.StatusCreated, org)
}

// GetOrganization handles GET /v1/organizations/{orgID}.
func (h *OrganizationHandler) GetOrganization(w http.ResponseWriter, r *http.Request) {
	orgID := chi.URLParam(r, "orgID")
	if orgID == "" {
		writeError(w, http.StatusBadRequest, "organization id missing from path")
		return
	}

	org, err := h.Store.Get(r.Context(), orgID)
	if err != nil {
		writeError(w, http.StatusNotFound, "organization not found")
		return
	}

	writeJSON(w, http.StatusOK, org)
}

func generateOrgID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "org_unknown"
	}
	return "org_" + hex.EncodeToString(b)
}
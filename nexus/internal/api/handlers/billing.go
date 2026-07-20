package handlers

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/shreyaabaranwal/nexus/internal/billing"
	"github.com/shreyaabaranwal/nexus/internal/organization"
)

type BillingHandler struct {
	Usage billing.Store
	Orgs  organization.Store
}

// GetInvoice handles GET /v1/organizations/{orgID}/invoice. Computes a
// live invoice for the last 30 days on every request — this is
// intentionally NOT cached or pre-computed, since usage_records is the
// single source of truth and a stale cached invoice would be actively
// misleading for a billing feature. Fine at NEXUS's current query
// volume; would need real caching before this scales to many
// concurrent invoice requests hitting Postgres directly each time.
func (h *BillingHandler) GetInvoice(w http.ResponseWriter, r *http.Request) {
	orgID := chi.URLParam(r, "orgID")
	if orgID == "" {
		writeError(w, http.StatusBadRequest, "organization id missing from path")
		return
	}

	org, err := h.Orgs.Get(r.Context(), orgID)
	if err != nil {
		writeError(w, http.StatusNotFound, "organization not found")
		return
	}

	periodStart := time.Now().AddDate(0, 0, -30)
	periodEnd := time.Now()

	// NOTE: usage_records is keyed by tenant_id, not organization_id —
	// those two concepts haven't been fully unified yet (see the
	// migration comment in 0003_create_organizations.sql). This uses
	// orgID as the tenant_id lookup key, which only works correctly if
	// callers have been treating them as the same string. This is a
	// known seam, not a hidden bug — a real fix means threading
	// organization_id through job creation instead of tenant_id.
	totalDuration, err := h.Usage.TotalDurationMS(r.Context(), orgID, periodStart)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to compute usage")
		return
	}

	jobCount, err := h.Usage.CountJobs(r.Context(), orgID, periodStart)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to count jobs")
		return
	}

	cost := billing.CalculateCost(org.PlanTier, totalDuration)

	writeJSON(w, http.StatusOK, billing.Invoice{
		OrganizationID:  org.ID,
		PlanTier:        string(org.PlanTier),
		PeriodStart:     periodStart,
		PeriodEnd:       periodEnd,
		JobCount:        jobCount,
		TotalDurationMS: totalDuration,
		CostCents:       cost,
	})
}
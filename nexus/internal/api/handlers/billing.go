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

	totalDuration, err := h.Usage.TotalDurationMS(r.Context(), orgID, periodStart)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to compute usage")
		return
	}

	totalCPU, err := h.Usage.TotalCPUSeconds(r.Context(), orgID, periodStart)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to compute cpu usage")
		return
	}

	jobCount, err := h.Usage.CountJobs(r.Context(), orgID, periodStart)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to count jobs")
		return
	}

	cost := billing.CalculateCost(org.PlanTier, totalCPU)

	writeJSON(w, http.StatusOK, billing.Invoice{
		OrganizationID:  org.ID,
		PlanTier:        string(org.PlanTier),
		PeriodStart:     periodStart,
		PeriodEnd:       periodEnd,
		JobCount:        jobCount,
		TotalDurationMS: totalDuration,
		TotalCPUSeconds: totalCPU,
		CostCents:       cost,
	})
}
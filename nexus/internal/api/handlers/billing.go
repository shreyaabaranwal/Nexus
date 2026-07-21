package handlers

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/shreyaabaranwal/nexus/internal/billing"
	"github.com/shreyaabaranwal/nexus/internal/organization"
)

type BillingHandler struct {
	Usage  billing.Store
	Orgs   organization.Store
	Stripe *billing.StripeClient // nil-safe, same pattern as OrganizationHandler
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

// ChargeInvoice handles POST /v1/organizations/{orgID}/invoice/charge.
// Separate from GetInvoice deliberately — computing an invoice (a
// read-only preview) and actually charging a customer's card via
// Stripe are very different operations with very different blast
// radii if triggered accidentally. Keeping them as distinct endpoints
// means a client can't trigger a real charge just by viewing their
// bill.
func (h *BillingHandler) ChargeInvoice(w http.ResponseWriter, r *http.Request) {
	if h.Stripe == nil {
		writeError(w, http.StatusServiceUnavailable, "stripe billing is not configured on this server")
		return
	}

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

	if org.StripeCustomerID == "" {
		writeError(w, http.StatusConflict, "organization has no linked Stripe customer — was it created with an email?")
		return
	}

	periodStart := time.Now().AddDate(0, 0, -30)

	totalCPU, err := h.Usage.TotalCPUSeconds(r.Context(), orgID, periodStart)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to compute cpu usage")
		return
	}

	cost := billing.CalculateCost(org.PlanTier, totalCPU)
	if cost <= 0 {
		writeError(w, http.StatusBadRequest, "no billable usage in this period")
		return
	}

	invoiceID, err := h.Stripe.CreateAndFinalizeInvoice(
		org.StripeCustomerID,
		cost,
		"NEXUS usage — last 30 days",
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create stripe invoice: "+err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"stripe_invoice_id": invoiceID,
		"cost_cents":         cost,
		"status":            "invoice_created_pending_payment",
	})
}
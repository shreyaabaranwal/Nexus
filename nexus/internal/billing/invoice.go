package billing

import "time"

// Invoice is a computed billing summary for one organization over a
// time window. It's assembled on-demand from UsageRecords — NEXUS
// doesn't persist invoices separately (yet); this struct is the
// response shape for a "show me my current usage/cost" query, not a
// stored entity with its own lifecycle (no "paid" status, no due date).
// A real billing system would need that; this is the metering layer
// that such a system would build on top of.
type Invoice struct {
	OrganizationID string    `json:"organization_id"`
	PlanTier       string    `json:"plan_tier"`
	PeriodStart    time.Time `json:"period_start"`
	PeriodEnd      time.Time `json:"period_end"`
	JobCount       int64     `json:"job_count"`
	TotalDurationMS int64    `json:"total_duration_ms"`
	CostCents      float64   `json:"cost_cents"`
}
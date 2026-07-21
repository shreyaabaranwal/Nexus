package billing

import "time"

type Invoice struct {
	OrganizationID  string    `json:"organization_id"`
	PlanTier        string    `json:"plan_tier"`
	PeriodStart     time.Time `json:"period_start"`
	PeriodEnd       time.Time `json:"period_end"`
	JobCount        int64     `json:"job_count"`
	TotalDurationMS int64     `json:"total_duration_ms"`
	TotalCPUSeconds float64   `json:"total_cpu_seconds"`
	CostCents       float64   `json:"cost_cents"`
}
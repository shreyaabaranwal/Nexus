package billing

import "github.com/shreyaabaranwal/nexus/internal/organization"

// RatePerCPUSecond is the price (in cents) charged per second of
// measured CPU time, keyed by plan tier. Switched from wall-clock
// duration to real CPU-seconds now that job_runner.go actually
// measures it — billing on CPU time (not wall-clock) is what makes
// this a defensible usage-based pricing model: a job that sleeps for
// 10 seconds waiting on I/O shouldn't cost the same as one that
// spends 10 CPU-seconds computing.
var RatePerCPUSecond = map[organization.PlanTier]float64{
	organization.PlanFree:       0.0,
	organization.PlanPro:        0.05,
	organization.PlanEnterprise: 0.03,
}

// CalculateCost converts measured CPU time into a cost in cents for
// the given plan tier. Returns 0 for unknown tiers rather than
// erroring — see the original reasoning: fail to zero-cost, not fail
// to crash a billing pipeline.
func CalculateCost(tier organization.PlanTier, totalCPUSeconds float64) float64 {
	rate, ok := RatePerCPUSecond[tier]
	if !ok {
		return 0
	}
	return totalCPUSeconds * rate
}
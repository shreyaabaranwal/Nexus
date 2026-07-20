package billing

import "github.com/shreyaabaranwal/nexus/internal/organization"

// RatePerSecond is the price (in cents) charged per second of job
// execution time, keyed by plan tier. A map, not a switch statement —
// same reasoning as rbac.go's rolePermissions: adding a new tier later
// is a one-line change here, not a scattered set of if/else branches.
var RatePerSecond = map[organization.PlanTier]float64{
	organization.PlanFree:       0.0,  // free tier: no charge, but still metered
	organization.PlanPro:        0.05, // $0.0005/sec = $0.05 for 100 seconds
	organization.PlanEnterprise: 0.03, // volume discount
}

// CalculateCost converts execution duration into a cost in cents for
// the given plan tier. Returns 0 for unknown tiers rather than erroring
// — a missing rate shouldn't crash invoice generation; it should just
// not charge, which is the safer failure mode for a billing system.
func CalculateCost(tier organization.PlanTier, totalDurationMS int64) float64 {
	rate, ok := RatePerSecond[tier]
	if !ok {
		return 0
	}
	seconds := float64(totalDurationMS) / 1000.0
	return seconds * rate
}
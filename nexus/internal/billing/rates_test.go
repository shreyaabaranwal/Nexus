package billing

import (
	"testing"

	"github.com/shreyaabaranwal/nexus/internal/organization"
)

func TestCalculateCost(t *testing.T) {
	tests := []struct {
		name       string
		tier       organization.PlanTier
		durationMS int64
		want       float64
	}{
		{"free tier is always zero", organization.PlanFree, 100000, 0},
		{"pro tier charges per second", organization.PlanPro, 100000, 5.0}, // 100s * $0.05
		{"unknown tier defaults to zero, not error", organization.PlanTier("bogus"), 100000, 0},
	}

	for _, tt := range tests {
		got := CalculateCost(tt.tier, tt.durationMS)
		if got != tt.want {
			t.Errorf("%s: CalculateCost() = %v, want %v", tt.name, got, tt.want)
		}
	}
}
package organization

import (
	"context"
	"time"
)

type PlanTier string

const (
	PlanFree       PlanTier = "free"
	PlanPro        PlanTier = "pro"
	PlanEnterprise PlanTier = "enterprise"
)

type Organization struct {
	ID        string
	Name      string
	PlanTier  PlanTier
	CreatedAt time.Time
}

// Store is the persistence interface — same pattern as auth.Store and
// workspace.Store: this package doesn't know or care whether Postgres,
// another DB, or a test double is behind it.
type Store interface {
	Create(ctx context.Context, org *Organization) error
	Get(ctx context.Context, id string) (*Organization, error)
}
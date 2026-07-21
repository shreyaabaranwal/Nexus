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
	ID               string
	Name             string
	PlanTier         PlanTier
	StripeCustomerID string // empty until CreateOrganization links it to Stripe
	CreatedAt        time.Time
}

type Store interface {
	Create(ctx context.Context, org *Organization) error
	Get(ctx context.Context, id string) (*Organization, error)
	SetStripeCustomerID(ctx context.Context, orgID, customerID string) error
}
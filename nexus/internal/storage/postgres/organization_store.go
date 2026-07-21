package postgres

import (
	"context"
	"fmt"

	"github.com/shreyaabaranwal/nexus/internal/organization"
)

type OrganizationStore struct {
	db *DB
}

func NewOrganizationStore(db *DB) *OrganizationStore {
	return &OrganizationStore{db: db}
}

func (s *OrganizationStore) Create(ctx context.Context, org *organization.Organization) error {
	_, err := s.db.Pool.Exec(ctx, `
		INSERT INTO organizations (id, name, plan_tier, created_at)
		VALUES ($1, $2, $3, $4)
	`, org.ID, org.Name, string(org.PlanTier), org.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create organization: %w", err)
	}
	return nil
}

func (s *OrganizationStore) Get(ctx context.Context, id string) (*organization.Organization, error) {
	row := s.db.Pool.QueryRow(ctx, `
		SELECT id, name, plan_tier, stripe_customer_id, created_at
		FROM organizations
		WHERE id = $1
	`, id)

	var org organization.Organization
	var tier string
	var stripeCustomerID *string
	if err := row.Scan(&org.ID, &org.Name, &tier, &stripeCustomerID, &org.CreatedAt); err != nil {
		return nil, fmt.Errorf("organization not found: %w", err)
	}
	org.PlanTier = organization.PlanTier(tier)
	if stripeCustomerID != nil {
		org.StripeCustomerID = *stripeCustomerID
	}

	return &org, nil
}

func (s *OrganizationStore) SetStripeCustomerID(ctx context.Context, orgID, customerID string) error {
	_, err := s.db.Pool.Exec(ctx, `
		UPDATE organizations SET stripe_customer_id = $1 WHERE id = $2
	`, customerID, orgID)
	if err != nil {
		return fmt.Errorf("failed to set stripe customer id: %w", err)
	}
	return nil
}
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
		SELECT id, name, plan_tier, created_at
		FROM organizations
		WHERE id = $1
	`, id)

	var org organization.Organization
	var tier string
	if err := row.Scan(&org.ID, &org.Name, &tier, &org.CreatedAt); err != nil {
		return nil, fmt.Errorf("organization not found: %w", err)
	}
	org.PlanTier = organization.PlanTier(tier)

	return &org, nil
}
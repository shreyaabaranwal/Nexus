package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/shreyaabaranwal/nexus/internal/auth"
)

type APIKeyStore struct {
	db *DB
}

func NewAPIKeyStore(db *DB) *APIKeyStore {
	return &APIKeyStore{db: db}
}

// GetAPIKeyByHash is the hot-path query — runs on every authenticated
// request. organization_id is nullable in the DB (older rows created
// before this column existed), so it's scanned into a *string and
// converted — a NULL becomes an empty OrganizationID rather than
// erroring the whole lookup.
func (s *APIKeyStore) GetAPIKeyByHash(ctx context.Context, hash string) (auth.APIKey, error) {
	row := s.db.Pool.QueryRow(ctx, `
		SELECT id, tenant_id, organization_id, key_hash, role, created_at, last_used_at, revoked
		FROM api_keys
		WHERE key_hash = $1
	`, hash)

	var key auth.APIKey
	var role string
	var orgID *string
	if err := row.Scan(&key.ID, &key.TenantID, &orgID, &key.KeyHash, &role, &key.CreatedAt, &key.LastUsedAt, &key.Revoked); err != nil {
		return auth.APIKey{}, fmt.Errorf("api key not found: %w", err)
	}
	key.Role = auth.Role(role)
	if orgID != nil {
		key.OrganizationID = *orgID
	}

	return key, nil
}

// CreateAPIKey inserts a newly generated key record. organization_id is
// written as NULL when empty (via a nil *string) rather than an empty
// string — an empty string would incorrectly look like "belongs to an
// org with ID ''" instead of "no org set yet".
func (s *APIKeyStore) CreateAPIKey(ctx context.Context, key auth.APIKey) error {
	var orgID *string
	if key.OrganizationID != "" {
		orgID = &key.OrganizationID
	}

	_, err := s.db.Pool.Exec(ctx, `
		INSERT INTO api_keys (id, tenant_id, organization_id, key_hash, role, created_at, revoked)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, key.ID, key.TenantID, orgID, key.KeyHash, string(key.Role), key.CreatedAt, key.Revoked)
	if err != nil {
		return fmt.Errorf("failed to create api key: %w", err)
	}
	return nil
}

func (s *APIKeyStore) TouchLastUsed(ctx context.Context, id string, t time.Time) error {
	_, err := s.db.Pool.Exec(ctx, `
		UPDATE api_keys SET last_used_at = $1 WHERE id = $2
	`, t, id)
	if err != nil {
		return fmt.Errorf("failed to update last_used_at: %w", err)
	}
	return nil
}

func (s *APIKeyStore) RevokeAPIKey(ctx context.Context, id string) error {
	_, err := s.db.Pool.Exec(ctx, `
		UPDATE api_keys SET revoked = true WHERE id = $1
	`, id)
	if err != nil {
		return fmt.Errorf("failed to revoke api key: %w", err)
	}
	return nil
}
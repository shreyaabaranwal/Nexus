package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/shreyaabaranwal/nexus/internal/auth"
)

// APIKeyStore implements auth.Store against Postgres. It's a separate
// type (not methods directly on *DB) so auth.Store's contract stays
// explicit and this file only touches the api_keys table — a session
// store or job store later won't accidentally end up in this same file.
type APIKeyStore struct {
	db *DB
}

func NewAPIKeyStore(db *DB) *APIKeyStore {
	return &APIKeyStore{db: db}
}

// GetAPIKeyByHash is the hot-path query — runs on every authenticated
// request. Looks up by key_hash, which is indexed, so this stays O(log n)
// as the table grows rather than scanning every row.
func (s *APIKeyStore) GetAPIKeyByHash(ctx context.Context, hash string) (auth.APIKey, error) {
	row := s.db.Pool.QueryRow(ctx, `
		SELECT id, tenant_id, key_hash, role, created_at, last_used_at, revoked
		FROM api_keys
		WHERE key_hash = $1
	`, hash)

	var key auth.APIKey
	var role string
	if err := row.Scan(&key.ID, &key.TenantID, &key.KeyHash, &role, &key.CreatedAt, &key.LastUsedAt, &key.Revoked); err != nil {
		return auth.APIKey{}, fmt.Errorf("api key not found: %w", err)
	}
	key.Role = auth.Role(role)

	return key, nil
}

// CreateAPIKey inserts a newly generated key record. Called from an
// admin-only path (key issuance), not the hot request path — no
// performance pressure here, correctness matters more.
func (s *APIKeyStore) CreateAPIKey(ctx context.Context, key auth.APIKey) error {
	_, err := s.db.Pool.Exec(ctx, `
		INSERT INTO api_keys (id, tenant_id, key_hash, role, created_at, revoked)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, key.ID, key.TenantID, key.KeyHash, string(key.Role), key.CreatedAt, key.Revoked)
	if err != nil {
		return fmt.Errorf("failed to create api key: %w", err)
	}
	return nil
}

// TouchLastUsed updates last_used_at. Called on every successful auth
// (see auth.Verify), so it's intentionally a single indexed UPDATE by
// primary key — cheap enough not to slow down the request path.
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
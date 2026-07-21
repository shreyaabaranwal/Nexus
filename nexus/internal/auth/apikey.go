package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// APIKey represents a key record as stored in the database.
// We never store the plaintext key — only its hash.
type APIKey struct {
	ID             string
	TenantID       string
	OrganizationID string // links to organization.Organization.ID — the real
	                       // multi-tenancy boundary; TenantID is being phased
	                       // out in favor of this, kept for backward compat
	                       // with existing rows until a migration backfills it.
	KeyHash        string
	Role           Role
	CreatedAt      time.Time
	LastUsedAt     *time.Time
	Revoked        bool
}

// Store is the persistence interface apikey.go depends on. It's an
// interface, not a concrete Postgres type, so this package stays
// testable without a real DB and doesn't hard-couple auth to storage.
type Store interface {
	GetAPIKeyByHash(ctx context.Context, hash string) (APIKey, error)
	CreateAPIKey(ctx context.Context, key APIKey) error
	TouchLastUsed(ctx context.Context, id string, t time.Time) error
	RevokeAPIKey(ctx context.Context, id string) error
}

var ErrInvalidKey = errors.New("invalid or revoked api key")

// GenerateAPIKey creates a new random key. Returns the plaintext (shown to
// the user exactly once) and its hash (what actually gets stored). If we
// ever need to show the key to the user again, we can't — that's by
// design. Losing it means generating a new one, same as GitHub/Stripe keys.
func GenerateAPIKey() (plaintext string, hash string, err error) {
	raw := make([]byte, 32) // 256 bits of entropy
	if _, err := rand.Read(raw); err != nil {
		return "", "", fmt.Errorf("failed to generate random key: %w", err)
	}

	// prefix makes keys greppable/identifiable in logs (like "sk-" for OpenAI,
	// "ghp_" for GitHub) without revealing anything about the key itself
	plaintext = "nx_" + base64.RawURLEncoding.EncodeToString(raw)
	hash = HashKey(plaintext)
	return plaintext, hash, nil
}

// HashKey deterministically hashes a plaintext key. Same input always
// produces the same output, which is what lets us look keys up by hash
// directly in the DB instead of scanning and comparing every row.
func HashKey(plaintext string) string {
	sum := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(sum[:])
}

// Verify checks a plaintext key against the store and returns the
// associated APIKey record if valid. This is the function that will get
// called on every single incoming request, so it stays minimal:
// one hash computation, one indexed DB lookup, one revoked check.
func Verify(ctx context.Context, store Store, plaintext string) (APIKey, error) {
	hash := HashKey(plaintext)

	key, err := store.GetAPIKeyByHash(ctx, hash)
	if err != nil {
		return APIKey{}, ErrInvalidKey
	}

	if key.Revoked {
		return APIKey{}, ErrInvalidKey
	}

	// best-effort — a failed touch shouldn't fail the auth check itself
	_ = store.TouchLastUsed(ctx, key.ID, time.Now())

	return key, nil
}
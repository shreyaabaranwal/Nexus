package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DB wraps a pgx connection pool. A pool, not a single connection,
// because NEXUS will have concurrent requests hitting Postgres
// simultaneously (auth lookups, session writes) — a pool handles that
// without every caller manually managing connection lifecycle.
type DB struct {
	Pool *pgxpool.Pool
}

// Connect opens a pool against the given DSN (e.g.
// "postgres://nexus:nexus@localhost:5432/nexus"). Called once at
// startup in cmd/ambassador/main.go, then the *DB is passed down to
// whatever needs storage — not re-opened per request.
func Connect(ctx context.Context, dsn string) (*DB, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to create postgres pool: %w", err)
	}

	// Ping immediately rather than waiting for the first real query to
	// fail — a bad DSN or unreachable DB should surface at startup, not
	// as a mysterious error on someone's first API request.
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping postgres: %w", err)
	}

	return &DB{Pool: pool}, nil
}

// Close releases all pooled connections. Call this on graceful shutdown.
func (db *DB) Close() {
	db.Pool.Close()
}
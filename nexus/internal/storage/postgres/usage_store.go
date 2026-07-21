package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/shreyaabaranwal/nexus/internal/billing"
)

type UsageStore struct {
	db *DB
}

func NewUsageStore(db *DB) *UsageStore {
	return &UsageStore{db: db}
}

func (s *UsageStore) Record(ctx context.Context, rec billing.UsageRecord) error {
	_, err := s.db.Pool.Exec(ctx, `
		INSERT INTO usage_records (id, tenant_id, workspace_id, job_id, duration_ms, cpu_seconds, exit_code, recorded_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, rec.ID, rec.TenantID, rec.WorkspaceID, rec.JobID, rec.DurationMS, rec.CPUSeconds, rec.ExitCode, rec.RecordedAt)
	if err != nil {
		return fmt.Errorf("failed to record usage: %w", err)
	}
	return nil
}

func (s *UsageStore) TotalDurationMS(ctx context.Context, tenantID string, since time.Time) (int64, error) {
	row := s.db.Pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(duration_ms), 0)
		FROM usage_records
		WHERE tenant_id = $1 AND recorded_at >= $2
	`, tenantID, since)

	var total int64
	if err := row.Scan(&total); err != nil {
		return 0, fmt.Errorf("failed to sum usage: %w", err)
	}
	return total, nil
}

func (s *UsageStore) TotalCPUSeconds(ctx context.Context, tenantID string, since time.Time) (float64, error) {
	row := s.db.Pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(cpu_seconds), 0)
		FROM usage_records
		WHERE tenant_id = $1 AND recorded_at >= $2
	`, tenantID, since)

	var total float64
	if err := row.Scan(&total); err != nil {
		return 0, fmt.Errorf("failed to sum cpu seconds: %w", err)
	}
	return total, nil
}

func (s *UsageStore) CountJobs(ctx context.Context, tenantID string, since time.Time) (int64, error) {
	row := s.db.Pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM usage_records
		WHERE tenant_id = $1 AND recorded_at >= $2
	`, tenantID, since)

	var count int64
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("failed to count jobs: %w", err)
	}
	return count, nil
}
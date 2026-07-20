package billing

import (
	"context"
	"time"
)

// UsageRecord captures one job execution's resource consumption. Note
// DurationMS is wall-clock time, not measured CPU time — NEXUS doesn't
// currently read Docker's cgroup CPU stats, so this is a proxy metric.
// Good enough for early-stage usage-based pricing on short sandboxed
// jobs; a real CPU-seconds figure would need ContainerStats() wired
// into JobRunner.Run, which is a documented follow-up, not done here.
type UsageRecord struct {
	ID          string
	TenantID    string
	WorkspaceID string
	JobID       string
	DurationMS  int64
	ExitCode    int
	RecordedAt  time.Time
}

// Store persists usage records and answers aggregate queries over
// them. Kept as its own interface (not bolted onto workspace.Store or
// auth.Store) because usage data has a fundamentally different access
// pattern — write-once, read-as-aggregates — from the rest of the
// system's CRUD-style stores.
type Store interface {
	Record(ctx context.Context, rec UsageRecord) error
	TotalDurationMS(ctx context.Context, tenantID string, since time.Time) (int64, error)
	CountJobs(ctx context.Context, tenantID string, since time.Time) (int64, error)
}
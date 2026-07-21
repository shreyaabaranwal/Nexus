package billing

import (
	"context"
	"time"
)

// UsageRecord captures one job execution's resource consumption.
// DurationMS is wall-clock time (kept for reference/debugging).
// CPUSeconds is the real measured CPU time from Docker's cgroup stats
// (see runtime/exec/job_runner.go's getCPUNanos) — this is what billing
// should actually charge against, since a job can run for 5 wall-clock
// seconds while only consuming 0.1 CPU-seconds if it's mostly idle/IO.
type UsageRecord struct {
	ID          string
	TenantID    string
	WorkspaceID string
	JobID       string
	DurationMS  int64
	CPUSeconds  float64
	ExitCode    int
	RecordedAt  time.Time
}

type Store interface {
	Record(ctx context.Context, rec UsageRecord) error
	TotalDurationMS(ctx context.Context, tenantID string, since time.Time) (int64, error)
	TotalCPUSeconds(ctx context.Context, tenantID string, since time.Time) (float64, error)
	CountJobs(ctx context.Context, tenantID string, since time.Time) (int64, error)
}
package coordinator

import (
	"context"
	"log"
	"time"

	"github.com/shreyaabaranwal/nexus/internal/billing"
	"github.com/shreyaabaranwal/nexus/internal/metrics"
	"github.com/shreyaabaranwal/nexus/internal/policy"
	"github.com/shreyaabaranwal/nexus/internal/runtime/exec"
	"github.com/shreyaabaranwal/nexus/internal/runtime/pool"
	"github.com/shreyaabaranwal/nexus/internal/tracing"
)

// Dispatcher is a single worker's consume loop: pop a task, validate it
// against policy, run it in a sandboxed container, then ack or retry
// based on the outcome. Multiple Dispatchers can run concurrently
// against the same Queue — Redis's BRPOPLPUSH makes that safe, since
// each task is only ever delivered to one popper.
type Dispatcher struct {
	Queue  *Queue
	Retry  *RetryPolicy
	Pool   *pool.Manager
	Runner *exec.JobRunner
	Policy policy.Policy
	Usage  billing.Store
}

// Run blocks forever, consuming tasks until ctx is cancelled. Intended
// to be launched with `go dispatcher.Run(ctx)` — one goroutine per
// worker, same shape as any long-running consumer loop.
func (d *Dispatcher) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			log.Println("dispatcher shutting down")
			return
		default:
		}

		task, err := d.Queue.Pop(ctx, 5*time.Second)
		if err != nil {
			log.Printf("dispatcher: queue pop error: %v", err)
			continue
		}
		if task == nil {
			continue // timeout, no task waiting — loop back and poll again
		}

		d.process(ctx, *task)
	}
}

// RunPromoter periodically checks the delayed set for due retries and
// moves them into the pending list. Runs as a separate goroutine
// alongside Run — intended to be launched with
// `go dispatcher.RunPromoter(ctx)` once per coordinator process, not
// once per worker (unlike Run, which can have multiple concurrent
// instances). This is what replaces the old blocking time.Sleep retry
// approach: a retry's backoff is just sitting in Redis's delayed set
// until this loop's next tick picks it up, so no worker goroutine is
// ever occupied just waiting out a backoff period.
func (d *Dispatcher) RunPromoter(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("retry promoter shutting down")
			return
		case <-ticker.C:
			promoted, err := d.Queue.PromoteDueDelayed(ctx)
			if err != nil {
				log.Printf("promoter: failed to check delayed tasks: %v", err)
				continue
			}
			if promoted > 0 {
				log.Printf("promoter: promoted %d delayed task(s) to pending", promoted)
			}
		}
	}
}

// process runs exactly one task end-to-end. Policy is checked BEFORE
// touching the runtime — same principle as the /jobs HTTP handler in
// Phase 3: a task the policy rejects should never cost a container
// acquisition, whether it arrived via HTTP or via the coordinator.
func (d *Dispatcher) process(ctx context.Context, task QueuedTask) {
	ctx, span := tracing.Tracer("nexus-coordinator").Start(ctx, "process_task")
	defer span.End()

	if err := policy.ValidateCommand(d.Policy, task.Command); err != nil {
		log.Printf("dispatcher: task %s rejected by policy: %v", task.TaskID, err)
		metrics.PolicyDenials.Inc()
		metrics.JobExecutions.WithLabelValues("policy_denied").Inc()
		_ = d.Queue.Ack(ctx, task)
		return
	}

	execCtx, cancel := context.WithTimeout(ctx, time.Duration(d.Policy.MaxExecTimeS)*time.Second)
	defer cancel()

	container, err := d.Pool.Acquire(execCtx)
	if err != nil {
		log.Printf("dispatcher: failed to acquire container for task %s: %v", task.TaskID, err)
		metrics.JobExecutions.WithLabelValues("failed").Inc()
		if retryErr := d.Retry.HandleFailure(ctx, task, err); retryErr != nil {
			log.Printf("dispatcher: retry handling failed: %v", retryErr)
		}
		return
	}
	defer d.Pool.Release(context.Background(), container)

	result, err := d.Runner.Run(execCtx, container, exec.Job{
		ID:          task.TaskID,
		Command:     task.Command,
		TimeoutSecs: d.Policy.MaxExecTimeS,
	})
	if err != nil {
		log.Printf("dispatcher: task %s execution failed: %v", task.TaskID, err)
		metrics.JobExecutions.WithLabelValues("failed").Inc()
		if retryErr := d.Retry.HandleFailure(ctx, task, err); retryErr != nil {
			log.Printf("dispatcher: retry handling failed: %v", retryErr)
		}
		return
	}

	log.Printf("dispatcher: task %s completed — exit_code=%d duration_ms=%d", task.TaskID, result.ExitCode, result.DurationMS)
	metrics.JobExecutions.WithLabelValues("success").Inc()
	metrics.JobDuration.Observe(float64(result.DurationMS) / 1000.0)

	if err := d.Usage.Record(ctx, billing.UsageRecord{
		ID:          task.TaskID,
		TenantID:    task.TenantID,
		WorkspaceID: task.WorkspaceID,
		JobID:       task.TaskID,
		DurationMS:  result.DurationMS,
		CPUSeconds:  result.CPUSeconds,
		ExitCode:    result.ExitCode,
		RecordedAt:  time.Now(),
	}); err != nil {
		log.Printf("dispatcher: failed to record usage for task %s: %v", task.TaskID, err)
	}

	_ = d.Queue.Ack(ctx, task)
}
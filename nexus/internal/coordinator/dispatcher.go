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

type Dispatcher struct {
	Queue  *Queue
	Retry  *RetryPolicy
	Pool   *pool.Manager
	Runner *exec.JobRunner
	Policy policy.Policy
	Usage  billing.Store
}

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
			continue
		}

		d.process(ctx, *task)
	}
}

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
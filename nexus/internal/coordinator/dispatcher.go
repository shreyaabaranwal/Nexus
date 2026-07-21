package coordinator

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"
	"time"

	"github.com/shreyaabaranwal/nexus/internal/agent"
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
	Policy policy.Policy // fallback policy, used when a task's AgentType is unrecognized
	Usage  billing.Store
	Agents *agent.Registry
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

// process runs exactly one task end-to-end. The policy used to
// validate/constrain this task comes from the agent registry, keyed by
// the task's AgentType — a data-agent task and a code-agent task are
// no longer validated against the same policy just because they came
// from the same DAG. Falls back to d.Policy for unrecognized agent
// types (see agent.Registry.Resolve's reasoning).
func (d *Dispatcher) process(ctx context.Context, task QueuedTask) {
	ctx, span := tracing.Tracer("nexus-coordinator").Start(ctx, "process_task")
	defer span.End()

	taskPolicy := d.Policy
	if d.Agents != nil {
		taskPolicy = d.Agents.Resolve(agent.Type(task.AgentType), d.Policy)
	}

	if err := policy.ValidateCommand(taskPolicy, task.Command); err != nil {
		log.Printf("dispatcher: task %s (agent=%s) rejected by policy: %v", task.TaskID, task.AgentType, err)
		metrics.PolicyDenials.Inc()
		metrics.JobExecutions.WithLabelValues("policy_denied").Inc()
		_ = d.Queue.Ack(ctx, task)
		return
	}

	execCtx, cancel := context.WithTimeout(ctx, time.Duration(taskPolicy.MaxExecTimeS)*time.Second)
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
		TimeoutSecs: taskPolicy.MaxExecTimeS,
	})
	if err != nil {
		log.Printf("dispatcher: task %s execution failed: %v", task.TaskID, err)
		metrics.JobExecutions.WithLabelValues("failed").Inc()
		if retryErr := d.Retry.HandleFailure(ctx, task, err); retryErr != nil {
			log.Printf("dispatcher: retry handling failed: %v", retryErr)
		}
		return
	}

	log.Printf("dispatcher: task %s (agent=%s) completed — exit_code=%d duration_ms=%d", task.TaskID, task.AgentType, result.ExitCode, result.DurationMS)
	metrics.JobExecutions.WithLabelValues("success").Inc()
	metrics.JobDuration.Observe(float64(result.DurationMS) / 1000.0)

	// NOTE: uses a freshly generated ID here, not task.TaskID — usage_records.id
	// is a primary key, and task.TaskID is caller-supplied (from whoever
	// pushed the task onto the queue). Reusing it directly caused a real
	// duplicate-key failure during testing when a task ID was reused
	// across two pushes. generateUsageID() guarantees a unique row every
	// time regardless of what the caller chose for TaskID.
	if err := d.Usage.Record(ctx, billing.UsageRecord{
		ID:          generateUsageID(),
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

func generateUsageID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "usage_unknown"
	}
	return "usage_" + hex.EncodeToString(b)
}
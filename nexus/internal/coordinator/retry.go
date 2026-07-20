package coordinator

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	maxAttempts       = 3
	deadLetterListKey = "nexus:jobs:dead_letter"
)

// RetryPolicy decides what happens to a task after it fails: retry
// with backoff, or give up and move it to the dead-letter list. Kept
// as its own type (not inlined in dispatcher.go) so the backoff curve
// and attempt ceiling are one clearly-testable unit, not buried inside
// the consume loop's control flow.
type RetryPolicy struct {
	queue *Queue
	rdb   *redis.Client
}

func NewRetryPolicy(queue *Queue, rdb *redis.Client) *RetryPolicy {
	return &RetryPolicy{queue: queue, rdb: rdb}
}

// backoffDuration grows exponentially with attempt number — 1s, 2s, 4s
// — so a transient failure (e.g. a momentary Docker daemon hiccup)
// gets retried quickly, while a task that keeps failing backs off
// instead of hammering the runtime repeatedly.
func backoffDuration(attempt int) time.Duration {
	seconds := 1 << attempt // 1, 2, 4, 8...
	return time.Duration(seconds) * time.Second
}

// HandleFailure decides the task's fate after a failed execution.
// Acks the old attempt out of "processing" either way — it's either
// being requeued as a new attempt, or permanently retired to the dead
// letter list, but it must not remain in "processing" in either case.
func (r *RetryPolicy) HandleFailure(ctx context.Context, task QueuedTask, execErr error) error {
	if err := r.queue.Ack(ctx, task); err != nil {
		return fmt.Errorf("failed to ack failed task before retry decision: %w", err)
	}

	if task.Attempt >= maxAttempts {
		return r.moveToDeadLetter(ctx, task, execErr)
	}

	// Sleeping inline here (rather than a delayed-queue mechanism) is a
	// deliberate simplicity trade-off for now — it blocks the worker
	// goroutine handling this specific task for the backoff duration,
	// which is fine at NEXUS's current scale (a handful of workers) but
	// would need a proper delayed-queue (e.g. Redis sorted set scored by
	// ready-time) before this scales to many concurrent workers.
	time.Sleep(backoffDuration(task.Attempt))

	task.Attempt++
	return r.queue.Push(ctx, task)
}

func (r *RetryPolicy) moveToDeadLetter(ctx context.Context, task QueuedTask, execErr error) error {
	record := struct {
		QueuedTask
		FinalError string    `json:"final_error"`
		FailedAt   time.Time `json:"failed_at"`
	}{
		QueuedTask: task,
		FinalError: execErr.Error(),
		FailedAt:   time.Now(),
	}

	data, err := json.Marshal(record)
	if err != nil {
		return fmt.Errorf("failed to marshal dead-letter record: %w", err)
	}

	return r.rdb.LPush(ctx, deadLetterListKey, data).Err()
}
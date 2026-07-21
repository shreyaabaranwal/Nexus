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

type RetryPolicy struct {
	queue *Queue
	rdb   *redis.Client
}

func NewRetryPolicy(queue *Queue, rdb *redis.Client) *RetryPolicy {
	return &RetryPolicy{queue: queue, rdb: rdb}
}

func backoffDuration(attempt int) time.Duration {
	seconds := 1 << attempt
	return time.Duration(seconds) * time.Second
}

// HandleFailure decides the task's fate after a failed execution.
// CHANGED: retries are now scheduled via PushDelayed (a Redis sorted
// set) instead of blocking this goroutine with time.Sleep. That
// previous version tied up an entire worker for the whole backoff
// duration — under load, retrying tasks would starve the pool of
// workers available for new, unrelated tasks. Scheduling into Redis
// and letting a separate promoter loop pick it back up means this
// function returns immediately regardless of backoff length.
func (r *RetryPolicy) HandleFailure(ctx context.Context, task QueuedTask, execErr error) error {
	if err := r.queue.Ack(ctx, task); err != nil {
		return fmt.Errorf("failed to ack failed task before retry decision: %w", err)
	}

	if task.Attempt >= maxAttempts {
		return r.moveToDeadLetter(ctx, task, execErr)
	}

	readyAt := time.Now().Add(backoffDuration(task.Attempt))
	task.Attempt++

	if err := r.queue.PushDelayed(ctx, task, readyAt); err != nil {
		return fmt.Errorf("failed to schedule retry: %w", err)
	}
	return nil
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
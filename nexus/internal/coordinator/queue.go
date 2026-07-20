package coordinator

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	pendingListKey    = "nexus:jobs:pending"
	processingListKey = "nexus:jobs:processing"
)

// QueuedTask is what actually goes into Redis — a single DAG node plus
// enough context (workspace, tenant) for a worker to execute it without
// needing to re-fetch the whole DAG from anywhere else.
type QueuedTask struct {
	TaskID      string   `json:"task_id"`
	WorkspaceID string   `json:"workspace_id"`
	TenantID    string   `json:"tenant_id"`
	AgentType   string   `json:"agent_type"`
	Command     []string `json:"command"`
	Attempt     int      `json:"attempt"`
}

// Queue wraps Redis lists to behave like a reliable work queue. Two
// lists, not one, because a plain LPUSH/RPOP queue loses a task the
// instant a worker crashes mid-processing — BRPOPLPUSH atomically moves
// a task into "processing" as it's picked up, so a crashed worker's
// tasks are still sitting in "processing" and can be recovered instead
// of silently vanishing.
type Queue struct {
	rdb *redis.Client
}

func NewQueue(rdb *redis.Client) *Queue {
	return &Queue{rdb: rdb}
}

// Push adds a task to the pending queue. LPUSH (not RPUSH) so that
// combined with BRPOPLPUSH's RPOP-from-the-right-side semantics, this
// behaves as FIFO — first task pushed is the first one popped.
func (q *Queue) Push(ctx context.Context, task QueuedTask) error {
	data, err := json.Marshal(task)
	if err != nil {
		return fmt.Errorf("failed to marshal task: %w", err)
	}

	if err := q.rdb.LPush(ctx, pendingListKey, data).Err(); err != nil {
		return fmt.Errorf("failed to push task to queue: %w", err)
	}
	return nil
}

// Pop blocks (up to timeout) waiting for a task, then atomically moves
// it from pending into processing before returning it — the task isn't
// considered "delivered" until the caller explicitly calls Ack.
func (q *Queue) Pop(ctx context.Context, timeout time.Duration) (*QueuedTask, error) {
	result, err := q.rdb.BRPopLPush(ctx, pendingListKey, processingListKey, timeout).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // timeout, no task available — not an error
		}
		return nil, fmt.Errorf("failed to pop task from queue: %w", err)
	}

	var task QueuedTask
	if err := json.Unmarshal([]byte(result), &task); err != nil {
		return nil, fmt.Errorf("failed to unmarshal task: %w", err)
	}
	return &task, nil
}

// Ack removes a completed task from the processing list. Must be
// called after successful execution — a task left in "processing"
// forever is exactly the kind of leak reconciler-style logic would
// need to clean up (see retry.go for how NEXUS handles this instead).
func (q *Queue) Ack(ctx context.Context, task QueuedTask) error {
	data, err := json.Marshal(task)
	if err != nil {
		return fmt.Errorf("failed to marshal task for ack: %w", err)
	}
	return q.rdb.LRem(ctx, processingListKey, 1, data).Err()
}
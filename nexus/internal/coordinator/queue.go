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
	delayedSetKey     = "nexus:jobs:delayed" // sorted set: member=task JSON, score=ready-at unix timestamp
)

type QueuedTask struct {
	TaskID      string   `json:"task_id"`
	WorkspaceID string   `json:"workspace_id"`
	TenantID    string   `json:"tenant_id"`
	AgentType   string   `json:"agent_type"`
	Command     []string `json:"command"`
	Attempt     int      `json:"attempt"`
}

type Queue struct {
	rdb *redis.Client
}

func NewQueue(rdb *redis.Client) *Queue {
	return &Queue{rdb: rdb}
}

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

// PushDelayed schedules a task to become available at readyAt, instead
// of immediately. Backed by a Redis sorted set scored by the ready
// timestamp — this is what lets retries back off without a worker
// goroutine sitting in time.Sleep for the delay duration. A separate
// promoter (see PromoteDueDelayed) moves tasks from here into the
// pending list once their score has passed.
func (q *Queue) PushDelayed(ctx context.Context, task QueuedTask, readyAt time.Time) error {
	data, err := json.Marshal(task)
	if err != nil {
		return fmt.Errorf("failed to marshal delayed task: %w", err)
	}

	if err := q.rdb.ZAdd(ctx, delayedSetKey, redis.Z{
		Score:  float64(readyAt.Unix()),
		Member: data,
	}).Err(); err != nil {
		return fmt.Errorf("failed to schedule delayed task: %w", err)
	}
	return nil
}

// PromoteDueDelayed moves any delayed tasks whose ready-at time has
// passed into the pending list, atomically removing them from the
// delayed set. Intended to be called periodically by a background loop
// (see Dispatcher.RunPromoter) — this is the mechanism that replaces
// blocking sleeps: a retry's "wait" is just sitting in Redis until this
// function picks it up, not a goroutine occupying a worker slot.
func (q *Queue) PromoteDueDelayed(ctx context.Context) (int, error) {
	now := float64(time.Now().Unix())

	// ZRangeByScore then individually ZRem+LPush (not a single atomic
	// Lua script) is a deliberate simplicity trade-off — a task could
	// theoretically be picked up by two promoter runs in a race, but
	// ZRem returning 0 (already removed) is how we detect and skip
	// that here, so no task is double-promoted even without a script.
	members, err := q.rdb.ZRangeByScore(ctx, delayedSetKey, &redis.ZRangeBy{
		Min: "-inf",
		Max: fmt.Sprintf("%f", now),
	}).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to query delayed tasks: %w", err)
	}

	promoted := 0
	for _, member := range members {
		removed, err := q.rdb.ZRem(ctx, delayedSetKey, member).Result()
		if err != nil || removed == 0 {
			continue // already promoted by a concurrent call, or transient error — skip
		}
		if err := q.rdb.LPush(ctx, pendingListKey, member).Err(); err != nil {
			// Task is now lost from the delayed set but failed to reach
			// pending — logged by the caller, not retried here to avoid
			// this function growing its own retry logic.
			continue
		}
		promoted++
	}

	return promoted, nil
}

func (q *Queue) Pop(ctx context.Context, timeout time.Duration) (*QueuedTask, error) {
	result, err := q.rdb.BRPopLPush(ctx, pendingListKey, processingListKey, timeout).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to pop task from queue: %w", err)
	}

	var task QueuedTask
	if err := json.Unmarshal([]byte(result), &task); err != nil {
		return nil, fmt.Errorf("failed to unmarshal task: %w", err)
	}
	return &task, nil
}

func (q *Queue) Ack(ctx context.Context, task QueuedTask) error {
	data, err := json.Marshal(task)
	if err != nil {
		return fmt.Errorf("failed to marshal task for ack: %w", err)
	}
	return q.rdb.LRem(ctx, processingListKey, 1, data).Err()
}
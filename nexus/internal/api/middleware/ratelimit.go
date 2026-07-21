package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

// RateLimiter enforces per-API-key request limits using Redis as the
// shared counter store. Switched from an in-memory map (previous
// version) because in-memory state is per-process — with multiple
// ambassador replicas behind a load balancer, each replica would
// enforce its own independent quota, letting a client effectively
// multiply their allowed rate by the number of replicas. Redis gives
// all replicas one shared view of each key's usage.
type RateLimiter struct {
	rdb      *redis.Client
	rate     int           // max requests allowed per window
	window   time.Duration // window size
}

func NewRateLimiter(rdb *redis.Client, ratePerWindow int, window time.Duration) *RateLimiter {
	return &RateLimiter{rdb: rdb, rate: ratePerWindow, window: window}
}

// allow implements a fixed-window counter via Redis INCR + EXPIRE.
// This trades away the smoothness of the old in-memory token bucket
// (which refilled continuously) for something that's actually safe to
// share across processes: INCR is atomic in Redis, so concurrent
// requests from different ambassador replicas can't race past each
// other the way two separate in-memory counters could.
//
// Fixed-window has a known edge case (a client can burst up to 2x rate
// right at a window boundary) — acceptable here since the previous
// implementation's per-process isolation was a strictly worse problem
// (unbounded multiplication by replica count, not just a 2x boundary
// burst).
func (rl *RateLimiter) allow(ctx context.Context, key string) (bool, error) {
	redisKey := fmt.Sprintf("nexus:ratelimit:%s", key)

	count, err := rl.rdb.Incr(ctx, redisKey).Result()
	if err != nil {
		return false, fmt.Errorf("rate limiter redis error: %w", err)
	}

	if count == 1 {
		// first request in this window — set the expiry now so the
		// window actually resets after `window` duration
		if err := rl.rdb.Expire(ctx, redisKey, rl.window).Err(); err != nil {
			return false, fmt.Errorf("rate limiter failed to set expiry: %w", err)
		}
	}

	return count <= int64(rl.rate), nil
}

func (rl *RateLimiter) RateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key, ok := APIKeyFromContext(r.Context())
		if !ok {
			http.Error(w, `{"error":"rate limiter requires authenticated request"}`, http.StatusInternalServerError)
			return
		}

		allowed, err := rl.allow(r.Context(), key.ID)
		if err != nil {
			// Fail OPEN on a Redis outage, not closed — a rate limiter
			// backend being down should degrade to "unrestricted" rather
			// than taking down the entire API. This is a deliberate
			// trade-off: availability over strict enforcement during an
			// infra incident.
			next.ServeHTTP(w, r)
			return
		}

		if !allowed {
			w.Header().Set("Retry-After", fmt.Sprintf("%d", int(rl.window.Seconds())))
			http.Error(w, `{"error":"rate limit exceeded"}`, http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}
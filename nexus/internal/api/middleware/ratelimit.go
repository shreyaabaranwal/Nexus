package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/shreyaabaranwal/nexus/internal/auth"
)

// bucket tracks one API key's token count. Tokens refill continuously
// over time rather than resetting all at once every N seconds — a hard
// reset lets a client burst its entire quota right at the reset boundary
// twice in a row; continuous refill smooths that out.
type bucket struct {
	tokens     float64
	lastRefill time.Time
}

// RateLimiter holds one bucket per API key in memory. This is
// single-instance only — if NEXUS ever runs multiple API replicas,
// this needs to move to Redis (INCR + EXPIRE) so limits are shared
// across instances instead of each replica enforcing its own quota.
type RateLimiter struct {
	mu       sync.Mutex
	buckets  map[string]*bucket
	rate     float64 // tokens added per second
	capacity float64 // max tokens a bucket can hold (burst allowance)
}

// NewRateLimiter creates a limiter. ratePerSecond is the sustained
// request rate; burst is how many requests can fire immediately before
// throttling kicks in (e.g. a client that's been idle for a while).
func NewRateLimiter(ratePerSecond float64, burst int) *RateLimiter {
	return &RateLimiter{
		buckets:  make(map[string]*bucket),
		rate:     ratePerSecond,
		capacity: float64(burst),
	}
}

// allow checks and consumes one token for the given key. Locking the
// entire limiter (not per-bucket) is a deliberate simplicity trade-off —
// at NEXUS's current scale this map access is microseconds, not a
// bottleneck worth the complexity of per-key locks yet.
func (rl *RateLimiter) allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	b, ok := rl.buckets[key]
	if !ok {
		b = &bucket{tokens: rl.capacity, lastRefill: time.Now()}
		rl.buckets[key] = b
	}

	now := time.Now()
	elapsed := now.Sub(b.lastRefill).Seconds()
	b.tokens += elapsed * rl.rate
	if b.tokens > rl.capacity {
		b.tokens = rl.capacity
	}
	b.lastRefill = now

	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// RateLimit returns middleware that enforces the limiter per
// authenticated API key. It MUST run after Auth — it reads the key
// from context rather than the raw header, so throttling is tied to
// the verified tenant, not a spoofable header value.
func (rl *RateLimiter) RateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key, ok := APIKeyFromContext(r.Context())
		if !ok {
			// Auth didn't run first, or this route is unauthenticated —
			// either way, rate-limiting without an identity to key on
			// doesn't make sense, so we fail closed here too.
			http.Error(w, `{"error":"rate limiter requires authenticated request"}`, http.StatusInternalServerError)
			return
		}

		if !rl.allow(key.ID) {
			w.Header().Set("Retry-After", "1")
			http.Error(w, `{"error":"rate limit exceeded"}`, http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r.WithContext(r.Context()))
	})
}

var _ auth.APIKey // keeps the auth import intentional/documented if unused elsewhere
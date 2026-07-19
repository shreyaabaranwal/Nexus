package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
)

// contextKey is a private type so this package's context keys can never
// collide with keys set by other packages — a plain string key like
// "request_id" could accidentally be overwritten by unrelated code.
type contextKey string

const requestIDKey contextKey = "request_id"

// RequestID is HTTP middleware that stamps every request with a unique
// ID before it reaches any handler. This has to run first, ahead of
// auth and rate-limiting, so that even a rejected/unauthenticated
// request still gets logged with a traceable ID.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := generateRequestID()

		// echo it back as a response header — lets a client or curl
		// correlate their request with server-side logs directly
		w.Header().Set("X-Request-ID", id)

		ctx := context.WithValue(r.Context(), requestIDKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// FromContext retrieves the request ID anywhere downstream — handlers,
// other middleware, error logging — without needing it passed as an
// explicit function argument through every layer.
func FromContext(ctx context.Context) string {
	id, ok := ctx.Value(requestIDKey).(string)
	if !ok {
		return ""
	}
	return id
}

func generateRequestID() string {
	b := make([]byte, 8) // 16 hex chars — short enough to read in logs
	if _, err := rand.Read(b); err != nil {
		return "unknown"
	}
	return hex.EncodeToString(b)
}
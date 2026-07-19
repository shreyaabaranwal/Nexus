package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/shreyaabaranwal/nexus/internal/auth"
)

// authContextKey mirrors the private-type pattern from requestid.go —
// same reasoning: prevents accidental key collisions across packages.
type authContextKey string

const apiKeyContextKey authContextKey = "api_key"

// Auth returns middleware that verifies the caller's API key against the
// given store. It's a function that returns middleware (not middleware
// itself) so the store can be injected once at server startup, instead
// of every handler needing its own reference to it.
func Auth(store auth.Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			plaintext := extractBearerToken(r)
			if plaintext == "" {
				http.Error(w, `{"error":"missing or malformed authorization header"}`, http.StatusUnauthorized)
				return
			}

			key, err := auth.Verify(r.Context(), store, plaintext)
			if err != nil {
				http.Error(w, `{"error":"invalid or revoked api key"}`, http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), apiKeyContextKey, key)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// APIKeyFromContext lets downstream handlers/middleware (like rbac
// checks) retrieve the authenticated caller's key record — including
// its Role and TenantID — without re-verifying it.
func APIKeyFromContext(ctx context.Context) (auth.APIKey, bool) {
	key, ok := ctx.Value(apiKeyContextKey).(auth.APIKey)
	return key, ok
}

// extractBearerToken pulls the key out of "Authorization: Bearer nx_...".
// Any other format (missing header, wrong scheme, empty token) returns
// "" and lets the caller above handle the single unauthorized response.
func extractBearerToken(r *http.Request) string {
	header := r.Header.Get("Authorization")
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return ""
	}
	return strings.TrimPrefix(header, prefix)
}
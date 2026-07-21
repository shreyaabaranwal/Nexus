package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/shreyaabaranwal/nexus/internal/auth"
)

type authContextKey string

const apiKeyContextKey authContextKey = "api_key"

// Auth accepts EITHER an API key OR a JWT session token in the
// Authorization header — both resolve to the same context shape
// (auth.APIKey) so downstream handlers don't need to know or care
// which auth mechanism the caller used. A JWT is converted into a
// synthetic APIKey value (no real DB row backs it) purely so
// RBAC checks (auth.Require) and TenantID/OrganizationID lookups work
// identically regardless of auth method. This does mean a JWT-derived
// "APIKey" has no ID that maps to a real api_keys row — audit logging
// on JWT-authenticated requests will show a synthetic actor ID, a
// known limitation worth revisiting if audit trails need to
// distinguish user-originated vs key-originated actions more precisely.
func Auth(store auth.Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := extractBearerToken(r)
			if token == "" {
				http.Error(w, `{"error":"missing or malformed authorization header"}`, http.StatusUnauthorized)
				return
			}

			// API keys always start with "nx_" (see auth.GenerateAPIKey) —
			// JWTs are three dot-separated base64 segments and never start
			// with that prefix, so this is an unambiguous way to route to
			// the right verification path without trying one and falling
			// back to the other.
			if strings.HasPrefix(token, "nx_") {
				key, err := auth.Verify(r.Context(), store, token)
				if err != nil {
					http.Error(w, `{"error":"invalid or revoked api key"}`, http.StatusUnauthorized)
					return
				}
				ctx := context.WithValue(r.Context(), apiKeyContextKey, key)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			claims, err := auth.VerifySessionToken(token)
			if err != nil {
				http.Error(w, `{"error":"invalid or expired session token"}`, http.StatusUnauthorized)
				return
			}

			syntheticKey := auth.APIKey{
				ID:             "user_session:" + claims.UserID,
				TenantID:       claims.OrganizationID,
				OrganizationID: claims.OrganizationID,
				Role:           auth.Role(claims.Role),
			}
			ctx := context.WithValue(r.Context(), apiKeyContextKey, syntheticKey)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func APIKeyFromContext(ctx context.Context) (auth.APIKey, bool) {
	key, ok := ctx.Value(apiKeyContextKey).(auth.APIKey)
	return key, ok
}

func extractBearerToken(r *http.Request) string {
	header := r.Header.Get("Authorization")
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return ""
	}
	return strings.TrimPrefix(header, prefix)
}
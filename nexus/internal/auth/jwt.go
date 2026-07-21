package auth

import (
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// jwtSecret is read from an environment variable so it's never
// hardcoded in source. Falls back to a fixed dev-only value if unset —
// clearly NOT safe for production (anyone with the source code could
// forge tokens), but lets the server start and JWTs work out of the
// box for local development without requiring env setup first. A real
// deployment MUST set NEXUS_JWT_SECRET to something random and long.
func jwtSecret() []byte {
	if s := os.Getenv("NEXUS_JWT_SECRET"); s != "" {
		return []byte(s)
	}
	return []byte("dev-only-insecure-secret-do-not-use-in-production")
}

type SessionClaims struct {
	UserID         string `json:"user_id"`
	OrganizationID string `json:"organization_id"`
	Role           string `json:"role"`
	jwt.RegisteredClaims
}

// IssueSessionToken creates a JWT valid for 24 hours. Short-ish
// lifetime (not 30 days) is deliberate — there's no refresh-token flow
// yet, so a stolen token is only useful for a day, not indefinitely. A
// real login system would add refresh tokens; this is documented as a
// known simplification, not silently glossed over.
func IssueSessionToken(userID, organizationID string, role Role) (string, error) {
	claims := SessionClaims{
		UserID:         userID,
		OrganizationID: organizationID,
		Role:           string(role),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(jwtSecret())
	if err != nil {
		return "", fmt.Errorf("failed to sign session token: %w", err)
	}
	return signed, nil
}

// VerifySessionToken parses and validates a JWT, returning its claims
// if valid. Rejects expired tokens and tokens signed with a different
// secret (i.e. forged tokens) — jwt.ParseWithClaims handles both via
// its signature and expiry checks internally.
func VerifySessionToken(tokenString string) (*SessionClaims, error) {
	claims := &SessionClaims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		return jwtSecret(), nil
	})
	if err != nil {
		return nil, fmt.Errorf("invalid session token: %w", err)
	}
	if !token.Valid {
		return nil, fmt.Errorf("session token is not valid")
	}

	return claims, nil
}
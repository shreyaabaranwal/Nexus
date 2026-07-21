package user

import (
	"context"
	"time"

	"github.com/shreyaabaranwal/nexus/internal/auth"
)

// User is a human account — distinct from auth.APIKey, which
// represents machine/programmatic access. A User logs in with
// email+password and gets a JWT session; an APIKey is issued (by an
// admin, via an authenticated request) for scripts/services to call
// the API directly. Both ultimately carry a Role (auth.Role) for RBAC,
// but they're two different authentication mechanisms for two
// different kinds of caller.
type User struct {
	ID             string
	OrganizationID string
	Email          string
	PasswordHash   string
	Role           auth.Role
	CreatedAt      time.Time
}

type Store interface {
	Create(ctx context.Context, u *User) error
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetByID(ctx context.Context, id string) (*User, error)
}
package workspace

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// State represents where a session currently sits in its lifecycle.
// A closed set (not a free-form string) so an invalid state like
// "runing" (typo) fails at compile time, not silently in production.
type State string

const (
	StateCreated State = "CREATED"
	StateRunning State = "RUNNING"
	StateStopped State = "STOPPED"
	StateDeleted State = "DELETED"
)

// validTransitions is the single source of truth for which state changes
// are legal. Encoding this as data (a map) rather than scattered if-else
// checks means adding a new transition later is a one-line change here,
// not a hunt through every place that mutates session state.
var validTransitions = map[State][]State{
	StateCreated: {StateRunning, StateDeleted},
	StateRunning: {StateStopped, StateDeleted},
	StateStopped: {StateRunning, StateDeleted}, // resume support
	StateDeleted: {},                           // terminal — no way out
}

var ErrInvalidTransition = errors.New("invalid session state transition")

// Session is a workspace's runtime record — separate from the Postgres
// row (storage layer owns persistence); this type is the in-process
// representation the runtime and API operate on.
type Session struct {
	ID          string
	TenantID    string
	WorkspaceID string
	State       State
	ContainerID string // empty until the runtime actually starts a container
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewSession creates a session in the CREATED state. It does not start
// a container — that's the runtime's job, triggered separately once the
// session record exists. Keeping "record exists" and "container is
// running" as two distinct steps is what makes reconciliation possible:
// if the process crashes between them, reconciler.go has a clear session
// row to check against reality.
func NewSession(id, tenantID, workspaceID string) *Session {
	now := time.Now()
	return &Session{
		ID:          id,
		TenantID:    tenantID,
		WorkspaceID: workspaceID,
		State:       StateCreated,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// Transition attempts to move the session to a new state, validating
// against validTransitions first. Every state change in NEXUS should
// go through this method rather than setting s.State directly — that's
// what guarantees an invalid jump (e.g. DELETED -> RUNNING) is caught
// here instead of surfacing as a confusing bug in the runtime later.
func (s *Session) Transition(to State) error {
	allowed, ok := validTransitions[s.State]
	if !ok {
		return fmt.Errorf("%w: unknown current state %q", ErrInvalidTransition, s.State)
	}

	for _, allowedState := range allowed {
		if allowedState == to {
			s.State = to
			s.UpdatedAt = time.Now()
			return nil
		}
	}

	return fmt.Errorf("%w: cannot go from %q to %q", ErrInvalidTransition, s.State, to)
}

// IsTerminal reports whether the session can ever change state again.
// Handlers can use this to short-circuit — e.g. reject any action on
// a DELETED session before even reaching the runtime.
func (s *Session) IsTerminal() bool {
	return len(validTransitions[s.State]) == 0
}

// Store is the persistence interface session.go depends on — same
// pattern as auth.Store: an interface here, a concrete Postgres
// implementation in internal/storage/postgres. Keeps workspace package
// testable without a real DB.
type Store interface {
	CreateSession(ctx context.Context, s *Session) error
	GetSession(ctx context.Context, id string) (*Session, error)
	UpdateSession(ctx context.Context, s *Session) error
	DeleteSession(ctx context.Context, id string) error
}
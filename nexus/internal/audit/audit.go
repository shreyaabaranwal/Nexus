package audit

import (
	"context"
	"time"
)

// Event is one recorded action — the audit trail's atomic unit. Kept
// deliberately generic (Action/ResourceType/ResourceID/Metadata rather
// than a struct per action type) because the set of auditable actions
// will keep growing, and a generic shape means adding a new one is a
// call site change, not a schema migration.
type Event struct {
	ID           string
	TenantID     string
	ActorKeyID   string
	Action       string
	ResourceType string
	ResourceID   string
	Metadata     map[string]interface{}
	CreatedAt    time.Time
}

// Common action names — a shared vocabulary so call sites don't invent
// slightly-different strings for the same event (e.g. "job.exec" vs
// "job.execute" vs "execute_job" all meaning the same thing).
const (
	ActionWorkspaceCreate = "workspace.create"
	ActionWorkspaceDelete = "workspace.delete"
	ActionJobExecute      = "job.execute"
	ActionPolicyDeny      = "policy.deny"
	ActionAPIKeyCreate    = "api_key.create"
	ActionAPIKeyRevoke    = "api_key.revoke"
	ActionOrgCreate       = "organization.create"
)

// Store persists audit events. Record is fire-and-forget from the
// caller's perspective at call sites (errors are logged, not
// propagated) — an audit log failure should never block or fail the
// actual user-facing operation it's recording.
type Store interface {
	Record(ctx context.Context, event Event) error
}
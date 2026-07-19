package auth

import "fmt"

// Role is one of the three tiers baked into NEXUS. Deliberately a closed
// set (not an open string) so a typo like "adnim" fails at compile time
// wherever these constants are used, instead of silently granting the
// wrong access at runtime.
type Role string

const (
	RoleAdmin  Role = "admin"
	RoleAgent  Role = "agent"
	RoleViewer Role = "viewer"
)

// Permission is a single capability — one verb-noun pair. Kept coarse-
// grained on purpose: NEXUS doesn't need per-endpoint permissions yet,
// and a smaller permission set is easier to reason about and audit.
type Permission string

const (
	PermWorkspaceCreate Permission = "workspace:create"
	PermWorkspaceDelete Permission = "workspace:delete"
	PermPolicyManage    Permission = "policy:manage"
	PermJobExecute      Permission = "job:execute"
	PermFilesystemWrite Permission = "filesystem:write"
	PermLogsRead        Permission = "logs:read"
	PermMetricsRead     Permission = "metrics:read"
)

// rolePermissions is the single source of truth for what each role can
// do. Everything else in this file just reads from this map — so
// changing a role's access later means editing one place, not hunting
// through scattered if-checks across handlers.
var rolePermissions = map[Role]map[Permission]bool{
	RoleAdmin: {
		PermWorkspaceCreate: true,
		PermWorkspaceDelete: true,
		PermPolicyManage:    true,
		PermJobExecute:      true,
		PermFilesystemWrite: true,
		PermLogsRead:        true,
		PermMetricsRead:     true,
	},
	RoleAgent: {
		PermJobExecute:      true,
		PermFilesystemWrite: true,
		PermLogsRead:        true,
	},
	RoleViewer: {
		PermLogsRead:    true,
		PermMetricsRead: true,
	},
}

var ErrForbidden = fmt.Errorf("insufficient permissions for this action")

// Can checks whether a role holds a specific permission. Unknown roles
// (e.g. a typo, or a role that predates a rolePermissions update) fail
// closed — no entry in the map means no permissions, not "assume admin."
func Can(role Role, perm Permission) bool {
	perms, ok := rolePermissions[role]
	if !ok {
		return false
	}
	return perms[perm]
}

// Require is the enforcement point handlers/middleware call directly:
// "does this role have this permission — if not, reject." Keeping Can
// and Require separate lets call sites choose between a boolean check
// (for conditional UI logic) and a hard error (for blocking a request).
func Require(role Role, perm Permission) error {
	if !Can(role, perm) {
		return fmt.Errorf("%w: role %q lacks %q", ErrForbidden, role, perm)
	}
	return nil
}
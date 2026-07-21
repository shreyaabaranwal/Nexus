package agent

import "github.com/shreyaabaranwal/nexus/internal/policy"

// Type identifies which specialized agent a task is routed to. A
// closed set (not a free-form string) so a typo in a DAG node's
// AgentType field fails at compile time wherever these constants are
// used, rather than silently falling through to unspecialized
// behavior at runtime.
type Type string

const (
	TypeCode     Type = "code-agent"
	TypeData     Type = "data-agent"
	TypeFile     Type = "file-agent"
	TypeWeb      Type = "web-agent"
	TypeSecurity Type = "security-agent"
)

// Profile is what makes one agent type meaningfully different from
// another at execution time. This is the "Own Policies" part of the
// README's per-agent design — NEXUS doesn't yet give each agent type
// its own prompt or memory (that requires the LLM-backed agent layer,
// a separate, larger feature), but policy-level specialization is
// genuinely enforced: a data-agent task literally cannot run commands
// a code-agent task could, because they're validated against
// different Policy values, not just labeled differently.
type Profile struct {
	Type   Type
	Policy policy.Policy
}

// Registry maps agent types to their profiles. A map, not a switch
// statement — same reasoning as rbac.go's rolePermissions and
// planner's decompose prompt: adding a new agent type later is a
// one-line addition here, not a scattered set of conditionals.
type Registry struct {
	profiles map[Type]Profile
}

func NewRegistry() *Registry {
	return &Registry{profiles: make(map[Type]Profile)}
}

func (r *Registry) Register(p Profile) {
	r.profiles[p.Type] = p
}

// Resolve returns the profile for a given agent type, falling back to
// a caller-supplied default if the type is unknown. Falling back
// (rather than erroring) matters here because a task's AgentType
// originates from an LLM's DAG output (see planner/decompose.go) — an
// unrecognized or hallucinated agent type shouldn't crash task
// execution, it should just run under the safest available policy.
func (r *Registry) Resolve(t Type, fallback policy.Policy) policy.Policy {
	profile, ok := r.profiles[t]
	if !ok {
		return fallback
	}
	return profile.Policy
}
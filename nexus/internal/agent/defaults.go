package agent

import "github.com/shreyaabaranwal/nexus/internal/policy"

// DefaultRegistry returns a Registry pre-populated with reasonable
// per-agent-type policies. These are deliberately conservative
// starting points, not tuned for any real workload — a genuine
// deployment would refine these based on what each agent type
// actually needs, but the differentiation itself (not identical
// policies copy-pasted per type) is the point being demonstrated here.
func DefaultRegistry() *Registry {
	r := NewRegistry()

	r.Register(Profile{
		Type: TypeCode,
		Policy: policy.Policy{
			AllowCommands:  []string{"python", "pip", "node", "npm"},
			DenyCommands:   []string{"curl", "wget", "ssh"},
			MaxCPUCores:    2,
			MaxMemoryMB:    512,
			MaxExecTimeS:   30,
			NetworkAccess:  false,
			FilesystemRoot: "/workspace",
		},
	})

	r.Register(Profile{
		// Data agents are read/parse-heavy, not general-purpose code
		// execution — a narrower allow-list than code-agent reflects
		// that this agent type should never need pip/npm at all.
		Type: TypeData,
		Policy: policy.Policy{
			AllowCommands:  []string{"python"},
			DenyCommands:   []string{"curl", "wget", "ssh", "pip", "npm"},
			MaxCPUCores:    1,
			MaxMemoryMB:    256,
			MaxExecTimeS:   20,
			NetworkAccess:  false,
			FilesystemRoot: "/workspace",
		},
	})

	r.Register(Profile{
		Type: TypeFile,
		Policy: policy.Policy{
			AllowCommands:  []string{"python", "bash"},
			DenyCommands:   []string{"curl", "wget", "ssh"},
			MaxCPUCores:    1,
			MaxMemoryMB:    256,
			MaxExecTimeS:   15,
			NetworkAccess:  false,
			FilesystemRoot: "/workspace",
		},
	})

	r.Register(Profile{
		// The only agent type that ever gets network_access = true —
		// this is the one place in the entire system where that's
		// deliberately allowed, because a web-agent's entire purpose
		// requires outbound requests. Every other agent type explicitly
		// denies it.
		Type: TypeWeb,
		Policy: policy.Policy{
			AllowCommands:  []string{"python", "curl"},
			DenyCommands:   []string{"ssh", "wget"},
			MaxCPUCores:    1,
			MaxMemoryMB:    256,
			MaxExecTimeS:   20,
			NetworkAccess:  true,
			FilesystemRoot: "/workspace",
		},
	})

	return r
}
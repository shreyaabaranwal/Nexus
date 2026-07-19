package policy

import "fmt"

// Policy is the parsed, validated shape of a workspace's TOML policy file.
// This struct is what the rest of the system trusts — nothing downstream
// re-reads the raw TOML, everything works off this validated form.
type Policy struct {
	AllowCommands []string `toml:"allow_commands"`
	DenyCommands  []string `toml:"deny_commands"`

	MaxCPUCores   int  `toml:"max_cpu_cores"`
	MaxMemoryMB   int  `toml:"max_memory_mb"`
	MaxExecTimeS  int  `toml:"max_exec_time_s"`
	NetworkAccess bool `toml:"network_access"`

	FilesystemRoot string `toml:"filesystem_root"`
}

// Validate enforces sane bounds BEFORE this policy is ever attached to a
// workspace. This matters more than it looks — a policy with
// max_memory_mb=0 would silently create containers with no memory limit
// at all (Docker treats 0 as "unlimited"), which is the opposite of what
// an empty/misconfigured field should mean.
func (p Policy) Validate() error {
	if p.MaxCPUCores <= 0 {
		return fmt.Errorf("max_cpu_cores must be > 0, got %d", p.MaxCPUCores)
	}
	if p.MaxMemoryMB <= 0 {
		return fmt.Errorf("max_memory_mb must be > 0, got %d", p.MaxMemoryMB)
	}
	if p.MaxMemoryMB > 8192 {
		// Arbitrary ceiling for now — this is exactly the kind of number
		// that should come from a tenant's subscription tier once billing
		// exists (Phase 8). Hardcoded here so Phase 2 fails safe instead
		// of letting one workspace request unlimited-feeling memory.
		return fmt.Errorf("max_memory_mb exceeds hard ceiling of 8192, got %d", p.MaxMemoryMB)
	}
	if p.MaxExecTimeS <= 0 {
		return fmt.Errorf("max_exec_time_s must be > 0, got %d", p.MaxExecTimeS)
	}
	if p.MaxExecTimeS > 300 {
		return fmt.Errorf("max_exec_time_s exceeds hard ceiling of 300s, got %d", p.MaxExecTimeS)
	}
	if p.FilesystemRoot == "" {
		return fmt.Errorf("filesystem_root must be set explicitly, not left empty")
	}
	return nil
}
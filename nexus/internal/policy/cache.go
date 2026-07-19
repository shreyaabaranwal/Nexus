package policy

import (
	"fmt"
	"sync"
)

// Cache holds parsed, validated policies in memory, keyed by workspace ID.
// Without this, every single job would re-read and re-parse a TOML file
// from disk before it could even start — that's a needless disk I/O and
// parse cost sitting directly in the hot path of every job dispatch.
type Cache struct {
	mu    sync.RWMutex
	store map[string]Policy
}

func NewCache() *Cache {
	return &Cache{store: make(map[string]Policy)}
}

// Get returns the cached policy for a workspace, or false if it isn't
// loaded yet — the caller (coordinator, in Phase 6) is responsible for
// calling Load first. This package deliberately doesn't reach out to
// Postgres or the filesystem itself here — cache.go only caches, it
// doesn't fetch. Keeping those concerns separate matters once policies
// start coming from a database instead of local TOML files.
func (c *Cache) Get(workspaceID string) (Policy, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	p, ok := c.store[workspaceID]
	return p, ok
}

// Load parses a policy file and stores it under workspaceID. Called once
// when a workspace is created, not on every job — that's the whole point
// of this cache existing.
func (c *Cache) Load(workspaceID, policyPath string) error {
	p, err := ParseFile(policyPath)
	if err != nil {
		return fmt.Errorf("failed to load policy for workspace %s: %w", workspaceID, err)
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	c.store[workspaceID] = p
	return nil
}

// Invalidate removes a workspace's cached policy — call this if a policy
// file is ever updated after the workspace was created, otherwise stale
// limits keep applying silently.
func (c *Cache) Invalidate(workspaceID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.store, workspaceID)
}
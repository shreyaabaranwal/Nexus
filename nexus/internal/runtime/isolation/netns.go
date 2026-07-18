package isolation

import (
	"github.com/docker/docker/api/types/container"
)

func NetworkHostConfig(p Profile) container.NetworkMode {
	if p.NetworkMode == "" {
		return "none"
	}
	return container.NetworkMode(p.NetworkMode)
}

func AllowlistedNetworkMode(allowedHosts []string) container.NetworkMode {
	// TODO(phase2): dedicated bridge network + iptables allowlist.
	return container.NetworkMode("nexus-restricted")
}
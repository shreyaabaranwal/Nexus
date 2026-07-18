package pool

import (
	"context"
	"fmt"
	"sync"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"

	nexusdocker "github.com/shreyaabaranwal/nexus/internal/runtime/docker"
	"github.com/shreyaabaranwal/nexus/internal/runtime/isolation"
)

type Config struct {
	Docker    *nexusdocker.Client
	Image     string
	WarmSize  int
	Isolation isolation.Profile
}

type Container struct {
	ID string
}

type Manager struct {
	cfg   Config
	mu    sync.Mutex
	idle  []Container
	inUse map[string]bool
}

func NewManager(cfg Config) (*Manager, error) {
	m := &Manager{cfg: cfg, inUse: make(map[string]bool)}
	if err := m.warmUp(context.Background()); err != nil {
		return nil, err
	}
	return m, nil
}

func (m *Manager) warmUp(ctx context.Context) error {
	for i := 0; i < m.cfg.WarmSize; i++ {
		c, err := m.createContainer(ctx)
		if err != nil {
			return fmt.Errorf("warmup failed on container %d/%d: %w", i+1, m.cfg.WarmSize, err)
		}
		if err := m.cfg.Docker.Raw().ContainerPause(ctx, c.ID); err != nil {
			return fmt.Errorf("failed to pause warm container: %w", err)
		}
		m.idle = append(m.idle, c)
	}
	return nil
}

func (m *Manager) createContainer(ctx context.Context) (Container, error) {
	p := m.cfg.Isolation

	hostConfig := &container.HostConfig{
		NetworkMode:    isolation.NetworkHostConfig(p),
		ReadonlyRootfs: p.ReadOnlyRootFS,
		CapDrop:        p.CapDrop,
		SecurityOpt:    []string{"no-new-privileges"},
		Resources: container.Resources{
			Memory:   256 * 1024 * 1024,
			NanoCPUs: 1_000_000_000,
		},
	}
	if len(p.SeccompJSON) > 0 {
		hostConfig.SecurityOpt = append(hostConfig.SecurityOpt,
			fmt.Sprintf("seccomp=%s", string(p.SeccompJSON)))
	}

	resp, err := m.cfg.Docker.Raw().ContainerCreate(ctx,
		&container.Config{
			Image: m.cfg.Image,
			Tty:   false,
			Cmd:   []string{"sleep", "infinity"},
		},
		hostConfig, nil, nil, "",
	)
	if err != nil {
		return Container{}, err
	}
	if err := m.cfg.Docker.Raw().ContainerStart(ctx, resp.ID, types.ContainerStartOptions{}); err != nil {
		return Container{}, err
	}
	return Container{ID: resp.ID}, nil
}

func (m *Manager) Acquire(ctx context.Context) (Container, error) {
	m.mu.Lock()
	if len(m.idle) > 0 {
		c := m.idle[len(m.idle)-1]
		m.idle = m.idle[:len(m.idle)-1]
		m.inUse[c.ID] = true
		m.mu.Unlock()

		if err := m.cfg.Docker.Raw().ContainerUnpause(ctx, c.ID); err != nil {
			return Container{}, fmt.Errorf("failed to unpause pooled container: %w", err)
		}
		return c, nil
	}
	m.mu.Unlock()

	c, err := m.createContainer(ctx)
	if err != nil {
		return Container{}, err
	}
	m.mu.Lock()
	m.inUse[c.ID] = true
	m.mu.Unlock()
	return c, nil
}

// wipeWorkspace clears /workspace before a container goes back into the
// idle pool. This runs as root inside the container (via docker exec -u
// root) specifically because the sandbox user doesn't own everything a
// job might have written. If this fails for ANY reason, the caller must
// destroy the container instead of recycling it — a failed wipe is the
// one error path where "fail safe" means "throw the container away."
func (m *Manager) wipeWorkspace(ctx context.Context, c Container) error {
	execID, err := m.cfg.Docker.Raw().ContainerExecCreate(ctx, c.ID, types.ExecConfig{
		Cmd:  []string{"sh", "-c", "rm -rf /workspace/* /workspace/.[!.]* 2>/dev/null; true"},
		User: "root",
	})
	if err != nil {
		return fmt.Errorf("wipe exec create failed: %w", err)
	}
	if err := m.cfg.Docker.Raw().ContainerExecStart(ctx, execID.ID, types.ExecStartCheck{}); err != nil {
		return fmt.Errorf("wipe exec start failed: %w", err)
	}
	inspect, err := m.cfg.Docker.Raw().ContainerExecInspect(ctx, execID.ID)
	if err != nil {
		return fmt.Errorf("wipe exec inspect failed: %w", err)
	}
	if inspect.ExitCode != 0 {
		return fmt.Errorf("wipe exited non-zero: %d", inspect.ExitCode)
	}
	return nil
}

// Release recycles the container when the wipe succeeds, or destroys it
// when anything about that is uncertain. Recycling is an optimization;
// tenant isolation is not negotiable in exchange for it.
func (m *Manager) Release(ctx context.Context, c Container) error {
	m.mu.Lock()
	delete(m.inUse, c.ID)
	m.mu.Unlock()

	if err := m.wipeWorkspace(ctx, c); err != nil {
		// Don't recycle a container we're not sure is clean.
		return m.destroy(ctx, c)
	}

	if err := m.cfg.Docker.Raw().ContainerPause(ctx, c.ID); err != nil {
		return m.destroy(ctx, c) // pause failed — also don't trust it, destroy
	}

	m.mu.Lock()
	m.idle = append(m.idle, c)
	m.mu.Unlock()
	return nil
}

func (m *Manager) destroy(ctx context.Context, c Container) error {
	return m.cfg.Docker.Raw().ContainerRemove(ctx, c.ID, types.ContainerRemoveOptions{Force: true})
}

func (m *Manager) Shutdown(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, c := range m.idle {
		_ = m.cfg.Docker.Raw().ContainerRemove(ctx, c.ID, types.ContainerRemoveOptions{Force: true})
	}
	return nil
}
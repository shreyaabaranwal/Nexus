package main

import (
	"context"
	"log"
	"time"

	"github.com/shreyaabaranwal/nexus/internal/runtime/docker"
	"github.com/shreyaabaranwal/nexus/internal/runtime/exec"
	"github.com/shreyaabaranwal/nexus/internal/runtime/isolation"
	"github.com/shreyaabaranwal/nexus/internal/runtime/pool"
)

func main() {
	ctx := context.Background()

	dockerClient, err := docker.NewClient()
	if err != nil {
		log.Fatalf("failed to connect to docker daemon: %v", err)
	}
	defer dockerClient.Close()

	if err := isolation.VerifyUserNSRemapActive(ctx, dockerClient.Raw()); err != nil {
		log.Fatalf("isolation check failed: %v", err)
	}

	profile := isolation.DefaultProfile()

	poolMgr, err := pool.NewManager(pool.Config{
		Docker:    dockerClient,
		Image:     "nexus-sandbox:python311",
		WarmSize:  2,
		Isolation: profile,
	})
	if err != nil {
		log.Fatalf("failed to start container pool: %v", err)
	}
	defer poolMgr.Shutdown(ctx)

	runner := exec.NewJobRunner(dockerClient)

	job := exec.Job{
		ID:          "job-dev-001",
		Command:     []string{"python3", "-c", "print('hello from inside the airgap')"},
		TimeoutSecs: 10,
	}

	container, err := poolMgr.Acquire(ctx)
	if err != nil {
		log.Fatalf("failed to acquire container from pool: %v", err)
	}
	defer poolMgr.Release(ctx, container)

	execCtx, cancel := context.WithTimeout(ctx, time.Duration(job.TimeoutSecs)*time.Second)
	defer cancel()

	result, err := runner.Run(execCtx, container, job)
	if err != nil {
		log.Fatalf("job failed: %v", err)
	}

	log.Printf("exit_code=%d duration_ms=%d stdout=%q", result.ExitCode, result.DurationMS, result.Stdout)
}
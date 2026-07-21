package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
     
	"github.com/shreyaabaranwal/nexus/internal/agent"
	"github.com/shreyaabaranwal/nexus/internal/coordinator"
	"github.com/shreyaabaranwal/nexus/internal/policy"
	"github.com/shreyaabaranwal/nexus/internal/runtime/docker"
	"github.com/shreyaabaranwal/nexus/internal/runtime/exec"
	"github.com/shreyaabaranwal/nexus/internal/runtime/isolation"
	"github.com/shreyaabaranwal/nexus/internal/runtime/pool"
	"github.com/shreyaabaranwal/nexus/internal/storage/postgres"
	nexusredis "github.com/shreyaabaranwal/nexus/internal/storage/redis"
	"github.com/shreyaabaranwal/nexus/internal/tracing"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	redisAddr := os.Getenv("NEXUS_REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	dsn := os.Getenv("NEXUS_DB_DSN")
	if dsn == "" {
		dsn = "postgres://nexus:nexus@localhost:5432/nexus"
	}

	shutdown, err := tracing.Init(ctx, "nexus-coordinator", "localhost:4318")
	if err != nil {
		log.Fatalf("failed to init tracing: %v", err)
	}
	defer shutdown(ctx)

	rdb, err := nexusredis.Connect(ctx, redisAddr)
	if err != nil {
		log.Fatalf("failed to connect to redis: %v", err)
	}
	defer rdb.Close()

	db, err := postgres.Connect(ctx, dsn)
	if err != nil {
		log.Fatalf("failed to connect to postgres: %v", err)
	}
	defer db.Close()

	usageStore := postgres.NewUsageStore(db)

	dockerClient, err := docker.NewClient()
	if err != nil {
		log.Fatalf("failed to create docker client: %v", err)
	}
	defer dockerClient.Close()

	if err := dockerClient.Ping(ctx); err != nil {
		log.Fatalf("docker daemon not reachable: %v", err)
	}

	containerPool, err := pool.NewManager(pool.Config{
		Docker:    dockerClient,
		Image:     "nexus-sandbox:python311",
		WarmSize:  1,
		Isolation: isolation.DefaultProfile(),
	})
	if err != nil {
		log.Fatalf("failed to initialize container pool: %v", err)
	}
	defer containerPool.Shutdown(ctx)

	jobRunner := exec.NewJobRunner(dockerClient)

	defaultPolicy, err := policy.ParseFile("configs/policies/example.toml")
	if err != nil {
		log.Fatalf("failed to load default policy: %v", err)
	}

	queue := coordinator.NewQueue(rdb.Raw())
	retry := coordinator.NewRetryPolicy(queue, rdb.Raw())
dispatcher := &coordinator.Dispatcher{
		Queue:  queue,
		Retry:  retry,
		Pool:   containerPool,
		Runner: jobRunner,
		Policy: defaultPolicy,
		Usage:  usageStore,
		Agents: agent.DefaultRegistry(),
	}
    go dispatcher.RunPromoter(ctx)
	log.Println("coordinator started — waiting for tasks")
	dispatcher.Run(ctx)
	log.Println("coordinator stopped")
}
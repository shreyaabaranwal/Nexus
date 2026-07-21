package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/shreyaabaranwal/nexus/internal/api"
	"github.com/shreyaabaranwal/nexus/internal/api/middleware"
	"github.com/shreyaabaranwal/nexus/internal/billing"
	"github.com/shreyaabaranwal/nexus/internal/policy"
	"github.com/shreyaabaranwal/nexus/internal/runtime/docker"
	"github.com/shreyaabaranwal/nexus/internal/runtime/exec"
	"github.com/shreyaabaranwal/nexus/internal/runtime/isolation"
	"github.com/shreyaabaranwal/nexus/internal/runtime/pool"
	"github.com/shreyaabaranwal/nexus/internal/storage/postgres"
	nexusredis "github.com/shreyaabaranwal/nexus/internal/storage/redis"
	"github.com/shreyaabaranwal/nexus/internal/tracing"
	"github.com/shreyaabaranwal/nexus/internal/websocket"
)

func main() {
	ctx := context.Background()

	dsn := os.Getenv("NEXUS_DB_DSN")
	if dsn == "" {
		dsn = "postgres://nexus:nexus@localhost:5432/nexus"
	}

	redisAddr := os.Getenv("NEXUS_REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	shutdown, err := tracing.Init(ctx, "nexus-ambassador", "localhost:4318")
	if err != nil {
		log.Fatalf("failed to init tracing: %v", err)
	}
	defer shutdown(ctx)

	db, err := postgres.Connect(ctx, dsn)
	if err != nil {
		log.Fatalf("failed to connect to postgres: %v", err)
	}
	defer db.Close()

	rdb, err := nexusredis.Connect(ctx, redisAddr)
	if err != nil {
		log.Fatalf("failed to connect to redis: %v", err)
	}
	defer rdb.Close()

	store := postgres.NewAPIKeyStore(db)
	wsStore := postgres.NewSessionStore(db)
	userStore := postgres.NewUserStore(db)
	orgStore := postgres.NewOrganizationStore(db)
	usageStore := postgres.NewUsageStore(db)
	auditStore := postgres.NewAuditStore(db)
	limiter := middleware.NewRateLimiter(rdb.Raw(), 10, time.Minute)

	stripeSecretKey := os.Getenv("STRIPE_SECRET_KEY")
	var stripeClient *billing.StripeClient
	if stripeSecretKey != "" {
		stripeClient = billing.NewStripeClient(stripeSecretKey)
	} else {
		log.Println("STRIPE_SECRET_KEY not set — Stripe billing features disabled")
	}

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

	hub := websocket.NewHub()

	router := api.NewRouter(store, wsStore, orgStore, userStore, usageStore, auditStore, stripeClient, limiter, containerPool, jobRunner, defaultPolicy, hub)

	addr := ":8080"
	log.Printf("ambassador listening on %s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
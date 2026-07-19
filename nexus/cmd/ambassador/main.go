package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/shreyaabaranwal/nexus/internal/api"
	"github.com/shreyaabaranwal/nexus/internal/api/middleware"
	"github.com/shreyaabaranwal/nexus/internal/storage/postgres"
)

func main() {
	ctx := context.Background()

	dsn := os.Getenv("NEXUS_DB_DSN")
	if dsn == "" {
		dsn = "postgres://nexus:nexus@localhost:5432/nexus"
	}

	db, err := postgres.Connect(ctx, dsn)
	if err != nil {
		log.Fatalf("failed to connect to postgres: %v", err)
	}
	defer db.Close()

	store := postgres.NewAPIKeyStore(db)
wsStore := postgres.NewSessionStore(db)
limiter := middleware.NewRateLimiter(5, 10)

router := api.NewRouter(store, wsStore, limiter)
	addr := ":8080"
	log.Printf("ambassador listening on %s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
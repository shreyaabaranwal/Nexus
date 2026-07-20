package redis

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// Client wraps go-redis. A thin wrapper, same pattern as
// runtime/docker/client.go and storage/postgres/db.go — every external
// dependency in NEXUS gets one, so callers depend on NEXUS's own type,
// not directly on a third-party SDK's API surface.
type Client struct {
	rdb *redis.Client
}

// Connect opens a connection against the given address (e.g.
// "localhost:6379"). Pings immediately, same reasoning as
// postgres.Connect — a bad address should fail at startup, not on the
// first real queue operation.
func Connect(ctx context.Context, addr string) (*Client, error) {
	rdb := redis.NewClient(&redis.Options{Addr: addr})

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to ping redis: %w", err)
	}

	return &Client{rdb: rdb}, nil
}

func (c *Client) Raw() *redis.Client {
	return c.rdb
}

func (c *Client) Close() error {
	return c.rdb.Close()
}
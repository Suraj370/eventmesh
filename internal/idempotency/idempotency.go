// Package idempotency provides duplicate-event detection shared across all
// replicas of a consumer, backed by Redis. A per-process in-memory map
// wouldn't work here: it only sees the events its own replica reads, and it
// grows without bound for the life of the process.
package idempotency

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Store struct {
	client *redis.Client
	ttl    time.Duration
}

func NewStore(addr string, ttl time.Duration) *Store {
	return &Store{
		client: redis.NewClient(&redis.Options{Addr: addr}),
		ttl:    ttl,
	}
}

func (s *Store) Close() error {
	return s.client.Close()
}

// SeenBefore atomically marks (consumerGroup, eventID) as seen and reports
// whether it had already been marked. The TTL bounds memory use instead of
// retaining every event ID forever.
func (s *Store) SeenBefore(ctx context.Context, consumerGroup, eventID string) (bool, error) {
	key := fmt.Sprintf("seen:%s:%s", consumerGroup, eventID)
	set, err := s.client.SetNX(ctx, key, "1", s.ttl).Result()
	if err != nil {
		return false, fmt.Errorf("idempotency check: %w", err)
	}
	return !set, nil
}

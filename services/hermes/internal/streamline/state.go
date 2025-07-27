package streamline

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	kafka_models "github.com/dejavu-project/pkg/kafka/models"
	"github.com/dejavu-project/pkg/redis"
)

// Using Redis as state store
type RedisStateStore struct {
	client *redis.RedisClient
}

type StateStore interface {
	Load(ctx context.Context, key string) (*kafka_models.CandleStick, error)
	Store(ctx context.Context, key string, state *kafka_models.CandleStick, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	Close()
}

func NewRedisStateStore(client *redis.RedisClient) StateStore {
	return &RedisStateStore{client: client}
}

// Load retrieves a window state from Redis based on the provided key.
func (rss *RedisStateStore) Load(ctx context.Context, key string) (*kafka_models.CandleStick, error) {
	data, err := rss.client.Get(ctx, key).Result()
	if err == redis.Nil {
		// not found
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get window from Redis: %w", err)
	}

	// Deserialize window state
	var state kafka_models.CandleStick
	if err := json.Unmarshal([]byte(data), &state); err != nil {
		return nil, fmt.Errorf("failed to unmarshal window state: %w", err)
	}

	return &state, nil
}

// Store saves a window state to Redis based on the provided key.
func (rss *RedisStateStore) Store(ctx context.Context, key string, state *kafka_models.CandleStick, ttl time.Duration) error {
	// Serialize window state
	data, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("failed to marshal window state: %w", err)
	}

	// Save window to Redis
	if err := rss.client.SetEx(ctx, key, data, ttl).Err(); err != nil {
		return fmt.Errorf("failed to save window to Redis: %w", err)
	}

	return nil
}

// Delete deletes a window state from Redis based on the provided key.
func (rss *RedisStateStore) Delete(ctx context.Context, key string) error {
	if err := rss.client.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to delete window from Redis: %w", err)
	}
	return nil
}

// Close closes the Redis client.
func (rss *RedisStateStore) Close() {
	rss.client.Close()
}

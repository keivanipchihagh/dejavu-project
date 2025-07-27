package aggregator

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/dejavu-project/pkg/redis"
	"github.com/dejavu-project/services/hermes/pkg/models"
)

// Using Redis as state store
type RedisWindowStore struct {
	client *redis.RedisClient
	ttl    time.Duration
}

type WindowStore interface {
	GetWindow(ctx context.Context, key models.WindowKey) (*models.WindowState, error)
	SaveWindow(ctx context.Context, key models.WindowKey, state *models.WindowState, ttl time.Duration) error
	DeleteWindow(ctx context.Context, key models.WindowKey) error
}

func NewRedisWindowStore(client *redis.RedisClient, ttl time.Duration) *RedisWindowStore {
    return &RedisWindowStore{
        client: client,
        ttl:    ttl,
    }
}

// GetWindow retrieves a window state from Redis based on the provided key.
func (rws *RedisWindowStore) GetWindow(ctx context.Context, key models.WindowKey) (*models.WindowState, error) {
	data, err := rws.client.Get(ctx, key.String()).Result()
	if err == redis.Nil {
		// not found
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get window from Redis: %w", err)
	}

	// Deserialize window state
	var state models.WindowState
	if err := json.Unmarshal([]byte(data), &state); err != nil {
		return nil, fmt.Errorf("failed to unmarshal window state: %w", err)
	}

	return &state, nil
}

// SaveWindow saves a window state to Redis based on the provided key.
func (rws *RedisWindowStore) SaveWindow(ctx context.Context, key models.WindowKey, state *models.WindowState, ttl time.Duration) error {
	// Serialize window state
	data, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("failed to marshal window state: %w", err)
	}

	// Save window to Redis
	if err := rws.client.SetEx(ctx, key.String(), data, ttl).Err(); err != nil {
		return fmt.Errorf("failed to save window to Redis: %w", err)
	}

	return nil
}

// DeleteWindow deletes a window state from Redis based on the provided key.
func (rws *RedisWindowStore) DeleteWindow(ctx context.Context, key models.WindowKey) error {
	if err := rws.client.Del(ctx, key.String()).Err(); err != nil {
		return fmt.Errorf("failed to delete window from Redis: %w", err)
	}
	return nil
}

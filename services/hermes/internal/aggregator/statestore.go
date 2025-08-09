package aggregator

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/dejavu-project/pkg/redis"
	"github.com/dejavu-project/services/hermes/pkg/models"
)

// StateStore provides Redis-based state storage for candle stick data.
// It handles serialization/deserialization and provides a clean interface
// for storing and retrieving window states.
type StateStore struct {
	client *redis.RedisClient
}

// NewStateStore creates a new StateStore instance with the provided Redis client.
func NewStateStore(client *redis.RedisClient) (*StateStore, error) {
	return &StateStore{client: client}, nil
}

// Get retrieves a candle stick state from Redis based on the provided key.
// Returns nil, nil if the key doesn't exist (not an error condition).
func (ss *StateStore) Get(ctx context.Context, key string) (*models.CandleStick, error) {
	data, err := ss.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, nil // Key doesn't exist - not an error
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get key %q from Redis: %w", key, err)
	}

	// Deserialize candle stick state
	var candleStick models.CandleStick
	if err := json.Unmarshal([]byte(data), &candleStick); err != nil {
		return nil, fmt.Errorf("failed to unmarshal candle stick data for key %q: %w", key, err)
	}

	return &candleStick, nil
}

// Set saves a candle stick state to Redis with the specified TTL.
func (ss *StateStore) Set(ctx context.Context, key string, candleStick models.CandleStick, ttl time.Duration) error {
	data, err := json.Marshal(candleStick)
	if err != nil {
		return fmt.Errorf("failed to marshal candle stick data: %w", err)
	}

	// Save to Redis with TTL
	if err := ss.client.SetEx(ctx, key, data, ttl).Err(); err != nil {
		return fmt.Errorf("failed to store candle stick data for key %q: %w", key, err)
	}

	return nil
}

// Delete removes a candle stick state from Redis based on the provided key.
// Returns an error if the deletion fails, but not if the key doesn't exist.
func (ss *StateStore) Delete(ctx context.Context, key string) error {
	if err := ss.client.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to delete key %q from Redis: %w", key, err)
	}
	return nil
}

// Close closes the Redis client connection.
// This method should be called when the StateStore is no longer needed.
func (ss *StateStore) Close() error {
	if err := ss.client.Close(); err != nil {
		return fmt.Errorf("failed to close Redis client: %w", err)
	}
	return nil
}

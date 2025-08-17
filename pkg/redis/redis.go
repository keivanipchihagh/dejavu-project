package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/dejavu-project/pkg/configs"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

var (
	// RedisHealthCheckInterval defines how often the health check goroutine
	// will ping the Redis server.
	RedisHealthCheckInterval = 30 * time.Second
	// Nil is a sentinel value used to indicate that a key does not exist in Redis.
	Nil = redis.Nil
)

// RedisClient wraps the go-redis client and provides additional functionality
// such as automatic health monitoring and graceful shutdown.
type RedisClient struct {
	*redis.Client
	healthCtx    context.Context
	healthCancel context.CancelFunc
	healthTicker *time.Ticker
	healthDone   chan bool
}

// NewRedisClient creates a new Redis client with the provided configuration
// and starts a background health monitoring goroutine.
func NewRedisClient(cfg configs.RedisConfig) (*RedisClient, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		PoolSize: cfg.PoolSize,
		Password: cfg.Password,
		DB:       cfg.Database,
	})

	redisClient := &RedisClient{Client: client}

	// Ping the Redis server
	if err := redisClient.HealthCheck(); err != nil {
		return nil, err
	}

	// Start health check goroutine
	redisClient.StartHealthCheck()

	return redisClient, nil
}

// StartHealthCheck starts a background goroutine that periodically checks Redis health.
// The goroutine will run until StopHealthCheck() is called or the client is closed.
func (rc *RedisClient) StartHealthCheck() {
	rc.healthCtx, rc.healthCancel = context.WithCancel(context.Background())
	rc.healthTicker = time.NewTicker(RedisHealthCheckInterval)
	rc.healthDone = make(chan bool)

	go func() {
		defer rc.healthTicker.Stop()
		defer close(rc.healthDone)

		for {
			select {
			case <-rc.healthCtx.Done():
				return
			case <-rc.healthTicker.C:
				if err := rc.HealthCheck(); err != nil {
					logrus.Warnf("Redis health check failed: %v", err)
				}
			}
		}
	}()
}

// StopHealthCheck stops the health check goroutine gracefully.

// It's safe to call this method multiple times - subsequent calls will be no-ops.
// This method is called automatically by Close().
func (rc *RedisClient) StopHealthCheck() {
	if rc.healthCancel != nil {
		rc.healthCancel()
		<-rc.healthDone // Wait for goroutine to finish
	}
}

// Close closes the Redis client and stops the health check goroutine.
//
// It's important to call this method when you're done with the client
// to prevent resource leaks.
func (rc *RedisClient) Close() error {
	rc.StopHealthCheck()
	return rc.Client.Close()
}

// HealthCheck performs a ping operation to verify Redis connectivity.
// This method is used both for manual health checks and by the background
// health monitoring goroutine.
func (rc *RedisClient) HealthCheck() error {
	return rc.Ping(context.TODO()).Err()
}

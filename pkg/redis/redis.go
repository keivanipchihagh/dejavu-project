package redis

import (
	"context"
	"fmt"

	"github.com/dejavu-project/pkg/configs"
	"github.com/redis/go-redis/v9"
)

type RedisClient struct {
	*redis.Client
}

const (
	Nil = redis.Nil
)

func NewRedisClient(cfg configs.RedisConfig) (*RedisClient, error) {
	redisClient := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		PoolSize: cfg.PoolSize,
		Password: cfg.Password,
		DB:       cfg.Database,
	})

	// Ping the Redis server
	if err := redisClient.Ping(context.TODO()).Err(); err != nil {
		return nil, err
	}

	return &RedisClient{redisClient}, nil
}

// HealthCheck checks the health of the Redis server.
func (rc *RedisClient) HealthCheck() error {
	return rc.Ping(context.TODO()).Err()
}

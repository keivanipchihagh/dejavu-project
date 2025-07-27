package redis

import (
	"context"
	"fmt"

	"github.com/dejavu-project/pkg/configs"
	"github.com/go-redis/redis/v8"
	"github.com/sirupsen/logrus"
)

type RedisClient struct {
	*redis.Client
}

func NewRedisClient(cfg configs.RedisConfig) *redis.Client {
	redisClient := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		PoolSize: cfg.PoolSize,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	_, err := redisClient.Ping(context.TODO()).Result()
	if err != nil {
		logrus.WithError(err).Fatal("failed to create redis client")
	}

	return redisClient
}

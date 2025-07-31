package pusher

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/dejavu-project/pkg/redis"
	"github.com/dejavu-project/services/hermes/pkg/models"
	r "github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

var (
	windowsSet = "klines"
)

type Pusher struct {
	redisClient *redis.RedisClient
}

func NewPusher(redisClient *redis.RedisClient) *Pusher {
	return &Pusher{
		redisClient: redisClient,
	}
}

func (p *Pusher) CleanUp(ctx context.Context, time time.Time) error {
	// Find all windows whose end ≤ now
	closedKeys, err := p.redisClient.ZRangeByScore(ctx, windowsSet, &r.ZRangeBy{Min: "-inf", Max: strconv.FormatInt(time.Unix(), 10)}).Result()
	if err != nil {
		logrus.WithError(err).Error("redis ZRangeByScore error")
		return err
	}

	// Initialize a Redis pipeline for batch operations
	pipe := p.redisClient.Pipeline()

	for _, key := range closedKeys {
		// Get the candlestick data from redis
		data, err := p.redisClient.Get(ctx, key).Result()
		if err != nil {
			logrus.WithError(err).Errorf("get %s error", key)
			continue
		}

		// Unmarshal the candlestick data
		var candlestick models.CandleStick
		if err := json.Unmarshal([]byte(data), &candlestick); err != nil {
			logrus.WithError(err).Errorf("unmarshal %s error", key)
			continue
		}

		// Queue the removal from Redis using the pipeline
		pipe.ZRem(ctx, windowsSet, key)
		pipe.Del(ctx, key)
	}

	// Execute all queued commands in the pipeline
	pipe.Exec(ctx)

	return nil
}

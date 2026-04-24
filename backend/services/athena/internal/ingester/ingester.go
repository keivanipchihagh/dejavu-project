package ingester

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	pkgredis "github.com/dejavu-project/pkg/redis"
	artemisModels "github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/repositories"
	"github.com/dejavu-project/services/athena/internal/config"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

// Ingester publishes candles to a Redis Stream and consumes them in batches
// into TimescaleDB. The stream survives process restarts — pending (unacked)
// entries are replayed on startup before switching to live messages.
type Ingester struct {
	redisClient     *pkgredis.RedisClient
	candlestickRepo repositories.CandleStickRepository
	config          config.IngesterConfig
	logger          *logrus.Entry
}

func New(
	redisClient *pkgredis.RedisClient,
	candlestickRepo repositories.CandleStickRepository,
	config config.IngesterConfig,
) *Ingester {
	return &Ingester{
		redisClient:     redisClient,
		candlestickRepo: candlestickRepo,
		config:          config,
		logger:          logrus.WithField("ingester", config.StreamKey),
	}
}

// Publish serialises a candle and appends it to the Redis Stream.
// Called by each broker goroutine after receiving a candle from the WebSocket.
func (i *Ingester) Publish(ctx context.Context, cs artemisModels.CandleStick) error {
	payload, err := json.Marshal(cs)
	if err != nil {
		return fmt.Errorf("marshal candle: %w", err)
	}
	return i.redisClient.XAdd(ctx, &redis.XAddArgs{
		Stream: i.config.StreamKey,
		MaxLen: i.config.StreamMaxLen,
		Approx: true,
		Values: map[string]any{"data": payload},
	}).Err()
}

// Run is the ingester loop. It reads from the Redis Stream, batches candles,
// and upserts them into TimescaleDB. On startup it replays any pending (unacked)
// entries left over from a previous crash before switching to new messages.
func (i *Ingester) Run(ctx context.Context) {
	// Ensure the consumer group exists.
	if err := i.ensureGroup(ctx); err != nil {
		i.logger.WithError(err).Fatal("failed to create Redis consumer group")
	}

	// Initialize the buffer and ticker.
	buf := make([]artemisModels.CandleStick, 0, i.config.FlushBatchSize)
	ticker := time.NewTicker(i.config.FlushInterval)
	defer ticker.Stop()

	// Flush the buffer to TimescaleDB.
	flush := func() {
		if len(buf) == 0 {
			return
		}
		if err := i.candlestickRepo.UpsertBatch(ctx, buf); err != nil {
			i.logger.WithError(err).Errorf("failed to upsert %d candles, dropping batch", len(buf))
			buf = buf[:0]
			return
		}
		i.logger.WithField("count", len(buf)).Debug("upserted candlestick batch")
		buf = buf[:0]
	}

	// Replay pending entries from a previous run before consuming new ones.
	i.drainPending(ctx, &buf, flush)

	for {
		select {
		case <-ctx.Done():
			flush()
			return
		case <-ticker.C:
			flush()
		default:
		}

		msgs, err := i.redisClient.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    i.config.ConsumerGroup,
			Consumer: i.config.ConsumerName,
			Streams:  []string{i.config.StreamKey, ">"},
			Count:    int64(i.config.FlushBatchSize),
			Block:    500 * time.Millisecond,
		}).Result()
		if err != nil {
			if err == redis.Nil || err == context.Canceled || err == context.DeadlineExceeded {
				continue
			}
			i.logger.WithError(err).Warn("XReadGroup error")
			continue
		}

		for _, stream := range msgs {
			for _, msg := range stream.Messages {
				cs, err := decode(msg)
				if err != nil {
					i.logger.WithError(err).Warnf("failed to decode stream message %s, skipping", msg.ID)
					i.ack(ctx, msg.ID)
					continue
				}
				buf = append(buf, cs)
				if len(buf) >= i.config.FlushBatchSize {
					flush()
				}
				i.ack(ctx, msg.ID)
			}
		}
	}
}

// ensureGroup creates the consumer group if it doesn't already exist.
// MKSTREAM creates the stream key on first run if it isn't there yet.
func (i *Ingester) ensureGroup(ctx context.Context) error {
	err := i.redisClient.XGroupCreateMkStream(ctx, i.config.StreamKey, i.config.ConsumerGroup, "0").Err()
	if err != nil && err.Error() != "BUSYGROUP Consumer Group name already exists" {
		return err
	}
	return nil
}

// drainPending replays XPENDING entries (unacked from a prior crash) before
// switching to live ">".
func (i *Ingester) drainPending(ctx context.Context, buf *[]artemisModels.CandleStick, flush func()) {
	for {
		msgs, err := i.redisClient.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    i.config.ConsumerGroup,
			Consumer: i.config.ConsumerName,
			Streams:  []string{i.config.StreamKey, "0"},
			Count:    int64(i.config.FlushBatchSize),
		}).Result()
		if err != nil || len(msgs) == 0 || len(msgs[0].Messages) == 0 {
			return
		}
		for _, msg := range msgs[0].Messages {
			cs, err := decode(msg)
			if err != nil {
				i.logger.WithError(err).Warnf("failed to decode pending message %s, skipping", msg.ID)
				i.ack(ctx, msg.ID)
				continue
			}
			*buf = append(*buf, cs)
			if len(*buf) >= i.config.FlushBatchSize {
				flush()
			}
			i.ack(ctx, msg.ID)
		}
	}
}

// ack acknowledges a message in the consumer group, removing it from the
// Pending Entry List. Until acked, Redis considers the message unprocessed
// and will re-deliver it on the next drainPending after a restart.
func (i *Ingester) ack(ctx context.Context, id string) {
	if err := i.redisClient.XAck(ctx, i.config.StreamKey, i.config.ConsumerGroup, id).Err(); err != nil {
		i.logger.WithError(err).Warnf("failed to XACK message %s", id)
	}
}

// decode extracts and unmarshals the "data" field of a stream message into a
// CandleStick. Returns an error if the field is missing or the JSON is malformed.
func decode(msg redis.XMessage) (artemisModels.CandleStick, error) {
	raw, ok := msg.Values["data"].(string)
	if !ok {
		return artemisModels.CandleStick{}, fmt.Errorf("missing data field in message %s", msg.ID)
	}
	var cs artemisModels.CandleStick
	if err := json.Unmarshal([]byte(raw), &cs); err != nil {
		return artemisModels.CandleStick{}, fmt.Errorf("unmarshal: %w", err)
	}
	return cs, nil
}

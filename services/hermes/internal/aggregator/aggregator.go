package aggregator

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	kafka1 "github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/dejavu-project/pkg/kafka"
	"github.com/dejavu-project/pkg/pool"
	"github.com/dejavu-project/pkg/redis"
	"github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/dejavu-project/services/hermes/pkg/repositories"
	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"
)

// Aggregator processes candlestick data from Kafka, aggregates them by timeframe,
// and publishes completed candlesticks back to Kafka while persisting them to a database.
type Aggregator struct {
	kafkaSub   kafka.Consumer                    // Kafka consumer for reading candlestick messages
	candleRepo repositories.CandleStickRepo      // Repository for working with candlesticks table in database
	stateStore StateStore                        // Redis state store for intermediate aggregation state
	ctx        context.Context                   // Context for lifecycle management and cancellation
	cancel     context.CancelFunc                // Cancel function for graceful shutdown
	subTopic   string                            // Input topic to consume from
	pubTopic   string                            // Output topic to publish to
	workerPool *pool.WorkerPool[*kafka1.Message] // Worker pool for concurrent message processing
	intervals  []models.Interval
}

// NewAggregator creates a new instance of Streamline.
//
// It initializes the internal context used for graceful shutdown,
// sets a default grace period for aggregation windows, and
// accepts Kafka producer/consumer and a state store as dependencies.
func NewAggregator(kafkaSub kafka.Consumer, candleRepo repositories.CandleStickRepo, stateStore StateStore, intervals []models.Interval, subTopic string) (*Aggregator, error) {
	ctx, cancel := context.WithCancel(context.Background())

	a := &Aggregator{
		kafkaSub:   kafkaSub,
		candleRepo: candleRepo,
		stateStore: stateStore,
		ctx:        ctx,
		cancel:     cancel,
		intervals:  intervals,
		subTopic:   subTopic,
	}

	// Create WorkerPool with concurrent workers
	// The worker pool handles message processing concurrently while providing:
	// - Backpressure: blocks when pool is full
	// - Graceful shutdown: waits for workers to complete
	// - Timeout handling: timeout for worker operations
	wp, err := pool.NewWorkPool(10, 10*time.Second, func(ctx context.Context, msg *kafka1.Message) {
		a.processMessage(msg)
	})
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to create worker pool: %w", err)
	}
	a.workerPool = wp

	return a, nil
}

// Start begins the main consumption loop, reading messages from the input Kafka topic
// and submitting them to the worker pool for processing.
func (a *Aggregator) Start() error {
	// Subscribe to topic
	if err := a.kafkaSub.Subscribe([]string{a.subTopic}); err != nil {
		return err
	}

	// Main consumption loop
	for {
		select {
		case <-a.ctx.Done():
			// Graceful shutdown
			logrus.Info("Context cancelled, stopping consumer loop")
			return nil
		default:
			msg, err := a.kafkaSub.ReadMessage(-1) // Read next message (blocks until one is available)
			if err != nil {
				// Distinguish between timeout (expected) and actual errors
				if kafkaErr, ok := err.(kafka1.Error); ok && kafkaErr.IsTimeout() {
					logrus.Warn("kafka consumer timed out")
				} else {
					logrus.WithError(err).Error("kafka consumer error occurred")
				}
				continue // skip to next iteration
			}
			a.workerPool.SubmitBlocking(msg)
		}
	}
}

func (a *Aggregator) processMessage(msg *kafka1.Message) {
	// Unmarshal candlestick
	var candleStick models.CandleStick
	if err := json.Unmarshal(msg.Value, &candleStick); err != nil {
		logrus.Errorf("failed to unmarshal candlestick: %v", err)
		return
	}

	// Update each configured interval
	for _, interval := range a.intervals {
		if err := a.aggregate(a.ctx, candleStick, interval.Duration); err != nil {
			log.Printf("failed to ggregation")
		}
	}
}

func (a *Aggregator) aggregate(ctx context.Context, candleStick models.CandleStick, interval time.Duration) error {

	// Compute bucket start (milliseconds)
	bucketMs := interval.Milliseconds()
	bucketStart := (candleStick.Timestamp / bucketMs) * bucketMs

	redisKey := fmt.Sprintf("%s:%s:%s:%d", candleStick.Broker, candleStick.Symbol, candleStick.Timeframe, bucketStart)

	stateCandle, err := a.stateStore.Load(ctx, redisKey)
	if err != nil {
		if err != redis.Nil {
			logrus.WithError(err).Errorf("failed to read from Redis: %s", redisKey)
			return err
		}

		// Set the new candle in Redis
		if err := a.stateStore.Store(ctx, redisKey, candleStick, 0); err != nil {
			logrus.WithError(err).Errorf("failed to set new candle in Redis: %s", redisKey)
			return nil
		}
	} else {
		// Update the candle
		stateCandle.Open = candleStick.Open
		stateCandle.Close = candleStick.Close
		stateCandle.High = decimal.Max(stateCandle.High, candleStick.High) // Highest high
		stateCandle.Low = decimal.Min(stateCandle.Low, candleStick.Low)    // Lowest low
		stateCandle.Volume = candleStick.Volume.Add(stateCandle.Volume)    // Total volume

		// Set the updated candle in Redis
		if err := a.stateStore.Store(ctx, redisKey, *stateCandle, 0); err != nil {
			logrus.WithError(err).Errorf("failed to set updated candle in Redis: %s", redisKey)
			return nil
		}
	}
	return nil
}

// Close gracefully cancels context and closes resources.
func (a *Aggregator) Close(timeout time.Duration) {
	logrus.Info("stopping streamline...")

	// Close worker pool and wait for workers to complete
	a.workerPool.Close(timeout)

	// Close resources
	if err := a.kafkaSub.Close(); err != nil {
		logrus.WithError(err).Error("error closing consumer")
	}
	if err := a.stateStore.Close(); err != nil {
		logrus.WithError(err).Error("error closing state store")
	}
	logrus.Info("Streamline stopped.")
}

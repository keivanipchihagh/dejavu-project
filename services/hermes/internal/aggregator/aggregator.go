package aggregator

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	kafka1 "github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/dejavu-project/pkg/kafka"
	"github.com/dejavu-project/pkg/pool"
	"github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/dejavu-project/services/hermes/pkg/repositories"
	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"
)

var (
	KafkaReadTimeOut = 10 * time.Second
)

// Aggregator processes candlestick data from Kafka, aggregates them by timeframe,
// and publishes completed candlesticks back to Kafka while persisting them to a database.
type Aggregator struct {
	kafkaSub   kafka.Consumer                    // Kafka consumer for reading candlestick messages
	kafkaPub   kafka.Producer                    // Kafka producer for publishing aggregated candlesticks
	candleRepo repositories.CandleStickRepo      // Repository for working with candlesticks table in database
	stateStore *StateStore                       // Redis state store for intermediate aggregation state
	ctx        context.Context                   // Context for lifecycle management and cancellation
	cancel     context.CancelFunc                // Cancel function for graceful shutdown
	subTopic   string                            // Input topic to consume from
	pubTopic   string                            // Output topic to publish to
	workerPool *pool.WorkerPool[*kafka1.Message] // Worker pool for concurrent message processing
	intervals  []models.Interval
}

// NewAggregator creates a new instance of Aggregator.
//
// It initializes the internal context used for graceful shutdown,
// sets a default grace period for aggregation windows, and
// accepts Kafka producer/consumer and a state store as dependencies.
func NewAggregator(kafkaSub kafka.Consumer, kafkaPub kafka.Producer, candleRepo repositories.CandleStickRepo, stateStore *StateStore, intervals []models.Interval, subTopic, pubTopic string) (*Aggregator, error) {
	ctx, cancel := context.WithCancel(context.Background())

	aggregator := &Aggregator{
		kafkaSub:   kafkaSub,
		kafkaPub:   kafkaPub,
		candleRepo: candleRepo,
		stateStore: stateStore,
		ctx:        ctx,
		cancel:     cancel,
		intervals:  intervals,
		subTopic:   subTopic,
		pubTopic:   pubTopic,
	}

	// Create WorkerPool with concurrent workers
	wp, err := pool.NewWorkPool(10, 10*time.Second, func(ctx context.Context, msg *kafka1.Message) {
		aggregator.processMessage(msg)
	})
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to create worker pool: %w", err)
	}
	aggregator.workerPool = wp

	return aggregator, nil
}

// Start begins the main consumption loop, reading messages from the input Kafka topic
// and submitting them to the worker pool for processing.
func (a *Aggregator) Start() error {
	// Subscribe to topic
	if err := a.kafkaSub.Subscribe([]string{a.subTopic}); err != nil {
		return fmt.Errorf("failed to subscribe to topic %s: %w", a.subTopic, err)
	}

	// Main consumption loop
	for {
		select {
		case <-a.ctx.Done():
			// Graceful shutdown
			logrus.Info("Context cancelled, stopping consumer loop")
			return nil
		default:
			msg, err := a.kafkaSub.ReadMessage(KafkaReadTimeOut) // Read next message
			if err != nil {
				// Distinguish between timeout (expected) and actual errors
				if kafkaErr, ok := err.(kafka1.Error); ok && kafkaErr.IsTimeout() {
					logrus.Debug("kafka consumer timed out")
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
	// Validate message
	if msg == nil || msg.Value == nil {
		logrus.Error("received nil message or message value")
		return
	}

	// Unmarshal candlestick
	var candleStick models.CandleStick
	if err := json.Unmarshal(msg.Value, &candleStick); err != nil {
		logrus.WithError(err).Error("failed to unmarshal candlestick")
		return
	}

	// Validate candlestick data
	if candleStick.Broker == "" || candleStick.Symbol == "" || candleStick.Timeframe == "" {
		logrus.WithFields(logrus.Fields{
			"broker":    candleStick.Broker,
			"symbol":    candleStick.Symbol,
			"timeframe": candleStick.Timeframe,
		}).Error("invalid candlestick data: missing required fields")
		return
	}

	// Update each configured interval
	for _, interval := range a.intervals {
		if err := a.aggregate(a.ctx, candleStick, interval.Duration); err != nil {
			logrus.WithError(err).WithFields(logrus.Fields{
				"broker":    candleStick.Broker,
				"symbol":    candleStick.Symbol,
				"timeframe": candleStick.Timeframe,
				"interval":  interval.Duration,
			}).Error("failed to aggregate candlestick")
		}
	}
}

func (a *Aggregator) aggregate(ctx context.Context, candleStick models.CandleStick, interval time.Duration) error {
	// Compute bucket start (milliseconds)
	bucketMs := interval.Milliseconds()
	bucketStart := (candleStick.Timestamp / bucketMs) * bucketMs

	// Use a more efficient key format with shorter separators
	redisKey := fmt.Sprintf("%s:%s:%s:%d", candleStick.Broker, candleStick.Symbol, candleStick.Timeframe, bucketStart)

	stateCandle, err := a.stateStore.Get(ctx, redisKey)
	if err != nil {
		logrus.WithError(err).Errorf("failed to read from Redis: %s", redisKey)
		return err
	}

	if stateCandle != nil {
		// Update the existing candle
		stateCandle.Close = candleStick.Close                              // Latest close
		stateCandle.High = decimal.Max(stateCandle.High, candleStick.High) // Highest high
		stateCandle.Low = decimal.Min(stateCandle.Low, candleStick.Low)    // Lowest low
		stateCandle.Volume = candleStick.Volume.Add(stateCandle.Volume)    // Total volume
	} else {
		// Create a new candle
		stateCandle = &candleStick
	}

	// Set the updated candle in Redis
	if err := a.stateStore.Set(ctx, redisKey, *stateCandle); err != nil {
		logrus.WithError(err).Errorf("failed to set updated candle in Redis: %s", redisKey)
		return err
	}

	// Check if the bucket is complete (next bucket has started)
	nextBucketStart := bucketStart + bucketMs
	if candleStick.Timestamp >= nextBucketStart && stateCandle != nil {
		// Publish completed candlestick
		if err := a.publishCompletedCandle(*stateCandle); err != nil {
			logrus.WithError(err).Error("failed to publish completed candlestick")
			return err
		}

		// Persist to database
		if err := a.candleRepo.Insert(ctx, *stateCandle); err != nil {
			logrus.WithError(err).Error("failed to persist candlestick to database")
			return err
		}

		// Remove from Redis state store
		if err := a.stateStore.Delete(ctx, redisKey); err != nil {
			logrus.WithError(err).Errorf("failed to delete completed candle from Redis: %s", redisKey)
			// Don't return error here as the main operation succeeded
		}
	}

	return nil
}

func (a *Aggregator) publishCompletedCandle(candle models.CandleStick) error {
	data, err := json.Marshal(candle)
	if err != nil {
		return fmt.Errorf("failed to marshal candlestick: %w", err)
	}

	// Create a unique key for the message
	key := fmt.Sprintf("%s:%s:%s:%d", candle.Broker, candle.Symbol, candle.Timeframe, candle.Timestamp)

	msg := &kafka1.Message{
		TopicPartition: kafka1.TopicPartition{Topic: &a.pubTopic, Partition: kafka1.PartitionAny},
		Key:            []byte(key),
		Value:          data,
		Timestamp:      time.Now(),
	}

	if err := a.kafkaPub.ProduceAsync(msg); err != nil {
		return fmt.Errorf("failed to produce message: %w", err)
	}

	logrus.WithFields(logrus.Fields{
		"broker":    candle.Broker,
		"symbol":    candle.Symbol,
		"timeframe": candle.Timeframe,
		"timestamp": candle.Timestamp,
	}).Debug("published completed candlestick")

	return nil
}

// Close gracefully cancels context and closes resources.
func (a *Aggregator) Close(timeout time.Duration) {
	logrus.Info("stopping aggregator...")

	// Cancel context to stop the main loop
	a.cancel()

	// Close worker pool and wait for workers to complete
	a.workerPool.Close(timeout)

	// Close resources
	if err := a.kafkaSub.Close(); err != nil {
		logrus.WithError(err).Error("error closing consumer")
	}
	if err := a.kafkaPub.Close(timeout); err != nil {
		logrus.WithError(err).Error("error closing producer")
	}
	if err := a.stateStore.Close(); err != nil {
		logrus.WithError(err).Error("error closing state store")
	}
	logrus.Info("Aggregator stopped.")
}

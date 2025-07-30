package streamline

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	kafka1 "github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/dejavu-project/pkg/kafka"
	kafka_models "github.com/dejavu-project/pkg/kafka/models"
	"github.com/dejavu-project/pkg/pool"
	"github.com/dejavu-project/services/hermes/pkg/repositories"
	"github.com/sirupsen/logrus"
)

// AggregateStreamline processes candlestick data from Kafka, aggregates them by timeframe,
// and publishes completed candlesticks back to Kafka while persisting them to a database.
type AggregateStreamline struct {
	kafkaSub   kafka.Consumer                    // Kafka consumer for reading candlestick messages
	kafkaPub   kafka.Producer                    // Kafka producer for publishing aggregated candlesticks
	candleRepo repositories.CandleStickRepo      // Repository for working with candlesticks table in database
	stateStore StateStore                        // Redis state store for intermediate aggregation state
	ctx        context.Context                   // Context for lifecycle management and cancellation
	cancel     context.CancelFunc                // Cancel function for graceful shutdown
	subTopic   string                            // Input topic to consume from
	pubTopic   string                            // Output topic to publish to
	workerPool *pool.WorkerPool[*kafka1.Message] // Worker pool for concurrent message processing
}

// Streamline defines the interface for the candlestick aggregation service.
type Streamline interface {
	Start() error
	Close(timeout time.Duration)
}

// NewStreamLine creates a new instance of Streamline.
//
// It initializes the internal context used for graceful shutdown,
// sets a default grace period for aggregation windows, and
// accepts Kafka producer/consumer and a state store as dependencies.
func NewStreamLine(kafkaPub kafka.Producer, kafkaSub kafka.Consumer, candleRepo repositories.CandleStickRepo, stateStore StateStore, subTopic string, pubTopic string) (Streamline, error) {
	ctx, cancel := context.WithCancel(context.Background())

	logrus.WithFields(logrus.Fields{
		"sub_topic": subTopic,
		"pub_topic": pubTopic,
	}).Info("initializing aggregate streamline")

	as := &AggregateStreamline{
		kafkaSub:   kafkaSub,
		kafkaPub:   kafkaPub,
		candleRepo: candleRepo,
		stateStore: stateStore,
		ctx:        ctx,
		cancel:     cancel,
		subTopic:   subTopic,
		pubTopic:   pubTopic,
	}

	// Create WorkerPool with concurrent workers
	// The worker pool handles message processing concurrently while providing:
	// - Backpressure: blocks when pool is full
	// - Graceful shutdown: waits for workers to complete
	// - Timeout handling: timeout for worker operations
	wp, err := pool.NewWorkPool(10, 10*time.Second, func(ctx context.Context, msg *kafka1.Message) {
		as.processMessage(msg)
	})
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to create worker pool: %w", err)
	}
	as.workerPool = wp

	return as, nil
}

// Start begins the main consumption loop, reading messages from the input Kafka topic
// and submitting them to the worker pool for processing.
func (as *AggregateStreamline) Start() error {
	// Subscribe to topic
	if err := as.kafkaSub.Subscribe([]string{as.subTopic}); err != nil {
		return err
	}

	// Main consumption loop
	for {
		select {
		case <-as.ctx.Done():
			// Graceful shutdown
			logrus.Info("Context cancelled, stopping consumer loop")
			return nil
		default:
			msg, err := as.kafkaSub.ReadMessage(100 * time.Millisecond)
			if err != nil {
				// Distinguish between timeout (expected) and actual errors
				if kafkaErr, ok := err.(kafka1.Error); ok && kafkaErr.IsTimeout() {
					logrus.Warn("kafka consumer timed out")
				} else {
					logrus.WithError(err).Error("kafka consumer error occurred")
				}
				continue // skip to next iteration
			}

			// Submit blocks until a worker is available
			as.workerPool.SubmitBlocking(msg)
		}
	}
}

func (as *AggregateStreamline) processMessage(msg *kafka1.Message) {
	// Unmarshal candlestick
	var candlestick kafka_models.CandleStick
	if err := json.Unmarshal(msg.Value, &candlestick); err != nil {
		logrus.Errorf("failed to unmarshal candlestick: %v", err)
		return
	}

	if err := as.aggregate(as.ctx, candlestick); err != nil {
		logrus.Errorf("failed to aggregate candlestick: %v", err)
		return
	}
}

func (as *AggregateStreamline) aggregate(ctx context.Context, candle kafka_models.CandleStick) error {
	// create state key
	key := fmt.Sprintf("%s:%s:%s", candle.Broker, candle.Symbol, candle.Timeframe)

	// load the existing candle from state store
	stateCandle, err := as.stateStore.Load(ctx, key)
	if err != nil {
		return err
	}

	if stateCandle == nil {
		// Candle is the first in the timeframe
		stateCandle = &candle
		as.emit(as.pubTopic, candle)

	} else if stateCandle.Timestamp < candle.Timestamp {
		// Candle timestamp has changed meaning the previous candle is closed
		as.emit(as.pubTopic, *stateCandle)

	} else if stateCandle.Timestamp == candle.Timestamp {
		// existing candle found - merge the new candle
		*stateCandle = stateCandle.Merge(candle)

	} else if stateCandle.Timestamp > candle.Timestamp {
		// late arrival or out of order message
		logrus.Warn("late or out of order message")
	}

	// save the updated window back to state store
	if err := as.stateStore.Store(ctx, key, stateCandle, time.Second*10 /*TODO*/); err != nil {
		return err
	}
	return nil
}

// emit sends a candlestick message to the specified Kafka topic and inserts it into the database.
func (as *AggregateStreamline) emit(topic string, candle kafka_models.CandleStick) error {
	// Produce the message
	if err := as.kafkaPub.Produce(&kafka1.Message{
		TopicPartition: kafka1.TopicPartition{
			Topic:     &topic,
			Partition: kafka1.PartitionAny,
		},
		Key:       fmt.Appendf(nil, "%s:%s", candle.Broker, candle.Symbol), // `broker:symbol`
		Value:     candle.ToByte(),
		Timestamp: time.Now(),
	}); err != nil {
		return fmt.Errorf("failed to produce candlestick: %w", err)
	}

	// Insert the message
	if err := as.candleRepo.Insert(as.ctx, candle); err != nil {
		logrus.Errorf("failed to insert candlestick: %v", err)
	}

	return nil
}

// Close gracefully cancels context and closes resources.
func (as *AggregateStreamline) Close(timeout time.Duration) {
	logrus.Info("stopping streamline...")

	// Close worker pool and wait for workers to complete
	as.workerPool.Close(timeout)

	// Close resources
	if err := as.kafkaSub.Close(); err != nil {
		logrus.WithError(err).Error("error closing consumer")
	}
	if err := as.kafkaPub.Close(timeout); err != nil {
		logrus.WithError(err).Error("error closing producer")
	}
	if err := as.stateStore.Close(); err != nil {
		logrus.WithError(err).Error("error closing state store")
	}
	logrus.Info("Streamline stopped.")
}

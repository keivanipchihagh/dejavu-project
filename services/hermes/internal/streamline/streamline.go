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

type AggregateStreamline struct {
	kafkaSub    kafka.Consumer               // Kafka consumer for reading candlestick messages
	kafkaPub    kafka.Producer               // Kafka producer for publishing aggregated candlesticks
	candleRepo  repositories.CandleStickRepo // Repository for storing and retrieving candlesticks
	store       StateStore                   // StateStore for holding intermediate aggregation state
	gracePeriod time.Duration                // Grace period before emitting or evicting a candle (used for handling late or out-of-order arrivals)
	ctx         context.Context              // Context for lifecycle and cancellation
	cancel      context.CancelFunc           // Cancel function for stopping the processing loop
	subTopic    string                       // Topic to subscribe to
	pubTopic    string                       // Topic to publish to
	workerPool  *pool.WorkerPool[*kafka1.Message]
}

type Streamline interface {
	Start() error
	Stop()
}

// NewStreamLine creates a new instance of Streamline.
//
// It initializes the internal context used for graceful shutdown,
// sets a default grace period for aggregation windows, and
// accepts Kafka producer/consumer and a state store as dependencies.
func NewStreamLine(kafkaPub kafka.Producer, kafkaSub kafka.Consumer, candleRepo repositories.CandleStickRepo, stateStore StateStore, subTopic string, pubTopic string) (Streamline, error) {
	ctx, cancel := context.WithCancel(context.Background())

	as := &AggregateStreamline{
		kafkaSub:    kafkaSub,
		kafkaPub:    kafkaPub,
		candleRepo:  candleRepo,
		store:       stateStore,
		gracePeriod: 10 * time.Second,
		ctx:         ctx,
		cancel:      cancel,
		subTopic:    subTopic,
		pubTopic:    pubTopic,
	}

	// 2) Create a WorkerPool that routes each *kafka1.Message into as.processMessage
	wp, err := pool.NewWorkPool(10, 10*time.Second, func(ctx context.Context, msg *kafka1.Message) {
		// inside the pool’s goroutine we just call your method
		as.processMessage(msg)
	})
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to create worker pool: %w", err)
	}
	as.workerPool = wp

	return as, nil
}

func (as *AggregateStreamline) Start() error {

	// Subscribe to topic
	if err := as.kafkaSub.Subscribe([]string{as.subTopic}); err != nil {
		return err
	}

	// Main consumption loop
	for {
		select {
		case <-as.ctx.Done():
			return nil
		default:
			msg, err := as.kafkaSub.ReadMessage(100 * time.Millisecond)
			if err != nil {
				logrus.Errorf("Consumer error: %v", err)
				continue
			}

			select {
			case <-as.ctx.Done():
				return nil
			default:
				as.workerPool.Submit(msg)
			}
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
	key := fmt.Sprintf("%s:%s:%s:%d", candle.Broker, candle.Symbol, candle.Timeframe, candle.Timestamp)

	stateCandle, err := as.store.Load(ctx, key)
	if err != nil {
		return err
	}

	if stateCandle == nil {
		// no existing candle - create a new one
		stateCandle = &candle
	} else {
		// existing candle found - merge the new candle
		mergeCandles(stateCandle, candle)
	}

	// save the updated window back to state store
	ttl := as.gracePeriod * 2 // Give some buffer beyond grace period
	if err := as.store.Store(ctx, key, stateCandle, ttl); err != nil {
		return err
	}

	// Log successful aggregation
	logrus.WithFields(logrus.Fields{
		"broker":    candle.Broker,
		"symbol":    candle.Symbol,
		"timeframe": candle.Timeframe,
		"timestamp": candle.Timestamp,
	}).Debug("aggregated candlestick stored")

	return nil
}

// mergeCandles updates the fields of the existing (old) candlestick with the values from a new one.
func mergeCandles(old *kafka_models.CandleStick, new kafka_models.CandleStick) {
	if new.EventTime < old.EventTime {
		old.Open = new.Open // earliest open
	}
	if new.EventTime > old.EventTime {
		old.Close = new.Close // latest close
	}
	old.High = max(old.High, new.High) // highest high
	old.Low = min(old.Low, new.Low)    // lowest low
	old.Volume += new.Volume           // total volume
}

func (as *AggregateStreamline) emitToKafka(topic string, candle kafka_models.CandleStick) error {
	// Marshal the candlestick tick into JSON payload
	payload, err := json.Marshal(candle)
	if err != nil {
		return fmt.Errorf("failed to marshal candlestick tick: %w", err)
	}

	// Create a message key using the broker and symbol
	key := fmt.Sprintf("%s:%s", candle.Broker, candle.Symbol)

	// Produce the message asynchronously to the Kafka topic
	if err := as.kafkaPub.Produce(&kafka1.Message{
		TopicPartition: kafka1.TopicPartition{
			Topic:     &topic,
			Partition: kafka1.PartitionAny,
		},
		Key:       []byte(key),
		Value:     payload,
		Timestamp: time.Now(),
	}); err != nil {
		return fmt.Errorf("failed to produce message: %w", err)
	}

	return nil
}

func (as *AggregateStreamline) storeToDb(candle kafka_models.CandleStick) {
	as.candleRepo.Insert(as.ctx, candle)
}

// Stop gracefully cancels context and closes resources.
func (as *AggregateStreamline) Stop() {
	logrus.Info("stopping streamline...")

	// Close resources
	if err := as.kafkaSub.Close(); err != nil {
		logrus.WithError(err).Error("error closing consumer")
	}
	if err := as.kafkaPub.Close(); err != nil {
		logrus.WithError(err).Error("error closing producer")
	}
	as.store.Close()
	logrus.Info("streamline stopped")
}

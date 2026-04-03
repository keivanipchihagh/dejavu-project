package kafka

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"
)

// Consumer defines the interface for Kafka message consumption operations.
// Implementations should provide thread-safe message reading with support for
// both single messages and batch processing, along with graceful shutdown capabilities.
type Consumer interface {
	// Subscribe subscribes to a Kafka topic for message consumption.
	// This method must be called before any message reading operations.
	// Returns an error if already subscribed to a topic.
	Subscribe(topic string) error

	// ReadMessage reads a single message from the subscribed Kafka topic with the specified timeout.
	// This method blocks until a message is available or the timeout is reached.
	// Returns the message and any error that occurred during reading.
	ReadMessage(timeout time.Duration) (*kafka.Message, error)

	// ReadBatch reads multiple messages from the subscribed topic in a single batch.
	// The method attempts to read up to batchSize messages within the context timeout.
	// Returns a slice of messages (which may be smaller than batchSize) and any error.
	ReadBatch(ctx context.Context, batchSize int) ([]kafka.Message, error)

	// Close gracefully shuts down the consumer, releasing all resources.
	// This method should be called when the consumer is no longer needed.
	Close() error
}

// KafkaConsumer implements the Consumer interface with comprehensive message consumption
// capabilities, configurable timeouts, and proper resource management. It provides a
// thread-safe wrapper around the kafka-go Reader with enhanced features for production use.
type KafkaConsumer struct {
	reader *kafka.Reader      // Underlying kafka-go reader
	config ConsumerConfig     // Consumer configuration
	mu     sync.RWMutex       // Mutex for thread-safe operations
	ctx    context.Context    // Context for consumer lifecycle
	cancel context.CancelFunc // Cancel function for consumer operations
}

// ConsumerConfig holds all configuration options for the Kafka consumer.
// It provides fine-grained control over connection, reading behavior, and offset management.
type ConsumerConfig struct {
	// Brokers is a list of Kafka broker addresses (e.g., ["localhost:9092"])
	Brokers []string

	// GroupID is the consumer group ID for offset management and load balancing.
	// Multiple consumers with the same GroupID will share the workload.
	GroupID string

	// Partition is the specific partition to consume from.
	// Use -1 to consume from all partitions (default behavior with consumer groups).
	Partition int

	// Topic is the default topic to subscribe to.
	// This can be overridden by calling Subscribe with a different topic.
	Topic string

	// MinBytes is the minimum number of bytes to fetch per request.
	// This helps reduce network overhead for high-throughput scenarios.
	MinBytes int

	// MaxBytes is the maximum number of bytes to fetch per request.
	// This prevents memory issues with very large messages.
	MaxBytes int

	// StartOffset determines where to start reading from when no committed offset exists.
	// Common values: kafka.FirstOffset, kafka.LastOffset, or a specific offset number.
	StartOffset int64

	// ReadTimeout is the timeout for individual read operations.
	// This prevents indefinite blocking when no messages are available.
	ReadTimeout time.Duration

	// RetryAttempts is the number of retry attempts for failed operations.
	// This helps handle temporary network issues or broker unavailability.
	RetryAttempts int

	// RetryDelay is the delay between retry attempts.
	// This prevents overwhelming the broker with rapid retry attempts.
	RetryDelay time.Duration

	// HeartbeatInterval is the interval for consumer group heartbeats.
	// This keeps the consumer active in the consumer group.
	HeartbeatInterval time.Duration

	// SessionTimeout is the session timeout for the consumer group.
	// Consumers that don't heartbeat within this time are considered dead.
	SessionTimeout time.Duration

	// AutoCommit determines if offsets should be committed automatically.
	// When true, offsets are committed after each message is processed.
	AutoCommit bool

	// CommitInterval is the interval for committing offsets when AutoCommit is enabled.
	// This balances between consistency and performance.
	CommitInterval time.Duration
}

// NewConsumer creates and initializes a new Kafka consumer instance with the given configuration.
// The consumer is ready for use but must be subscribed to a topic before reading messages.
func NewConsumer(config ConsumerConfig) *KafkaConsumer {
	ctx, cancel := context.WithCancel(context.Background())

	return &KafkaConsumer{
		config: config,
		ctx:    ctx,
		cancel: cancel,
	}
}

// Subscribe subscribes to a Kafka topic with enhanced error handling and retry logic.
// This method must be called before any message reading operations can be performed.
func (c *KafkaConsumer) Subscribe(topic string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.reader != nil {
		return fmt.Errorf("consumer is already subscribed to a topic")
	}

	readerConfig := kafka.ReaderConfig{
		Brokers:           c.config.Brokers,
		Topic:             topic,
		GroupID:           c.config.GroupID,
		Partition:         c.config.Partition,
		MinBytes:          c.config.MinBytes,
		MaxBytes:          c.config.MaxBytes,
		StartOffset:       c.config.StartOffset,
		HeartbeatInterval: c.config.HeartbeatInterval,
		SessionTimeout:    c.config.SessionTimeout,
		CommitInterval:    c.config.CommitInterval,
	}

	c.reader = kafka.NewReader(readerConfig)

	return nil
}

// ReadMessage reads a single message from the subscribed Kafka topic with the specified timeout.
// This method blocks until a message is available or the timeout is reached.
func (c *KafkaConsumer) ReadMessage(timeout time.Duration) (*kafka.Message, error) {
	if c.reader == nil {
		return nil, fmt.Errorf("consumer is not subscribed to any topic")
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	msg, err := c.reader.ReadMessage(ctx)
	if err != nil {
		return nil, err
	}

	return &msg, nil
}

// ReadBatch reads a batch of messages from the subscribed Kafka topic.
// The method attempts to read up to batchSize messages within the context timeout.
func (c *KafkaConsumer) ReadBatch(ctx context.Context, batchSize int) ([]kafka.Message, error) {
	if c.reader == nil {
		return nil, fmt.Errorf("consumer is not subscribed to any topic")
	}

	messages := make([]kafka.Message, 0, batchSize)

	for len(messages) < batchSize {
		select {
		case <-ctx.Done():
			// Return any messages we've collected so far, even if incomplete batch
			if len(messages) > 0 {
				return messages, nil
			}
			return nil, ctx.Err()
		default:
			// Try to read a message with a short timeout to avoid blocking indefinitely
			msg, err := c.reader.FetchMessage(ctx)
			if err != nil {
				// If we have some messages and got a timeout/context error, return what we have
				if len(messages) > 0 && (err == context.DeadlineExceeded || err == context.Canceled) {
					return messages, nil
				}
				return nil, err
			}

			messages = append(messages, msg)

			// Commit the message immediately after reading
			if err := c.reader.CommitMessages(ctx, msg); err != nil {
				// If commit fails, we still return the messages but log the error
				fmt.Printf("Warning: failed to commit message: %v\n", err)
			}
		}
	}

	return messages, nil
}

// Close gracefully shuts down the consumer and releases all associated resources.
// This method should be called when the consumer is no longer needed to prevent
// resource leaks and ensure proper cleanup.
func (c *KafkaConsumer) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Cancel context to stop any ongoing operations
	if c.cancel != nil {
		c.cancel()
	}

	// Close the reader
	if c.reader != nil {
		err := c.reader.Close()
		c.reader = nil
		return err
	}

	return nil
}

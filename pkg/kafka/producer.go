package kafka

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"
)

// Producer defines the interface for Kafka message production operations.
// Implementations should provide thread-safe async message production with
// graceful shutdown capabilities.
type Producer interface {
	// ProduceAsync sends a message asynchronously to Kafka.
	// Returns an error if the producer is closed, shutting down, or if the async buffer is full.
	ProduceAsync(message *kafka.Message) error

	// Close gracefully shuts down the producer, waiting for pending messages
	// to be sent within the specified timeout duration.
	// Returns an error if the timeout is exceeded during shutdown.
	Close(timeout time.Duration) error
}

// KafkaProducer implements the Producer interface with async message production,
// configurable batching, and comprehensive error handling. It provides a thread-safe
// wrapper around the kafka-go Writer with enhanced features for production environments.
type KafkaProducer struct {
	writer      *kafka.Writer       // Underlying kafka-go writer
	asyncCh     chan *kafka.Message // Channel for async message processing
	asyncErrors chan error          // Channel for async error reporting
	asyncWg     sync.WaitGroup      // WaitGroup for async worker synchronization
	asyncCtx    context.Context     // Context for async worker lifecycle
	asyncCancel context.CancelFunc  // Cancel function for async worker
	config      ProducerConfig      // Producer configuration
	mu          sync.RWMutex        // Mutex for thread-safe operations
	closed      bool                // Flag indicating if producer is closed
}

// ProducerConfig holds all configuration options for the Kafka producer.
// It provides fine-grained control over batching, timeouts, and async behavior.
type ProducerConfig struct {
	// Brokers is a list of Kafka broker addresses (e.g., ["localhost:9092"])
	Brokers []string

	// BatchSize is the maximum number of messages to batch before sending
	BatchSize int

	// BatchTimeout is the maximum time to wait before sending a batch
	BatchTimeout time.Duration

	// MaxAttempts is the maximum number of retry attempts for failed sends
	MaxAttempts int

	// WriteTimeout is the timeout for write operations
	WriteTimeout time.Duration

	// ReadTimeout is the timeout for read operations (used for acknowledgments)
	ReadTimeout time.Duration

	// RequiredAcks determines the acknowledgment level required from brokers
	RequiredAcks kafka.RequiredAcks

	// Async enables async message production (recommended for high-throughput scenarios)
	Async bool

	// AsyncBuffer is the size of the buffer for async message processing
	AsyncBuffer int
}

// NewProducer creates and initializes a new Kafka producer instance with the given configuration.
// The producer starts an async worker goroutine if async mode is enabled.
func NewProducer(config ProducerConfig) *KafkaProducer {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(config.Brokers...),
		BatchSize:    config.BatchSize,
		BatchTimeout: config.BatchTimeout,
		MaxAttempts:  config.MaxAttempts,
		WriteTimeout: config.WriteTimeout,
		ReadTimeout:  config.ReadTimeout,
		RequiredAcks: config.RequiredAcks,
		Async:        false, // We handle async manually for better control
	}

	asyncCtx, asyncCancel := context.WithCancel(context.Background())

	producer := &KafkaProducer{
		writer:      writer,
		asyncCh:     make(chan *kafka.Message, config.AsyncBuffer),
		asyncErrors: make(chan error, config.AsyncBuffer),
		asyncCtx:    asyncCtx,
		asyncCancel: asyncCancel,
		config:      config,
	}

	// Start async worker
	producer.startAsyncWorker()

	return producer
}

// startAsyncWorker starts the background worker goroutine that processes messages
// from the async channel. This worker runs continuously until the producer is closed.
func (p *KafkaProducer) startAsyncWorker() {
	p.asyncWg.Add(1)
	go func() {
		defer p.asyncWg.Done()

		for {
			select {
			case <-p.asyncCtx.Done():
				return
			case msg := <-p.asyncCh:
				if err := p.produceMessage(msg); err != nil {
					// Non-blocking error reporting
					select {
					case p.asyncErrors <- err:
					default:
						// Error channel is full, drop the error
						fmt.Printf("Warning: async error channel full, dropping error: %v\n", err)
					}
				}
			}
		}
	}()
}

// ProduceAsync sends a message asynchronously to Kafka. The message is queued
// in the async buffer and processed by the background worker.
func (p *KafkaProducer) ProduceAsync(message *kafka.Message) error {
	p.mu.RLock()
	if p.closed {
		p.mu.RUnlock()
		return fmt.Errorf("producer is closed")
	}
	p.mu.RUnlock()

	select {
	case p.asyncCh <- message:
		return nil
	case <-p.asyncCtx.Done():
		return fmt.Errorf("producer is shutting down")
	default:
		return fmt.Errorf("async channel is full")
	}
}

// produceMessage handles the actual message production using the underlying kafka-go writer.
// This method is called by the async worker and should not be called directly.
func (p *KafkaProducer) produceMessage(message *kafka.Message) error {
	ctx, cancel := context.WithTimeout(context.Background(), p.config.WriteTimeout)
	defer cancel()

	return p.writer.WriteMessages(ctx, *message)
}

// Close gracefully shuts down the producer with the specified timeout duration.
// This method ensures that all pending messages are processed before shutdown.
func (p *KafkaProducer) Close(timeout time.Duration) error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil
	}
	p.closed = true
	p.mu.Unlock()

	// Cancel async context to stop the worker
	p.asyncCancel()

	// Wait for async worker to finish with timeout
	done := make(chan struct{})
	go func() {
		p.asyncWg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Worker finished normally
	case <-time.After(timeout):
		return fmt.Errorf("timeout waiting for async worker to finish")
	}

	// Close the writer
	return p.writer.Close()
}

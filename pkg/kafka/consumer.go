package kafka

import (
	"errors"
	"maps"
	"math"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

type Consumer interface {
	Subscribe(topics []string) error
	ReadMessage(timeout time.Duration) (*kafka.Message, error)
	CommitMessage(message *kafka.Message) error
	CommitAllPartitions() error
	Close() error
}

var (
	defaultConsumerConfigs = kafka.ConfigMap{
		"StatisticsIntervalMs": 3_000, // interval in milliseconds for emitting metrics.
	}
)

type consumer struct {
	consumer   *kafka.Consumer
	eventsChan chan kafka.Event
}

func NewConsumer(configs kafka.ConfigMap) (Consumer, error) {
	finalConfigs := maps.Clone(defaultConsumerConfigs)
	maps.Copy(finalConfigs, configs)
	c, err := kafka.NewConsumer(&finalConfigs)
	if err != nil {
		return nil, err
	}
	eventsChan := make(chan kafka.Event, 1000)
	return &consumer{
		consumer:   c,
		eventsChan: eventsChan,
	}, nil
}

// Subscribe subscribes the consumer to the specified topics.
// It starts the background partition assignment process.
func (c *consumer) Subscribe(topics []string) error {
	return c.consumer.SubscribeTopics(topics, nil)
}

// ReadMessage polls the consumer for a single message. It waits
// up to the given timeout duration; for no timeout, pass zero.
// Internally it uses kafka.Consumer.Poll with the remaining
// milliseconds, handling errors, Kafka events, and timeouts.
func (c *consumer) ReadMessage(timeout time.Duration) (*kafka.Message, error) {
	var absTimeout time.Time
	var timeoutMs int

	if timeout > 0 {
		absTimeout = time.Now().Add(timeout)
		timeoutMs = (int)(timeout.Seconds() * 1000.0)
	} else {
		timeoutMs = (int)(timeout)
	}

	for {
		ev := c.consumer.Poll(timeoutMs)
		switch e := ev.(type) {
		case *kafka.Message:
			if e.TopicPartition.Error != nil {
				return e, e.TopicPartition.Error
			}
			return e, nil
		case kafka.Error:
			return nil, e
		case nil:
		default:
			c.eventsChan <- ev
		}

		if timeout > 0 {
			// Calculate remaining time
			timeoutMs = int(math.Max(0.0, float64(time.Until(absTimeout)*1000.0)))
		}
		if timeoutMs == 0 && ev == nil {
			return nil, errors.New("read timeout")
		}
	}
}

// CommitMessage commits the offset of the provided message
// synchronously and returns an error if the commit fails.
func (c *consumer) CommitMessage(message *kafka.Message) error {
	_, err := c.consumer.CommitMessage(message)
	return err
}

// CommitAllPartitions commits offsets for all partitions
// assigned to this consumer and returns any error encountered.
func (c *consumer) CommitAllPartitions() error {
	_, err := c.consumer.Commit()
	return err
}

// Close cleanly closes the Kafka consumer if not already closed.
// It returns an error if closing fails.
func (c *consumer) Close() error {
	if !c.consumer.IsClosed() {
		return c.consumer.Close()
	}
	return nil
}

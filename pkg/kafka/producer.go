package kafka

import (
	"fmt"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/sirupsen/logrus"
)

type Producer interface {
	Produce(message *kafka.Message) error
	ProduceAsync(message *kafka.Message) error
	Close(timeout time.Duration) error
}

type producer struct {
	producer *kafka.Producer
}

// ProduceAsync enqueues the message for asynchronous delivery to Kafka.
// Delivery reports will be returned on the producer's Events() channel (not handled here).
func NewProducer(configs kafka.ConfigMap) (Producer, error) {
	p, err := kafka.NewProducer(&configs)
	if err != nil {
		return nil, err
	}

	producer := &producer{producer: p}

	md, err := producer.GetMetadata()
	if err != nil {
		return nil, err
	}

	logrus.Infof("Connected to Kafka cluster: %v", md.Brokers)
	return producer, nil
}

// ProduceAsync enqueues the message for asynchronous delivery to Kafka.
func (p *producer) ProduceAsync(message *kafka.Message) error {
	return p.producer.Produce(message, nil)
}

// Produce synchronously sends a message to Kafka and waits for its delivery report.
// On success, it returns nil; otherwise, it returns an error. Note that the
// delivery report might not necessarily indicate that the message was actually
// written to Kafka, but rather that the message was successfully transmitted to
// the Kafka broker. See the Kafka documentation for more details.
func (p *producer) Produce(message *kafka.Message) error {
	eventChan := make(chan kafka.Event, 1)
	err := p.producer.Produce(message, eventChan)
	if err != nil {
		return err
	}
	switch ev := (<-eventChan).(type) {
	case *kafka.Message:
		if ev.TopicPartition.Error != nil {
			return ev.TopicPartition.Error
		}
	}
	return nil
}

// Close cleanly closes the Kafka producer if not already closed.
// It flushes the events to broker and waits up to timeout for outstanding messages
// to be sent. It returns an error if closing fails.
func (p *producer) Close(timeout time.Duration) error {
	// Flush will wait up to timeout for outstanding messages
	pending := p.producer.Flush(int(timeout.Milliseconds()))
	// Close the producer and underlying network connections
	p.producer.Close()

	if pending > 0 {
		return fmt.Errorf("couldn't flush %d events within timeout", pending)
	}
	return nil
}

// GetMetadata fetches cluster metadata from one of the brokers
// and returns it. It times out after the given duration if the
// metadata cannot be fetched within that time.
func (p *producer) GetMetadata() (*kafka.Metadata, error) {
	metadata, err := p.producer.GetMetadata(nil, true, 1000)
	if err != nil {
		return nil, err
	}
	return metadata, nil
}

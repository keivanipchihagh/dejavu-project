package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	kafka1 "github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/dejavu-project/pkg/kafka"
	"github.com/dejavu-project/services/hermes/internal/kline"
	"github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"
)

type KlineWebsocket struct {
	kline     kline.Kline
	kafkaPub  kafka.Producer
	topic     string
	conn      *websocket.Conn
	ctx       context.Context
	cancel    context.CancelFunc
	reconnect chan struct{}
	mu        sync.RWMutex
}

func NewKlineWebsocket(kline kline.Kline, kafkaPub kafka.Producer, topic string) *KlineWebsocket {
	ctx, cancel := context.WithCancel(context.Background())
	return &KlineWebsocket{
		kline:     kline,
		kafkaPub:  kafkaPub,
		topic:     topic,
		reconnect: make(chan struct{}, 1),
		ctx:       ctx,
		cancel:    cancel,
	}
}

// ProduceTick sends a candlestick tick message to the specified Kafka topic asynchronously.
// It marshals the tick into JSON format and constructs a message key using the broker and symbol.
func (kw *KlineWebsocket) ProduceTick(candle models.CandleStick) {
	// Marshal the candlestick tick into JSON payload
	payload, err := json.Marshal(candle)
	if err != nil {
		logrus.WithError(err).Errorf("failed to marshal candlestick")
		return // Return early on marshaling error
	}

	// create redis key
	key := fmt.Sprintf("%s:%s:%s:%d", candle.Broker, candle.Symbol, candle.Timeframe, candle.Timestamp)

	// Produce the message asynchronously to the Kafka topic
	if err := kw.kafkaPub.ProduceAsync(&kafka1.Message{
		TopicPartition: kafka1.TopicPartition{
			Topic:     &kw.topic,
			Partition: kafka1.PartitionAny,
		},
		Key:       []byte(key),
		Value:     payload,
		Timestamp: time.Now(),
	}); err != nil {
		logrus.WithError(err).Errorf("failed to produce message: %s", key)
	}
}

// readMessages runs an infinite loop that reads messages from the WebSocket
// connection and parses them into a generic data structure using the broker's
// ParseMessage method. If the context is canceled, the loop exits and the
// connection is closed. If the connection is lost, the loop exits and a
// reconnect signal is sent.
func (kw *KlineWebsocket) readMessages() {
	// Close connection on exit and signal reconnect
	defer func() {
		kw.disconnect()
		select {
		case kw.reconnect <- struct{}{}:
		default:
		}
	}()

	for {
		select {
		case <-kw.ctx.Done():
			return
		default:
			// Read next message
			_, msg, err := kw.conn.ReadMessage()
			if err != nil {
				logrus.WithError(err).Error("error reading message")
				return
			}
			// Parse message
			candleStick, err := kw.kline.ParseMessage(msg)
			if err != nil {
				logrus.WithError(err).Error("error parsing message")
				continue
			}
			// Produce to Kafka
			kw.ProduceTick(*candleStick)
			logrus.Info("produced tick")
		}
	}
}

// connectWithRetry attempts to establish a WebSocket connection using the
// URL from the config with retry logic. It will continuously retry the
// connection until it is successful, or the context is canceled. If the
// connection is canceled, it returns the context error.
func (kw *KlineWebsocket) connectWithRetry() error {
	for {
		// Try establishing a connection
		conn, err := kw.kline.Connect(kw.ctx)
		kw.conn = conn
		if err == nil {
			logrus.Info("connected")
			return nil
		}

		logrus.WithError(err).Info("connection failed. retrying...")

		select {
		case <-kw.ctx.Done():
			return kw.ctx.Err()
		case <-time.After(1 * time.Second):
			// Continue retry loop
		}
	}
}

// connectionLoop runs an infinite loop that attempts to establish a connection
// using the URL from the config with retry logic. Once connected, it starts a
// message reader goroutine. If the connection is lost, it waits for a reconnection
// signal or context cancellation. If the context is canceled, it returns.
// Otherwise, it attempts to reconnect.
func (kw *KlineWebsocket) connectionLoop() {
	for {
		// Attempt connection with retry logic
		if err := kw.connectWithRetry(); err != nil {
			logrus.WithError(err).Infof("connection failed")
			return
		}

		// Start message reader
		go kw.readMessages()

		// Wait for reconnection signal or context cancellation
		select {
		case <-kw.ctx.Done():
			return
		case <-kw.reconnect:
			logrus.Info("reconnecting...")
			kw.disconnect()
		}
	}
}

// Start starts the connection loop
func (kw *KlineWebsocket) Start() {
	go kw.connectionLoop()
}

// disconnect closes the WebSocket connection and marks it as disconnected.
// It is safe to call even if the connection is already closed.
func (kw *KlineWebsocket) disconnect() {
	if kw.conn != nil {
		kw.conn.Close()
		kw.conn = nil
		logrus.Info("disconnected")
	}
}

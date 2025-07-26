package ingest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sync"
	"time"

	kafka1 "github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/dejavu-project/pkg/kafka"
	"github.com/dejavu-project/pkg/kafka/models"
	kafka_models "github.com/dejavu-project/pkg/kafka/models"
	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"
)

type BrokerConfig interface {
	GetURL() url.URL
	GetName() string
	ParseMessage([]byte) (kafka_models.CandleStick, error)
}

type WebSocketManager struct {
	config    BrokerConfig
	conn      *websocket.Conn
	ctx       context.Context
	reconnect chan struct{}
	mu        sync.RWMutex
	kafkaPub  kafka.Producer
}

func NewWebSocketManager(config BrokerConfig, kafkaPub kafka.Producer) *WebSocketManager {
	return &WebSocketManager{
		config:    config,
		ctx:       context.Background(),
		reconnect: make(chan struct{}, 1),
		kafkaPub:  kafkaPub,
	}
}

// connect attempts to establish a WebSocket connection to the configured broker.
func (w *WebSocketManager) connect() error {
	url := w.config.GetURL()

	logrus.Printf("[%s] connecting to %s", w.config.GetName(), url.String())
	conn, _, err := websocket.DefaultDialer.Dial(url.String(), nil)
	if err != nil {
		return err
	}

	w.mu.Lock()
	w.conn = conn
	w.mu.Unlock()

	logrus.Printf("[%s] connected", w.config.GetName())
	return nil
}

// disconnect closes the WebSocket connection and marks it as disconnected.
// It is safe to call even if the connection is already closed.
func (w *WebSocketManager) disconnect() {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.conn != nil {
		w.conn.Close()
		logrus.Printf("[%s] disconnected", w.config.GetName())
	}
}

// ProduceTick sends a candlestick tick message to the specified Kafka topic asynchronously.
// It marshals the tick into JSON format and constructs a message key using the broker and symbol.
func (w *WebSocketManager) ProduceTick(topic string, candle models.CandleStick) error {
	// Marshal the candlestick tick into JSON payload
	payload, err := json.Marshal(candle)
	if err != nil {
		return fmt.Errorf("failed to marshal candlestick tick: %w", err)
	}

	// Create a message key using the broker and symbol
	key := fmt.Sprintf("%s:%s", candle.Broker, candle.Symbol)

	// Produce the message asynchronously to the Kafka topic
	if err := w.kafkaPub.ProduceAsync(&kafka1.Message{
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

// readMessages runs an infinite loop that reads messages from the WebSocket
// connection and parses them into a generic data structure using the broker's
// ParseMessage method. If the context is canceled, the loop exits and the
// connection is closed. If the connection is lost, the loop exits and a
// reconnect signal is sent.
func (w *WebSocketManager) readMessages() {
	// Close connection on exit and signal reconnect
	defer func() {
		w.disconnect()
		select {
		case w.reconnect <- struct{}{}:
		default:
		}
	}()

	for {
		select {
		case <-w.ctx.Done():
			return
		default:
			// Read next message
			_, message, err := w.conn.ReadMessage()
			if err != nil {
				logrus.Printf("[%s] read error: %v", w.config.GetName(), err)
				return
			}
			// Parse message
			data, err := w.config.ParseMessage(message)
			if err != nil {
				logrus.Printf("[%s] parse error: %v", w.config.GetName(), err)
				continue
			}
			// Produce to Kafka
			w.ProduceTick("topic", data)
			logrus.Printf("[%s] read message: %v", w.config.GetName(), data)
		}
	}
}

// connectWithRetry attempts to establish a WebSocket connection using the
// URL from the config with retry logic. It will continuously retry the
// connection until it is successful, or the context is canceled. If the
// connection is canceled, it returns the context error.
func (w *WebSocketManager) connectWithRetry() error {
	for {
		// Try establishing a connection
		err := w.connect()
		if err == nil {
			logrus.Printf("[%s] connected", w.config.GetName())
			return nil
		}

		logrus.Printf("[%s] connection failed: %v, retrying...", w.config.GetName(), err)

		select {
		case <-w.ctx.Done():
			return w.ctx.Err()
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
func (w *WebSocketManager) connectionLoop() {
	for {
		// Attempt connection with retry logic
		if err := w.connectWithRetry(); err != nil {
			logrus.Printf("[%s] connection failed: %v", w.config.GetName(), err)
			return
		}

		// Start message reader
		go w.readMessages()

		// Wait for reconnection signal or context cancellation
		select {
		case <-w.ctx.Done():
			return
		case <-w.reconnect:
			logrus.Printf("[%s] reconnecting...", w.config.GetName())
			w.disconnect()
		}
	}
}

// Start starts the connection loop
func (w *WebSocketManager) Start() {
	go w.connectionLoop()
}

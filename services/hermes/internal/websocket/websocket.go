package websocket

import (
	"context"
	"sync"
	"time"

	"github.com/dejavu-project/services/hermes/internal/config"
	"github.com/dejavu-project/services/hermes/internal/kline"
	"github.com/dejavu-project/services/hermes/pkg/repositories"
	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"
)

type KlineWebsocket struct {
	kline           kline.Kline
	candleStickRepo repositories.CandleStickRepo
	conn            *websocket.Conn
	ctx             context.Context
	cancel          context.CancelFunc
	reconnect       chan struct{}
	mu              sync.RWMutex
	logger          *logrus.Entry

	// Batching queue system
	queue *CandleStickQueue

	// Configuration
	config *config.Websocket
}

func NewKlineWebsocket(kline kline.Kline, candleStickRepo repositories.CandleStickRepo, cfg *config.Websocket) *KlineWebsocket {
	ctx, cancel := context.WithCancel(context.Background())

	ws := &KlineWebsocket{
		kline:           kline,
		candleStickRepo: candleStickRepo,
		reconnect:       make(chan struct{}, 1),
		ctx:             ctx,
		cancel:          cancel,
		config:          cfg,
		queue:           NewCandleStickQueue(ctx, candleStickRepo, cfg),
		logger: logrus.WithFields(logrus.Fields{
			"module": "websocket",
			"kline":  kline.GetName(),
		}),
	}

	return ws
}

// readMessages runs an infinite loop that reads messages from the WebSocket
// connection and parses them into a generic data structure using the broker's
// ParseMessage method. If the context is canceled, the loop exits and the
// connection is closed. If the connection is lost, the loop exits and a
// reconnect signal is sent.
func (kw *KlineWebsocket) readMessages() {
	// Close the connection and send a reconnect signal when the context is canceled
	defer func() {
		kw.disconnect()
		select {
		case kw.reconnect <- struct{}{}:
		default:
		}
	}()

	// Read messages from the WebSocket connection
	for {
		select {
		case <-kw.ctx.Done():
			return
		default:
			// Read next message
			_, msg, err := kw.conn.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					kw.logger.WithError(err).Error("unexpected close error")
				} else {
					kw.logger.WithError(err).Debug("connection closed")
				}
				return
			}

			// Parse message
			candleStick, err := kw.kline.ParseMessage(msg)
			if err != nil {
				kw.logger.WithError(err).Error("error parsing message")
				continue
			}

			if candleStick != nil {
				// Add to batching queue
				kw.queue.Add(*candleStick)
			}
		}
	}
}

// connectWithRetry attempts to establish a WebSocket connection using the
// URL from the config with exponential backoff retry logic. It will continuously retry the
// connection until it is successful, or the context is canceled.
func (kw *KlineWebsocket) connectWithRetry() error {
	for {
		// Try establishing a connection
		conn, err := kw.kline.Connect()
		if err == nil {
			kw.mu.Lock()
			kw.conn = conn
			kw.mu.Unlock()
			kw.logger.Info("connected successfully")
			return nil
		}

		kw.logger.WithError(err).Info("connection failed, retrying...")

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
			kw.logger.WithError(err).Info("connection failed permanently")
			return
		}

		// Start reading messages
		go kw.readMessages()

		// Wait for reconnection signal or context cancellation
		select {
		case <-kw.ctx.Done():
			return
		case <-kw.reconnect:
			kw.logger.Info("reconnecting...")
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
	kw.mu.Lock()
	defer kw.mu.Unlock()

	if kw.conn != nil {
		kw.conn.Close()
		kw.conn = nil
		kw.logger.Info("disconnected")
	}
}

// Close gracefully stops the websocket and cleans up resources
func (kw *KlineWebsocket) Close() {
	// Stop the queue
	if kw.queue != nil {
		kw.queue.Close()
	}

	// Flush any remaining items in the queue
	kw.queue.Flush()

	// Cancel the context and close the connection
	kw.disconnect()
	kw.cancel()

	kw.logger.Info("websocket stopped")
}

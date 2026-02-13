package websocket

import (
	"context"
	"sync"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/repositories"
	"github.com/dejavu-project/services/hermes/internal/config"
	"github.com/dejavu-project/services/hermes/internal/kline"
	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"
)

// KlineWebsocket manages a WebSocket connection for streaming candlestick data.
// It handles connection lifecycle, automatic reconnection, message parsing,
// and batched persistence of candlestick data to the database.
type KlineWebsocket struct {
	kline           kline.Kline
	candleStickRepo repositories.CandleStickRepository
	conn            *websocket.Conn
	ctx             context.Context
	cancel          context.CancelFunc
	reconnect       chan struct{}
	mu              sync.RWMutex
	logger          *logrus.Entry
	queue           *CandleStickQueue // Batching queue for efficient database writes
	config          *config.WebsocketConfig
}

// NewKlineWebsocket creates a new WebSocket instance for streaming candlestick data.
// The WebSocket will automatically handle connection management and data batching.
func NewKlineWebsocket(kline kline.Kline, candleStickRepo repositories.CandleStickRepository, cfg *config.WebsocketConfig) *KlineWebsocket {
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

// Start initiates the WebSocket connection and begins processing messages.
// This method is non-blocking and will run the connection loop in a separate goroutine.
func (kw *KlineWebsocket) Start() {
	kw.logger.Info("starting websocket connection")
	kw.connectionLoop()
}

// connectionLoop manages the WebSocket connection lifecycle with automatic reconnection.
// It continuously attempts to establish and maintain a connection, handling
// disconnections and reconnection requests.
func (kw *KlineWebsocket) connectionLoop() {
	for {
		select {
		case <-kw.ctx.Done():
			kw.logger.Debug("connection loop stopped by context cancellation")
			return
		default:
			// Attempt to establish connection with retry logic
			if err := kw.connectWithRetry(); err != nil {
				if err == context.Canceled {
					kw.logger.Info("connection loop stopped by context cancellation")
				} else {
					kw.logger.WithError(err).Error("connection failed permanently")
				}
				return
			}

			// Start message processing in a separate goroutine
			go kw.readMessages()

			// Wait for reconnection signal or context cancellation
			select {
			case <-kw.ctx.Done():
				kw.logger.Debug("connection loop stopped by context cancellation")
				return
			case <-kw.reconnect:
				kw.logger.Info("reconnection requested")
				kw.disconnect()
			}
		}
	}
}

// connectWithRetry attempts to establish a WebSocket connection with exponential backoff.
// It will continuously retry until successful or the context is canceled.
func (kw *KlineWebsocket) connectWithRetry() error {
	retryStrategy := NewRetryStrategy(10*time.Second, 1.5)
	delay := retryStrategy.CalculateBackoffDelay()

	logger := kw.logger.WithField("delay", delay.String())

	for {
		logger.Debug("attempting connection")

		// Try establishing a connection
		conn, err := kw.kline.Connect()
		if err == nil {
			kw.setConnection(conn)
			kw.logger.Info("connection established successfully")
			return nil
		}

		logger.WithError(err).Info("connection failed, retrying")

		// Wait before retry with exponential backoff
		select {
		case <-kw.ctx.Done():
			return kw.ctx.Err()
		case <-time.After(delay):
			// Increase backoff for next attempt
			delay = retryStrategy.CalculateBackoffDelay()
		}
	}
}

// readMessages continuously reads and processes messages from the WebSocket connection.
// It parses incoming messages into candlestick data and adds them to the batching queue.
// The method exits when the connection is closed or the context is canceled.
func (kw *KlineWebsocket) readMessages() {
	defer func() {
		kw.disconnect()
		kw.signalReconnect()
	}()

	for {
		select {
		case <-kw.ctx.Done():
			return
		default:
			if err := kw.processNextMessage(); err != nil {
				return
			}
		}
	}
}

// processNextMessage reads and processes a single message from the WebSocket.
// Returns an error if the connection should be closed.
func (kw *KlineWebsocket) processNextMessage() error {
	conn := kw.getConnection()
	if conn == nil {
		return context.Canceled
	}

	// Read next message
	_, msg, err := conn.ReadMessage()
	if err != nil {
		return kw.handleReadError(err)
	}

	// Parse and process the message
	return kw.handleMessage(msg)
}

// handleReadError processes WebSocket read errors and determines if the connection
// should be closed or if it's a normal disconnection.
func (kw *KlineWebsocket) handleReadError(err error) error {
	if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
		kw.logger.WithError(err).Debug("connection closed normally")
	} else {
		kw.logger.WithError(err).Error("unexpected connection close")
	}
	return err
}

// handleMessage parses a WebSocket message and adds valid candlestick data to the queue.
func (kw *KlineWebsocket) handleMessage(msg []byte) error {
	candleStick, err := kw.kline.ParseMessage(msg)
	if err != nil {
		kw.logger.WithError(err).Error("failed to parse message")
		return nil // Continue processing other messages
	}

	if candleStick != nil {
		kw.queue.Add(*candleStick)
	}

	return nil
}

// setConnection safely sets the WebSocket connection.
func (kw *KlineWebsocket) setConnection(conn *websocket.Conn) {
	kw.mu.Lock()
	defer kw.mu.Unlock()
	kw.conn = conn
}

// getConnection safely retrieves the current WebSocket connection.
func (kw *KlineWebsocket) getConnection() *websocket.Conn {
	kw.mu.RLock()
	defer kw.mu.RUnlock()
	return kw.conn
}

// disconnect safely closes the WebSocket connection and clears the reference.
// It is safe to call even if the connection is already closed.
func (kw *KlineWebsocket) disconnect() {
	kw.mu.Lock()
	defer kw.mu.Unlock()

	if kw.conn != nil {
		kw.conn.Close()
		kw.conn = nil
		kw.logger.Debug("connection closed")
	}
}

// signalReconnect sends a reconnection signal without blocking.
func (kw *KlineWebsocket) signalReconnect() {
	select {
	case kw.reconnect <- struct{}{}:
	default:
		// Channel is full, signal already pending
	}
}

// Close gracefully shuts down the WebSocket connection and cleans up resources.
// This method should be called when the service is shutting down.
func (kw *KlineWebsocket) Close() {
	kw.logger.Info("shutting down websocket")

	// Cancel context to stop all goroutines
	kw.cancel()

	// Close the connection
	kw.disconnect()

	// Close the queue and flush remaining data
	if kw.queue != nil {
		kw.queue.Close()
	}

	kw.logger.Info("websocket shutdown complete")
}

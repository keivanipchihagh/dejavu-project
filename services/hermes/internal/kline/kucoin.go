package kline

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
	kline "github.com/dejavu-project/services/hermes/internal/kline/models"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"
)

const (
	// KucoinAuthURL is the URL for Kucoin authentication
	KucoinAuthURL = "https://api.kucoin.com/api/v1/bullet-public"
)

// KucoinKline represents a Kucoin kline WebSocket client that connects to Kucoin's spot trading
// WebSocket API and subscribes to kline data for specified trading pairs.
type KucoinKline struct {
	klineStr
}

// NewKucoinKline creates a new KucoinKline instance with the specified trading symbols.
// The symbols should be in the format expected by Kucoin (e.g., "BTC-USDT", "ETH-USDT").
func NewKucoinKline(symbols []string) Kline {
	ctx, cancel := context.WithCancel(context.Background())
	return &KucoinKline{
		klineStr: klineStr{
			Symbols: symbols,
			Logger:  logrus.WithField("broker", "kucoin"),
			Ctx:     ctx,
			Cancel:  cancel,
			Name:    "kucoin",
		},
	}
}

func (k *KucoinKline) auth() (*kline.KucoinAuthResponseMessage, error) {

	payload, err := json.Marshal(kline.KucoinAuthRequestMessage{})
	if err != nil {
		k.Logger.WithError(err).Error(ErrAuthFailed)
		return nil, err
	}

	resp, err := http.Post(KucoinAuthURL, "application/json", bytes.NewBuffer(payload))
	if err != nil {
		k.Logger.WithError(err).Error(ErrAuthFailed)
		return nil, err
	}

	var authResp kline.KucoinAuthResponseMessage
	if err := json.NewDecoder(resp.Body).Decode(&authResp); err != nil {
		k.Logger.WithError(err).Error(ErrAuthFailed)
		return nil, err
	}

	k.Logger.Info("Successfully authenticated with Kucoin")
	return &authResp, nil
}

// Connect establishes a WebSocket connection to Kucoin's spot trading API and subscribes
// to kline data for all configured symbols. It also starts a keep-alive routine to maintain
// the connection.
func (k *KucoinKline) Connect() (*websocket.Conn, error) {

	// Authenticate with Kucoin
	authResp, err := k.auth()
	if err != nil {
		return nil, err
	}

	// Build the WebSocket URL with token and connectId
	connectID := uuid.New().String()
	pingInterval := time.Duration(authResp.Data.InstanceServers[0].PingInterval) * time.Millisecond
	wsURL := fmt.Sprintf("%s?token=%s&connectId=%s", authResp.Data.InstanceServers[0].Endpoint, authResp.Data.Token, connectID)

	// Connect to websocket
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		k.Logger.WithError(err).Error(ErrWebSocketConnection)
		return nil, ErrWebSocketConnection
	}

	k.Conn = conn

	// Subscribe to kline data for all symbols
	if err := k.subscribeToSymbols(); err != nil {
		conn.Close()
		k.Logger.WithError(err).Error(ErrSubscriptionFailed)
		return nil, ErrSubscriptionFailed
	}

	// Start ping goroutine to keep connection alive
	go k.keepAliveRoutine(pingInterval)

	return conn, nil
}

// subscribeToSymbols creates and sends subscription requests for all configured symbols
// using the Kucoin kline topic format.
func (k *KucoinKline) subscribeToSymbols() error {
	req := kline.NewKuCoinTickerSubscribeMsg(k.Symbols)

	// Send subscription request
	if err := k.Conn.WriteJSON(req); err != nil {
		k.Logger.WithError(err).Error(ErrWriteMessage)
		return ErrWriteMessage
	}

	k.Logger.WithField("symbols", k.Symbols).Info("Successfully subscribed to kline symbols")
	return nil
}

// keepAliveRoutine sends periodic ping messages to maintain the WebSocket connection.
// It runs in a separate goroutine and stops when the context is cancelled.
func (k *KucoinKline) keepAliveRoutine(duration time.Duration) {
	ticker := time.NewTicker(duration)
	defer ticker.Stop()

	for {
		select {
		case <-k.Ctx.Done():
			return
		case <-ticker.C:
			if err := k.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				k.Logger.WithError(err).Error(ErrPingFailed)
				return
			}
		}
	}
}

// ParseMessage unmarshals a JSON message from the Kucoin WebSocket and converts it
// to a CandleStick model using the existing ToCandleStick method.
func (k *KucoinKline) ParseMessage(msg []byte) (*models.CandleStick, error) {
	var klineMsg kline.KucoinKlineMessage
	if err := json.Unmarshal(msg, &klineMsg); err != nil {
		k.Logger.WithError(err).Error(ErrMessageUnmarshal)
		return nil, ErrMessageUnmarshal
	}

	if klineMsg.Topic == "" {
		k.Logger.WithField("msg", string(msg)).Error(ErrInvalidMessageFormat)
		return nil, nil
	}

	// Convert kline message to candlestick
	candleStick := klineMsg.ToCandleStick()
	return &candleStick, nil
}

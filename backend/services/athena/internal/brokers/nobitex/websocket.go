package nobitex

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/athena/pkg/backoff"
	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"
)

const (
	brokerName   = "nobitex"
	pingInterval = 20 * time.Second
	pingTimeout  = 30 * time.Second
)

// NobitexBroker streams OHLCV data from Nobitex WebSocket.
// Nobitex uses a Centrifugo-based WebSocket protocol.
type NobitexBroker struct {
	wsURL             string
	restURL           string
	apiToken          string
	symbols           []string
	nativeToCanonical map[string]string
	logger            *logrus.Entry
}

// NewNobitexBroker creates a broker for the given native Nobitex symbols (e.g. "BTCUSDT").
// It derives the canonical name by stripping the "USDT" suffix.
func NewNobitexBroker(wsURL, restURL, apiToken string, syms []string) *NobitexBroker {
	m := make(map[string]string, len(syms))
	for _, native := range syms {
		m[strings.ToUpper(native)] = strings.TrimSuffix(strings.ToUpper(native), "USDT")
	}
	return &NobitexBroker{
		wsURL:             wsURL,
		restURL:           restURL,
		apiToken:          apiToken,
		symbols:           syms,
		nativeToCanonical: m,
		logger:            logrus.WithField("broker", brokerName),
	}
}

func (b *NobitexBroker) Name() string {
	return brokerName
}

// Subscribe connects to Nobitex WebSocket and forwards OHLCV events with automatic reconnect.
func (b *NobitexBroker) Subscribe(ctx context.Context, out chan<- models.CandleStick) error {
	bk := backoff.New()

	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		connectedAt := time.Now()
		err := b.connectAndRead(ctx, out)

		if ctx.Err() != nil {
			return ctx.Err()
		}

		if time.Since(connectedAt) >= backoff.StableThreshold {
			bk.Reset()
		}

		b.logger.WithError(err).Warn("connection lost, reconnecting")
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(bk.Next()):
		}
	}
}

// centrifugoPush is a server push message.
type centrifugoPush struct {
	Channel string          `json:"channel"`
	Pub     json.RawMessage `json:"pub,omitempty"`
}

// ohlcData is the OHLCV payload from Nobitex.
type ohlcData struct {
	Market     string  `json:"market"`
	Resolution int     `json:"resolution"` // 1 = 1 minute
	Open       float64 `json:"open"`
	High       float64 `json:"high"`
	Low        float64 `json:"low"`
	Close      float64 `json:"close"`
	Volume     float64 `json:"volume"`
	Timestamp  int64   `json:"timestamp"` // Unix seconds
}

func (b *NobitexBroker) connectAndRead(ctx context.Context, out chan<- models.CandleStick) error {
	header := map[string][]string{}
	if b.apiToken != "" {
		header["Authorization"] = []string{"Token " + b.apiToken}
	}

	b.logger.WithField("url", b.wsURL).Info("connecting")
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, b.wsURL, header)
	if err != nil {
		return fmt.Errorf("dial: %w", err)
	}
	defer conn.Close()
	b.logger.Info("connected")

	// Send connect command (Centrifugo protocol).
	connectCmd, _ := json.Marshal(map[string]any{
		"connect": map[string]any{
			"token": b.apiToken,
		},
		"id": 1,
	})
	if err := conn.WriteMessage(websocket.TextMessage, connectCmd); err != nil {
		return fmt.Errorf("connect cmd: %w", err)
	}

	// Subscribe to OHLC channels for each symbol.
	for i, sym := range b.symbols {
		subCmd, _ := json.Marshal(map[string]any{
			"subscribe": map[string]any{
				"channel": "market-data-v2-ohlc-" + strings.ToLower(sym) + "-1",
			},
			"id": i + 2,
		})
		if err := conn.WriteMessage(websocket.TextMessage, subCmd); err != nil {
			return fmt.Errorf("subscribe %s: %w", sym, err)
		}
	}

	exitCh := make(chan error, 2)

	// Ping goroutine — defensive: if no pong within timeout, reconnect.
	go func() {
		ticker := time.NewTicker(pingInterval)
		defer ticker.Stop()
		conn.SetPongHandler(func(string) error {
			return conn.SetReadDeadline(time.Now().Add(pingTimeout))
		})
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(5*time.Second)); err != nil {
					exitCh <- fmt.Errorf("ping: %w", err)
					return
				}
				// Extend read deadline on each ping sent.
				if err := conn.SetReadDeadline(time.Now().Add(pingTimeout)); err != nil {
					exitCh <- fmt.Errorf("set deadline: %w", err)
					return
				}
			}
		}
	}()

	// Read goroutine.
	go func() {
		exitCh <- b.readLoop(conn, out)
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-exitCh:
		return err
	}
}

func (b *NobitexBroker) readLoop(conn *websocket.Conn, out chan<- models.CandleStick) error {
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			return fmt.Errorf("read: %w", err)
		}

		// Nobitex/Centrifugo sends a wrapper with a "push" field.
		var wrapper struct {
			Push *centrifugoPush `json:"push,omitempty"`
		}
		if err := json.Unmarshal(msg, &wrapper); err != nil || wrapper.Push == nil {
			continue
		}

		push := wrapper.Push
		// Only handle OHLC channels.
		if !strings.Contains(push.Channel, "ohlc") {
			continue
		}

		var pubWrapper struct {
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(push.Pub, &pubWrapper); err != nil {
			b.logger.WithError(err).Debug("failed to parse pub wrapper")
			continue
		}

		var ohlc ohlcData
		if err := json.Unmarshal(pubWrapper.Data, &ohlc); err != nil {
			b.logger.WithError(err).Debug("failed to parse ohlc data")
			continue
		}

		// Only process 1-minute resolution.
		if ohlc.Resolution != 1 {
			continue
		}

		canonical, ok := b.nativeToCanonical[strings.ToUpper(ohlc.Market)]
		if !ok {
			b.logger.WithField("market", ohlc.Market).Debug("unknown market, skipping")
			continue
		}

		candle := models.CandleStick{
			EventTime:      time.Now().UTC(),
			Broker:         brokerName,
			Symbol:         canonical,
			Interval:       "1m",
			Timestamp:      time.Unix(ohlc.Timestamp, 0).UTC(),
			Open:           ohlc.Open,
			High:           ohlc.High,
			Low:            ohlc.Low,
			Close:          ohlc.Close,
			Volume:         ohlc.Volume,
			NumberOfTrades: 0, // Nobitex doesn't provide trade count in OHLC WS
		}

		select {
		case out <- candle:
		default:
			b.logger.Warn("candleCh full, dropping candle")
		}
	}
}


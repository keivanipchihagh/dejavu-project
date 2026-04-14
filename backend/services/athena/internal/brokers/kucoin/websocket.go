package kucoin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/athena/pkg/backoff"
	"github.com/dejavu-project/services/athena/pkg/utils"
	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"
)

const (
	brokerName = "kucoin"
	// Proactively reconnect before KuCoin's 24h hard limit.
	reconnectAfter = 23*time.Hour + 50*time.Minute
)

// tokenResponse is the response from POST /api/v1/bullet-public.
type tokenResponse struct {
	Code string `json:"code"`
	Data struct {
		Token           string `json:"token"`
		InstanceServers []struct {
			Endpoint     string `json:"endpoint"`
			PingInterval int    `json:"pingInterval"` // milliseconds
		} `json:"instanceServers"`
	} `json:"data"`
}

// wsMsg is a generic KuCoin WebSocket message.
type wsMsg struct {
	Type    string          `json:"type"`
	Topic   string          `json:"topic"`
	Subject string          `json:"subject"`
	Data    json.RawMessage `json:"data"`
}

// candleData is the payload inside a kline message.
type candleData struct {
	Symbol  string   `json:"symbol"`
	Candles []string `json:"candles"` // [openTime, open, close, high, low, volume, quoteVolume]
	Time    int64    `json:"time"`    // nanoseconds
}

// KuCoinBroker streams 1m kline data from KuCoin WebSocket.
type KuCoinBroker struct {
	restURL           string
	symbols           []string
	nativeToCanonical map[string]string
	logger            *logrus.Entry
}

// NewKuCoinBroker creates a broker for the given native KuCoin symbols (e.g. "BTC-USDT").
// It derives the canonical name by stripping the "-USDT" suffix.
func NewKuCoinBroker(restURL string, syms []string) *KuCoinBroker {
	m := make(map[string]string, len(syms))
	for _, native := range syms {
		m[native] = strings.TrimSuffix(native, "-USDT")
	}
	return &KuCoinBroker{
		restURL:           restURL,
		symbols:           syms,
		nativeToCanonical: m,
		logger:            logrus.WithField("broker", brokerName),
	}
}

func (b *KuCoinBroker) Name() string { return brokerName }

// Subscribe connects to KuCoin and forwards kline events with automatic reconnect.
func (b *KuCoinBroker) Subscribe(ctx context.Context, out chan<- models.CandleStick) error {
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

		if err != nil {
			b.logger.WithError(err).Warn("connection lost, reconnecting")
		} else {
			// Clean proactive reconnect (24h timer fired).
			b.logger.Info("proactive reconnect (24h limit)")
			bk.Reset()
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(bk.Next()):
		}
	}
}

func (b *KuCoinBroker) connectAndRead(ctx context.Context, out chan<- models.CandleStick) error {
	token, endpoint, pingIntervalMs, err := b.fetchToken(ctx)
	if err != nil {
		return fmt.Errorf("fetch token: %w", err)
	}

	url := fmt.Sprintf("%s?token=%s", endpoint, token)
	b.logger.WithField("endpoint", endpoint).Info("connecting")

	conn, _, err := websocket.DefaultDialer.DialContext(ctx, url, nil)
	if err != nil {
		return fmt.Errorf("dial: %w", err)
	}
	defer conn.Close()

	b.logger.Info("connected")

	// Subscribe to all symbol kline topics.
	topic := "/market/candles:" + strings.Join(b.symbols, ",") + "_1min"
	subMsg, _ := json.Marshal(map[string]any{
		"id":             time.Now().UnixNano(),
		"type":           "subscribe",
		"topic":          topic,
		"privateChannel": false,
		"response":       true,
	})
	if err := conn.WriteMessage(websocket.TextMessage, subMsg); err != nil {
		return fmt.Errorf("subscribe: %w", err)
	}

	pingInterval := max(time.Duration(pingIntervalMs)*time.Millisecond-2*time.Second, time.Second)

	exitCh := make(chan error, 2)

	// Ping goroutine.
	go func() {
		ticker := time.NewTicker(pingInterval)
		defer ticker.Stop()
		reconnectTimer := time.NewTimer(reconnectAfter)
		defer reconnectTimer.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-reconnectTimer.C:
				// Proactive reconnect — signal clean exit (nil error).
				exitCh <- nil
				return
			case <-ticker.C:
				ping, _ := json.Marshal(map[string]any{
					"id":   time.Now().UnixNano(),
					"type": "ping",
				})
				if err := conn.WriteMessage(websocket.TextMessage, ping); err != nil {
					exitCh <- fmt.Errorf("ping: %w", err)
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
		return err // nil = proactive reconnect, non-nil = error
	}
}

func (b *KuCoinBroker) readLoop(conn *websocket.Conn, out chan<- models.CandleStick) error {
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			return fmt.Errorf("read: %w", err)
		}

		var m wsMsg
		if err := json.Unmarshal(msg, &m); err != nil {
			b.logger.WithError(err).Debug("failed to parse message")
			continue
		}

		// Only process kline data messages.
		if m.Type != "message" || !strings.HasPrefix(m.Topic, "/market/candles:") {
			continue
		}

		var data candleData
		if err := json.Unmarshal(m.Data, &data); err != nil {
			b.logger.WithError(err).Debug("failed to parse candle data")
			continue
		}

		// data.Candles: [openTime, open, close, high, low, volume, quoteVolume]
		if len(data.Candles) < 6 {
			continue
		}

		// Extract native symbol (topic: /market/candles:BTC-USDT_1min → "BTC-USDT")
		native := data.Symbol
		canonical, ok := b.nativeToCanonical[native]
		if !ok {
			b.logger.WithField("symbol", native).Debug("unknown symbol, skipping")
			continue
		}

		candle := models.CandleStick{
			EventTime:      time.Now().UTC(),
			Broker:         brokerName,
			Symbol:         canonical,
			Interval:       "1m",
			Timestamp:      time.Unix(utils.ParseInt(data.Candles[0]), 0).UTC(),
			Open:           utils.ParseFloat(data.Candles[1]),
			Close:          utils.ParseFloat(data.Candles[2]),
			High:           utils.ParseFloat(data.Candles[3]),
			Low:            utils.ParseFloat(data.Candles[4]),
			Volume:         utils.ParseFloat(data.Candles[5]),
			NumberOfTrades: 0, // KuCoin doesn't provide trade count in WS kline
		}

		select {
		case out <- candle:
		default:
			b.logger.Warn("candleCh full, dropping candle")
		}
	}
}

func (b *KuCoinBroker) fetchToken(ctx context.Context) (token, endpoint string, pingIntervalMs int, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.restURL+"/api/v1/bullet-public", bytes.NewReader(nil))
	if err != nil {
		return "", "", 0, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", 0, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var tr tokenResponse
	if err := json.Unmarshal(body, &tr); err != nil {
		return "", "", 0, fmt.Errorf("parse token response: %w", err)
	}
	srv := tr.Data.InstanceServers[0]
	return tr.Data.Token, srv.Endpoint, srv.PingInterval, nil
}

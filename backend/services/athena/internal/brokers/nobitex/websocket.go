package nobitex

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/athena/pkg/backoff"
	"github.com/gorilla/websocket"
)

// Subscribe connects to Nobitex and forwards candles, reconnects on failure.
func (b *Broker) Subscribe(ctx context.Context, out chan<- models.CandleStick) error {
	bk := backoff.New()
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		start := time.Now()
		err := b.run(ctx, out)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if time.Since(start) >= backoff.StableThreshold {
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

// run opens one WebSocket connection, subscribes, and reads until error or ctx done.
func (b *Broker) run(ctx context.Context, out chan<- models.CandleStick) error {
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, wsURL, nil)
	if err != nil {
		return fmt.Errorf("dial: %w", err)
	}
	defer conn.Close()
	b.logger.Debugf("connected to %s", wsURL)

	if err := send(conn, map[string]any{"connect": map[string]any{}, "id": 1}); err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	if err := b.subscribeAll(conn); err != nil {
		return err
	}
	return b.readLoop(ctx, conn, out)
}

// subscribeAll sends one Centrifugo subscribe command per market.
func (b *Broker) subscribeAll(conn *websocket.Conn) error {
	id := 2
	for _, market := range b.markets {
		channel := b.candleChannel(market.Symbol)
		msg := map[string]any{"subscribe": map[string]any{"channel": channel}, "id": id}
		if err := send(conn, msg); err != nil {
			return fmt.Errorf("subscribe %s: %w", channel, err)
		}
		id++
		b.logger.Debugf("subscribed to %s", channel)
	}
	return nil
}

// readLoop reads frames until the connection errors or ctx is cancelled.
func (b *Broker) readLoop(ctx context.Context, conn *websocket.Conn, out chan<- models.CandleStick) error {
	if err := conn.SetReadDeadline(time.Now().Add(readDeadline)); err != nil {
		return err
	}
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		_, message, err := conn.ReadMessage()
		if err != nil {
			return fmt.Errorf("read: %w", err)
		}
		_ = conn.SetReadDeadline(time.Now().Add(readDeadline))

		if err := b.handleFrame(conn, message, out); err != nil {
			return err
		}
	}
}

// handleFrame dispatches a single frame: replies to Centrifugo pings and
// forwards candle pushes.
func (b *Broker) handleFrame(conn *websocket.Conn, message []byte, out chan<- models.CandleStick) error {
	if isPing(message) {
		if err := send(conn, map[string]any{}); err != nil {
			return fmt.Errorf("pong: %w", err)
		}
		return nil
	}

	candlestick := b.parseCandle(message)
	if candlestick == nil {
		return nil
	}
	select {
	case out <- *candlestick:
	default:
		b.logger.Warn("candle channel full, dropping")
	}
	return nil
}

// parseCandle decodes a server push frame into a CandleStick.
// Returns nil for non-push frames, unknown markets, or malformed payloads.
func (b *Broker) parseCandle(message []byte) *models.CandleStick {
	var f frame
	if err := json.Unmarshal(message, &f); err != nil || f.Push.Channel == "" {
		b.logger.WithError(err).Debug("failed to parse frame")
		return nil
	}

	native, ok := parseMarket(f.Push.Channel)
	if !ok {
		b.logger.Debugf("unknown market: %s", f.Push.Channel)
		return nil
	}
	canonical, ok := b.nativeToCanonical(native)
	if !ok {
		b.logger.Debugf("unknown canonical symbol: %s", native)
		return nil
	}
	market, ok := b.markets[canonical]
	if !ok {
		b.logger.Debugf("no market record for canonical: %s", canonical)
		return nil
	}

	// Nobitex encodes the candle payload as a JSON-string inside the data field
	// (i.e. data is "\"{ ... }\""). Unquote it first; if data is already an
	// object, use it as-is.
	raw := []byte(f.Push.Pub.Data)
	if len(raw) > 0 && raw[0] == '"' {
		var inner string
		if err := json.Unmarshal(raw, &inner); err != nil {
			b.logger.WithError(err).Debug("failed to unquote candle data")
			return nil
		}
		raw = []byte(inner)
	}
	var c candle
	if err := json.Unmarshal(raw, &c); err != nil {
		b.logger.WithError(err).Debug("failed to parse candle data")
		return nil
	}
	cs := c.toCandleStick(b.id, market.Id, b.timeframeId)
	b.logger.Debugf("parsed candlestick: %s", cs.String())
	return &cs
}

package nobitex

import (
	"bytes"
	"encoding/json"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/gorilla/websocket"
)

// frame is the Centrifugo server push envelope delivered on subscribed
// channels. Pub.Data is captured as raw JSON because Nobitex sends the candle
// payload as a JSON-encoded string (i.e. a quoted string whose content is
// itself JSON). RawMessage lets us handle that without a type mismatch if a
// different frame shape arrives.
type frame struct {
	Push struct {
		Channel string `json:"channel"`
		Pub     struct {
			Data json.RawMessage `json:"data"`
		} `json:"pub"`
	} `json:"push"`
}

// candle is the OHLCV payload carried inside frame.Push.Pub.Data on a
// candle channel push.
type candle struct {
	T int64   `json:"t"` // open time, unix seconds
	O float64 `json:"o"`
	H float64 `json:"h"`
	L float64 `json:"l"`
	C float64 `json:"c"`
	V float64 `json:"v"`
}

// toCandleStick converts the raw payload into the canonical CandleStick.
func (c candle) toCandleStick(brokerId int32, symbolId int32) models.CandleStick {
	return models.CandleStick{
		EventTime: time.Now().UTC(),
		BrokerId:  brokerId,
		SymbolId:  symbolId,
		Interval:  interval,
		Timestamp: time.Unix(c.T, 0).UTC(),
		Open:      c.O,
		High:      c.H,
		Low:       c.L,
		Close:     c.C,
		Volume:    c.V,
	}
}

// send writes a JSON text frame to the connection.
func send(conn *websocket.Conn, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return conn.WriteMessage(websocket.TextMessage, b)
}

// isPing reports whether a frame is a Centrifugo empty-object ping.
func isPing(msg []byte) bool {
	return bytes.Equal(bytes.TrimSpace(msg), []byte("{}"))
}

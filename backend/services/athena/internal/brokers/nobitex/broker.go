package nobitex

import (
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/athena/internal/brokers"
	"github.com/sirupsen/logrus"
)

// Nobitex WebSocket is a Centrifugo server.
// Docs: https://apidocs.nobitex.ir/?shell#websocket-candle
const (
	brokerName = "nobitex"
	wsURL      = "wss://ws.nobitex.ir/connection/websocket"
	interval   = "1m"

	// readDeadline bounds how long we wait for any server frame (ping or
	// publication). Centrifugo disconnects clients that don't pong within
	// 25s, so frames should arrive well within this window; the extra
	// grace avoids tripping the deadline on a ping landing at the boundary.
	readDeadline = 30 * time.Second
)

type Broker struct {
	id      int32
	symbols map[string]models.Symbol // keyed by canonical acronym (e.g. "BTC")
	logger  *logrus.Entry
}

var _ brokers.Broker = (*Broker)(nil)

func NewNobitexBroker(id int32, symbols []models.Symbol) *Broker {
	m := make(map[string]models.Symbol, len(symbols))
	for _, s := range symbols {
		m[s.Acronym] = s
	}
	return &Broker{
		id:      id,
		symbols: m,
		logger:  logrus.WithField("broker", brokerName),
	}
}

func (b *Broker) Name() string { return brokerName }

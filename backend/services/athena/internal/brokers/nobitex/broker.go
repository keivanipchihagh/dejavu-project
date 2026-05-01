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

	// timeframeAcronym is the candle resolution Nobitex publishes on
	// the public channels we subscribe to.
	timeframeAcronym = "1m"

	// readDeadline bounds how long we wait for any server frame (ping or
	// publication). Centrifugo disconnects clients that don't pong within
	// 25s, so frames should arrive well within this window; the extra
	// grace avoids tripping the deadline on a ping landing at the boundary.
	readDeadline = 30 * time.Second
)

type Broker struct {
	id          int32
	timeframeId int32
	markets     map[string]models.Market // keyed by canonical symbol (e.g. "BTC")
	logger      *logrus.Entry
}

var _ brokers.Broker = (*Broker)(nil)

// NewNobitexBroker constructs a Nobitex adapter scoped to the given
// broker id. `markets` should be the markets that belong to this broker
// (typically `MarketRepository.ListByBroker(brokerId)`). `timeframeId`
// is the int32 id of the 1-minute timeframe — the resolution we publish.
func NewNobitexBroker(id int32, markets []models.Market, timeframeId int32) *Broker {
	m := make(map[string]models.Market, len(markets))
	for _, mk := range markets {
		m[mk.Symbol] = mk
	}
	return &Broker{
		id:          id,
		timeframeId: timeframeId,
		markets:     m,
		logger:      logrus.WithField("broker", brokerName),
	}
}

func (b *Broker) Name() string { return brokerName }

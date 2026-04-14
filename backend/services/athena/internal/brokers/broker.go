package brokers

import (
	"context"

	"github.com/dejavu-project/services/artemis/pkg/models"
)

// Broker is the contract each exchange adapter must satisfy.
type Broker interface {
	// Name returns the canonical broker name stored in the DB (e.g. "kucoin").
	Name() string

	// Subscribe starts the WebSocket listener and emits candles onto out.
	// It must reconnect autonomously on failure and return only when ctx is cancelled.
	Subscribe(ctx context.Context, out chan<- models.CandleStick) error
}

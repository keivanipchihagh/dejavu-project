package brokers

import (
	"context"

	"github.com/dejavu-project/services/artemis/pkg/models"
)

type Broker interface {
	Name() string
	Subscribe(ctx context.Context, out chan<- models.CandleStick) error
}

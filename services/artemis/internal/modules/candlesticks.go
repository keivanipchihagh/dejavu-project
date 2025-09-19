package modules

import (
	"context"
	"time"

	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	hermesRepositories "github.com/dejavu-project/services/hermes/pkg/repositories"
)

type CandlesticksModule struct {
	candlestickRepo hermesRepositories.CandleStickRepo
}

// NewCandlesticksModule creates a new candlesticks module.
func NewCandlesticksModule(
	candlestickRepo hermesRepositories.CandleStickRepo,
) *CandlesticksModule {
	return &CandlesticksModule{
		candlestickRepo: candlestickRepo,
	}
}

func (m *CandlesticksModule) GetCandlesticks(ctx context.Context, broker, symbol, interval string, from, to time.Time) ([]hermesModels.CandleStick, error) {
	candlesticks, err := m.candlestickRepo.List(ctx, broker, symbol, interval, from, to)
	if err != nil {
		return nil, err
	}
	return candlesticks, nil
}

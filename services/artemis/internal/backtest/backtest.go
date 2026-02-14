package backtest

import (
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
)

type BacktestModule struct {
	*models.Backtest
}

// BacktestModule creates a new backtest instance
func NewBacktestModule(configs *models.BacktestConfigs) (*BacktestModule, error) {

	return &BacktestModule{
		&models.Backtest{
			Configs:      configs,
			Signals:      make([]models.Signal, 0),
			CurrentPrice: 0.0,
			CurrentTime:  time.Now().UTC(),
			CreatedAt:    time.Now().UTC(),
			Cash:         configs.InitialCapital,
		},
	}, nil
}

// Run runs the backtest with the provided signals
func (b *BacktestModule) Run(signals []models.Signal) (*models.Backtest, error) {
	return nil, nil
}

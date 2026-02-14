package backtest

import (
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
)

type BacktestModule struct {
	*models.Backtest
}

// BacktestModule creates a new backtest instance
func NewBacktestModule(capital float64, commissionPtc float64) (*BacktestModule, error) {

	return &BacktestModule{
		&models.Backtest{
			Capital:       capital,
			CommissionPtc: commissionPtc,
			CreatedAt:     time.Now().UTC(),
		},
	}, nil
}

// Run runs the backtest with the provided signals
func (b *BacktestModule) Run(signals []models.Signal) (*models.Backtest, error) {
	return nil, nil
}

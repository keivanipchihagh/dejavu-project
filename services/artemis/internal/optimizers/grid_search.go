package optimizers

import (
	"time"

	"github.com/dejavu-project/services/artemis/internal/backtest"
	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/structpb"
)

type GridSearch struct {
	OptimizerImpl
}

// NewGridSearch returns a new instance of the GridSearch optimizer
func NewGridSearch(capital float64, commissionPtc float64) (Optimizer, error) {
	return &GridSearch{
		OptimizerImpl: OptimizerImpl{
			Capital:       capital,
			CommissionPtc: commissionPtc,
		},
	}, nil
}

// NewGridSearchWithWorkers returns a new instance with custom worker count
func NewGridSearchWithWorkers(capital float64, commissionPtc float64) (Optimizer, error) {
	return &GridSearch{
		OptimizerImpl: OptimizerImpl{
			Capital:       capital,
			CommissionPtc: commissionPtc,
		},
	}, nil
}

func (o *GridSearch) Run(runner strategies.Runner, parametersGrid []*structpb.Struct, candlesticks []models.CandleStick) (*models.Optimization, error) {
	backtests := make([]models.Backtest, len(parametersGrid))

	for i, parameters := range parametersGrid {
		signals, err := runner(parameters, candlesticks)
		if err != nil {
			return nil, err
		}
		// Create backtest module
		backtestModule, err := backtest.NewBacktestModule(o.Capital, o.CommissionPtc)
		if err != nil {
			return nil, err
		}
		// Run backtest
		backtest, err := backtestModule.Run(signals)
		if err != nil {
			return nil, err
		}
		backtests[i] = *backtest
	}
	return &models.Optimization{
		Id:        uuid.New(),
		Backtests: backtests,
		CreatedAt: time.Now().UTC(),
	}, nil
}

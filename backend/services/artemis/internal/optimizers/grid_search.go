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
func NewGridSearch(backtestParmaters models.BacktestParameters) (Optimizer, error) {
	return &GridSearch{
		OptimizerImpl: OptimizerImpl{
			BacktestParmaters: backtestParmaters,
		},
	}, nil
}

// NewGridSearchWithWorkers returns a new instance with custom worker count
func NewGridSearchWithWorkers(backtestParmaters models.BacktestParameters) (Optimizer, error) {
	return &GridSearch{
		OptimizerImpl{
			BacktestParmaters: backtestParmaters,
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
		backtestModule, err := backtest.NewBacktestModule(o.BacktestParmaters)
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

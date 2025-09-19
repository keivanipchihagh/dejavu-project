package optimizaers

import (
	"github.com/dejavu-project/services/artemis/internal/backtest"
	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/dejavu-project/services/artemis/pkg/models"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
)

type GridSearch struct {
	OptimizerImpl
}

// NewGridSearch returns a new instance of the GridSearch optimizer
func NewGridSearch(backtestConfig *models.BacktestConfig) (Optimizer, error) {
	return &GridSearch{
		OptimizerImpl: OptimizerImpl{
			BacktestConfig: backtestConfig,
		},
	}, nil
}

// NewGridSearchWithWorkers returns a new instance with custom worker count
func NewGridSearchWithWorkers(backtestConfig *models.BacktestConfig) (Optimizer, error) {
	return &GridSearch{
		OptimizerImpl: OptimizerImpl{
			BacktestConfig: backtestConfig,
		},
	}, nil
}

func (o *GridSearch) Optimize(strategyName string, paramsGrid map[string][]any, candlesticks []*hermesModels.CandleStick) error {
	paramss := getParameterGrid(paramsGrid)

	// Submit all work items to the worker pool
	for _, params := range paramss {
		// Parse strategy
		strategy, err := strategies.Parse(strategyName, params)
		if err != nil {
			return err
		}
		// Get signals
		signals, err := strategy.Calculate(candlesticks)
		if err != nil {
			return err
		}
		// Run backtest
		backtest, err := backtest.NewBacktest(o.BacktestConfig)
		if err != nil {
			return err
		}
		err = backtest.RunBacktest(signals)
		if err != nil {
			return err
		}
	}
	return nil
}

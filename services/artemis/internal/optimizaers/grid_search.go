package optimizaers

import (
	"github.com/dejavu-project/services/artemis/internal/backtest"
	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/dejavu-project/services/artemis/pkg/models"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"google.golang.org/protobuf/types/known/structpb"
)

type GridSearch struct {
	OptimizerImpl
}

// NewGridSearch returns a new instance of the GridSearch optimizer
func NewGridSearch(backtestConfig *models.BacktestConfigs) (Optimizer, error) {
	return &GridSearch{
		OptimizerImpl: OptimizerImpl{
			BacktestConfigs: backtestConfig,
		},
	}, nil
}

// NewGridSearchWithWorkers returns a new instance with custom worker count
func NewGridSearchWithWorkers(backtestConfig *models.BacktestConfigs) (Optimizer, error) {
	return &GridSearch{
		OptimizerImpl: OptimizerImpl{
			BacktestConfigs: backtestConfig,
		},
	}, nil
}

func (o *GridSearch) Optimize(strategy strategies.LegacyStrategy, parametersGrid []*structpb.Struct, candlesticks []hermesModels.CandleStick) error {
	parametersGrid := getParameterGrid(parametersGrid)

	// Submit all work items to the worker pool
	for _, params := range parametersGrid {
		// Parse strategy
		strategy, err := strategies.ParseParams(params)
		if err != nil {
			return err
		}
		// Get signals
		signals, err := strategy.Run(candlesticks)
		if err != nil {
			return err
		}
		// Run backtest
		backtestModule, err := backtest.NewBacktestModule(o.BacktestConfigs)
		if err != nil {
			return err
		}
		err = backtestModule.Run(signals)
		if err != nil {
			return err
		}
	}
	return nil
}

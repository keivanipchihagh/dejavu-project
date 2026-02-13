package optimizaers

import (
	"time"

	"github.com/dejavu-project/services/artemis/internal/backtest"
	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/dejavu-project/services/artemis/pkg/models"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/google/uuid"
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

func (o *GridSearch) Run(strategy strategies.LegacyStrategy, argumentsGrid []*structpb.Struct, candlesticks []hermesModels.CandleStick) (*models.Optimization, error) {

	backtests := make([]models.Backtest, len(argumentsGrid))

	for i, arguments := range argumentsGrid {
		// Parse strategy
		parsedArguments, err := strategy.ParseArguments(arguments)
		if err != nil {
			return nil, err
		}
		// Get signals
		signals, err := strategy.Run(parsedArguments, candlesticks)
		if err != nil {
			return nil, err
		}
		// Create backtest module
		backtestModule, err := backtest.NewBacktestModule(o.BacktestConfigs)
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

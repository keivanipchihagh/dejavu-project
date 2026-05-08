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

// NewGridSearch returns a new instance of the GridSearch optimizer.
func NewGridSearch(backtestParmaters models.BacktestParameters) (Optimizer, error) {
	return &GridSearch{
		OptimizerImpl: OptimizerImpl{
			BacktestParmaters: backtestParmaters,
		},
	}, nil
}

// Run executes one backtest per parameter combination sequentially. Order
// of results matches the input grid.
func (o *GridSearch) Run(runner strategies.Runner, parametersGrid []*structpb.Struct, candlesticks []models.CandleStick) (*models.Optimization, error) {
	backtests := make([]models.Backtest, len(parametersGrid))

	for i, parameters := range parametersGrid {
		signals, err := runner(parameters, candlesticks)
		if err != nil {
			return nil, err
		}
		bm, err := backtest.NewBacktestModule(o.BacktestParmaters)
		if err != nil {
			return nil, err
		}
		bt, err := bm.Run(signals)
		if err != nil {
			return nil, err
		}
		backtests[i] = *bt
	}

	return &models.Optimization{
		Id:        uuid.New(),
		Backtests: backtests,
		CreatedAt: time.Now().UTC(),
	}, nil
}

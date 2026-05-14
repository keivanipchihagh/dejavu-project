package optimizers

import (
	"context"
	"math/rand/v2"
	"time"

	"github.com/dejavu-project/services/artemis/internal/backtest"
	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/dejavu-project/services/artemis/pkg/models"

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
// of results matches the input grid. Each child backtest is stamped with
// the base strategy plus the parameter values from its combo so callers
// can tell which configuration produced which result.
//
// Cancellation: ctx is checked between combos so a client disconnect
// short-circuits the loop and prevents the persist step from firing.
// The runner and backtest module don't take ctx yet, so an in-flight
// combo runs to completion — granularity is one backtest, not one
// candle.
func (o *GridSearch) Run(ctx context.Context, strategy models.Strategy, runner strategies.Runner, parametersGrid []*structpb.Struct, candlesticks []models.CandleStick) (*models.Optimization, error) {
	backtests := make([]models.Backtest, len(parametersGrid))

	for i, parameters := range parametersGrid {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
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
		bt.Parameters.Strategy = applyComboToStrategy(strategy, parameters)
		backtests[i] = *bt
	}

	return &models.Optimization{
		Id:        rand.Int32(),
		Strategy:  strategy,
		Backtests: backtests,
		CreatedAt: time.Now().UTC(),
	}, nil
}

// applyComboToStrategy returns a copy of the base strategy whose parameter
// defaults are overridden with the combo's values. The frontend reads
// each parameter's default* field to display "which combo produced this
// row", so writing the combo values into those fields is the simplest
// way to expose the configuration without changing the proto.
func applyComboToStrategy(base models.Strategy, combo *structpb.Struct) models.Strategy {
	out := base
	params := make([]models.ParameterField, len(base.Parameters))
	copy(params, base.Parameters)
	fields := combo.GetFields()
	for i := range params {
		v, ok := fields[params[i].Name]
		if !ok {
			continue
		}
		switch params[i].Type {
		case models.ParameterTypeInt:
			params[i].Default = int(v.GetNumberValue())
		case models.ParameterTypeFloat:
			params[i].Default = v.GetNumberValue()
		case models.ParameterTypeBool:
			params[i].Default = v.GetBoolValue()
		case models.ParameterTypeSelect:
			params[i].Default = v.GetStringValue()
		}
	}
	out.Parameters = params
	return out
}

package optimizers

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/structpb"
)

// noopRunner is a strategies.Runner that returns no signals — the grid-
// search will run an empty backtest for each combo. We only care that
// ctx is honored between combos; signal/backtest semantics are tested
// elsewhere.
var noopRunner strategies.Runner = func(*structpb.Struct, []models.CandleStick) ([]models.Signal, error) {
	return nil, nil
}

func gridOf(n int) []*structpb.Struct {
	out := make([]*structpb.Struct, n)
	for i := range out {
		out[i] = &structpb.Struct{Fields: map[string]*structpb.Value{}}
	}
	return out
}

func newGS(t *testing.T) Optimizer {
	t.Helper()
	gs, err := NewGridSearch(models.BacktestParameters{Capital: 1000, RiskPerTrade: 1})
	require.NoError(t, err)
	return gs
}

func TestGridSearch_Run_HonorsAlreadyCancelledContext(t *testing.T) {
	gs := newGS(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	opt, err := gs.Run(ctx, models.Strategy{Id: "test"}, noopRunner, gridOf(50), nil)

	require.Error(t, err)
	assert.True(t, errors.Is(err, context.Canceled), "expected context.Canceled, got %v", err)
	assert.Nil(t, opt, "optimization must not be returned when cancelled")
}

func TestGridSearch_Run_CancelsMidGrid(t *testing.T) {
	// counting runner: cancels ctx after the 3rd combo runs. The loop
	// should then bail before completing the 50-combo grid and return
	// no optimization.
	ctx, cancel := context.WithCancel(context.Background())
	var calls atomic.Int32
	counting := strategies.Runner(func(*structpb.Struct, []models.CandleStick) ([]models.Signal, error) {
		n := calls.Add(1)
		if n == 3 {
			cancel()
		}
		return nil, nil
	})

	gs := newGS(t)
	opt, err := gs.Run(ctx, models.Strategy{Id: "test"}, counting, gridOf(50), nil)

	require.Error(t, err)
	assert.True(t, errors.Is(err, context.Canceled))
	assert.Nil(t, opt)
	// The runner ran for some combos before cancel, but the loop must
	// have stopped well short of the full grid.
	assert.Less(t, int(calls.Load()), 50, "loop should bail out before completing the grid")
}

func TestGridSearch_Run_CompletesWhenCtxAlive(t *testing.T) {
	gs := newGS(t)
	const n = 5
	opt, err := gs.Run(context.Background(), models.Strategy{Id: "test", Acronym: "TST"}, noopRunner, gridOf(n), nil)

	require.NoError(t, err)
	require.NotNil(t, opt)
	assert.Equal(t, "TST", opt.Strategy.Acronym, "parent optimization must carry the strategy")
	assert.Len(t, opt.Backtests, n, "one child backtest per combo")
}

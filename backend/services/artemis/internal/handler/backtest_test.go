package handler

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/structpb"
)

func getMockBacktest(id uuid.UUID) *models.Backtest {
	return &models.Backtest{Id: id}
}

func getMockBacktests() []models.Backtest {
	id, _ := uuid.NewUUID()
	return []models.Backtest{
		*getMockBacktest(id),
		*getMockBacktest(id),
		*getMockBacktest(id),
	}
}

const testUserId int32 = 42

func TestGetBacktest(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return backtest by id, scoped to user", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		testID := uuid.New()
		mockBacktest := getMockBacktest(testID)

		ts.backtestRepo.EXPECT().Get(ctx, testID, testUserId).Return(mockBacktest, nil).Times(1)

		bt, err := ts.handler.GetBacktest(ctx, testID, testUserId)

		require.NoError(t, err)
		assert.Equal(t, testID, bt.Id)
	})
}

// makeRsiCandles produces a synthetic candle series whose closes oscillate
// hard enough to push RSI into both extremes — guarantees the RSI strategy
// emits BUY and SELL signals so the backtest engine has work to do.
func makeRsiCandles(n int) []models.CandleStick {
	candles := make([]models.CandleStick, n)
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < n; i++ {
		// Sine wave around 100 with amplitude 20 — drives RSI > 70 / < 30 cleanly.
		price := 100 + 20*math.Sin(float64(i)*0.6)
		candles[i] = models.CandleStick{
			BrokerId:    1,
			MarketId:    1,
			TimeframeId: 1,
			Timestamp:   base.Add(time.Duration(i) * time.Hour),
			Open:        price,
			High:        price + 1,
			Low:         price - 1,
			Close:       price,
			Volume:      1000,
		}
	}
	return candles
}

func TestRunBacktest(t *testing.T) {
	ctx := getTestContext()

	// The handler resolves the strategy via the package-level Registry, so
	// the registry has to be primed once before any RunBacktest test runs.
	strategies.InitRegistry()

	rsiParams, err := structpb.NewStruct(map[string]interface{}{
		"period":               14.0,
		"field":                "close",
		"overbought_threshold": 70.0,
		"oversold_threshold":   30.0,
	})
	require.NoError(t, err)

	btParams := models.BacktestParameters{
		Capital:       10000,
		CommissionPtc: 0.001,
		Slippage:      0.0005,
		RiskPerTrade:  1,
		BrokerId:      1,
		MarketId:      1,
		TimeframeId:   1,
	}

	t.Run("should run, persist with userId, and return the backtest", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		candles := makeRsiCandles(120)

		var captured models.Backtest
		ts.backtestRepo.EXPECT().
			Create(ctx, gomock.Any()).
			DoAndReturn(func(_ interface{}, bt models.Backtest) error {
				captured = bt
				return nil
			}).
			Times(1)

		bt, err := ts.handler.RunBacktest(ctx, testUserId, "rsi", rsiParams, btParams, candles)
		require.NoError(t, err)
		require.NotNil(t, bt)

		assert.Equal(t, testUserId, bt.UserId, "userId must be stamped on the persisted backtest")
		assert.NotEqual(t, uuid.Nil, bt.Id, "backtest must have a generated id")
		assert.Equal(t, btParams.Capital, bt.Parameters.Capital)
		assert.Equal(t, "rsi", bt.Parameters.Strategy.Id, "handler must inject the resolved strategy")
		assert.Equal(t, captured.Id, bt.Id, "returned backtest must equal the persisted one")
		assert.Equal(t, testUserId, captured.UserId)
	})

	t.Run("should return ErrStrategyNotFound for unknown strategy and not persist", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// No EXPECT on Create — gomock will fail the test if it's called.
		bt, err := ts.handler.RunBacktest(ctx, testUserId, "does-not-exist", rsiParams, btParams, makeRsiCandles(50))
		require.Error(t, err)
		assert.Nil(t, bt)
		assert.ErrorIs(t, err, pkg.ErrStrategyNotFound)
	})

	t.Run("should propagate repo error from Create", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		repoErr := errors.New("db down")
		ts.backtestRepo.EXPECT().Create(ctx, gomock.Any()).Return(repoErr).Times(1)

		bt, err := ts.handler.RunBacktest(ctx, testUserId, "rsi", rsiParams, btParams, makeRsiCandles(120))
		require.Error(t, err)
		assert.Nil(t, bt)
		assert.ErrorIs(t, err, repoErr)
	})
}

func TestListBacktests(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return all backtests for the user", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		mockBacktests := getMockBacktests()
		ts.backtestRepo.EXPECT().List(ctx, testUserId).Return(mockBacktests, nil).Times(1)

		backtests, err := ts.handler.ListBacktests(ctx, testUserId)

		require.NoError(t, err)
		assert.Len(t, backtests, len(mockBacktests))
	})

	t.Run("should return empty list when the user has no backtests", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		ts.backtestRepo.EXPECT().List(ctx, testUserId).Return([]models.Backtest{}, nil).Times(1)

		backtests, err := ts.handler.ListBacktests(ctx, testUserId)

		require.NoError(t, err)
		assert.NotNil(t, backtests)
		assert.Len(t, backtests, 0)
		assert.IsType(t, []models.Backtest{}, backtests)
	})
}

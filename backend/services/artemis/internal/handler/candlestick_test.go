package handler

import (
	"errors"
	"testing"
	"time"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func getMockCandles() []models.CandleStick {
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	return []models.CandleStick{
		{BrokerId: 1, MarketId: 1, TimeframeId: 1, Timestamp: base, Open: 100, High: 105, Low: 98, Close: 103, Volume: 500},
		{BrokerId: 1, MarketId: 1, TimeframeId: 1, Timestamp: base.Add(time.Hour), Open: 103, High: 108, Low: 101, Close: 106, Volume: 600},
	}
}

var (
	mockBroker    = &models.Broker{Id: 1}
	mockMarket    = &models.Market{Id: 1}
	mockTimeframe = &models.Timeframe{Id: 1, Acronym: "1m"}
)

func validSelector() *pb.CandlestickSelector {
	return &pb.CandlestickSelector{BrokerId: 1, MarketId: 1, TimeframeId: 1}
}

// ---------- ListCandlesticks ----------

func TestListCandlesticks(t *testing.T) {
	ctx := getTestContext()

	t.Run("nil selector returns InvalidArgument", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		candles, err := ts.handler.ListCandlesticks(ctx, nil)
		require.Error(t, err)
		assert.Nil(t, candles)
	})

	t.Run("unknown broker returns ErrBrokerNotFound", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		ts.brokerRepo.EXPECT().Get(ctx, int32(1)).Return(nil, errors.New("not found")).Times(1)

		candles, err := ts.handler.ListCandlesticks(ctx, validSelector())
		require.Error(t, err)
		assert.ErrorIs(t, err, pkg.ErrBrokerNotFound)
		assert.Nil(t, candles)
	})

	t.Run("unknown market returns ErrMarketNotFound", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		ts.brokerRepo.EXPECT().Get(ctx, int32(1)).Return(mockBroker, nil).Times(1)
		ts.marketRepo.EXPECT().Get(ctx, int32(1)).Return(nil, errors.New("not found")).Times(1)

		candles, err := ts.handler.ListCandlesticks(ctx, validSelector())
		require.Error(t, err)
		assert.ErrorIs(t, err, pkg.ErrMarketNotFound)
		assert.Nil(t, candles)
	})

	t.Run("unknown timeframe returns ErrTimeframeNotFound", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		ts.brokerRepo.EXPECT().Get(ctx, int32(1)).Return(mockBroker, nil).Times(1)
		ts.marketRepo.EXPECT().Get(ctx, int32(1)).Return(mockMarket, nil).Times(1)
		ts.timeframeRepo.EXPECT().Get(ctx, int32(1)).Return(nil, errors.New("not found")).Times(1)

		candles, err := ts.handler.ListCandlesticks(ctx, validSelector())
		require.Error(t, err)
		assert.ErrorIs(t, err, pkg.ErrTimeframeNotFound)
		assert.Nil(t, candles)
	})

	t.Run("repo error propagates", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		repoErr := errors.New("db error")
		ts.brokerRepo.EXPECT().Get(ctx, int32(1)).Return(mockBroker, nil).Times(1)
		ts.marketRepo.EXPECT().Get(ctx, int32(1)).Return(mockMarket, nil).Times(1)
		ts.timeframeRepo.EXPECT().Get(ctx, int32(1)).Return(mockTimeframe, nil).Times(1)
		ts.candlestickRepo.EXPECT().List(ctx, int32(1), int32(1), *mockTimeframe, (*int64)(nil), (*int64)(nil)).Return(nil, repoErr).Times(1)

		candles, err := ts.handler.ListCandlesticks(ctx, validSelector())
		require.Error(t, err)
		assert.ErrorIs(t, err, repoErr)
		assert.Nil(t, candles)
	})

	t.Run("returns candles on success", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		mock := getMockCandles()
		ts.brokerRepo.EXPECT().Get(ctx, int32(1)).Return(mockBroker, nil).Times(1)
		ts.marketRepo.EXPECT().Get(ctx, int32(1)).Return(mockMarket, nil).Times(1)
		ts.timeframeRepo.EXPECT().Get(ctx, int32(1)).Return(mockTimeframe, nil).Times(1)
		ts.candlestickRepo.EXPECT().List(ctx, int32(1), int32(1), *mockTimeframe, (*int64)(nil), (*int64)(nil)).Return(mock, nil).Times(1)

		candles, err := ts.handler.ListCandlesticks(ctx, validSelector())
		require.NoError(t, err)
		assert.Len(t, candles, len(mock))
	})

	t.Run("passes from/to to repo when set", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		var from int64 = 1700000000
		var to int64 = 1700003600
		sel := &pb.CandlestickSelector{BrokerId: 1, MarketId: 1, TimeframeId: 1, From: &from, To: &to}

		ts.brokerRepo.EXPECT().Get(ctx, int32(1)).Return(mockBroker, nil).Times(1)
		ts.marketRepo.EXPECT().Get(ctx, int32(1)).Return(mockMarket, nil).Times(1)
		ts.timeframeRepo.EXPECT().Get(ctx, int32(1)).Return(mockTimeframe, nil).Times(1)
		ts.candlestickRepo.EXPECT().List(ctx, int32(1), int32(1), *mockTimeframe, &from, &to).Return(getMockCandles(), nil).Times(1)

		candles, err := ts.handler.ListCandlesticks(ctx, sel)
		require.NoError(t, err)
		assert.NotEmpty(t, candles)
	})
}

// ---------- CountCandlesticks ----------

func TestCountCandlesticks(t *testing.T) {
	ctx := getTestContext()

	t.Run("nil selector returns InvalidArgument", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		count, err := ts.handler.CountCandlesticks(ctx, nil)
		require.Error(t, err)
		assert.Zero(t, count)
	})

	t.Run("unknown broker returns ErrBrokerNotFound", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		ts.brokerRepo.EXPECT().Get(ctx, int32(1)).Return(nil, errors.New("not found")).Times(1)

		count, err := ts.handler.CountCandlesticks(ctx, validSelector())
		require.Error(t, err)
		assert.ErrorIs(t, err, pkg.ErrBrokerNotFound)
		assert.Zero(t, count)
	})

	t.Run("unknown market returns ErrMarketNotFound", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		ts.brokerRepo.EXPECT().Get(ctx, int32(1)).Return(mockBroker, nil).Times(1)
		ts.marketRepo.EXPECT().Get(ctx, int32(1)).Return(nil, errors.New("not found")).Times(1)

		count, err := ts.handler.CountCandlesticks(ctx, validSelector())
		require.Error(t, err)
		assert.ErrorIs(t, err, pkg.ErrMarketNotFound)
		assert.Zero(t, count)
	})

	t.Run("unknown timeframe returns ErrTimeframeNotFound", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		ts.brokerRepo.EXPECT().Get(ctx, int32(1)).Return(mockBroker, nil).Times(1)
		ts.marketRepo.EXPECT().Get(ctx, int32(1)).Return(mockMarket, nil).Times(1)
		ts.timeframeRepo.EXPECT().Get(ctx, int32(1)).Return(nil, errors.New("not found")).Times(1)

		count, err := ts.handler.CountCandlesticks(ctx, validSelector())
		require.Error(t, err)
		assert.ErrorIs(t, err, pkg.ErrTimeframeNotFound)
		assert.Zero(t, count)
	})

	t.Run("repo error propagates", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		repoErr := errors.New("db error")
		ts.brokerRepo.EXPECT().Get(ctx, int32(1)).Return(mockBroker, nil).Times(1)
		ts.marketRepo.EXPECT().Get(ctx, int32(1)).Return(mockMarket, nil).Times(1)
		ts.timeframeRepo.EXPECT().Get(ctx, int32(1)).Return(mockTimeframe, nil).Times(1)
		ts.candlestickRepo.EXPECT().Count(ctx, int32(1), int32(1), *mockTimeframe, (*int64)(nil), (*int64)(nil)).Return(int64(0), repoErr).Times(1)

		count, err := ts.handler.CountCandlesticks(ctx, validSelector())
		require.Error(t, err)
		assert.ErrorIs(t, err, repoErr)
		assert.Zero(t, count)
	})

	t.Run("returns count on success", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		ts.brokerRepo.EXPECT().Get(ctx, int32(1)).Return(mockBroker, nil).Times(1)
		ts.marketRepo.EXPECT().Get(ctx, int32(1)).Return(mockMarket, nil).Times(1)
		ts.timeframeRepo.EXPECT().Get(ctx, int32(1)).Return(mockTimeframe, nil).Times(1)
		ts.candlestickRepo.EXPECT().Count(ctx, int32(1), int32(1), *mockTimeframe, (*int64)(nil), (*int64)(nil)).Return(int64(42), nil).Times(1)

		count, err := ts.handler.CountCandlesticks(ctx, validSelector())
		require.NoError(t, err)
		assert.Equal(t, int64(42), count)
	})

	t.Run("passes from/to to repo when set", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		var from int64 = 1700000000
		var to int64 = 1700003600
		sel := &pb.CandlestickSelector{BrokerId: 1, MarketId: 1, TimeframeId: 1, From: &from, To: &to}

		ts.brokerRepo.EXPECT().Get(ctx, int32(1)).Return(mockBroker, nil).Times(1)
		ts.marketRepo.EXPECT().Get(ctx, int32(1)).Return(mockMarket, nil).Times(1)
		ts.timeframeRepo.EXPECT().Get(ctx, int32(1)).Return(mockTimeframe, nil).Times(1)
		ts.candlestickRepo.EXPECT().Count(ctx, int32(1), int32(1), *mockTimeframe, &from, &to).Return(int64(7), nil).Times(1)

		count, err := ts.handler.CountCandlesticks(ctx, sel)
		require.NoError(t, err)
		assert.Equal(t, int64(7), count)
	})
}

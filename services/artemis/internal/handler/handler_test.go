package handler

import (
	"context"
	"testing"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/repositories"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HandlerTestSuite contains all the mocks and handler for testing
type HandlerTestSuite struct {
	ctrl             *gomock.Controller
	handler          *Handler
	candlestickRepo  *repositories.MockCandleStickRepository
	symbolRepo       *repositories.MockSymbolRepository
	brokerRepo       *repositories.MockBrokerRepository
	intervalRepo     *repositories.MockIntervalRepository
	backtestRepo     *repositories.MockBacktestRepository
	optimizationRepo *repositories.MockOptimizationRepository
	indicatorRepo    *repositories.MockIndicatorRepository
	strategyRepo     *repositories.MockStrategyRepository
}

// setupHandlerTestSuite creates a new test suite with all mocks
func setupHandlerTestSuite(t *testing.T) *HandlerTestSuite {
	ctrl := gomock.NewController(t)

	// Create mock repositories
	candlestickRepo := repositories.NewMockCandleStickRepository(ctrl)
	symbolRepo := repositories.NewMockSymbolRepository(ctrl)
	brokerRepo := repositories.NewMockBrokerRepository(ctrl)
	intervalRepo := repositories.NewMockIntervalRepository(ctrl)
	backtestRepo := repositories.NewMockBacktestRepository(ctrl)
	optimizationRepo := repositories.NewMockOptimizationRepository(ctrl)
	indicatorRepo := repositories.NewMockIndicatorRepository(ctrl)
	strategyRepo := repositories.NewMockStrategyRepository(ctrl)

	// Create handler
	handler := NewTestHandler(
		candlestickRepo,
		symbolRepo,
		brokerRepo,
		intervalRepo,
		backtestRepo,
		optimizationRepo,
		indicatorRepo,
		strategyRepo,
	)

	return &HandlerTestSuite{
		ctrl:             ctrl,
		handler:          handler,
		candlestickRepo:  candlestickRepo,
		symbolRepo:       symbolRepo,
		brokerRepo:       brokerRepo,
		backtestRepo:     backtestRepo,
		optimizationRepo: optimizationRepo,
		intervalRepo:     intervalRepo,
		indicatorRepo:    indicatorRepo,
		strategyRepo:     strategyRepo,
	}
}

// teardown cleans up the test suite
func (ts *HandlerTestSuite) teardown() {
	ts.ctrl.Finish()
}

func NewTestHandler(
	candlestickRepo repositories.CandleStickRepository,
	symbolRepo repositories.SymbolRepository,
	brokerRepo repositories.BrokerRepository,
	intervalRepo repositories.IntervalRepository,
	backtestRepo repositories.BacktestRepository,
	optimizationRepo repositories.OptimizationRepository,
	indicatorRepo repositories.IndicatorRepository,
	strategyRepo repositories.StrategyRepository,
) *Handler {
	return &Handler{
		candlestickRepo:  candlestickRepo,
		symbolRepo:       symbolRepo,
		brokerRepo:       brokerRepo,
		backtestRepo:     backtestRepo,
		optimizationRepo: optimizationRepo,
		intervalRepo:     intervalRepo,
		indicatorRepo:    indicatorRepo,
		strategyRepo:     strategyRepo,
		logger:           logrus.WithField("module", "handlers"),
	}
}

// getMockBacktests returns mock backtest data for testing
func getMockBacktests() []models.Backtest {
	id, _ := uuid.NewUUID()
	return []models.Backtest{
		{Id: id},
		{Id: id},
		{Id: id},
	}
}

// getMockOptimizations returns mock optimization data for testing
func getMockOptimizations() []models.Optimization {
	id, _ := uuid.NewUUID()
	return []models.Optimization{
		{Id: id},
		{Id: id},
	}
}

// getMockBroker returns a mock broker for testing
func getMockBroker() models.Broker {
	return models.Broker{Id: 2, Name: "test-broker"}
}

// getMockSymbol returns a mock symbol for testing
func getMockSymbol() models.Symbol {
	return models.Symbol{Id: 1, Name: "BTCUSD"}
}

// getMockInterval returns a mock interval for testing
func getMockInterval() models.Interval {
	return models.Interval{Id: "1h", Name: "1 Hour"}
}

// getMockCandlesticks returns mock candlestick data for testing
func getMockCandlesticks() []models.CandleStick {
	return []models.CandleStick{
		{
			Open:  100,
			High:  110,
			Low:   95,
			Close: 105,
		},
		{
			Open:  105,
			High:  115,
			Low:   100,
			Close: 110,
		},
	}
}

// getMockCandlestickSelector returns a mock candlestick filter for testing
func getMockCandlestickSelector() *pb.CandlestickSelector {
	return &pb.CandlestickSelector{
		SymbolId:   1,
		BrokerId:   2,
		IntervalId: "1h",
		From:       1000,
		To:         2000,
	}
}

// getMockOptimization returns a single mock optimization for testing
func getMockOptimization(id uuid.UUID) *models.Optimization {
	return &models.Optimization{Id: id}
}

// getMockBacktest returns a single mock backtest for testing
func getMockBacktest(id uuid.UUID) *models.Backtest {
	return &models.Backtest{Id: id}
}

// Helper function to create a context for testing
func getTestContext() context.Context {
	return context.Background()
}

// TestListBacktests tests the ListBacktests handler
func TestListBacktests(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return all backtests", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations
		mockBacktests := getMockBacktests()
		ts.backtestRepo.EXPECT().List(ctx).Return(mockBacktests, nil).Times(1)

		// Call the handler
		backtests, err := ts.handler.ListBacktests(ctx)

		// Verify results
		require.NoError(t, err)
		assert.Len(t, backtests, len(mockBacktests))
	})

	t.Run("should return empty list when no backtests exist", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations - return empty slice
		ts.backtestRepo.EXPECT().List(ctx).Return([]models.Backtest{}, nil).Times(1)

		// Call the handler
		backtests, err := ts.handler.ListBacktests(ctx)

		// Verify results
		require.NoError(t, err)
		assert.NotNil(t, backtests)
		assert.Len(t, backtests, 0)
		assert.IsType(t, []models.Backtest{}, backtests)
	})
}

func TestListOptimizations(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return all optimizations", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations
		mockOptimizations := getMockOptimizations()
		ts.optimizationRepo.EXPECT().List(ctx).Return(mockOptimizations, nil).Times(1)

		// Call the handler
		optimizations, err := ts.handler.ListOptimizations(ctx)

		// Verify results
		require.NoError(t, err)
		assert.Len(t, optimizations, len(mockOptimizations))
	})

	t.Run("should return empty list when no optimizations exist", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations - return empty slice
		ts.optimizationRepo.EXPECT().List(ctx).Return([]models.Optimization{}, nil).Times(1)

		// Call the handler
		optimizations, err := ts.handler.ListOptimizations(ctx)

		// Verify results
		require.NoError(t, err)
		assert.NotNil(t, optimizations)
		assert.Len(t, optimizations, 0)
		assert.IsType(t, []models.Optimization{}, optimizations)
	})
}

func TestGetBacktest(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return backtest by id", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup test data using helper functions
		testID := uuid.New()
		mockBacktest := getMockBacktest(testID)

		// Setup mock expectations
		ts.backtestRepo.EXPECT().Get(ctx, testID).Return(mockBacktest, nil).Times(1)

		// Call the handler
		backtest, err := ts.handler.GetBacktest(ctx, testID)

		// Verify results
		require.NoError(t, err)
		assert.Equal(t, testID, backtest.Id)
	})
}

// TestListCandlesticks tests the ListCandlesticks handler
func TestListCandlesticks(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return candlesticks successfully", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup test data using helper functions
		filter := getMockCandlestickSelector()
		mockBroker := getMockBroker()
		mockSymbol := getMockSymbol()
		mockInterval := getMockInterval()
		mockCandlesticks := getMockCandlesticks()

		// Setup mock expectations
		ts.brokerRepo.EXPECT().Get(ctx, int32(2)).Return(&mockBroker, nil).Times(1)

		ts.symbolRepo.EXPECT().Get(ctx, int32(1)).Return(&mockSymbol, nil).Times(1)

		ts.intervalRepo.EXPECT().Get(ctx, "1h").Return(&mockInterval, nil).Times(1)

		ts.candlestickRepo.EXPECT().List(ctx, "test-broker", "BTCUSD", mockInterval, int64(1000), int64(2000)).Return(mockCandlesticks, nil).Times(1)

		// Call the handler
		candlesticks, err := ts.handler.ListCandlesticks(ctx, filter)

		// Verify results
		require.NoError(t, err)
		assert.Len(t, candlesticks, 2)
		assert.Equal(t, 100.0, candlesticks[0].Open)
		assert.Equal(t, 110.0, candlesticks[1].Close)
	})

	t.Run("should return error when broker not found", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup test data using helper functions
		filter := getMockCandlestickSelector()

		// Setup mock expectations
		ts.brokerRepo.EXPECT().Get(ctx, int32(2)).Return(nil, assert.AnError).Times(1)

		// Call the handler
		candlesticks, err := ts.handler.ListCandlesticks(ctx, filter)

		// Verify results
		require.Error(t, err)
		assert.Nil(t, candlesticks)
	})
}

// TestGetOptimization tests the GetOptimization handler
func TestGetOptimization(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return optimization by id", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup test data using helper functions
		testID := uuid.New()
		mockOptimization := getMockOptimization(testID)

		// Setup mock expectations
		ts.optimizationRepo.EXPECT().Get(ctx, testID).Return(mockOptimization, nil).Times(1)

		// Call the handler
		optimization, err := ts.handler.GetOptimization(ctx, testID)

		// Verify results
		require.NoError(t, err)
		assert.Equal(t, testID, optimization.Id)
	})

	t.Run("should return error when optimization not found", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup test data
		testID := uuid.New()

		// Setup mock expectations
		ts.optimizationRepo.EXPECT().Get(ctx, testID).Return(nil, assert.AnError).Times(1)

		// Call the handler
		optimization, err := ts.handler.GetOptimization(ctx, testID)

		// Verify results
		require.Error(t, err)
		assert.Nil(t, optimization)
	})
}

// TestListIndicators tests the ListIndicators handler
func TestListIndicators(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return list of indicators from registry", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		mockIndicators := []models.Indicator{
			{Id: "rsi", Name: "RSI", Acronym: "RSI"},
		}
		ts.indicatorRepo.EXPECT().
			List(ctx).
			Return(mockIndicators, nil)

		// Call the handler
		indicators, err := ts.handler.ListIndicators(ctx)

		// Verify results
		require.NoError(t, err)
		assert.NotNil(t, indicators)
		assert.IsType(t, []models.Indicator{}, indicators)
		assert.GreaterOrEqual(t, len(indicators), 1, "Should have at least 1 indicator available")
	})
}

// TestListStrategies tests the ListStrategies handler
func TestListStrategies(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return list of strategies from registry", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		mockStrategies := []models.Strategy{
			{Id: "test-strategy", Name: "Test Strategy", Acronym: "TS"},
		}
		ts.strategyRepo.EXPECT().
			List(ctx).
			Return(mockStrategies, nil)

		// Call the handler
		strategies, err := ts.handler.ListStrategies(ctx)

		// Verify results
		require.NoError(t, err)
		assert.NotNil(t, strategies)
		assert.IsType(t, []models.Strategy{}, strategies)
		assert.GreaterOrEqual(t, len(strategies), 1, "Should have at least one strategy available")
	})
}

package handler

import (
	"context"
	"math/rand"
	"testing"

	pkgUtils "github.com/dejavu-project/pkg/utils"
	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/repositories"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HandlerTestSuite contains all the mocks and handler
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
	strategyRepo := repositories.NewMockStrategyRepository(ctrl)
	indicatorRepo := repositories.NewMockIndicatorRepository(ctrl)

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

// getMockBacktest returns a single mock backtest
func getMockBacktest(id uuid.UUID) *models.Backtest {
	return &models.Backtest{Id: id}
}

// getMockBacktests returns a list of mock backtest
func getMockBacktests() []models.Backtest {
	id, _ := uuid.NewUUID()
	return []models.Backtest{
		*getMockBacktest(id),
		*getMockBacktest(id),
		*getMockBacktest(id),
	}
}

// getMockOptimization returns a single mock optimization
func getMockOptimization(id uuid.UUID) *models.Optimization {
	return &models.Optimization{Id: id}
}

// getMockOptimizations returns mock optimization data
func getMockOptimizations() []models.Optimization {
	id, _ := uuid.NewUUID()
	return []models.Optimization{
		*getMockOptimization(id),
		*getMockOptimization(id),
		*getMockOptimization(id),
	}
}

// getMockBroker returns a mock broker
func getMockBroker(id int64) *models.Broker {
	return &models.Broker{Id: id}
}

// getMockBrokers returns a list of mock brokers
func getMockBrokers() []models.Broker {
	id := rand.Int63()
	return []models.Broker{
		*getMockBroker(id),
		*getMockBroker(id),
		*getMockBroker(id),
	}
}

// getMockSymbol returns a mock symbol
func getMockSymbol(id int64) *models.Symbol {
	return &models.Symbol{Id: id}
}

// getMockSymbols returns a list of mock symbols
func getMockSymbols() []models.Symbol {
	id := rand.Int63()
	return []models.Symbol{
		*getMockSymbol(id),
		*getMockSymbol(id),
		*getMockSymbol(id),
	}
}

// getMockInterval returns a mock interval
func getMockInterval(id string) *models.Interval {
	return &models.Interval{Id: id}
}

// getMockIntervals returns a list of mock intervals
func getMockIntervals() []models.Interval {
	id := pkgUtils.RandomString()
	return []models.Interval{
		*getMockInterval(id),
		*getMockInterval(id),
		*getMockInterval(id),
	}
}

// getMockCandlestick returns a mock candlestick
func getMockCandlestick() *models.CandleStick {
	return &models.CandleStick{
		Open:  rand.Float64(),
		High:  rand.Float64(),
		Low:   rand.Float64(),
		Close: rand.Float64(),
	}
}

// getMockCandlesticks returns a list of mock candlesticks
func getMockCandlesticks() []models.CandleStick {
	return []models.CandleStick{
		*getMockCandlestick(),
		*getMockCandlestick(),
		*getMockCandlestick(),
	}
}

// getMockCandlestickSelector returns a mock candlestick filter
func getMockCandlestickSelector() *pb.CandlestickSelector {
	return &pb.CandlestickSelector{
		SymbolId:   1,
		BrokerId:   2,
		IntervalId: "1h",
		From:       1000,
		To:         2000,
	}
}

// getMockIndicator returns a mock indicator
func getMockIndicator() *models.Indicator {
	id := pkgUtils.RandomString()
	return &models.Indicator{Id: id}
}

// getMockIndicators returns a list of mock indicators
func getMockIndicators() []models.Indicator {
	return []models.Indicator{
		*getMockIndicator(),
		*getMockIndicator(),
		*getMockIndicator(),
	}
}

// getMockStrategy returns a mock strategy
func getMockStrategy() *models.Strategy {
	id := pkgUtils.RandomString()
	return &models.Strategy{Id: id}
}

// getMockStrategies returns a list of mock strategies
func getMockStrategies() []models.Strategy {
	return []models.Strategy{
		*getMockStrategy(),
		*getMockStrategy(),
		*getMockStrategy(),
	}
}

// Helper function to create a context
func getTestContext() context.Context {
	return context.Background()
}

// TestListIndicators tests the ListIndicators handler
func TestListIndicators(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return all indicators", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations
		mockIndicators := getMockIndicators()
		ts.indicatorRepo.EXPECT().List(ctx).Return(mockIndicators, nil).Times(1)

		// Call the handler
		indicators, err := ts.handler.ListIndicators(ctx)

		// Verify results
		require.NoError(t, err)
		assert.Len(t, indicators, len(mockIndicators))
	})

	t.Run("should return empty list when no indicators exist", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations - return empty slice
		ts.indicatorRepo.EXPECT().List(ctx).Return([]models.Indicator{}, nil).Times(1)

		// Call the handler
		indicators, err := ts.handler.ListIndicators(ctx)

		// Verify results
		require.NoError(t, err)
		assert.NotNil(t, indicators)
		assert.Len(t, indicators, 0)
		assert.IsType(t, []models.Indicator{}, indicators)
	})
}

// TestListSymbols tests the ListSymbols handler
func TestListSymbols(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return all symbols", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations
		mockSymbols := getMockSymbols()
		ts.symbolRepo.EXPECT().List(ctx).Return(mockSymbols, nil).Times(1)

		// Call the handler
		symbols, err := ts.handler.ListSymbols(ctx)

		// Verify results
		require.NoError(t, err)
		assert.Len(t, symbols, len(mockSymbols))
	})

	t.Run("should return empty list when no symbols exist", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations - return empty slice
		ts.symbolRepo.EXPECT().List(ctx).Return([]models.Symbol{}, nil).Times(1)

		// Call the handler
		symbols, err := ts.handler.ListSymbols(ctx)

		// Verify results
		require.NoError(t, err)
		assert.NotNil(t, symbols)
		assert.Len(t, symbols, 0)
		assert.IsType(t, []models.Symbol{}, symbols)
	})
}

// ListStrategies tests the ListStrategis handler
func TestListStrategies(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return all strategies", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations
		mockStrategis := getMockStrategies()
		ts.strategyRepo.EXPECT().List(ctx).Return(mockStrategis, nil).Times(1)

		// Call the handler
		strategies, err := ts.handler.ListStrategies(ctx)

		// Verify results
		require.NoError(t, err)
		assert.Len(t, strategies, len(mockStrategis))
	})

	t.Run("should return empty list when no strategies exist", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations - return empty slice
		ts.strategyRepo.EXPECT().List(ctx).Return([]models.Strategy{}, nil).Times(1)

		// Call the handler
		strategies, err := ts.handler.ListStrategies(ctx)

		// Verify results
		require.NoError(t, err)
		assert.NotNil(t, strategies)
		assert.Len(t, strategies, 0)
		assert.IsType(t, []models.Strategy{}, strategies)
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

// TestListOptimizations tests the ListOptimizations handler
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

// TestListIntervals tests the ListIntervals handler
func TestListIntervals(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return all intervals", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations
		mockIntervals := getMockIntervals()
		ts.intervalRepo.EXPECT().List(ctx).Return(mockIntervals, nil).Times(1)

		// Call the handler
		intervals, err := ts.handler.ListIntervals(ctx)

		// Verify results
		require.NoError(t, err)
		assert.Len(t, intervals, len(mockIntervals))
	})

	t.Run("should return empty list when no intervals exist", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations - return empty slice
		ts.intervalRepo.EXPECT().List(ctx).Return([]models.Interval{}, nil).Times(1)

		// Call the handler
		intervals, err := ts.handler.ListIntervals(ctx)

		// Verify results
		require.NoError(t, err)
		assert.NotNil(t, intervals)
		assert.Len(t, intervals, 0)
		assert.IsType(t, []models.Interval{}, intervals)
	})
}

// TestListBrokers tests the ListBrokers handler
func TestListBrokers(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return all brokers", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations
		mockBrokers := getMockBrokers()
		ts.brokerRepo.EXPECT().List(ctx).Return(mockBrokers, nil).Times(1)

		// Call the handler
		brokers, err := ts.handler.ListBrokers(ctx)

		// Verify results
		require.NoError(t, err)
		assert.Len(t, brokers, len(mockBrokers))
	})

	t.Run("should return empty list when no brokers exist", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations - return empty slice
		ts.brokerRepo.EXPECT().List(ctx).Return([]models.Broker{}, nil).Times(1)

		// Call the handler
		brokers, err := ts.handler.ListBrokers(ctx)

		// Verify results
		require.NoError(t, err)
		assert.NotNil(t, brokers)
		assert.Len(t, brokers, 0)
		assert.IsType(t, []models.Broker{}, brokers)
	})
}

// TestGetBacktest tests the GetBacktest handler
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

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

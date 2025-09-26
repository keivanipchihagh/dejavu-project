package tests

import (
	apolloRepositories "github.com/dejavu-project/services/apollo/pkg/repositories"
	"github.com/dejavu-project/services/artemis/internal/handler"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/repositories"
	hermesRepositories "github.com/dejavu-project/services/hermes/pkg/repositories"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
)

// TestService contains the test environment setup
type TestService struct {
	Controller       *gomock.Controller
	Handler          *handler.Handler
	BrokerRepo       *apolloRepositories.MockBrokerRepository
	SymbolRepo       *apolloRepositories.MockSymbolRepository
	IntervalRepo     *apolloRepositories.MockIntervalRepository
	CandlestickRepo  *hermesRepositories.MockCandleStickRepository
	BacktestRepo     *repositories.MockBacktestRepository
	optimizationRepo *repositories.MockOptimizationRepository
}

func (ts *TestService) Start() *TestService {
	ctrl := gomock.NewController(nil)

	// Create mock repositories
	backtestRepo := repositories.NewMockBacktestRepository(ctrl)
	optimizationRepo := repositories.NewMockOptimizationRepository(ctrl)
	symbolRepo := apolloRepositories.NewMockSymbolRepository(ctrl)
	brokerRepo := apolloRepositories.NewMockBrokerRepository(ctrl)
	intervalRepo := apolloRepositories.NewMockIntervalRepository(ctrl)
	candlestickRepo := hermesRepositories.NewMockCandleStickRepository(ctrl)

	// Create handler
	h := handler.NewHandler(candlestickRepo, symbolRepo, brokerRepo, backtestRepo, optimizationRepo, intervalRepo)

	// Assign to the receiver
	ts.Controller = ctrl
	ts.Handler = h
	ts.BacktestRepo = backtestRepo
	ts.CandlestickRepo = candlestickRepo
	ts.SymbolRepo = symbolRepo
	ts.BrokerRepo = brokerRepo
	ts.IntervalRepo = intervalRepo
	ts.optimizationRepo = optimizationRepo

	return ts
}

func (ts *TestService) Close() {
	ts.Controller.Finish()
}

// GetMockBrokers returns mock broker data for testing
func GetMockBrokers() []models.Backtest {
	id, _ := uuid.NewUUID()
	return []models.Backtest{
		{Id: id},
		{Id: id},
		{Id: id},
	}
}

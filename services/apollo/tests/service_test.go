package tests

import (
	"github.com/dejavu-project/services/apollo/internal/handler"
	"github.com/dejavu-project/services/apollo/pkg/models"
	"github.com/dejavu-project/services/apollo/pkg/repositories"
	artemisRepositories "github.com/dejavu-project/services/artemis/pkg/repositories"
	"github.com/golang/mock/gomock"
)

// TestService contains the test environment setup
type TestService struct {
	Controller       *gomock.Controller
	Handler          *handler.Handler
	MockBrokerRepo   *repositories.MockBrokerRepository
	MockSymbolRepo   *repositories.MockSymbolRepository
	MockUserRepo     *repositories.MockUserRepository
	MockBacktestRepo *artemisRepositories.MockBacktestRepository
	MockIntervalRepo *repositories.MockIntervalRepository
}

func (ts *TestService) Start() *TestService {
	ctrl := gomock.NewController(nil)

	// Create mock repositories
	mockUserRepo := repositories.NewMockUserRepository(ctrl)
	mockBacktestRepo := artemisRepositories.NewMockBacktestRepository(ctrl)
	mockSymbolRepo := repositories.NewMockSymbolRepository(ctrl)
	mockBrokerRepo := repositories.NewMockBrokerRepository(ctrl)
	mockIntervalRepo := repositories.NewMockIntervalRepository(ctrl)

	// Create handler
	h := handler.NewHandler(mockUserRepo, mockBacktestRepo, mockSymbolRepo, mockBrokerRepo, mockIntervalRepo)

	// Assign to the receiver
	ts.Controller = ctrl
	ts.Handler = h
	ts.MockBrokerRepo = mockBrokerRepo
	ts.MockSymbolRepo = mockSymbolRepo
	ts.MockUserRepo = mockUserRepo
	ts.MockBacktestRepo = mockBacktestRepo
	ts.MockIntervalRepo = mockIntervalRepo

	return ts
}

func (ts *TestService) Close() {
	ts.Controller.Finish()
}

// GetMockBrokers returns mock broker data for testing
func GetMockBrokers() []models.Broker {
	return []models.Broker{
		{Id: 1, Name: "Binance"},
		{Id: 2, Name: "Coinbase Pro"},
		{Id: 3, Name: "Kraken"},
		{Id: 4, Name: "Bitfinex"},
		{Id: 5, Name: "Huobi"},
	}
}

// GetMockSymbols returns mock symbol data for testing
func GetMockSymbols() []models.Symbol {
	return []models.Symbol{
		{Id: 1, Name: "BTCUSDT"},
		{Id: 2, Name: "ETHUSDT"},
		{Id: 3, Name: "ADAUSDT"},
		{Id: 4, Name: "DOTUSDT"},
		{Id: 5, Name: "LINKUSDT"},
		{Id: 6, Name: "UNIUSDT"},
		{Id: 7, Name: "LTCUSDT"},
		{Id: 8, Name: "BCHUSDT"},
	}
}

// GetMockIntervals returns mock interval data for testing
func GetMockIntervals() []models.Interval {
	return []models.Interval{
		{Id: "1m", Name: "1 Minute", ParentId: "1m"},     // core
		{Id: "3m", Name: "3 Minutes", ParentId: "1m"},    // derived
		{Id: "5m", Name: "5 Minutes", ParentId: "5m"},    // core
		{Id: "15m", Name: "15 Minutes", ParentId: "5m"},  // core
		{Id: "30m", Name: "30 Minutes", ParentId: "15m"}, // derived
		{Id: "1h", Name: "1 Hour", ParentId: "1h"},       // core
		{Id: "2h", Name: "2 Hours", ParentId: "1h"},      // core
		{Id: "4h", Name: "4 Hours", ParentId: "4h"},      // core
		{Id: "1d", Name: "1 Day", ParentId: "1d"},        // core
		{Id: "1w", Name: "1 Week", ParentId: "1d"},       // derived
	}
}

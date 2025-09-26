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
	MockBrokerRepo   *repositories.MockBrokerRepo
	MockSymbolRepo   *repositories.MockSymbolRepo
	MockUserRepo     *repositories.MockUserRepository
	MockBacktestRepo *artemisRepositories.MockBacktestRepo
}

func (ts *TestService) Start() *TestService {
	ctrl := gomock.NewController(nil)

	// Create mock repositories
	mockUserRepo := repositories.NewMockUserRepository(ctrl)
	mockBacktestRepo := artemisRepositories.NewMockBacktestRepo(ctrl)
	mockSymbolRepo := repositories.NewMockSymbolRepo(ctrl)
	mockBrokerRepo := repositories.NewMockBrokerRepo(ctrl)

	// Create handler
	h := handler.NewHandler(mockUserRepo, mockBacktestRepo, mockSymbolRepo, mockBrokerRepo)

	// Assign to the receiver
	ts.Controller = ctrl
	ts.Handler = h
	ts.MockBrokerRepo = mockBrokerRepo
	ts.MockSymbolRepo = mockSymbolRepo
	ts.MockUserRepo = mockUserRepo
	ts.MockBacktestRepo = mockBacktestRepo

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

package handler

import (
	"context"
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/repositories"
	"github.com/golang/mock/gomock"
	"github.com/sirupsen/logrus"
	"go.uber.org/goleak"
)

// HandlerTestSuite contains all the mocks and handler
type HandlerTestSuite struct {
	ctrl             *gomock.Controller
	handler          *Handler
	candlestickRepo  *repositories.MockCandleStickRepository
	marketRepo       *repositories.MockMarketRepository
	brokerRepo       *repositories.MockBrokerRepository
	timeframeRepo     *repositories.MockTimeframeRepository
	backtestRepo     *repositories.MockBacktestRepository
	optimizationRepo *repositories.MockOptimizationRepository
	wishlistRepo     *repositories.MockWishlistRepository
	newsletterRepo   *repositories.MockNewsletterRepository
	userRepo         *repositories.MockUserRepository
}

// setupHandlerTestSuite creates a new test suite with all mocks
func setupHandlerTestSuite(t *testing.T) *HandlerTestSuite {
	ctrl := gomock.NewController(t)

	candlestickRepo := repositories.NewMockCandleStickRepository(ctrl)
	marketRepo := repositories.NewMockMarketRepository(ctrl)
	brokerRepo := repositories.NewMockBrokerRepository(ctrl)
	timeframeRepo := repositories.NewMockTimeframeRepository(ctrl)
	backtestRepo := repositories.NewMockBacktestRepository(ctrl)
	optimizationRepo := repositories.NewMockOptimizationRepository(ctrl)
	wishlistRepo := repositories.NewMockWishlistRepository(ctrl)
	newsletterRepo := repositories.NewMockNewsletterRepository(ctrl)
	userRepo := repositories.NewMockUserRepository(ctrl)

	handler := NewTestHandler(
		candlestickRepo,
		marketRepo,
		brokerRepo,
		timeframeRepo,
		backtestRepo,
		optimizationRepo,
		wishlistRepo,
		newsletterRepo,
		userRepo,
	)

	return &HandlerTestSuite{
		ctrl:             ctrl,
		handler:          handler,
		candlestickRepo:  candlestickRepo,
		marketRepo:       marketRepo,
		brokerRepo:       brokerRepo,
		backtestRepo:     backtestRepo,
		optimizationRepo: optimizationRepo,
		timeframeRepo:     timeframeRepo,
		wishlistRepo:     wishlistRepo,
		newsletterRepo:   newsletterRepo,
		userRepo:         userRepo,
	}
}

// teardown cleans up the test suite
func (ts *HandlerTestSuite) teardown() {
	ts.ctrl.Finish()
}

func NewTestHandler(
	candlestickRepo repositories.CandleStickRepository,
	marketRepo repositories.MarketRepository,
	brokerRepo repositories.BrokerRepository,
	timeframeRepo repositories.TimeframeRepository,
	backtestRepo repositories.BacktestRepository,
	optimizationRepo repositories.OptimizationRepository,
	wishlistRepo repositories.WishlistRepository,
	newsletterRepo repositories.NewsletterRepository,
	userRepo repositories.UserRepository,
) *Handler {
	return &Handler{
		candlestickRepo:  candlestickRepo,
		marketRepo:       marketRepo,
		brokerRepo:       brokerRepo,
		backtestRepo:     backtestRepo,
		optimizationRepo: optimizationRepo,
		timeframeRepo:     timeframeRepo,
		wishlistRepo:     wishlistRepo,
		newsletterRepo:   newsletterRepo,
		userRepo:         userRepo,
		logger:           logrus.WithField("module", "handlers"),
	}
}

func getTestContext() context.Context {
	return context.Background()
}

func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}

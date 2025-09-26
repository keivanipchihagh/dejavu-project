package internal

import (
	"github.com/dejavu-project/pkg/logger"
	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/pkg/service"
	apolloModels "github.com/dejavu-project/services/apollo/pkg/models"
	apolloRepositories "github.com/dejavu-project/services/apollo/pkg/repositories"
	"github.com/dejavu-project/services/hermes/internal/config"
	"github.com/dejavu-project/services/hermes/internal/kline"
	"github.com/dejavu-project/services/hermes/internal/websocket"
	"github.com/dejavu-project/services/hermes/pkg/repositories"
	"github.com/sirupsen/logrus"
)

type Service struct {
	klineWebsocket *websocket.KlineWebsocket
}

func (s *Service) Start(service *service.Service) {

	// Load configuration
	cfg, err := config.NewConfig()
	if err != nil {
		logrus.Fatalf("failed to load service config: %v", err)
	}

	// Configure logging
	logger.SetLogFormat(cfg.Logger.Format)
	logger.SetLogLevel(cfg.Logger.Level)

	// Initialize PostgreSQL client
	postgresClient, err := postgres.NewPostgresClient(service.Ctx, cfg.Postgres)
	if err != nil {
		logrus.Fatalf("failed to create postgres client: %v", err)
	}

	// Initialize repositories
	candleStickRepo := repositories.NewCandleStickRepository(service.Name, postgresClient)
	symbolRepo := apolloRepositories.NewSymbolRepository(service.Name, postgresClient)
	brokerRepo := apolloRepositories.NewBrokerRepository(service.Name, postgresClient)

	// Create symbols
	symbolRepo.CreateOrUpdate(service.Ctx, apolloModels.Symbol{Id: 0, Name: "btcusdt"})
	symbolRepo.CreateOrUpdate(service.Ctx, apolloModels.Symbol{Id: 1, Name: "ethusdt"})

	// Create brokers
	brokerRepo.CreateOrUpdate(service.Ctx, apolloModels.Broker{Id: 0, Name: "bybit"})
	brokerRepo.CreateOrUpdate(service.Ctx, apolloModels.Broker{Id: 1, Name: "kucoin"})

	// Run Kline Websocket for Bybit
	bybitKline := kline.NewBybitKline(cfg.Symbols)
	s.klineWebsocket = websocket.NewKlineWebsocket(bybitKline, candleStickRepo, &cfg.Websocket)
	s.klineWebsocket.Start()

	// Run Kline Websocket for Kucoin
	kucoinKline := kline.NewKucoinKline(cfg.Symbols)
	s.klineWebsocket = websocket.NewKlineWebsocket(kucoinKline, candleStickRepo, &cfg.Websocket)
	s.klineWebsocket.Start()
}

// Shutdown the service
func (s *Service) Close() {
	if s.klineWebsocket != nil {
		s.klineWebsocket.Close()
	}
}

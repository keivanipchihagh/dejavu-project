package internal

import (
	"github.com/dejavu-project/pkg/logger"
	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/pkg/service"
	artemisModels "github.com/dejavu-project/services/artemis/pkg/models"
	artemisRepositories "github.com/dejavu-project/services/artemis/pkg/repositories"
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
	symbolRepo := artemisRepositories.NewSymbolRepository(service.Name, postgresClient)
	brokerRepo := artemisRepositories.NewBrokerRepository(service.Name, postgresClient)
	intervalRepo := artemisRepositories.NewIntervalRepository(service.Name, postgresClient)

	// Create symbols
	_ = symbolRepo.CreateOrUpdate(service.Ctx, artemisModels.Symbol{Id: 0, Name: "BTCUSDT"})
	_ = symbolRepo.CreateOrUpdate(service.Ctx, artemisModels.Symbol{Id: 1, Name: "ETHUSDT"})

	// Create brokers
	_ = brokerRepo.CreateOrUpdate(service.Ctx, artemisModels.Broker{Id: 0, Name: "bybit"})
	_ = brokerRepo.CreateOrUpdate(service.Ctx, artemisModels.Broker{Id: 1, Name: "kucoin"})

	// Create intervals
	_ = intervalRepo.CreateOrUpdate(service.Ctx, artemisModels.Interval{Id: "1s", Name: "1 Second", ParentId: "1s"})     // derived
	_ = intervalRepo.CreateOrUpdate(service.Ctx, artemisModels.Interval{Id: "5s", Name: "5 Seconds", ParentId: "1s"})    // derived
	_ = intervalRepo.CreateOrUpdate(service.Ctx, artemisModels.Interval{Id: "15s", Name: "15 Seconds", ParentId: "1s"})  // derived
	_ = intervalRepo.CreateOrUpdate(service.Ctx, artemisModels.Interval{Id: "30s", Name: "30 Seconds", ParentId: "1s"})  // derived
	_ = intervalRepo.CreateOrUpdate(service.Ctx, artemisModels.Interval{Id: "1m", Name: "1 Minute", ParentId: "1m"})     // core
	_ = intervalRepo.CreateOrUpdate(service.Ctx, artemisModels.Interval{Id: "3m", Name: "3 Minutes", ParentId: "1m"})    // derived
	_ = intervalRepo.CreateOrUpdate(service.Ctx, artemisModels.Interval{Id: "5m", Name: "5 Minutes", ParentId: "5m"})    // core
	_ = intervalRepo.CreateOrUpdate(service.Ctx, artemisModels.Interval{Id: "15m", Name: "15 Minutes", ParentId: "15m"}) // core
	_ = intervalRepo.CreateOrUpdate(service.Ctx, artemisModels.Interval{Id: "30m", Name: "30 Minutes", ParentId: "15m"}) // derived
	_ = intervalRepo.CreateOrUpdate(service.Ctx, artemisModels.Interval{Id: "1h", Name: "1 Hour", ParentId: "1h"})       // core
	_ = intervalRepo.CreateOrUpdate(service.Ctx, artemisModels.Interval{Id: "2h", Name: "2 Hours", ParentId: "1h"})      // derived
	_ = intervalRepo.CreateOrUpdate(service.Ctx, artemisModels.Interval{Id: "4h", Name: "4 Hours", ParentId: "4h"})      // core
	_ = intervalRepo.CreateOrUpdate(service.Ctx, artemisModels.Interval{Id: "6h", Name: "6 Hours", ParentId: "4h"})      // derived
	_ = intervalRepo.CreateOrUpdate(service.Ctx, artemisModels.Interval{Id: "8h", Name: "8 Hours", ParentId: "4h"})      // derived
	_ = intervalRepo.CreateOrUpdate(service.Ctx, artemisModels.Interval{Id: "12h", Name: "12 Hours", ParentId: "4h"})    // derived
	_ = intervalRepo.CreateOrUpdate(service.Ctx, artemisModels.Interval{Id: "1d", Name: "1 Day", ParentId: "1d"})        // core
	_ = intervalRepo.CreateOrUpdate(service.Ctx, artemisModels.Interval{Id: "3d", Name: "3 Days", ParentId: "1d"})       // derived
	_ = intervalRepo.CreateOrUpdate(service.Ctx, artemisModels.Interval{Id: "1w", Name: "1 Week", ParentId: "1d"})       // derived
	_ = intervalRepo.CreateOrUpdate(service.Ctx, artemisModels.Interval{Id: "1M", Name: "1 Month", ParentId: "1d"})      // derived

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

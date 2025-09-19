package internal

import (
	"github.com/dejavu-project/pkg/logger"
	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/pkg/service"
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
	candleStickRepo := repositories.NewCandleStickRepo(service.Name, postgresClient)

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

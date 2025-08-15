package internal

import (
	"github.com/dejavu-project/pkg/configs"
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
	cfg, err := configs.NewConfigs[config.Config]()
	if err != nil {
		logrus.Fatalf("failed to load service config: %v", err)
	}

	logger.SetLogLevel(cfg.Logger.Level)
	logger.SetLogFormat(cfg.Logger.Format)

	// Initialize PostgreSQL client
	postgresClient, err := postgres.NewPostgresClient(service.Ctx, cfg.Postgres)
	if err != nil {
		logrus.Fatalf("failed to create postgres client: %v", err)
	}

	// Initialize repositories
	candleStickRepo := repositories.NewCandleStickRepo(postgresClient)

	// Service configuration loaded successfully
	bybitKline := kline.NewBybitKline(cfg.Service.Symbols)
	s.klineWebsocket = websocket.NewKlineWebsocket(bybitKline, candleStickRepo, &cfg.Service.Websocket)
	s.klineWebsocket.Start()
}

// Shutdown the service
func (s *Service) Close() {
	if s.klineWebsocket != nil {
		s.klineWebsocket.Close()
	}
}

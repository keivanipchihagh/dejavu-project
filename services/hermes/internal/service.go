package internal

import (
	"time"

	"github.com/dejavu-project/pkg/configs"
	"github.com/dejavu-project/pkg/kafka"
	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/pkg/service"
	"github.com/dejavu-project/services/hermes/internal/config"
	"github.com/dejavu-project/services/hermes/internal/kline"
	"github.com/dejavu-project/services/hermes/internal/websocket"
	"github.com/dejavu-project/services/hermes/pkg/repositories"
	"github.com/sirupsen/logrus"
)

type Service struct {
	kafkaPub kafka.Producer
	kafkaSub kafka.Consumer
}

func (s *Service) Start(service *service.Service) {

	// Load configuration
	cfg, err := configs.NewConfig[config.Config]()
	if err != nil {
		logrus.Fatalf("failed to load config: %v", err)
	}

	// Initialize PostgreSQL client
	postgresClient, err := postgres.NewPostgresClient(service.Ctx, cfg.Postgres)
	if err != nil {
		logrus.Fatalf("failed to create postgres client: %v", err)
	}

	// Initialize repositories
	// brokerRepo := repositories.NewBrokerRepo(postgresClient)
	// intervalRepo := repositories.NewIntervalRepo(postgresClient)
	// symbolRepo := repositories.NewSymbolRepo(postgresClient)
	candleStickRepo := repositories.NewCandleStickRepo(postgresClient)

	bybitKline := kline.NewBybitKline(cfg.Service.Symbols)
	klineWebsocket := websocket.NewKlineWebsocket(bybitKline, candleStickRepo, &cfg.Service.Websocket)
	go klineWebsocket.Start()
}

// Shutdown the service
func (s *Service) Close() {
	// Close kafka consumer
	if s.kafkaSub != nil {
		if err := s.kafkaSub.Close(); err != nil {
			logrus.Errorf("failed to close kafka consumer: %v", err)
		}
	}

	// Close kafka producer
	if s.kafkaPub != nil {
		if err := s.kafkaPub.Close(time.Second * 5); err != nil {
			logrus.Errorf("failed to close kafka producer: %v", err)
		}
	}
}

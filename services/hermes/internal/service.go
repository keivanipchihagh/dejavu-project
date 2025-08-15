package internal

import (
	"fmt"

	"github.com/dejavu-project/pkg/configs"
	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/pkg/service"
	"github.com/dejavu-project/services/hermes/internal/config"
	"github.com/dejavu-project/services/hermes/internal/kline"
	"github.com/dejavu-project/services/hermes/internal/websocket"
	"github.com/dejavu-project/services/hermes/pkg/repositories"
	"github.com/sirupsen/logrus"
)

type Service struct {
}

func (s *Service) Start(service *service.Service) {

	// Load service-specific configuration
	serviceCfg, err := configs.NewServiceConfig[config.Config]()
	if err != nil {
		logrus.Fatalf("failed to load service config: %v", err)
	}

	// Load base configuration for other services
	baseCfg, err := configs.NewConfig[config.Config]()
	if err != nil {
		logrus.Fatalf("failed to load base config: %v", err)
	}
	logrus.SetLevel(logrus.DebugLevel)

	// Initialize PostgreSQL client
	postgresClient, err := postgres.NewPostgresClient(service.Ctx, baseCfg.Postgres)
	if err != nil {
		logrus.Fatalf("failed to create postgres client: %v", err)
	}

	// Initialize repositories
	// brokerRepo := repositories.NewBrokerRepo(postgresClient)
	// intervalRepo := repositories.NewIntervalRepo(postgresClient)
	// symbolRepo := repositories.NewSymbolRepo(postgresClient)
	candleStickRepo := repositories.NewCandleStickRepo(postgresClient)

	// Service configuration loaded successfully
	fmt.Println(serviceCfg)
	bybitKline := kline.NewBybitKline(serviceCfg.Symbols)
	klineWebsocket := websocket.NewKlineWebsocket(bybitKline, candleStickRepo, &serviceCfg.Websocket)
	go klineWebsocket.Start()
}

// Shutdown the service
func (s *Service) Close() {

}

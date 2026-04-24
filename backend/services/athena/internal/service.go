package internal

import (
	"github.com/dejavu-project/pkg/logger"
	"github.com/dejavu-project/pkg/postgres"
	pkgredis "github.com/dejavu-project/pkg/redis"
	"github.com/dejavu-project/pkg/service"
	artemisModels "github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/repositories"
	"github.com/dejavu-project/services/athena/internal/ingester"
	"github.com/dejavu-project/services/athena/internal/brokers"
	"github.com/dejavu-project/services/athena/internal/brokers/nobitex"
	"github.com/dejavu-project/services/athena/internal/config"
	"github.com/sirupsen/logrus"
)

// Service implements the athena lifecycle.
type Service struct {
	svc *service.Service
}

func (s *Service) Start(svc *service.Service) {
	s.svc = svc

	cfg, err := config.NewConfig()
	if err != nil {
		logrus.Fatalf("failed to load config: %v", err)
	}

	logger.SetLogFormat(cfg.Logger.Format)
	logger.SetLogLevel(cfg.Logger.Level)

	postgresClient, err := postgres.NewPostgresClient(svc.Ctx, cfg.Postgres)
	if err != nil {
		logrus.Fatalf("failed to create postgres client: %v", err)
	}

	redisClient, err := pkgredis.NewRedisClient(cfg.Redis)
	if err != nil {
		logrus.Fatalf("failed to create redis client: %v", err)
	}

	// Init repositories
	candlestickRepo := repositories.NewCandleStickRepository(svc.Name, postgresClient)
	symbolRepo := repositories.NewSymbolRepository(svc.Name, postgresClient)
	brokerRepo := repositories.NewBrokerRepository(svc.Name, postgresClient)

	// Load enabled symbols
	symbols, err := symbolRepo.List(svc.Ctx)
	if err != nil {
		logrus.Fatalf("failed to load symbols: %v", err)
	}

	// Load enabled brokers
	dbBrokers, err := brokerRepo.List(svc.Ctx)
	if err != nil {
		logrus.Fatalf("failed to load brokers: %v", err)
	}

	// Build active broker list
	activeBrokers := buildBrokers(symbols, dbBrokers)
	if len(activeBrokers) == 0 {
		logrus.Warn("no brokers enabled — athena will only serve health checks")
	}

	ing := ingester.New(redisClient, candlestickRepo, cfg.Ingester)

	// Start ingester — reads from Redis Stream and batch-upserts into TimescaleDB.
	go ing.Run(svc.Ctx)

	// Start each broker's WebSocket loop; each broker publishes candles to Redis Stream.
	for _, b := range activeBrokers {
		go func() {
			out := make(chan artemisModels.CandleStick)
			go func() {
				for cs := range out {
					if err := ing.Publish(svc.Ctx, cs); err != nil && svc.Ctx.Err() == nil {
						logrus.WithError(err).Warn("failed to publish candle to stream")
					}
				}
			}()
			if err := b.Subscribe(svc.Ctx, out); err != nil && svc.Ctx.Err() == nil {
				logrus.WithError(err).Errorf("broker %s exited unexpectedly", b.Name())
			}
		}()
	}
}

func (s *Service) Close() {
}

// buildBrokers constructs broker adapters for each broker that is enabled in the DB.
func buildBrokers(symbols []artemisModels.Symbol, dbBrokers []artemisModels.Broker) []brokers.Broker {
	var active []brokers.Broker
	for _, b := range dbBrokers {
		if b.Name == "Nobitex" {
			active = append(active, nobitex.NewNobitexBroker(symbols))
		}
	}
	return active
}

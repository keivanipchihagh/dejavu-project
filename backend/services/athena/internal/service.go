package internal

import (
	"fmt"

	"github.com/dejavu-project/pkg/logger"
	"github.com/dejavu-project/pkg/postgres"
	pkgredis "github.com/dejavu-project/pkg/redis"
	"github.com/dejavu-project/pkg/service"
	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	artemisModels "github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/repositories"
	"github.com/dejavu-project/services/athena/internal/brokers"
	"github.com/dejavu-project/services/athena/internal/brokers/nobitex"
	"github.com/dejavu-project/services/athena/internal/config"
	"github.com/dejavu-project/services/athena/internal/alerting"
	"github.com/dejavu-project/services/athena/internal/ingester"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Service struct {
	service *service.Service
	conn    *grpc.ClientConn
}

func (s *Service) Start(service *service.Service) {
	s.service = service

	cfg, err := config.NewConfig()
	if err != nil {
		logrus.Fatalf("failed to load config: %v", err)
	}

	logger.SetLogFormat(cfg.Logger.Format)
	logger.SetLogLevel(cfg.Logger.Level)

	postgresClient, err := postgres.NewPostgresClient(service.Ctx, cfg.Postgres)
	if err != nil {
		logrus.Fatalf("failed to create postgres client: %v", err)
	}

	redisClient, err := pkgredis.NewRedisClient(cfg.Redis)
	if err != nil {
		logrus.Fatalf("failed to create redis client: %v", err)
	}

	// Init repositories
	candlestickRepo := repositories.NewCandleStickRepository(service.Name, postgresClient)
	symbolRepo := repositories.NewSymbolRepository(service.Name, postgresClient)
	brokerRepo := repositories.NewBrokerRepository(service.Name, postgresClient)

	// Connect to Artemis gRPC
	artemisAddr := fmt.Sprintf("%s:%d", cfg.Artemis.GrpcHost, cfg.GrpcServer.Port)
	s.conn, err = grpc.NewClient(artemisAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logrus.Fatalf("failed to connect to artemis gRPC: %v", err)
	}
	artemisClient := pb.NewArtemisServiceClient(s.conn)

	// Load enabled symbols
	symbols, err := symbolRepo.List(service.Ctx)
	if err != nil {
		logrus.Fatalf("failed to load symbols: %v", err)
	}

	// Load enabled brokers
	dbBrokers, err := brokerRepo.List(service.Ctx)
	if err != nil {
		logrus.Fatalf("failed to load brokers: %v", err)
	}

	// Build active broker list
	activeBrokers := buildBrokers(symbols, dbBrokers)
	if len(activeBrokers) == 0 {
		logrus.Warn("no brokers enabled — athena will only serve health checks")
	}

	ing := ingester.New(redisClient, candlestickRepo, cfg.Ingester)
	alert := alerting.New(artemisClient)

	// Start ingester — reads from Redis Stream and batch-upserts into TimescaleDB.
	go ing.Run(service.Ctx)

	// Start each broker's WebSocket loop; each broker publishes candles to Redis Stream.
	for _, b := range activeBrokers {
		go func() {
			out := make(chan artemisModels.CandleStick)
			go func() {
				for cs := range out {
					if err := ing.Publish(service.Ctx, cs); err != nil && service.Ctx.Err() == nil {
						logrus.WithError(err).Warn("failed to publish candle to stream")
					}
					go alert.OnCandle(service.Ctx, cs)
				}
			}()
			if err := b.Subscribe(service.Ctx, out); err != nil && service.Ctx.Err() == nil {
				logrus.WithError(err).Errorf("broker %s exited unexpectedly", b.Name())
			}
		}()
	}
}

func (s *Service) Close() {
	if s.conn != nil {
		s.conn.Close()
	}
}

// buildBrokers constructs broker adapters for each broker that is enabled in the DB.
func buildBrokers(symbols []artemisModels.Symbol, dbBrokers []artemisModels.Broker) []brokers.Broker {
	var active []brokers.Broker
	for _, b := range dbBrokers {
		if b.Name == "Nobitex" {
			active = append(active, nobitex.NewNobitexBroker(b.Id, symbols))
		}
	}
	return active
}

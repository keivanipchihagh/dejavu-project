package internal

import (
	"context"
	"fmt"

	"github.com/dejavu-project/pkg/logger"
	"github.com/dejavu-project/pkg/postgres"
	pkgredis "github.com/dejavu-project/pkg/redis"
	"github.com/dejavu-project/pkg/service"
	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	artemisModels "github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/repositories"
	"github.com/dejavu-project/services/athena/internal/alerting"
	"github.com/dejavu-project/services/athena/internal/brokers"
	"github.com/dejavu-project/services/athena/internal/brokers/nobitex"
	"github.com/dejavu-project/services/athena/internal/config"
	"github.com/dejavu-project/services/athena/internal/ingester"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Service struct {
	service        *service.Service
	conn           *grpc.ClientConn
	postgresClient *postgres.PostgresClient
	redisClient    *pkgredis.RedisClient
}

func (s *Service) Start(service *service.Service) {
	s.service = service

	cfg, err := config.NewConfig()
	if err != nil {
		logrus.Fatalf("failed to load config: %v", err)
	}

	logger.SetLogFormat(cfg.Logger.Format)
	logger.SetLogLevel(cfg.Logger.Level)

	s.postgresClient, err = postgres.NewPostgresClient(service.Ctx, cfg.Postgres)
	if err != nil {
		logrus.Fatalf("failed to create postgres client: %v", err)
	}

	s.redisClient, err = pkgredis.NewRedisClient(cfg.Redis)
	if err != nil {
		logrus.Fatalf("failed to create redis client: %v", err)
	}

	// Init repositories
	candlestickRepo := repositories.NewCandleStickRepository(service.Name, s.postgresClient)
	marketRepo := repositories.NewMarketRepository(service.Name, s.postgresClient)
	brokerRepo := repositories.NewBrokerRepository(service.Name, s.postgresClient)
	timeframeRepo := repositories.NewTimeframeRepository(service.Name, s.postgresClient)

	// Connect to Artemis gRPC
	artemisAddr := fmt.Sprintf("%s:%d", cfg.Artemis.GrpcHost, cfg.GrpcServer.Port)
	s.conn, err = grpc.NewClient(artemisAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logrus.Fatalf("failed to connect to artemis gRPC: %v", err)
	}
	artemisClient := pb.NewArtemisServiceClient(s.conn)

	// Load enabled brokers
	dbBrokers, err := brokerRepo.List(service.Ctx)
	if err != nil {
		logrus.Fatalf("failed to load brokers: %v", err)
	}

	// Load enabled timeframes and build an acronym → id lookup. Athena
	// only ingests 1-minute candles today, but we keep the full table
	// here so the broker can resolve the right timeframe id for any
	// stream resolution it might add later.
	timeframes, err := timeframeRepo.List(service.Ctx)
	if err != nil {
		logrus.Fatalf("failed to load timeframes: %v", err)
	}
	tfByAcronym := make(map[string]int32, len(timeframes))
	for _, tf := range timeframes {
		tfByAcronym[tf.Acronym] = tf.Id
	}

	// Build active broker list — each broker only sees the markets that
	// are scoped to it via Market.BrokerId.
	activeBrokers := buildBrokers(service.Ctx, marketRepo, dbBrokers, tfByAcronym)
	if len(activeBrokers) == 0 {
		logrus.Warn("no brokers enabled — athena will only serve health checks")
	}

	ing := ingester.New(s.redisClient, candlestickRepo, cfg.Ingester)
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
	s.conn.Close()
	s.redisClient.Close()
	s.postgresClient.Close()
}

// buildBrokers constructs broker adapters for each broker that is enabled
// in the DB. Each adapter is given just the markets that belong to its
// broker (Market.BrokerId), plus the resolved 1m timeframe id so it can
// tag the candles it publishes.
func buildBrokers(
	ctx context.Context,
	marketRepo repositories.MarketRepository,
	dbBrokers []artemisModels.Broker,
	tfByAcronym map[string]int32,
) []brokers.Broker {
	var active []brokers.Broker
	for _, b := range dbBrokers {
		brokerMarkets, err := marketRepo.ListByBroker(ctx, b.Id)
		if err != nil {
			logrus.WithError(err).Warnf("failed to load markets for broker %s", b.Name)
			continue
		}
		if len(brokerMarkets) == 0 {
			logrus.Warnf("broker %s has no enabled markets — skipping", b.Name)
			continue
		}
		switch b.Name {
		case "Nobitex":
			tfId, ok := tfByAcronym["1m"]
			if !ok {
				logrus.Warn("Nobitex needs a 1m timeframe — none found, skipping")
				continue
			}
			active = append(active, nobitex.NewNobitexBroker(b.Id, brokerMarkets, tfId))
		}
	}
	return active
}

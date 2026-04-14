package internal

import (
	"context"
	"fmt"
	"time"

	pkgGrpc "github.com/dejavu-project/pkg/grpc"
	pkgHttp "github.com/dejavu-project/pkg/http"
	"github.com/dejavu-project/pkg/jwt"
	"github.com/dejavu-project/pkg/logger"
	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/pkg/service"
	artemisModels "github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/repositories"
	"github.com/dejavu-project/services/athena/api"
	pb "github.com/dejavu-project/services/athena/api/proto/src/go"
	"github.com/dejavu-project/services/athena/internal/brokers"
	"github.com/dejavu-project/services/athena/internal/brokers/kucoin"
	"github.com/dejavu-project/services/athena/internal/brokers/nobitex"
	"github.com/dejavu-project/services/athena/internal/config"
	"github.com/dejavu-project/services/athena/internal/handler"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Service implements the athena lifecycle.
type Service struct {
	grpcServer *pkgGrpc.GrpcServer
	httpServer *pkgHttp.HttpServer
	svc        *service.Service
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

	jwtService, err := jwt.NewJwt(cfg.Jwt)
	if err != nil {
		logrus.Fatalf("failed to initialize JWT service: %v", err)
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
	Brokers, err := brokerRepo.List(svc.Ctx)
	if err != nil {
		logrus.Fatalf("failed to load brokers: %v", err)
	}

	// Build active broker list
	activeBrokers := buildBrokers(cfg, symbols, Brokers)
	if len(activeBrokers) == 0 {
		logrus.Warn("no brokers enabled — athena will only serve health checks")
	}

	// Shared ingestion channel (buffered to absorb short database write spikes).
	candleCh := make(chan artemisModels.CandleStick, cfg.Pipeline.BufferSize)

	// Start aggregator — single goroutine owns the batch.
	go runAggregator(svc.Ctx, candleCh, candlestickRepo, cfg.Pipeline)

	// Start each broker's WebSocket loop.
	for _, b := range activeBrokers {
		go func() {
			if err := b.Subscribe(svc.Ctx, candleCh); err != nil && svc.Ctx.Err() == nil {
				logrus.WithError(err).Errorf("broker %s exited unexpectedly", b.Name())
			}
		}()
	}

	// gRPC + HTTP gateway (health check only in v1).
	h := handler.NewHandler()
	server := api.NewServer(h, jwtService)

	s.grpcServer = pkgGrpc.NewGrpcServer(svc.Name, jwtService, api.SkipJwtForMethod)
	pb.RegisterAthenaServiceServer(s.grpcServer.Server, server)

	grpcAddr := fmt.Sprintf("%s:%d", cfg.GrpcServer.Host, cfg.GrpcServer.Port)
	httpAddr := fmt.Sprintf("%s:%d", cfg.HttpServer.Host, cfg.HttpServer.Port)

	s.grpcServer.Start(grpcAddr)
	s.startHTTPGateway(grpcAddr, httpAddr, jwtService)
}

func (s *Service) Close() {
	s.httpServer.Close()
	s.grpcServer.Close()
}

func (s *Service) startHTTPGateway(grpcAddr, httpAddr string, jwtService jwt.JwtService) {
	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	time.Sleep(3 * time.Second)

	ctx := context.Background()
	if err := pb.RegisterAthenaServiceHandlerFromEndpoint(ctx, mux, grpcAddr, opts); err != nil {
		logrus.Fatalf("failed to register gateway: %v", err)
	}

	s.httpServer = pkgHttp.NewHttpServer(s.svc.Name, mux, jwtService, api.SkipJwtForPath)
	s.httpServer.Start(httpAddr)
}

// buildBrokers constructs broker adapters for each broker that is enabled in the DB.
func buildBrokers(cfg config.Config, symbols []artemisModels.Symbol, dbBrokers []artemisModels.Broker) []brokers.Broker {
	var active []brokers.Broker

	for _, b := range dbBrokers {
		if b.Name == "kucoin" {
			if syms := kucoin.MapSymbols(symbols); len(syms) > 0 {
				active = append(active, kucoin.NewKuCoinBroker(cfg.KuCoin.RestUrl, syms))
			}
		}
		if b.Name == "nobitex" {
			if syms := nobitex.MapSymbols(symbols); len(syms) > 0 {
				active = append(active, nobitex.NewNobitexBroker(
					cfg.Nobitex.WsUrl, cfg.Nobitex.RestUrl, cfg.Nobitex.ApiToken, syms,
				))
			}
		}
	}

	return active
}

// runAggregator batches candles from all brokers and upserts them into TimescaleDB.
// It runs as a single goroutine to avoid mutex overhead on the batch slice.
// On DB error it logs and drops the batch — gap-fill (v2) will recover missing data.
func runAggregator(
	ctx context.Context,
	candleCh <-chan artemisModels.CandleStick,
	repo repositories.CandleStickRepository,
	cfg config.PipelineConfig,
) {
	buf := make([]artemisModels.CandleStick, 0, cfg.FlushBatchSize)
	ticker := time.NewTicker(cfg.FlushInterval)
	defer ticker.Stop()

	flush := func() {
		if len(buf) == 0 {
			return
		}
		if err := repo.UpsertBatch(ctx, buf); err != nil {
			logrus.WithError(err).Errorf("failed to upsert %d candles, dropping batch", len(buf))
		} else {
			logrus.WithField("count", len(buf)).Debug("upserted candlestick batch")
		}
		buf = buf[:0]
	}

	for {
		select {
		case <-ctx.Done():
			flush()
			return
		case candle := <-candleCh:
			buf = append(buf, candle)
			if len(buf) >= cfg.FlushBatchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}

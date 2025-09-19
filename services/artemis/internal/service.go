package internal

import (
	"github.com/dejavu-project/pkg/grpc"
	"github.com/dejavu-project/pkg/logger"
	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/pkg/service"
	"github.com/dejavu-project/services/artemis/api"
	"github.com/dejavu-project/services/artemis/internal/config"
	"github.com/dejavu-project/services/artemis/internal/modules"
	"github.com/dejavu-project/services/artemis/pkg/pb/v1"
	"github.com/dejavu-project/services/artemis/pkg/repositories"
	hermesRepositories "github.com/dejavu-project/services/hermes/pkg/repositories"
	"github.com/sirupsen/logrus"
)

type Service struct {
	grpcServer *grpc.GrpcServer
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
	_ = repositories.NewBacktestRepository(service.Name, postgresClient)
	candlestickRepo := hermesRepositories.NewCandleStickRepo(service.Name, postgresClient)

	// Initialize modules
	candlestickModule := modules.NewCandlesticksModule(candlestickRepo)

	// Initialie Handlers
	handler := api.NewHandler(*candlestickModule)

	// Start gRPC server
	s.grpcServer = grpc.NewGrpcServer(service.Name)
	pb.RegisterArtemisServiceServer(s.grpcServer.Server, handler)
	s.grpcServer.Start(cfg.GrpcServer.Host, cfg.GrpcServer.Port)

	// optimizer, err := optimizaers.NewGridSearch(&models.BacktestConfig{
	// 	InitialCapital: decimal.NewFromInt(10000),
	// 	CommissionPtc:  decimal.NewFromFloat(0.001),
	// })
	// if err != nil {
	// 	panic(err)
	// }

	// params := map[string][]any{
	// 	"OverboughtThreshold": {70, 80, 90},
	// 	"OversoldThreshold":   {30, 40, 50},
	// 	"Period":              {3, 4, 5},
	// }
	// err = optimizer.Optimize("rsi", params, candlesticks)
	// if err != nil {
	// 	panic(err)
	// }
}

func (s *Service) Close() {
	s.grpcServer.Close() // Stop the gRPC server
}

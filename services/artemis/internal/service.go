package internal

import (
	"context"
	"log"
	"time"

	"github.com/dejavu-project/pkg/grpc"
	"github.com/dejavu-project/pkg/logger"
	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/pkg/service"
	"github.com/dejavu-project/services/artemis/internal/backtest"
	"github.com/dejavu-project/services/artemis/internal/config"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/repositories"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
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
	backtestRepo := repositories.NewBacktestRepository(service.Name, postgresClient)

	// Start gRPC server
	s.grpcServer = grpc.NewGrpcServer(service.Name)
	s.grpcServer.Start(cfg.GrpcServer.Host, cfg.GrpcServer.Port)

	b, _ := backtest.NewBacktest(&models.BacktestConfig{
		InitialCapital: decimal.NewFromInt(10000),
		CommissionPtc:  decimal.NewFromFloat(0.001),
		SlippagePtc:    decimal.NewFromFloat(0.0005),
	})
	b.RunBacktest([]*models.Signal{
		{Id: uuid.MustParse("6f1d7f84-2f6f-4f6c-9c3c-9b8b3d5f9e3a"), Side: models.SignalSideBuy, Timestamp: mustTime("2025-09-04T08:10:00Z"), Price: decimal.NewFromInt(42000), StopLoss: &decimal.Zero, TakeProfit: &decimal.Zero},
		{Id: uuid.MustParse("e2d4c0c3-1b7f-49e1-b2c4-8f2e9d7c8a10"), Side: models.SignalSideSell, Timestamp: mustTime("2025-09-04T08:15:00Z"), Price: decimal.NewFromInt(43000), StopLoss: &decimal.Zero, TakeProfit: &decimal.Zero},
		// {Id: uuid.MustParse("b9f85a20-31b5-47f7-8c91-5f4db1f3eae6"), Side: models.SignalSideBuy, Timestamp: mustTime("2025-09-04T08:20:00Z"), Price: decimal.NewFromInt(43000), StopLoss: &decimal.Zero, TakeProfit: &decimal.Zero},
		// {Id: uuid.MustParse("a3c23f84-5f7b-45d3-b95c-4de42d3bcb22"), Side: models.SignalSideSell, Timestamp: mustTime("2025-09-04T08:25:00Z"), Price: decimal.NewFromInt(42210), StopLoss: &decimal.Zero, TakeProfit: &decimal.Zero},
		// {Id: uuid.MustParse("d4e67a93-9afc-4e55-94f0-7c5ad3bcb3f0"), Side: models.SignalSideBuy, Timestamp: mustTime("2025-09-04T08:30:00Z"), Price: decimal.NewFromInt(41880), StopLoss: &decimal.Zero, TakeProfit: &decimal.Zero},
		// {Id: uuid.MustParse("7e9d4b64-6b2c-47d7-87d1-4f3a3bcbcc7d"), Side: models.SignalSideSell, Timestamp: mustTime("2025-09-04T08:35:00Z"), Price: decimal.NewFromInt(42350), StopLoss: &decimal.Zero, TakeProfit: &decimal.Zero},
		// {Id: uuid.MustParse("f1b84d67-8c3e-41f2-bc5c-3b2e9a6d4f8a"), Side: models.SignalSideBuy, Timestamp: mustTime("2025-09-04T08:40:00Z"), Price: decimal.NewFromInt(41901), StopLoss: &decimal.Zero, TakeProfit: &decimal.Zero},
		// {Id: uuid.MustParse("2d6b5f93-4b2d-47a9-b1c5-7c8f3a2e9d4a"), Side: models.SignalSideSell, Timestamp: mustTime("2025-09-04T08:45:00Z"), Price: decimal.NewFromInt(42400), StopLoss: &decimal.Zero, TakeProfit: &decimal.Zero},
		// {Id: uuid.MustParse("c4a8f3d2-5e7c-4b9a-9d2c-1b2f3c8d7e4a"), Side: models.SignalSideBuy, Timestamp: mustTime("2025-09-04T08:50:00Z"), Price: decimal.NewFromInt(41851), StopLoss: &decimal.Zero, TakeProfit: &decimal.Zero},
		// {Id: uuid.MustParse("e8d3f7a2-9c1b-4b3a-8d2c-7f5a9e3d4b2c"), Side: models.SignalSideSell, Timestamp: mustTime("2025-09-04T08:55:00Z"), Price: decimal.NewFromInt(42500), StopLoss: &decimal.Zero, TakeProfit: &decimal.Zero},
	})

	err = backtestRepo.Create(context.Background(), *b.Backtest)
	if err != nil {
		log.Fatalf("Failed to create backtest: %v", err)
	}
}

func mustTime(str string) time.Time {
	t, err := time.Parse(time.RFC3339, str)
	if err != nil {
		panic(err)
	}
	return t
}

func (s *Service) Close() {
	s.grpcServer.Close() // Stop the gRPC server
}

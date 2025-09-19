package internal

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/dejavu-project/pkg/grpc"
	"github.com/dejavu-project/pkg/logger"
	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/pkg/service"
	"github.com/dejavu-project/services/artemis/internal/config"
	"github.com/dejavu-project/services/artemis/internal/optimizaers"
	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/repositories"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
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

	candlesticks := []*hermesModels.CandleStick{
		{Timestamp: mustTime("2025-09-04T08:00:00Z"), Open: decimal.NewFromInt(40000), High: decimal.NewFromInt(42000), Low: decimal.NewFromInt(40000), Close: decimal.NewFromInt(41000)},
		{Timestamp: mustTime("2025-09-04T08:05:00Z"), Open: decimal.NewFromInt(41000), High: decimal.NewFromInt(43000), Low: decimal.NewFromInt(41000), Close: decimal.NewFromInt(42000)},
		{Timestamp: mustTime("2025-09-04T08:10:00Z"), Open: decimal.NewFromInt(42000), High: decimal.NewFromInt(43000), Low: decimal.NewFromInt(42000), Close: decimal.NewFromInt(43000)},
		{Timestamp: mustTime("2025-09-04T08:15:00Z"), Open: decimal.NewFromInt(43000), High: decimal.NewFromInt(44000), Low: decimal.NewFromInt(43000), Close: decimal.NewFromInt(44000)},
		{Timestamp: mustTime("2025-09-04T08:20:00Z"), Open: decimal.NewFromInt(44000), High: decimal.NewFromInt(45000), Low: decimal.NewFromInt(44000), Close: decimal.NewFromInt(45000)},
		{Timestamp: mustTime("2025-09-04T08:25:00Z"), Open: decimal.NewFromInt(45000), High: decimal.NewFromInt(46000), Low: decimal.NewFromInt(45000), Close: decimal.NewFromInt(46000)},
		{Timestamp: mustTime("2025-09-04T08:30:00Z"), Open: decimal.NewFromInt(46000), High: decimal.NewFromInt(47000), Low: decimal.NewFromInt(46000), Close: decimal.NewFromInt(47000)},
		{Timestamp: mustTime("2025-09-04T08:35:00Z"), Open: decimal.NewFromInt(47000), High: decimal.NewFromInt(48000), Low: decimal.NewFromInt(47000), Close: decimal.NewFromInt(48000)},
		{Timestamp: mustTime("2025-09-04T08:40:00Z"), Open: decimal.NewFromInt(48000), High: decimal.NewFromInt(49000), Low: decimal.NewFromInt(48000), Close: decimal.NewFromInt(49000)},
		{Timestamp: mustTime("2025-09-04T08:45:00Z"), Open: decimal.NewFromInt(49000), High: decimal.NewFromInt(50000), Low: decimal.NewFromInt(49000), Close: decimal.NewFromInt(50000)},
		{Timestamp: mustTime("2025-09-04T08:50:00Z"), Open: decimal.NewFromInt(50000), High: decimal.NewFromInt(51000), Low: decimal.NewFromInt(50000), Close: decimal.NewFromInt(51000)},
		{Timestamp: mustTime("2025-09-04T08:55:00Z"), Open: decimal.NewFromInt(51000), High: decimal.NewFromInt(52000), Low: decimal.NewFromInt(51000), Close: decimal.NewFromInt(52000)},
	}

	// Print the fields of strategies.RsiParams in JSON format
	rsiParamsJSON, err := json.MarshalIndent(&strategies.RsiParams{}, "", "  ")
	if err != nil {
		logrus.Errorf("failed to encode strategies.RsiParams to JSON: %v", err)
	}
	logrus.Infof("strategies.RsiParams fields:\n%s", string(rsiParamsJSON))

	err = backtestRepo.Create(context.Background(), models.Backtest{})
	if err != nil {
		log.Fatalf("Failed to create backtest: %v", err)
	}

	fmt.Println("!!!")
	optimizer, err := optimizaers.NewGridSearch(&models.BacktestConfig{
		InitialCapital: decimal.NewFromInt(10000),
		CommissionPtc:  decimal.NewFromFloat(0.001),
	})
	if err != nil {
		panic(err)
	}

	params := map[string][]any{
		"OverboughtThreshold": {70, 80, 90},
		"OversoldThreshold":   {30, 40, 50},
		"Period":              {3, 4, 5},
	}
	err = optimizer.Optimize("rsi", params, candlesticks)
	if err != nil {
		panic(err)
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

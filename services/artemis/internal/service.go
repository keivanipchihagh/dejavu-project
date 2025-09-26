package internal

import (
	"context"
	"fmt"
	"net/http"
	"time"

	pkgGrpc "github.com/dejavu-project/pkg/grpc"
	"github.com/dejavu-project/pkg/logger"
	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/pkg/service"
	apolloRepositories "github.com/dejavu-project/services/apollo/pkg/repositories"
	"github.com/dejavu-project/services/artemis/api"
	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/internal/config"
	handlers "github.com/dejavu-project/services/artemis/internal/handler"
	"github.com/dejavu-project/services/artemis/pkg/repositories"
	hermesRepositories "github.com/dejavu-project/services/hermes/pkg/repositories"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Service struct {
	grpcServer *pkgGrpc.GrpcServer
	httpServer *http.Server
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
	candlestickRepo := hermesRepositories.NewCandleStickRepository(service.Name, postgresClient)
	symbolRepo := apolloRepositories.NewSymbolRepository(service.Name, postgresClient)
	brokerRepo := apolloRepositories.NewBrokerRepository(service.Name, postgresClient)
	optimizationRepo := repositories.NewOptimizationRepository(service.Name, postgresClient)
	intervalRepo := apolloRepositories.NewIntervalRepository(service.Name, postgresClient)

	// Initialize modules
	handler := handlers.NewHandler(candlestickRepo, symbolRepo, brokerRepo, backtestRepo, optimizationRepo, intervalRepo)

	// Initialie Handlers
	server := api.NewServer(handler)

	// Start gRPC server
	s.grpcServer = pkgGrpc.NewGrpcServer(service.Name)
	pb.RegisterArtemisServiceServer(s.grpcServer.Server, server)

	grpcAddr := fmt.Sprintf("%s:%d", cfg.GrpcServer.Host, cfg.GrpcServer.Port)
	httpAddr := fmt.Sprintf("%s:%d", cfg.HttpServer.Host, cfg.HttpServer.Port)

	s.grpcServer.Start(grpcAddr)
	s.startHTTPGateway(grpcAddr, httpAddr)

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
	s.httpServer.Close() // Stop the HTTP server
	s.grpcServer.Close() // Stop the gRPC server
}

func (s *Service) startHTTPGateway(grpcAddr, httpAddr string) {
	// Create a new gRPC-gateway mux
	mux := runtime.NewServeMux()

	// Register the gateway - connect to the gRPC server
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	// Wait for gRPC server to be ready
	time.Sleep(3 * time.Second)

	ctx := context.Background()
	if err := pb.RegisterArtemisServiceHandlerFromEndpoint(ctx, mux, grpcAddr, opts); err != nil {
		logrus.Fatalf("failed to register gateway: %v", err)
	}

	// Add CORS middleware
	corsHandler := func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Set CORS headers
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
			w.Header().Set("Access-Control-Max-Age", "86400")

			// Handle preflight OPTIONS request
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			// Call the next handler
			h.ServeHTTP(w, r)
		})
	}

	// Start HTTP server with CORS middleware
	s.httpServer = &http.Server{
		Addr:    httpAddr,
		Handler: corsHandler(mux),
	}

	go func() {
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("failed to serve HTTP: %v", err)
		}
	}()
	logrus.Infof("HTTP gateway listening on %s", httpAddr)
}

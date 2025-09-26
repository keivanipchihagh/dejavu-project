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
	"github.com/dejavu-project/services/apollo/api"
	pb "github.com/dejavu-project/services/apollo/api/proto/src/go"
	"github.com/dejavu-project/services/apollo/internal/config"
	handlers "github.com/dejavu-project/services/apollo/internal/handler"
	"github.com/dejavu-project/services/apollo/pkg/repositories"
	artemisRepo "github.com/dejavu-project/services/artemis/pkg/repositories"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Service struct {
	grpcServer *pkgGrpc.GrpcServer
	httpServer *http.Server
	ctx        context.Context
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
	userRepo := repositories.NewUserRepository(service.Name, postgresClient)
	backtestRepo := artemisRepo.NewBacktestRepository(service.Name, postgresClient)
	symbolRepo := repositories.NewSymbolRepository(service.Name, postgresClient)
	brokerRepo := repositories.NewBrokerRepository(service.Name, postgresClient)
	intervalRepo := repositories.NewIntervalRepository(service.Name, postgresClient)

	s.ctx = service.Ctx

	// Initialize modules
	handler := handlers.NewHandler(userRepo, backtestRepo, symbolRepo, brokerRepo, intervalRepo)

	// Initialie Handlers
	server := api.NewServer(handler)

	// Start gRPC server
	s.grpcServer = pkgGrpc.NewGrpcServer(service.Name)
	pb.RegisterApolloServiceServer(s.grpcServer.Server, server)

	grpcAddr := fmt.Sprintf("%s:%d", cfg.GrpcServer.Host, cfg.GrpcServer.Port)
	httpAddr := fmt.Sprintf("%s:%d", cfg.HttpServer.Host, cfg.HttpServer.Port)

	s.grpcServer.Start(grpcAddr)
	s.startHTTPGateway(grpcAddr, httpAddr)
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
	if err := pb.RegisterApolloServiceHandlerFromEndpoint(ctx, mux, grpcAddr, opts); err != nil {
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

func (s *Service) Close() {
	s.httpServer.Close() // Stop the HTTP server
	s.grpcServer.Close() // Stop the gRPC server
}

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
	httpServer *pkgHttp.HttpServer
	ctx        context.Context
	service    *service.Service
}

func (s *Service) Start(service *service.Service) {
	s.service = service

	// Load configuration
	cfg, err := config.NewConfig()
	if err != nil {
		logrus.Fatalf("failed to load service config: %v", err)
	}

	// Configure logging
	logger.SetLogFormat(cfg.Logger.Format)
	logger.SetLogLevel(cfg.Logger.Level)

	// Initialize JWT service
	jwtService, err := jwt.NewJwt(cfg.Jwt)
	if err != nil {
		logrus.Fatalf("failed to initialize JWT service: %v", err)
	}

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
	handler := handlers.NewHandler(service.Name, userRepo, backtestRepo, symbolRepo, brokerRepo, intervalRepo, jwtService)

	// Initialie Handlers
	server := api.NewServer(handler)

	// Start gRPC server
	s.grpcServer = pkgGrpc.NewGrpcServer(service.Name, jwtService, api.PublicPaths)
	pb.RegisterApolloServiceServer(s.grpcServer.Server, server)

	grpcAddr := fmt.Sprintf("%s:%d", cfg.GrpcServer.Host, cfg.GrpcServer.Port)
	httpAddr := fmt.Sprintf("%s:%d", cfg.HttpServer.Host, cfg.HttpServer.Port)

	s.grpcServer.Start(grpcAddr)
	s.startHTTPGateway(grpcAddr, httpAddr, jwtService)
}

func (s *Service) startHTTPGateway(grpcAddr, httpAddr string, jwtService jwt.JwtService) {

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

	// Create middleware chain with CORS and JWT middlewares
	// CORS middleware should be first (outermost) to handle preflight requests
	middlewareChain := pkgHttp.MiddlewareChain(
		pkgHttp.CorsMiddleware(),
		pkgHttp.JwtMiddleware(jwtService, api.PublicPaths),
		pkgHttp.MetricsMiddleware(s.service.Name),
	)

	// Create HTTP server with Prometheus metrics
	s.httpServer = pkgHttp.NewHttpServer(middlewareChain(mux))

	// Start the HTTP server
	s.httpServer.Start(httpAddr)
}

func (s *Service) Close() {
	s.httpServer.Close() // Stop the HTTP server
	s.grpcServer.Close() // Stop the gRPC server
}

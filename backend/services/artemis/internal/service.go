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
	pkgRedis "github.com/dejavu-project/pkg/redis"
	"github.com/dejavu-project/pkg/service"
	"github.com/dejavu-project/services/artemis/api"
	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/internal/config"
	handlers "github.com/dejavu-project/services/artemis/internal/handler"
	"github.com/dejavu-project/services/artemis/internal/indicators"
	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/dejavu-project/services/artemis/pkg/repositories"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Service struct {
	grpcServer     *pkgGrpc.GrpcServer
	httpServer     *pkgHttp.HttpServer
	service        *service.Service
	redisClient    *pkgRedis.RedisClient
	postgresClient *postgres.PostgresClient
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

	// Initialize PostgreSQL client
	s.postgresClient, err = postgres.NewPostgresClient(service.Ctx, cfg.Postgres)
	if err != nil {
		logrus.Fatalf("failed to create postgres client: %v", err)
	}

	// Initialize JWT service
	jwtService, err := jwt.NewJwt(cfg.Jwt)
	if err != nil {
		logrus.Fatalf("failed to initialize JWT service: %v", err)
	}

	// Initialize Redis client
	s.redisClient, err = pkgRedis.NewRedisClient(cfg.Redis)
	if err != nil {
		logrus.Fatalf("failed to create redis client: %v", err)
	}

	// Initialize repositories
	backtestRepo := repositories.NewBacktestRepository(service.Name, s.postgresClient)
	candlestickRepo := repositories.NewCandleStickRepository(service.Name, s.postgresClient)
	marketRepo := repositories.NewMarketRepository(service.Name, s.postgresClient)
	brokerRepo := repositories.NewBrokerRepository(service.Name, s.postgresClient)
	timeframeRepo := repositories.NewTimeframeRepository(service.Name, s.postgresClient)
	optimizationRepo := repositories.NewOptimizationRepository(service.Name, s.postgresClient)
	walkForwardRepo := repositories.NewWalkForwardRepository(service.Name, s.postgresClient)
	wishlistRepo := repositories.NewWishlistRepository(service.Name, s.postgresClient)
	newsletterRepo := repositories.NewNewsletterRepository(service.Name, s.postgresClient)
	userRepo := repositories.NewUserRepository(service.Name, s.postgresClient)
	alertRepo := repositories.NewAlertRepository(service.Name, s.postgresClient)
	// Initialize modules
	handler := handlers.NewHandler(candlestickRepo, marketRepo, brokerRepo, timeframeRepo, backtestRepo, optimizationRepo, walkForwardRepo, wishlistRepo, newsletterRepo, userRepo, alertRepo)

	// Redis-backed JWT revocation. Logout writes denylist entries
	// keyed by session id; the JWT middleware consults this on every
	// authenticated request.
	revoker := jwt.NewRedisRevoker(s.redisClient.Client, "")

	// Initialie Handlers
	server := api.NewServer(handler, jwtService, revoker, s.redisClient, cfg.App.Version)

	// Initialize registries
	indicators.InitRegistry()
	strategies.InitRegistry()

	// Start gRPC server
	s.grpcServer = pkgGrpc.NewGrpcServer(service.Name, jwtService, cfg.GrpcServer.RequestTimeout)
	pb.RegisterArtemisServiceServer(s.grpcServer.Server, server)

	grpcAddr := fmt.Sprintf("0.0.0.0:%d", cfg.GrpcServer.Port)
	httpAddr := fmt.Sprintf("0.0.0.0:%d", cfg.HttpServer.Port)

	s.grpcServer.Start(grpcAddr)
	s.startHTTPGateway(grpcAddr, httpAddr, jwtService, revoker, cfg.HttpServer.RequestTimeout, cfg.HttpServer.MaxBodyBytes, cfg.HttpServer.AllowedOrigins)
}

func (s *Service) Close() {
	s.httpServer.Close()
	s.grpcServer.Close()
	s.redisClient.Close()
	s.postgresClient.Close()
}

func (s *Service) startHTTPGateway(grpcAddr, httpAddr string, jwtService jwt.JwtService, revoker jwt.Revoker, requestTimeout time.Duration, maxBodyBytes int64, allowedOrigins []string) {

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

	// Create HTTP server (middlewares are applied internally)
	s.httpServer = pkgHttp.NewHttpServer(s.service.Name, mux, jwtService, api.SkipJwtForPath, requestTimeout, maxBodyBytes, revoker, allowedOrigins)

	// Start the HTTP server
	s.httpServer.Start(httpAddr)
}

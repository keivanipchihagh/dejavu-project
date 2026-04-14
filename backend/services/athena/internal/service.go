package internal

import (
	"context"
	"fmt"
	"time"

	pkgGrpc "github.com/dejavu-project/pkg/grpc"
	pkgHttp "github.com/dejavu-project/pkg/http"
	"github.com/dejavu-project/pkg/jwt"
	"github.com/dejavu-project/pkg/logger"
	"github.com/dejavu-project/pkg/service"
	"github.com/dejavu-project/services/athena/api"
	pb "github.com/dejavu-project/services/athena/api/proto/src/go"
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

	jwtService, err := jwt.NewJwt(cfg.Jwt)
	if err != nil {
		logrus.Fatalf("failed to initialize JWT service: %v", err)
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

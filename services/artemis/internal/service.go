package internal

import (
	"github.com/dejavu-project/pkg/grpc"
	"github.com/dejavu-project/pkg/logger"
	"github.com/dejavu-project/pkg/service"
	"github.com/dejavu-project/services/artemis/internal/config"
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

	// Start gRPC server
	s.grpcServer = grpc.NewGrpcServer(service.Name)
	s.grpcServer.Start(cfg.GrpcServer.Host, cfg.GrpcServer.Port)
}

func (s *Service) Close() {
	s.grpcServer.Close() // Stop the gRPC server
}

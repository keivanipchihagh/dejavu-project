package internal

import (
	"github.com/dejavu-project/pkg/configs"
	"github.com/dejavu-project/pkg/grpc"
	"github.com/dejavu-project/pkg/service"
	"github.com/dejavu-project/services/artemis/internal/config"
)

type Service struct {
	grpcServer *grpc.GrpcServer
}

func (s *Service) Start(service *service.Service) {
	// Load all configurations
	cfg, _ := configs.NewConfigs[config.Config]()

	// Start gRPC server
	s.grpcServer = grpc.NewGrpcServer(service.Name)
	s.grpcServer.Start(cfg.GrpcServer.Address)
}

func (s *Service) Close() {
	s.grpcServer.Close() // Stop the gRPC server
}

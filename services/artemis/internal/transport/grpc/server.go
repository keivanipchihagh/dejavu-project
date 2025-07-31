package grpc

import (
	"context"

	"github.com/dejavu-project/services/artemis/pkg/pb/v1"
)

type Server struct {
	pb.UnimplementedIndicatorServiceServer
	pb.UnimplementedStrategyServiceServer
}

func NewServer() *Server {
	return &Server{}
}

func (s *Server) GetIndicators(ctx context.Context, req *pb.GetIndicatorsRequest) (*pb.GetIndicatorsResponse, error) {
	return nil, nil
}

func (s *Server) GetStrategies(ctx context.Context, req *pb.GetStrategiesRequest) (*pb.GetStrategiesResponse, error) {
	return nil, nil
}

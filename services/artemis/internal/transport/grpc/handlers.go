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

func (s *Server) ListIndicators(ctx context.Context, req *pb.ListIndicatorsRequest) (*pb.ListIndicatorsResponse, error) {
	return &pb.ListIndicatorsResponse{}, nil
}

func (s *Server) CalculateIndicator(ctx context.Context, req *pb.CalculateIndicatorRequest) (*pb.CalculateIndicatorResponse, error) {
	return &pb.CalculateIndicatorResponse{}, nil
}

func (s *Server) GetIndicatorInfo(ctx context.Context, req *pb.GetIndicatorInfoRequest) (*pb.GetIndicatorInfoResponse, error) {
	return &pb.GetIndicatorInfoResponse{}, nil
}

func (s *Server) RunBacktest(ctx context.Context, req *pb.RunBacktestRequest) (*pb.RunBacktestResponse, error) {
	return &pb.RunBacktestResponse{}, nil
}

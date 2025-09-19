package grpc

import (
	"context"

	"github.com/dejavu-project/services/artemis/pkg/pb/v1"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Handler struct {
	pb.UnimplementedArtemisServiceServer
}

func NewHandler() *Handler {
	return &Handler{}
}

func (s *Handler) ListIndicators(ctx context.Context, req *emptypb.Empty) (*pb.ListIndicatorsResponse, error) {
	return &pb.ListIndicatorsResponse{}, nil
}

func (s *Handler) ListStrategies(ctx context.Context, req *emptypb.Empty) (*pb.ListStrategiesResponse, error) {
	return &pb.ListStrategiesResponse{}, nil
}

func (s *Handler) RunBacktest(ctx context.Context, req *pb.RunBacktestRequest) (*pb.RunBacktestResponse, error) {
	return &pb.RunBacktestResponse{}, nil
}

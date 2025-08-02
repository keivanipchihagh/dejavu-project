package grpc

import (
	"context"

	"github.com/dejavu-project/services/athena/pkg/pb/v1"
)

type Server struct {
	pb.UnimplementedBacktestServiceServer
}

func NewServer() *Server {
	return &Server{}
}

func (s *Server) RunBacktest(ctx context.Context, req *pb.RunBacktestRequest) (*pb.RunBacktestResponse, error) {
	return &pb.RunBacktestResponse{}, nil
}

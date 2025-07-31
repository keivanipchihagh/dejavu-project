package api

import "github.com/dejavu-project/services/artemis/pkg/pb/v1"

type Server struct {
	pb.UnimplementedIndicatorServiceServer
	pb.UnimplementedStrategyServiceServer
}

func NewServer() *Server {
	return &Server{}
}

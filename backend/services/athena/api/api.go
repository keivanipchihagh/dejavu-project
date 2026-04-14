package api

import (
	"context"

	"github.com/dejavu-project/pkg/jwt"
	pb "github.com/dejavu-project/services/athena/api/proto/src/go"
	"github.com/dejavu-project/services/athena/internal/handler"
	"github.com/sirupsen/logrus"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Server struct {
	pb.UnimplementedAthenaServiceServer
	handler    *handler.Handler
	jwtService jwt.JwtService
	logger     *logrus.Entry
}

// SkipJwtForPath returns true for HTTP paths that should not require JWT.
func SkipJwtForPath(path string) bool {
	return path == "/api/v1/health"
}

// SkipJwtForMethod returns true for gRPC full methods that should not require JWT.
func SkipJwtForMethod(fullMethod string) bool {
	return fullMethod == pb.AthenaService_Health_FullMethodName
}

func NewServer(h *handler.Handler, jwtService jwt.JwtService) *Server {
	return &Server{
		handler:    h,
		jwtService: jwtService,
		logger:     logrus.WithField("module", "server"),
	}
}

// Health returns an empty response to indicate the service is healthy.
func (s *Server) Health(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

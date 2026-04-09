package api

import (
	"context"

	"github.com/dejavu-project/pkg/jwt"
	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	handlers "github.com/dejavu-project/services/artemis/internal/handler"
	"github.com/sirupsen/logrus"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Server struct {
	pb.UnimplementedArtemisServiceServer
	handler    *handlers.Handler
	jwtService jwt.JwtService
	logger     *logrus.Entry
}

// SkipJwtForPath returns true for HTTP paths that should not require JWT (public endpoints).
// Define public routes here so auth policy lives next to the API.
func SkipJwtForPath(path string) bool {
	switch path {
	case "/api/v1/health":
		return true
	case "/api/v1/wishlists":
		return true
	case "/api/v1/newsletters":
		return true
	case "/api/v1/auth/register":
		return true
	case "/api/v1/auth/login":
		return true
	default:
		return false
	}
}

// SkipJwtForMethod returns true for gRPC full methods that should not require JWT (public methods).
// Define public methods here so auth policy lives next to the API.
func SkipJwtForMethod(fullMethod string) bool {
	switch fullMethod {
	case pb.ArtemisService_Health_FullMethodName:
		return true
	case pb.ArtemisService_CreateWishlist_FullMethodName:
		return true
	case pb.ArtemisService_CreateNewsletter_FullMethodName:
		return true
	case pb.ArtemisService_Register_FullMethodName:
		return true
	case pb.ArtemisService_Login_FullMethodName:
		return true
	default:
		return false
	}
}

// NewServer creates a new handler
func NewServer(handler *handlers.Handler, jwtService jwt.JwtService) *Server {
	return &Server{
		handler:    handler,
		jwtService: jwtService,
		logger:     logrus.WithField("module", "server"),
	}
}

// Health returns an empty response to indicate the service is healthy.
func (s *Server) Health(ctx context.Context, req *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

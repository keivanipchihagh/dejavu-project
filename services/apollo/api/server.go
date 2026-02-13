package api

import (
	"context"

	pb "github.com/dejavu-project/services/apollo/api/proto/src/go"
	"github.com/dejavu-project/services/apollo/internal/handler"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	pb.UnimplementedApolloServiceServer
	handler *handler.Handler
	logger  *logrus.Entry
}

var PublicPaths = []string{
	// SignIn
	"/api/v1/signin",
	"/apollo.ApolloService/SignIn",
	// SignUp
	"/api/v1/signup",
	"/apollo.ApolloService/SignUp",
}

// NewServer creates a new handler
func NewServer(
	handler *handler.Handler,
) *Server {
	return &Server{
		handler: handler,
		logger:  logrus.WithField("module", "server"),
	}
}

// SignUp
func (s *Server) SignUp(ctx context.Context, req *pb.SignUpRequest) (*pb.SignUpResponse, error) {
	accessToken, err := s.handler.SignUp(ctx, req.Password, req.Email, req.FirstName, req.LastName)
	if err != nil {
		return nil, err
	}

	return &pb.SignUpResponse{
		AccessToken: accessToken,
	}, nil
}

// SignIn
func (s *Server) SignIn(ctx context.Context, req *pb.SignInRequest) (*pb.SignInResponse, error) {
	if req.Email == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "email and password are required")
	}

	accessToken, err := s.handler.SignIn(ctx, req.Email, req.Password)
	if err != nil {
		return nil, err
	}

	return &pb.SignInResponse{
		AccessToken: accessToken,
	}, nil
}

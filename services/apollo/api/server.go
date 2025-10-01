package api

import (
	"context"

	pb "github.com/dejavu-project/services/apollo/api/proto/src/go"
	"github.com/dejavu-project/services/apollo/internal/handler"
	"github.com/dejavu-project/services/apollo/pkg/models"
	"github.com/samber/lo"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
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

// ListBrokers returns a list of brokers
func (s *Server) ListBrokers(ctx context.Context, req *emptypb.Empty) (*pb.ListBrokersResponse, error) {
	brokers, err := s.handler.ListBrokers(ctx)
	if err != nil {
		return nil, err
	}

	brokerStructs := lo.Map(brokers, func(broker models.Broker, _ int) *pb.Broker {
		return brokerToProto(&broker)
	})

	return &pb.ListBrokersResponse{
		Brokers: brokerStructs,
	}, nil
}

// ListSymbols returns a list of symbols
func (s *Server) ListSymbols(ctx context.Context, req *emptypb.Empty) (*pb.ListSymbolsResponse, error) {
	symbols, err := s.handler.ListSymbols(ctx)
	if err != nil {
		return nil, err
	}

	symbolStructs := lo.Map(symbols, func(symbol models.Symbol, _ int) *pb.Symbol {
		return symbolToProto(&symbol)
	})

	return &pb.ListSymbolsResponse{
		Symbols: symbolStructs,
	}, nil
}

// ListIntervals returns a list of symbols
func (s *Server) ListIntervals(ctx context.Context, req *emptypb.Empty) (*pb.ListIntervalsResponse, error) {
	intervals, err := s.handler.ListIntervals(ctx)
	if err != nil {
		return nil, err
	}

	intervalStructs := lo.Map(intervals, func(interval models.Interval, _ int) *pb.Interval {
		return intervalToProto(&interval)
	})

	return &pb.ListIntervalsResponse{
		Intervals: intervalStructs,
	}, nil
}

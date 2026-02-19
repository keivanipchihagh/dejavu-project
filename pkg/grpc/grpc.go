package grpc

import (
	"net"

	"github.com/dejavu-project/pkg/jwt"
	"github.com/dejavu-project/pkg/prometheus"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
)

// GrpcServer wraps a grpc.Server
type GrpcServer struct {
	*grpc.Server
	serviceName string
}

// NewGrpcServer creates a new GrpcServer
func NewGrpcServer(serviceName string, jwtService jwt.JwtService, publicPaths []string) *GrpcServer {
	// Get Prometheus metrics instance
	metrics := prometheus.GetMetrics()

	server := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			// unaryJwtInterceptor(jwtService, publicPaths),
			unaryPrometheusInterceptor(serviceName, metrics),
		),
	)

	return &GrpcServer{
		Server:      server,
		serviceName: serviceName,
	}
}

// Start begins serving the gRPC service on the given address
func (s *GrpcServer) Start(addr string) {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		logrus.Fatalf("failed to listen: %v", err)
	}

	go func() {
		if err := s.Serve(lis); err != nil {
			logrus.Fatalf("failed to serve: %v", err)
		}
	}()
	logrus.Infof("gRPC server listening on %s", addr)
}

// Close gracefully stops the gRPC server
func (s *GrpcServer) Close() {
	s.GracefulStop()
}

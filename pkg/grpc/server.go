package grpc

import (
	"context"
	"net"
	"path"
	"time"

	"github.com/dejavu-project/pkg/prometheus"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// GrpcServer wraps a grpc.Server and associates it with a service name
// for metric labeling.
type GrpcServer struct {
	*grpc.Server
	serviceName string
}

// NewGrpcServer creates a new GrpcServer for the given serviceName.
// All unary RPCs on this server will be instrumented with Prometheus metrics and logging.
func NewGrpcServer(serviceName string) *GrpcServer {
	// Get Prometheus metrics instance
	metrics := prometheus.GetMetrics()

	// Create server with chained interceptors
	server := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			unaryLoggingInterceptor(serviceName),
			unaryPrometheusInterceptor(serviceName, metrics),
		),
	)

	return &GrpcServer{
		Server:      server,
		serviceName: serviceName,
	}
}

// Start begins serving the gRPC service on the given address.
// It listens for incoming connections, and logs a fatal error
// if the service fails to start or serve.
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

// Close gracefully stops the gRPC server, ensuring that all ongoing RPCs are completed
// before shutting down the server. It does not accept new connections during the shutdown process.
func (s *GrpcServer) Close() {
	s.GracefulStop()
}

// unaryLoggingInterceptor returns a grpc.UnaryServerInterceptor that
// logs every RPC method call with method name, duration, and status.
func unaryLoggingInterceptor(serviceName string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		methodName := getMethodName(info.FullMethod)

		resp, err := handler(ctx, req)
		duration := time.Since(start)

		// Log the completion with status and duration
		statusCode := getStatusCode(err)

		logger := logrus.WithFields(logrus.Fields{
			"service": serviceName,
			"method":  methodName,
			"latency": float64(duration.Nanoseconds()) / 1e6, // Convert to milliseconds
			"status":  statusCode,
		})

		if err != nil {
			logger.WithField("error", err.Error()).Error("RPC method completed with error")
		} else {
			logger.Info("RPC method completed successfully")
		}

		return resp, err
	}
}

// unaryPrometheusInterceptor returns a grpc.UnaryServerInterceptor that
// records metrics around every unary RPC: start time, duration, status code,
// and origin (from incoming metadata).
func unaryPrometheusInterceptor(serviceName string, metrics *prometheus.Metrics) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()

		resp, err := handler(ctx, req)
		duration := time.Since(start).Seconds()

		// Record metrics
		labels := map[string]string{
			"service": serviceName,
			"method":  getMethodName(info.FullMethod),
			"origin":  getOrigin(ctx),
			"success": getStatusCode(err),
		}
		metrics.MethodDuration.With(labels).Observe(duration)
		metrics.MethodCount.With(labels).Inc()

		return resp, err
	}
}

// getMethodName returns only the base method name from a full RPC path.
// e.g. "/package.Service/Method" → "Method".
func getMethodName(fullMethod string) string {
	return path.Base(fullMethod)
}

// getStatusCode maps a gRPC error to its canonical status code string.
// If err is nil, returns "OK". If err is not a gRPC status, returns "unknown".
func getStatusCode(err error) string {
	if err == nil {
		return "OK"
	}

	st, ok := status.FromError(err)
	if !ok {
		return "unknown"
	}

	return st.Code().String()
}

// getOrigin looks for an "origin" header in the incoming metadata.
// If none is set, returns "unknown".
func getOrigin(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "unknown"
	}

	origins := md.Get("origin")
	if len(origins) == 0 {
		return "unknown"
	}
	return origins[0]
}

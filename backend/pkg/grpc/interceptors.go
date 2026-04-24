package grpc

import (
	"context"
	"time"

	"github.com/dejavu-project/pkg/prometheus"
	"google.golang.org/grpc"
)

// unaryPrometheusInterceptor returns a grpc.UnaryServerInterceptor for Prometheus metrics
func unaryPrometheusInterceptor(serviceName string, metrics *prometheus.Metrics) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		duration := time.Since(start).Seconds()

		labels := map[string]string{
			"service":  serviceName,
			"protocol": "grpc",
			"method":   getMethodName(info.FullMethod),
			"origin":   getOrigin(ctx),
			"success":  getStatusCode(err),
		}
		metrics.MethodDuration.With(labels).Observe(duration)
		metrics.MethodCount.With(labels).Inc()

		return resp, err
	}
}

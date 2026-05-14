package grpc

import (
	"context"
	"strings"
	"time"

	"github.com/dejavu-project/pkg/jwt"
	"github.com/dejavu-project/pkg/prometheus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// unaryTimeoutInterceptor caps every unary RPC at the given server-side
// duration. Clients cannot extend or shorten it — we strip the inbound
// ctx's cancel/deadline with context.WithoutCancel before applying our
// own timeout. Inbound metadata and ctx values survive. Zero disables.
func unaryTimeoutInterceptor(d time.Duration) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if d <= 0 {
			return handler(ctx, req)
		}
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), d)
		defer cancel()
		return handler(ctx, req)
	}
}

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

// unaryJwtInterceptor parses the Authorization metadata header on every
// gRPC call and, if present, decodes the JWT and writes the claims to
// the request context. Missing / invalid tokens are NOT rejected here —
// the HTTP middleware already does that for HTTP-served routes, and
// purely-internal gRPC callers (athena → artemis) don't carry tokens.
//
// Why we need this in addition to the HTTP middleware: grpc-gateway
// forwards HTTP requests over a real gRPC dial, so context.Value()s
// set by the HTTP middleware do NOT survive into the gRPC handler.
// Metadata does. The gateway forwards HTTP `Authorization` as gRPC
// metadata under both the lowercased original key and the
// `grpcgateway-authorization` key; we accept either.
func unaryJwtInterceptor(jwtService jwt.JwtService) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return handler(ctx, req)
		}

		var authHeader string
		for _, key := range []string{"authorization", "grpcgateway-authorization"} {
			if vals := md.Get(key); len(vals) > 0 {
				authHeader = vals[0]
				break
			}
		}
		if authHeader == "" {
			return handler(ctx, req)
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return handler(ctx, req)
		}

		claims, err := jwtService.ValidateToken(parts[1])
		if err != nil {
			return handler(ctx, req)
		}

		ctx = jwt.WithClaims(ctx, claims)
		return handler(ctx, req)
	}
}

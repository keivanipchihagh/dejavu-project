package grpc

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/dejavu-project/pkg/jwt"
	"github.com/dejavu-project/pkg/prometheus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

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

// unaryJwtInterceptor returns a grpc.UnaryServerInterceptor that validates JWT tokens
// from the Authorization metadata and adds claims to the context.
func unaryJwtInterceptor(jwtService jwt.JwtService, publicPaths []string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		// Skip JWT validation for specific methods
		if slices.Contains(publicPaths, info.FullMethod) {
			return handler(ctx, req)
		}

		// Extract metadata from context
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}

		// Get authorization header
		authHeaders := md.Get("authorization")
		if len(authHeaders) == 0 {
			return nil, status.Error(codes.Unauthenticated, "missing authorization header")
		}

		authHeader := authHeaders[0]

		// Check if the header starts with "Bearer "
		tokenParts := strings.SplitN(authHeader, " ", 2)
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			return nil, status.Error(codes.Unauthenticated, "invalid authorization header format")
		}

		tokenString := tokenParts[1]

		// Validate the token
		claims, err := jwtService.ValidateToken(tokenString)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, "invalid token")
		}

		// Add claims to context
		ctx = jwt.WithClaims(ctx, claims)

		// Call the next handler
		return handler(ctx, req)
	}
}

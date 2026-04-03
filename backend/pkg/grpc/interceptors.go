package grpc

import (
	"context"
	"strings"
	"time"

	"github.com/dejavu-project/pkg/jwt"
	"github.com/dejavu-project/pkg/prometheus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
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

// SkipAuthFunc returns true if the given gRPC full method should skip JWT validation (public method).
// nil means no methods skip auth (all require JWT).
type SkipAuthFunc func(fullMethod string) bool

// unaryJwtInterceptor returns a grpc.UnaryServerInterceptor for JWT validation
func unaryJwtInterceptor(jwtService jwt.JwtService, skipAuth SkipAuthFunc) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if skipAuth != nil && skipAuth(info.FullMethod) {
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
			return nil, status.Error(codes.Unauthenticated, jwt.ErrMissingAuthHeader.Error())
		}
		authHeader := authHeaders[0]

		// Check if the header starts with "Bearer"
		tokenParts := strings.SplitN(authHeader, " ", 2)
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			return nil, status.Error(codes.Unauthenticated, jwt.ErrInvalidAuthHeader.Error())
		}
		tokenString := tokenParts[1]

		// Validate token
		claims, err := jwtService.ValidateToken(tokenString)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, jwt.ErrInvalidToken.Error())
		}

		// Add claims to context
		ctx = jwt.WithClaims(ctx, claims)

		// Call the next handler
		return handler(ctx, req)
	}
}

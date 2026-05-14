package http

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/dejavu-project/pkg/jwt"
	"github.com/dejavu-project/pkg/prometheus"
)

// TimeoutMiddleware caps every request at the given server-side
// duration. Clients cannot extend or shorten it — we strip the inbound
// ctx's cancel signal with context.WithoutCancel and then apply the
// server's own timeout. Inbound ctx values (JWT claims, etc.) are
// preserved.
//
// A zero duration disables the middleware (passthrough). When the
// timeout fires the handler's ctx is cancelled and downstream layers
// (handlers, repos, optimizer loop) abort; the body the handler writes
// after that point is best-effort.
func TimeoutMiddleware(d time.Duration) func(http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		if d <= 0 {
			return h
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), d)
			defer cancel()
			h.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// CorsMiddleware returns an HTTP middleware that adds CORS headers to responses.
// It allows cross-origin requests from any origin with common HTTP methods and headers.
func CorsMiddleware() func(http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Set CORS headers
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
			w.Header().Set("Access-Control-Max-Age", "86400")

			// Handle preflight OPTIONS request
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			// Call the next handler
			h.ServeHTTP(w, r)
		})
	}
}

// SkipAuthFunc returns true if the given path should skip JWT validation (public endpoint).
// nil means no paths skip auth (all require JWT).
type SkipAuthFunc func(path string) bool

// JwtMiddleware returns an HTTP middleware that validates JWT tokens.
// It extracts the token from the Authorization header, validates it, and adds claims to the request context.
// When skipAuth is non-nil and returns true for r.URL.Path, JWT validation is skipped.
func JwtMiddleware(jwtService jwt.JwtService, skipAuth SkipAuthFunc) func(http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if skipAuth != nil && skipAuth(r.URL.Path) {
				h.ServeHTTP(w, r)
				return
			}

			// Get authorization header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				writeErrorResponse(w, http.StatusUnauthorized, jwt.ErrMissingAuthHeader)
				return
			}

			// Check if the header starts with "Bearer"
			tokenParts := strings.SplitN(authHeader, " ", 2)
			if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
				writeErrorResponse(w, http.StatusUnauthorized, jwt.ErrInvalidAuthHeader)
				return
			}
			tokenString := tokenParts[1]

			// Validate token
			claims, err := jwtService.ValidateToken(tokenString)
			if err != nil {
				writeErrorResponse(w, http.StatusUnauthorized, jwt.ErrInvalidToken)
				return
			}

			// Add claims to context
			ctx := jwt.WithClaims(r.Context(), claims)
			r = r.WithContext(ctx)

			// Call the next handler
			h.ServeHTTP(w, r)
		})
	}
}

// PrometheusMiddleware returns a middleware function that records metrics for requests
func PrometheusMiddleware(serviceName string) func(http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Create a response writer wrapper to capture status code
			wrappedWriter := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

			// Call the next handler
			h.ServeHTTP(wrappedWriter, r)

			duration := time.Since(start).Seconds()

			// Get Prometheus metrics instance
			metrics := prometheus.GetMetrics()

			// Record metrics
			labels := map[string]string{
				"service":  serviceName,
				"protocol": "http",
				"method":   getHttpMethod(r),
				"origin":   getHttpOrigin(r),
				"success":  getHttpStatusCode(wrappedWriter.statusCode),
			}
			metrics.MethodDuration.With(labels).Observe(duration)
			metrics.MethodCount.With(labels).Inc()
		})
	}
}

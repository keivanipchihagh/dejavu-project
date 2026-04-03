package http

import (
	"net/http"
	"strings"
	"time"

	"github.com/dejavu-project/pkg/jwt"
	"github.com/dejavu-project/pkg/prometheus"
)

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

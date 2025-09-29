package http

import (
	"context"
	"net/http"
	"time"

	"github.com/dejavu-project/pkg/prometheus"
	"github.com/sirupsen/logrus"
)

// HttpServer wraps an http.Server and associates it with a service name
// for metric labeling.
type HttpServer struct {
	*http.Server
	serviceName string
}

// NewHttpServer creates a new HttpServer for the given serviceName.
// All HTTP requests on this server will be instrumented with Prometheus metrics and logging.
func NewHttpServer(serviceName string) *HttpServer {
	// Get Prometheus metrics instance
	metrics := prometheus.GetMetrics()

	// Create server with metrics middleware
	server := &http.Server{
		Handler: httpMetricsMiddleware(serviceName, metrics),
	}

	return &HttpServer{
		Server:      server,
		serviceName: serviceName,
	}
}

// SetHandler sets the HTTP handler for the server, wrapping it with metrics middleware.
func (s *HttpServer) SetHandler(handler http.Handler) {
	metrics := prometheus.GetMetrics()
	s.Handler = httpMetricsMiddlewareWithHandler(s.serviceName, metrics, handler)
}

// Start begins serving the HTTP service on the given address.
// It logs a fatal error if the service fails to start or serve.
func (s *HttpServer) Start(addr string) {
	s.Addr = addr

	go func() {
		if err := s.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("failed to serve: %v", err)
		}
	}()
	logrus.Infof("HTTP server listening on %s", addr)
}

// Close gracefully stops the HTTP server, ensuring that all ongoing requests are completed
// before shutting down the server. It does not accept new connections during the shutdown process.
func (s *HttpServer) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := s.Shutdown(ctx); err != nil {
		logrus.Errorf("HTTP server shutdown error: %v", err)
	}
}

// httpMetricsMiddleware returns an http.Handler that records metrics for requests
// but doesn't serve any actual content (useful for testing or as a base).
func httpMetricsMiddleware(serviceName string, metrics *prometheus.Metrics) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Create a response writer wrapper to capture status code
		wrappedWriter := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		// Serve a basic 404 response since no handler is set
		http.NotFound(wrappedWriter, r)

		duration := time.Since(start).Seconds()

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

// httpMetricsMiddlewareWithHandler returns an http.Handler that wraps the provided handler
// and records metrics around every HTTP request: start time, duration, status code,
// and origin (from incoming headers).
func httpMetricsMiddlewareWithHandler(serviceName string, metrics *prometheus.Metrics, handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Create a response writer wrapper to capture status code
		wrappedWriter := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		// Call the provided handler
		handler.ServeHTTP(wrappedWriter, r)

		duration := time.Since(start).Seconds()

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

// responseWriter wraps http.ResponseWriter to capture the status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// getHttpMethod returns the HTTP method and path as a combined string.
// e.g. "GET /api/users" → "GET /api/users".
func getHttpMethod(r *http.Request) string {
	return r.Method + " " + r.URL.Path
}

// getHttpStatusCode maps an HTTP status code to its canonical string representation.
// Returns "OK" for 2xx, "CLIENT_ERROR" for 4xx, "SERVER_ERROR" for 5xx, etc.
func getHttpStatusCode(statusCode int) string {
	switch {
	case statusCode >= 200 && statusCode < 300:
		return "OK"
	case statusCode >= 300 && statusCode < 400:
		return "REDIRECT"
	case statusCode >= 400 && statusCode < 500:
		return "CLIENT_ERROR"
	case statusCode >= 500:
		return "SERVER_ERROR"
	default:
		return "UNKNOWN"
	}
}

// getHttpOrigin looks for an "Origin" header in the incoming request.
// If none is set, returns "unknown".
func getHttpOrigin(r *http.Request) string {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return "unknown"
	}
	return origin
}

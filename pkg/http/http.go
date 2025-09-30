package http

import (
	"context"
	"net/http"
	"time"

	"github.com/sirupsen/logrus"
)

// HttpServer wraps an http.Server and associates it with a service name
// for metric labeling.
type HttpServer struct {
	*http.Server
}

// NewHttpServer creates a new HttpServer for the given serviceName.
// All HTTP requests on this server will be instrumented with Prometheus metrics and logging.
func NewHttpServer(handler http.Handler) *HttpServer {
	// Create server with metrics middleware
	server := &http.Server{
		Handler: handler,
	}

	return &HttpServer{
		Server: server,
	}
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

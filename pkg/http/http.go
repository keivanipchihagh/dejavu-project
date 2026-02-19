package http

import (
	"context"
	"net/http"
	"time"

	"github.com/dejavu-project/pkg/jwt"
	"github.com/sirupsen/logrus"
)

// HttpServer wraps an http.Server
type HttpServer struct {
	*http.Server
	serviceName string
}

// NewHttpServer creates a new HttpServer with all middlewares applied
func NewHttpServer(serviceName string, handler http.Handler, jwtService jwt.JwtService, publicPaths []string) *HttpServer {
	// Apply middleware chain
	middlewareChain := MiddlewareChain(
		CorsMiddleware(),
		// JwtMiddleware(jwtService, publicPaths),
		PrometheusMiddleware(serviceName),
	)
	handler = middlewareChain(handler)

	return &HttpServer{
		Server:      &http.Server{Handler: handler},
		serviceName: serviceName,
	}
}

// Start begins serving the service on the given address
func (s *HttpServer) Start(addr string) {
	s.Addr = addr

	go func() {
		if err := s.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("failed to serve: %v", err)
		}
	}()
	logrus.Infof("HTTP server listening on %s", addr)
}

// Close gracefully stops the server
func (s *HttpServer) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := s.Shutdown(ctx); err != nil {
		logrus.Errorf("HTTP server shutdown error: %v", err)
	}
}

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

// NewHttpServer creates a new HttpServer with all middlewares applied.
// JwtMiddleware sits in the chain so every route requires a valid Bearer
// token unless the caller's skipAuth predicate exempts it (used for
// public landing-page endpoints like /health, /auth/login, /auth/register).
//
// requestTimeout caps every request server-side; zero disables. Timeout
// sits outermost so the JWT and Prometheus middlewares also see the
// bounded ctx — long auth lookups or stuck handlers abort.
//
// maxBodyBytes caps inbound request body size; 0 disables. Body limit
// sits right after timeout so oversized bodies are rejected before the
// JWT/Prometheus middlewares touch them.
func NewHttpServer(serviceName string, handler http.Handler, jwtService jwt.JwtService, skipAuth SkipAuthFunc, requestTimeout time.Duration, maxBodyBytes int64, revoker jwt.Revoker, allowedOrigins []string) *HttpServer {
	middlewareChain := MiddlewareChain(
		SecurityHeadersMiddleware(),
		TimeoutMiddleware(requestTimeout),
		MaxBodyBytesMiddleware(maxBodyBytes),
		CorsMiddleware(allowedOrigins),
		JwtMiddleware(jwtService, skipAuth, revoker),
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

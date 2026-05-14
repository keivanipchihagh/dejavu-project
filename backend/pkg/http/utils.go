package http

import (
	"encoding/json"
	"net/http"

	"github.com/sirupsen/logrus"
)

// MiddlewareChain creates a chain of middlewares that will be applied in order.
// The first middleware in the slice will be the outermost middleware.
func MiddlewareChain(middlewares ...func(http.Handler) http.Handler) func(http.Handler) http.Handler {
	return func(finalHandler http.Handler) http.Handler {
		// Apply middlewares in reverse order so the first middleware is outermost
		for i := len(middlewares) - 1; i >= 0; i-- {
			finalHandler = middlewares[i](finalHandler)
		}
		return finalHandler
	}
}

// publicErrorMessage maps an HTTP status code to a coarse,
// non-leaking response body. Keeping the messages deliberately
// generic — exact reasons (missing-header vs. bad-shape vs. bad-sig
// vs. expired) are server-side log fodder, not client-facing copy.
// Helps attackers distinguish failure modes less.
func publicErrorMessage(statusCode int) string {
	switch {
	case statusCode == http.StatusUnauthorized:
		return "unauthorized"
	case statusCode == http.StatusForbidden:
		return "forbidden"
	case statusCode == http.StatusNotFound:
		return "not found"
	case statusCode == http.StatusRequestEntityTooLarge:
		return "payload too large"
	case statusCode >= 400 && statusCode < 500:
		return "bad request"
	case statusCode >= 500:
		return "internal server error"
	default:
		return http.StatusText(statusCode)
	}
}

// writeErrorResponse writes a JSON error response. The body never
// echoes err.Error() — callers can hand us any error (a DB driver
// failure, a JWT parse error, a custom sentinel) and we only return a
// generic, status-aligned message. The original err is logged here so
// it isn't lost.
//
// This is a defense-in-depth helper: even careful handlers should not
// have to remember which errors are safe to surface. By making the
// helper itself enforce the contract, a future careless caller can't
// regress us.
func writeErrorResponse(w http.ResponseWriter, statusCode int, err error) {
	if err != nil {
		logrus.WithError(err).WithField("status", statusCode).Debug("http error response")
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	body := map[string]string{"error": publicErrorMessage(statusCode)}
	if encErr := json.NewEncoder(w).Encode(body); encErr != nil {
		http.Error(w, "failed to encode error response", http.StatusInternalServerError)
	}
}

// getHttpOrigin looks for an "Origin" header in the incoming request
func getHttpOrigin(r *http.Request) string {
	// Return "unknown" if the origin is not set
	origin := r.Header.Get("Origin")
	if origin == "" {
		return "unknown"
	}
	return origin
}

// getHttpStatusCode maps an HTTP status code to its string representation
func getHttpStatusCode(statusCode int) string {
	switch {
	case statusCode >= 200 && statusCode < 300:
		return "ok"
	case statusCode >= 300 && statusCode < 400:
		return "redirect"
	case statusCode >= 400 && statusCode < 500:
		return "bad_request"
	case statusCode >= 500:
		return "internal_error"
	default:
		return "unknown"
	}
}

// getHttpMethod returns the HTTP method and path as a combined string.
// e.g. "GET /api/users" → "GET /api/users"
func getHttpMethod(r *http.Request) string {
	return r.Method + " " + r.URL.Path
}

// responseWriter wraps http.ResponseWriter
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

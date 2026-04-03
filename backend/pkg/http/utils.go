package http

import (
	"encoding/json"
	"net/http"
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

// writeErrorResponse writes a JSON error response
func writeErrorResponse(w http.ResponseWriter, statusCode int, err error) {
	w.WriteHeader(statusCode)

	errorResponse := map[string]string{
		"error": err.Error(),
	}

	if err := json.NewEncoder(w).Encode(errorResponse); err != nil {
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

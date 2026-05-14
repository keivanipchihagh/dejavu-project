package http

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/dejavu-project/pkg/jwt"
	"github.com/dejavu-project/pkg/prometheus"
)

// SecurityHeadersMiddleware sets a baseline of response headers that
// blunt the most common browser-side attacks. HSTS is intentionally
// omitted — artemis runs HTTP-only behind a reverse proxy, so HSTS
// belongs at the proxy where TLS terminates. CSP is omitted for the
// API surface (JSON responses, not HTML); the frontend server sets a
// page-level CSP separately.
func SecurityHeadersMiddleware() func(http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("Referrer-Policy", "no-referrer")
			w.Header().Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
			h.ServeHTTP(w, r)
		})
	}
}

// MaxBodyBytesMiddleware caps the inbound request body. Larger reads
// from r.Body return an error which downstream handlers surface as
// 400/413 to the client. Headers (e.g. preflight, GET without body)
// are unaffected. Zero disables the middleware.
//
// Why a middleware rather than per-handler http.MaxBytesReader: covers
// every route uniformly, including future endpoints the author forgot
// to harden.
func MaxBodyBytesMiddleware(n int64) func(http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		if n <= 0 {
			return h
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Body != nil {
				r.Body = http.MaxBytesReader(w, r.Body, n)
			}
			h.ServeHTTP(w, r)
		})
	}
}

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

// CorsMiddleware returns an HTTP middleware that emits CORS headers
// only for origins on the supplied allowlist. The browser enforces
// the response — when an origin doesn't match, we just omit the
// Access-Control-Allow-Origin header and the browser blocks the
// cross-origin read in the page. Same-origin requests (no Origin
// header) pass through untouched.
//
// An allowlist containing the literal "*" preserves the old
// behaviour (any origin). Use this only for local development and
// flag it explicitly in config.
//
// Vary: Origin is set whenever the request carries an Origin header
// so caches don't serve a response built for origin A to origin B.
func CorsMiddleware(allowedOrigins []string) func(http.Handler) http.Handler {
	allowAny := false
	allow := make(map[string]struct{}, len(allowedOrigins))
	for _, o := range allowedOrigins {
		if o == "*" {
			allowAny = true
			continue
		}
		allow[o] = struct{}{}
	}
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" {
				w.Header().Add("Vary", "Origin")
				switch {
				case allowAny:
					w.Header().Set("Access-Control-Allow-Origin", "*")
				default:
					if _, ok := allow[origin]; ok {
						w.Header().Set("Access-Control-Allow-Origin", origin)
					}
				}
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
				w.Header().Set("Access-Control-Max-Age", "86400")
			}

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
// It extracts the token from the Authorization header, validates it,
// optionally checks the session id against a Revoker denylist, and
// adds claims to the request context.
//
// When skipAuth is non-nil and returns true for r.URL.Path, JWT
// validation is skipped entirely (used for public landing endpoints).
//
// revoker may be nil — in which case no denylist check runs. When
// supplied, the middleware fails *open* on revoker errors: a transient
// Redis outage falls back to "token is valid" rather than locking
// every user out. The worst case (token already logged out + revoker
// down) is a stale token surviving up to its natural exp — which is
// the same as the no-revoker baseline.
func JwtMiddleware(jwtService jwt.JwtService, skipAuth SkipAuthFunc, revoker jwt.Revoker) func(http.Handler) http.Handler {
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

			// Denylist check (logout / forced revocation). Errors are
			// swallowed — fail-open per the comment above.
			if revoker != nil {
				if revoked, _ := revoker.IsRevoked(r.Context(), claims.SessionId); revoked {
					writeErrorResponse(w, http.StatusUnauthorized, jwt.ErrInvalidToken)
					return
				}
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

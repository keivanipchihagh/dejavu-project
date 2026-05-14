package http

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dejavu-project/pkg/configs"
	"github.com/dejavu-project/pkg/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// helper — build a JwtService backed by a real secret so we exercise
// the full sign+verify path. Mocking the lib feels less useful than
// just signing and validating real tokens.
func newTestJwtService(t *testing.T) jwt.JwtService {
	t.Helper()
	svc, err := jwt.NewJwt(configs.JwtConfig{
		SecretKey:       "test-secret-key",
		AccessTokenTTL:  time.Hour,
		RefreshTokenTTL: time.Hour,
		Issuer:          "test",
		Audience:        "test",
	})
	require.NoError(t, err)
	return svc
}

// helper — call the middleware with the supplied request and capture
// (status, body, downstream-handler-was-called).
func runMiddleware(t *testing.T, mw func(http.Handler) http.Handler, req *http.Request) (int, string, bool, http.Request) {
	t.Helper()
	called := false
	var seen http.Request
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		seen = *r
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	body, _ := io.ReadAll(rec.Body)
	return rec.Code, string(body), called, seen
}

func TestJwtMiddleware_MissingHeader_Returns401(t *testing.T) {
	svc := newTestJwtService(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/backtests/list", nil)
	status, body, called, _ := runMiddleware(t, JwtMiddleware(svc, nil, nil), req)
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.False(t, called, "handler should not be called when auth fails")
	// Generic public message — specific reason is server-log fodder.
	assert.Contains(t, strings.ToLower(body), "unauthorized")
}

func TestJwtMiddleware_BadHeaderShape_Returns401(t *testing.T) {
	svc := newTestJwtService(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/backtests/list", nil)
	req.Header.Set("Authorization", "BasicNotBearer abc.def.ghi")
	status, _, called, _ := runMiddleware(t, JwtMiddleware(svc, nil, nil), req)
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.False(t, called)
}

func TestJwtMiddleware_GarbageToken_Returns401(t *testing.T) {
	svc := newTestJwtService(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/backtests/list", nil)
	req.Header.Set("Authorization", "Bearer not-a-real-token")
	status, _, called, _ := runMiddleware(t, JwtMiddleware(svc, nil, nil), req)
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.False(t, called)
}

func TestJwtMiddleware_ValidToken_PassesThroughWithClaims(t *testing.T) {
	svc := newTestJwtService(t)
	tok, err := svc.CreateAccessToken(42, 7, "web")
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/backtests/list", nil)
	req.Header.Set("Authorization", "Bearer "+tok)

	status, body, called, seen := runMiddleware(t, JwtMiddleware(svc, nil, nil), req)
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, "ok", body)
	require.True(t, called)
	uid, ok := jwt.GetUserIdFromContext(seen.Context())
	assert.True(t, ok)
	assert.Equal(t, int32(42), uid)
}

func TestJwtMiddleware_SkipAuthBypassesValidation(t *testing.T) {
	svc := newTestJwtService(t)
	skip := func(path string) bool { return path == "/api/v1/auth/login" }

	// No auth header → still allowed because path is on the skip list.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	status, _, called, seen := runMiddleware(t, JwtMiddleware(svc, skip, nil), req)
	assert.Equal(t, http.StatusOK, status)
	require.True(t, called)
	// And the handler shouldn't see a userId on the context for skipped paths.
	_, ok := jwt.GetUserIdFromContext(seen.Context())
	assert.False(t, ok)
}

func TestJwtMiddleware_TokenSignedByDifferentSecret_Rejected(t *testing.T) {
	correct := newTestJwtService(t)
	other, err := jwt.NewJwt(configs.JwtConfig{
		SecretKey:      "another-secret",
		AccessTokenTTL: time.Hour,
	})
	require.NoError(t, err)

	otherToken, err := other.CreateAccessToken(1, 0, "web")
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+otherToken)
	status, _, called, _ := runMiddleware(t, JwtMiddleware(correct, nil, nil), req)
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.False(t, called)
}

// ----- TimeoutMiddleware -----

func TestTimeoutMiddleware_CancelsAfterDuration(t *testing.T) {
	var sawDone bool
	slow := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
			sawDone = true
		case <-time.After(500 * time.Millisecond):
		}
		w.WriteHeader(http.StatusOK)
	})

	h := TimeoutMiddleware(50 * time.Millisecond)(slow)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))

	assert.True(t, sawDone, "handler ctx must be cancelled when server timeout fires")
}

func TestTimeoutMiddleware_StripsClientDeadline(t *testing.T) {
	// Client sets a 10ms deadline; server's 200ms timeout must win.
	clientCtx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	time.Sleep(20 * time.Millisecond) // ensure client deadline has expired

	var observed error
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		observed = r.Context().Err()
	})

	h := TimeoutMiddleware(200 * time.Millisecond)(handler)
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(clientCtx)
	h.ServeHTTP(rr, req)

	assert.NoError(t, observed, "client's expired deadline must not propagate")
}

func TestTimeoutMiddleware_PreservesContextValues(t *testing.T) {
	type key string
	const k key = "user-id"
	parent := context.WithValue(context.Background(), k, "u-42")

	var got any
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Context().Value(k)
	})

	h := TimeoutMiddleware(200 * time.Millisecond)(handler)
	req := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(parent)
	h.ServeHTTP(httptest.NewRecorder(), req)

	assert.Equal(t, "u-42", got, "inbound ctx values must survive timeout wrapping")
}

func TestTimeoutMiddleware_ZeroDisables(t *testing.T) {
	var called bool
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		assert.Nil(t, r.Context().Err())
	})
	h := TimeoutMiddleware(0)(handler)
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	assert.True(t, called)
}

// ----- MaxBodyBytesMiddleware -----

func TestMaxBodyBytes_AllowsUnderLimit(t *testing.T) {
	body := strings.NewReader(strings.Repeat("a", 100))
	called := false
	h := MaxBodyBytesMiddleware(1024)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		called = true
	}))
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/", body))
	assert.True(t, called)
}

func TestMaxBodyBytes_RejectsOverLimit(t *testing.T) {
	body := strings.NewReader(strings.Repeat("a", 2048))
	var readErr error
	h := MaxBodyBytesMiddleware(1024)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, readErr = io.ReadAll(r.Body)
	}))
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/", body))
	require.Error(t, readErr, "ReadAll must surface http.MaxBytesError once the cap is exceeded")
}

func TestMaxBodyBytes_ZeroDisables(t *testing.T) {
	body := strings.NewReader(strings.Repeat("a", 5_000_000))
	var n int
	h := MaxBodyBytesMiddleware(0)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		n = len(b)
	}))
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/", body))
	assert.Equal(t, 5_000_000, n)
}

// ----- SecurityHeadersMiddleware -----

func TestSecurityHeaders_SetOnEveryResponse(t *testing.T) {
	h := SecurityHeadersMiddleware()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))

	assert.Equal(t, "nosniff",                                          rr.Header().Get("X-Content-Type-Options"))
	assert.Equal(t, "DENY",                                             rr.Header().Get("X-Frame-Options"))
	assert.Equal(t, "no-referrer",                                      rr.Header().Get("Referrer-Policy"))
	assert.Equal(t, "geolocation=(), microphone=(), camera=()",         rr.Header().Get("Permissions-Policy"))
}

// ----- JWT revocation -----

// stubRevoker is a hand-rolled Revoker for tests so we don't pull in
// gomock here. revoked controls IsRevoked's return; revokeErr lets us
// exercise the fail-open behavior.
type stubRevoker struct {
	revoked   bool
	checkErr  error
	revokes   []int32
}

func (s *stubRevoker) IsRevoked(_ context.Context, _ int32) (bool, error) {
	return s.revoked, s.checkErr
}
func (s *stubRevoker) Revoke(_ context.Context, sid int32, _ int64) error {
	s.revokes = append(s.revokes, sid)
	return nil
}

func TestJwtMiddleware_RevokedSession_Returns401(t *testing.T) {
	svc := newTestJwtService(t)
	tok, _ := svc.CreateAccessToken(42, 7, "web")
	rev := &stubRevoker{revoked: true}

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	status, _, called, _ := runMiddleware(t, JwtMiddleware(svc, nil, rev), req)
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.False(t, called, "revoked session must not pass through to handler")
}

func TestJwtMiddleware_FailsOpenOnRevokerError(t *testing.T) {
	// Fail-open: a revoker error must not lock the user out. The
	// trade-off is documented at JwtMiddleware's call site.
	svc := newTestJwtService(t)
	tok, _ := svc.CreateAccessToken(42, 7, "web")
	rev := &stubRevoker{checkErr: assert.AnError}

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	status, _, called, _ := runMiddleware(t, JwtMiddleware(svc, nil, rev), req)
	assert.Equal(t, http.StatusOK, status)
	assert.True(t, called, "revoker error should not block valid tokens")
}

func TestJwtMiddleware_NilRevokerSkipsCheck(t *testing.T) {
	svc := newTestJwtService(t)
	tok, _ := svc.CreateAccessToken(42, 7, "web")

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	status, _, called, _ := runMiddleware(t, JwtMiddleware(svc, nil, nil), req)
	assert.Equal(t, http.StatusOK, status)
	assert.True(t, called)
}

// ----- CORS allowlist -----

func TestCors_AllowsListedOrigin(t *testing.T) {
	h := CorsMiddleware([]string{"https://app.example.com"})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Origin", "https://app.example.com")
	h.ServeHTTP(rr, req)
	assert.Equal(t, "https://app.example.com", rr.Header().Get("Access-Control-Allow-Origin"))
	assert.Contains(t, rr.Header().Get("Vary"), "Origin")
}

func TestCors_DeniesUnlistedOrigin(t *testing.T) {
	h := CorsMiddleware([]string{"https://app.example.com"})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Origin", "https://evil.example.com")
	h.ServeHTTP(rr, req)
	assert.Empty(t, rr.Header().Get("Access-Control-Allow-Origin"),
		"unlisted origin must NOT receive an Allow-Origin header; the browser blocks the cross-origin read")
}

func TestCors_StarAllowsAny(t *testing.T) {
	h := CorsMiddleware([]string{"*"})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Origin", "https://anywhere.example.com")
	h.ServeHTTP(rr, req)
	assert.Equal(t, "*", rr.Header().Get("Access-Control-Allow-Origin"))
}

func TestCors_NoOriginHeaderIsPassthrough(t *testing.T) {
	// Same-origin requests (e.g. our SPA fetching same host) carry
	// no Origin header and must work without CORS headers at all.
	h := CorsMiddleware([]string{"https://app.example.com"})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	assert.Empty(t, rr.Header().Get("Access-Control-Allow-Origin"))
	assert.Equal(t, http.StatusOK, rr.Code)
}

// ----- writeErrorResponse hardening -----

func TestWriteErrorResponse_NeverEchoesRawError(t *testing.T) {
	rr := httptest.NewRecorder()
	// A deliberately scary error string. The body must not contain it.
	scary := assert.AnError
	writeErrorResponse(rr, http.StatusUnauthorized, scary)
	body := rr.Body.String()
	assert.NotContains(t, body, scary.Error(),
		"public response body must not leak the raw error string")
	assert.Contains(t, strings.ToLower(body), "unauthorized")
}

func TestWriteErrorResponse_NilErrorSafe(t *testing.T) {
	rr := httptest.NewRecorder()
	writeErrorResponse(rr, http.StatusForbidden, nil)
	assert.Equal(t, http.StatusForbidden, rr.Code)
	assert.Contains(t, strings.ToLower(rr.Body.String()), "forbidden")
}

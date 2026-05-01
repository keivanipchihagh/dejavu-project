package http

import (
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
	status, body, called, _ := runMiddleware(t, JwtMiddleware(svc, nil), req)
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.False(t, called, "handler should not be called when auth fails")
	assert.Contains(t, strings.ToLower(body), "missing")
}

func TestJwtMiddleware_BadHeaderShape_Returns401(t *testing.T) {
	svc := newTestJwtService(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/backtests/list", nil)
	req.Header.Set("Authorization", "BasicNotBearer abc.def.ghi")
	status, _, called, _ := runMiddleware(t, JwtMiddleware(svc, nil), req)
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.False(t, called)
}

func TestJwtMiddleware_GarbageToken_Returns401(t *testing.T) {
	svc := newTestJwtService(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/backtests/list", nil)
	req.Header.Set("Authorization", "Bearer not-a-real-token")
	status, _, called, _ := runMiddleware(t, JwtMiddleware(svc, nil), req)
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.False(t, called)
}

func TestJwtMiddleware_ValidToken_PassesThroughWithClaims(t *testing.T) {
	svc := newTestJwtService(t)
	tok, err := svc.CreateAccessToken(42, 7, "web")
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/backtests/list", nil)
	req.Header.Set("Authorization", "Bearer "+tok)

	status, body, called, seen := runMiddleware(t, JwtMiddleware(svc, nil), req)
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
	status, _, called, seen := runMiddleware(t, JwtMiddleware(svc, skip), req)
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
	status, _, called, _ := runMiddleware(t, JwtMiddleware(correct, nil), req)
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.False(t, called)
}

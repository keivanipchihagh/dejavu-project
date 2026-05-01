package jwt

import (
	"context"
	"testing"
	"time"

	"github.com/dejavu-project/pkg/configs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newSvc(t *testing.T, ttl time.Duration) JwtService {
	t.Helper()
	svc, err := NewJwt(configs.JwtConfig{
		SecretKey:      "secret",
		AccessTokenTTL: ttl,
	})
	require.NoError(t, err)
	return svc
}

func TestNewJwt_RejectsEmptySecret(t *testing.T) {
	_, err := NewJwt(configs.JwtConfig{SecretKey: ""})
	assert.ErrorIs(t, err, ErrMissingSecretKey)
}

func TestCreateAndValidate_RoundTrip(t *testing.T) {
	svc := newSvc(t, time.Hour)
	tok, err := svc.CreateAccessToken(123, 9, "web")
	require.NoError(t, err)

	claims, err := svc.ValidateToken(tok)
	require.NoError(t, err)
	assert.Equal(t, int32(123), claims.UserId)
	assert.Equal(t, int32(9), claims.SessionId)
	assert.Equal(t, "web", claims.Origin)
}

func TestValidate_RejectsExpiredToken(t *testing.T) {
	svc := newSvc(t, -time.Minute) // already expired on issue
	tok, err := svc.CreateAccessToken(1, 0, "web")
	require.NoError(t, err)

	_, err = svc.ValidateToken(tok)
	assert.Error(t, err)
}

func TestValidate_RejectsTamperedToken(t *testing.T) {
	svc := newSvc(t, time.Hour)
	tok, err := svc.CreateAccessToken(1, 0, "web")
	require.NoError(t, err)

	// flip a character in the signature segment
	tampered := tok[:len(tok)-1] + map[bool]string{true: "A", false: "B"}[tok[len(tok)-1] != 'A']
	_, err = svc.ValidateToken(tampered)
	assert.Error(t, err)
}

func TestWithClaims_RoundTripsAllValues(t *testing.T) {
	c := NewClaims(7, 5, "ios", time.Now().Add(time.Hour))
	ctx := WithClaims(context.Background(), c)

	uid, ok := GetUserIdFromContext(ctx)
	assert.True(t, ok)
	assert.Equal(t, int32(7), uid)

	sid, ok := GetSessionIdFromContext(ctx)
	assert.True(t, ok)
	assert.Equal(t, int32(5), sid)

	origin, ok := GetOriginFromContext(ctx)
	assert.True(t, ok)
	assert.Equal(t, "ios", origin)
}

func TestGetUserIdFromContext_AbsentReturnsFalse(t *testing.T) {
	_, ok := GetUserIdFromContext(context.Background())
	assert.False(t, ok)
}

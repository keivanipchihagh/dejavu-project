package grpc

import (
	"context"
	"testing"
	"time"

	"github.com/dejavu-project/pkg/configs"
	"github.com/dejavu-project/pkg/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func newJwt(t *testing.T) jwt.JwtService {
	t.Helper()
	svc, err := jwt.NewJwt(configs.JwtConfig{
		SecretKey:      "test-secret",
		AccessTokenTTL: time.Hour,
	})
	require.NoError(t, err)
	return svc
}

// runInterceptor wraps the helper boilerplate: hands a context with the
// supplied metadata to the JWT interceptor and returns the user id the
// downstream handler saw (or 0 + ok=false when no claims were attached).
func runInterceptor(t *testing.T, svc jwt.JwtService, md metadata.MD) (int32, bool, error) {
	t.Helper()
	ctx := metadata.NewIncomingContext(context.Background(), md)
	var seenUid int32
	var seenOk bool
	handler := func(ctx context.Context, req any) (any, error) {
		seenUid, seenOk = jwt.GetUserIdFromContext(ctx)
		return nil, nil
	}
	_, err := unaryJwtInterceptor(svc)(ctx, nil, &grpc.UnaryServerInfo{}, handler)
	return seenUid, seenOk, err
}

func TestUnaryJwtInterceptor_NoMetadata_PassesThroughWithoutClaims(t *testing.T) {
	svc := newJwt(t)
	uid, ok, err := runInterceptor(t, svc, nil)
	assert.NoError(t, err)
	assert.False(t, ok, "no metadata should not write claims")
	assert.Equal(t, int32(0), uid)
}

func TestUnaryJwtInterceptor_NoAuthHeader_PassesThroughWithoutClaims(t *testing.T) {
	svc := newJwt(t)
	uid, ok, err := runInterceptor(t, svc, metadata.Pairs("x-other", "stuff"))
	assert.NoError(t, err)
	assert.False(t, ok)
	assert.Equal(t, int32(0), uid)
}

func TestUnaryJwtInterceptor_BearerToken_AttachesClaims(t *testing.T) {
	svc := newJwt(t)
	tok, err := svc.CreateAccessToken(1234, 0, "web")
	require.NoError(t, err)

	uid, ok, err := runInterceptor(t, svc, metadata.Pairs("authorization", "Bearer "+tok))
	assert.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, int32(1234), uid)
}

func TestUnaryJwtInterceptor_GrpcGatewayHeaderAlsoAccepted(t *testing.T) {
	// grpc-gateway forwards HTTP `Authorization` as `grpcgateway-authorization`.
	svc := newJwt(t)
	tok, err := svc.CreateAccessToken(99, 0, "web")
	require.NoError(t, err)

	uid, ok, err := runInterceptor(t, svc, metadata.Pairs("grpcgateway-authorization", "Bearer "+tok))
	assert.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, int32(99), uid)
}

func TestUnaryJwtInterceptor_InvalidToken_PassesThroughWithoutClaims(t *testing.T) {
	// The interceptor never rejects — that's the HTTP middleware's job.
	// Bad tokens just don't get claims attached.
	svc := newJwt(t)
	uid, ok, err := runInterceptor(t, svc, metadata.Pairs("authorization", "Bearer not-a-real-token"))
	assert.NoError(t, err)
	assert.False(t, ok)
	assert.Equal(t, int32(0), uid)
}

func TestUnaryJwtInterceptor_NonBearerScheme_Ignored(t *testing.T) {
	svc := newJwt(t)
	uid, ok, err := runInterceptor(t, svc, metadata.Pairs("authorization", "Basic abc.def"))
	assert.NoError(t, err)
	assert.False(t, ok)
	assert.Equal(t, int32(0), uid)
}

// ----- unaryTimeoutInterceptor -----

func TestTimeoutInterceptor_CancelsAfterDuration(t *testing.T) {
	var sawDone bool
	handler := func(ctx context.Context, req any) (any, error) {
		select {
		case <-ctx.Done():
			sawDone = true
		case <-time.After(500 * time.Millisecond):
		}
		return nil, nil
	}
	_, err := unaryTimeoutInterceptor(50*time.Millisecond)(context.Background(), nil, &grpc.UnaryServerInfo{}, handler)
	require.NoError(t, err)
	assert.True(t, sawDone, "handler ctx must be cancelled when interceptor timeout fires")
}

func TestTimeoutInterceptor_StripsClientDeadline(t *testing.T) {
	// Caller's 10ms deadline expires before our 200ms timeout — the
	// interceptor must drop it.
	clientCtx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	time.Sleep(20 * time.Millisecond)

	var observed error
	handler := func(ctx context.Context, req any) (any, error) {
		observed = ctx.Err()
		return nil, nil
	}
	_, _ = unaryTimeoutInterceptor(200*time.Millisecond)(clientCtx, nil, &grpc.UnaryServerInfo{}, handler)
	assert.NoError(t, observed, "caller's expired deadline must not propagate")
}

func TestTimeoutInterceptor_PreservesMetadata(t *testing.T) {
	md := metadata.Pairs("authorization", "Bearer abc")
	parent := metadata.NewIncomingContext(context.Background(), md)

	var seen metadata.MD
	handler := func(ctx context.Context, req any) (any, error) {
		seen, _ = metadata.FromIncomingContext(ctx)
		return nil, nil
	}
	_, _ = unaryTimeoutInterceptor(200*time.Millisecond)(parent, nil, &grpc.UnaryServerInfo{}, handler)
	assert.Equal(t, []string{"Bearer abc"}, seen.Get("authorization"))
}

func TestTimeoutInterceptor_ZeroDisables(t *testing.T) {
	var called bool
	handler := func(ctx context.Context, req any) (any, error) {
		called = true
		_, hasDeadline := ctx.Deadline()
		assert.False(t, hasDeadline)
		return nil, nil
	}
	_, _ = unaryTimeoutInterceptor(0)(context.Background(), nil, &grpc.UnaryServerInfo{}, handler)
	assert.True(t, called)
}

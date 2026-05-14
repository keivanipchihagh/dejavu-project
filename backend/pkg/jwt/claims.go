package jwt

import (
	"context"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type ContextKey string

const (
	UserIdContextKey    ContextKey = "user_id"
	SessionIdContextKey ContextKey = "session_id"
	OriginContextKey    ContextKey = "origin"
	ExpiryContextKey    ContextKey = "exp"
)

type Claims struct {
	UserId    int32  `json:"user_id"`
	SessionId int32  `json:"session_id"`
	Origin    string `json:"origin"`
	jwt.RegisteredClaims
}

// NewClaims creates a new Claims struct
func NewClaims(userId int32, sessionId int32, origin string, ExpiresAt time.Time) *Claims {
	return &Claims{
		UserId:    userId,
		SessionId: sessionId,
		Origin:    origin,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(ExpiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}
}

// GetUserIdFromContext extracts user ID from context
func GetUserIdFromContext(ctx context.Context) (int32, bool) {
	userId, ok := ctx.Value(UserIdContextKey).(int32)
	return userId, ok
}

// GetSessionIdFromContext extracts session ID from context
func GetSessionIdFromContext(ctx context.Context) (int32, bool) {
	sessionId, ok := ctx.Value(SessionIdContextKey).(int32)
	return sessionId, ok
}

// GetOriginFromContext extracts origin from context
func GetOriginFromContext(ctx context.Context) (string, bool) {
	origin, ok := ctx.Value(OriginContextKey).(string)
	return origin, ok
}

// GetExpiryFromContext returns the token's exp claim as a Unix
// timestamp (seconds). Used by the logout handler to compute how long
// the denylist entry should live — by definition no longer than the
// token itself.
func GetExpiryFromContext(ctx context.Context) (int64, bool) {
	exp, ok := ctx.Value(ExpiryContextKey).(int64)
	return exp, ok
}

// WithClaims adds JWT claims to the context
func WithClaims(ctx context.Context, claims *Claims) context.Context {
	ctx = context.WithValue(ctx, UserIdContextKey, claims.UserId)
	ctx = context.WithValue(ctx, SessionIdContextKey, claims.SessionId)
	ctx = context.WithValue(ctx, OriginContextKey, claims.Origin)
	if claims.ExpiresAt != nil {
		ctx = context.WithValue(ctx, ExpiryContextKey, claims.ExpiresAt.Unix())
	}
	return ctx
}

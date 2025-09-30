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
	MetadataContextKey  ContextKey = "metadata"
)

type Claims struct {
	UserId    string `json:"user_id"`
	SessionId string `json:"session_id"`
	jwt.RegisteredClaims
}

// NewClaims creates a new Claims struct
func NewClaims(userId string, sessionId string, ExpiresAt time.Time) *Claims {
	return &Claims{
		UserId:    userId,
		SessionId: sessionId,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(ExpiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}
}

// GetUserIdFromContext extracts user ID from context
func GetUserIdFromContext(ctx context.Context) (string, bool) {
	userId, ok := ctx.Value(UserIdContextKey).(string)
	return userId, ok
}

// GetSessionIdFromContext extracts session ID from context
func GetSessionIdFromContext(ctx context.Context) (string, bool) {
	sessionId, ok := ctx.Value(SessionIdContextKey).(string)
	return sessionId, ok
}

// WithClaims adds JWT claims to the context
func WithClaims(ctx context.Context, claims *Claims) context.Context {
	ctx = context.WithValue(ctx, UserIdContextKey, claims.UserId)
	ctx = context.WithValue(ctx, SessionIdContextKey, claims.SessionId)
	return ctx
}

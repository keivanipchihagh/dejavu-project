package jwt

import (
	"errors"
)

var (
	ErrInvalidToken            = errors.New("invalid token")
	ErrExpiredToken            = errors.New("token has expired")
	ErrInvalidSignature        = errors.New("invalid token signature")
	ErrInvalidClaims           = errors.New("invalid token claims")
	ErrMissingSecretKey        = errors.New("JWT secret key is not configured")
	ErrUnexpectedSigningMethod = errors.New("unexpected signing method")
	ErrInvalidAuthHeader       = errors.New("invalid authorization header")
	ErrMissingAuthHeader       = errors.New("authorization header is missing")
	// ErrUnauthenticated is returned by handlers when the JWT context
	// claim is missing — should only happen if a route is reachable
	// without going through JwtMiddleware (i.e. mis-configured route).
	ErrUnauthenticated = errors.New("unauthenticated")
)

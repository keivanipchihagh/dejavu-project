package jwt

//go:generate mockgen -source=jwt.go -destination=jwt_mock.go -package=jwt

import (
	"time"

	"github.com/dejavu-project/pkg/configs"
	"github.com/golang-jwt/jwt/v5"
)

// Service defines the interface for JWT operations
type JwtService interface {
	// GenerateToken creates a new JWT token with the given claims
	GenerateToken(claims *Claims) (string, error)

	// ValidateToken validates a JWT token and returns the claims
	ValidateToken(tokenString string) (*Claims, error)

	// RefreshToken generates a new token from an existing valid token
	RefreshToken(tokenString string) (string, error)

	// CreateAccessToken creates an access token with the given claims
	CreateAccessToken(userId int64, sessionId int64, origin string) (string, error)
}

// Jwt implements the Service interface
type JwtImpl struct {
	config configs.JwtConfig
}

// NewJwt creates a new JWT service instance
func NewJwt(config configs.JwtConfig) (JwtService, error) {

	if config.SecretKey == "" {
		return nil, ErrMissingSecretKey
	}

	return &JwtImpl{
		config: config,
	}, nil
}

// GenerateToken creates a new JWT token with the given claims
func (s *JwtImpl) GenerateToken(claims *Claims) (string, error) {
	if claims.ExpiresAt == nil {
		claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(s.config.AccessTokenTTL))
	}
	if claims.IssuedAt == nil {
		claims.IssuedAt = jwt.NewNumericDate(time.Now())
	}
	if claims.NotBefore == nil {
		claims.NotBefore = jwt.NewNumericDate(time.Now())
	}
	if s.config.Issuer != "" && claims.Issuer == "" {
		claims.Issuer = s.config.Issuer
	}
	if s.config.Audience != "" && len(claims.Audience) == 0 {
		claims.Audience = []string{s.config.Audience}
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS512, claims)
	tokenString, err := token.SignedString([]byte(s.config.SecretKey))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// ValidateToken validates a JWT token and returns the claims
func (s *JwtImpl) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrUnexpectedSigningMethod
		}
		return []byte(s.config.SecretKey), nil
	})

	if err != nil || !token.Valid {
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, ErrInvalidClaims
	}

	return claims, nil
}

// RefreshToken generates a new token from an existing valid token
func (s *JwtImpl) RefreshToken(tokenString string) (string, error) {
	claims, err := s.ValidateToken(tokenString)
	if err != nil {
		return "", ErrInvalidToken
	}

	// Create new claims with updated expiration time
	newClaims := NewClaims(claims.UserId, claims.SessionId, claims.Origin, time.Now().Add(s.config.RefreshTokenTTL))
	return s.GenerateToken(newClaims)
}

// CreateAccessToken creates an access token with the given claims
func (s *JwtImpl) CreateAccessToken(userId int64, sessionId int64, origin string) (string, error) {
	claims := NewClaims(userId, sessionId, origin, time.Now().Add(s.config.AccessTokenTTL))
	return s.GenerateToken(claims)
}

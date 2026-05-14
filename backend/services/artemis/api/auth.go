package api

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"

	pkgJwt "github.com/dejavu-project/pkg/jwt"
	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	"google.golang.org/protobuf/types/known/emptypb"
)

// Register registers a new user
func (s *Server) Register(ctx context.Context, req *pb.RegisterRequest) (*emptypb.Empty, error) {
	if req.FirstName == "" || req.LastName == "" {
		return nil, pkg.ErrAuthInvalidName
	}
	// Validate email
	if !utils.IsValidEmail(req.Email) {
		return nil, pkg.ErrAuthInvalidEmail
	}
	// Validate password
	if !utils.IsStrongPassword(req.Password) {
		return nil, pkg.ErrAuthInvalidPassword
	}

	// Register user
	if err := s.handler.Register(ctx, req.FirstName, req.LastName, req.Email, req.Password); err != nil {
		if errors.Is(err, pkg.ErrAuthEmailExists) {
			return nil, pkg.ErrAuthEmailExists
		}
		s.logger.WithField("error", err).Error("auth register failed")
		return nil, pkg.InternalError
	}
	return &emptypb.Empty{}, nil
}

// Login logs in a user
func (s *Server) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	if req.Email == "" || req.Password == "" {
		return nil, pkg.ErrAuthInvalidCredentials
	}

	// Login user
	user, err := s.handler.Login(ctx, req.Email, req.Password)
	if err != nil {
		if errors.Is(err, pkg.ErrAuthInvalidCredentials) {
			return nil, pkg.ErrAuthInvalidCredentials
		}
		s.logger.WithField("error", err).Error("auth login failed")
		return nil, pkg.InternalError
	}

	// Generate access token. The session id is a fresh per-login
	// random int32 used by the JWT denylist (logout / forced
	// revocation). Non-cryptographic randomness is fine here — the
	// id is opaque inside a signed token, an attacker who could
	// forge a session id could already forge the whole token.
	sessionId := rand.Int32()
	token, err := s.jwtService.CreateAccessToken(user.Id, sessionId, "web")
	if err != nil {
		s.logger.WithField("error", err).Error("auth token generation failed")
		return nil, pkg.InternalError
	}

	return &pb.LoginResponse{
		AccessToken: token,
		User: &pb.User{
			Id:        user.Id,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			Email:     user.Email,
			CreatedAt: user.CreatedAt.Unix(),
		},
	}, nil
}

// Logout revokes the caller's session by adding its session id to the
// denylist. The JWT middleware has already verified the token, so the
// session id and expiry both live on r.Context() — we just compute
// the remaining TTL and write the entry.
//
// We deliberately swallow non-authentication errors and return Empty
// even on revoker failure: a frontend that fails to log out locally
// after a server hiccup is the worse UX. Server-side, the worst case
// is the token surviving up to its natural exp, which matches the
// no-revoker baseline.
func (s *Server) Logout(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	sessionId, ok := pkgJwt.GetSessionIdFromContext(ctx)
	if !ok {
		// JWT middleware should have rejected this already, but be
		// explicit: no session id, no work to do.
		return &emptypb.Empty{}, nil
	}
	expUnix, _ := pkgJwt.GetExpiryFromContext(ctx)
	ttl := expUnix - time.Now().Unix()
	if err := s.revoker.Revoke(ctx, sessionId, ttl); err != nil {
		s.logger.WithField("error", err).Warn("auth logout: revoker write failed")
	}
	return &emptypb.Empty{}, nil
}

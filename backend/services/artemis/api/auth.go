package api

import (
	"context"
	"errors"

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
		s.logger.Errorf("failed to register user %s: %v", req.Email, err)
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
		s.logger.Errorf("failed to login user %s: %v", req.Email, err)
		return nil, pkg.InternalError
	}

	// Generate access token
	token, err := s.jwtService.CreateAccessToken(user.Id, 0, "web")
	if err != nil {
		s.logger.Errorf("failed to generate token for user %s: %v", req.Email, err)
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

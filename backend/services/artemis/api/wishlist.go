package api

import (
	"context"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	"google.golang.org/protobuf/types/known/emptypb"
)

// CreateWishlist creates a new wishlist entry
func (s *Server) CreateWishlist(ctx context.Context, req *pb.CreateWishlistRequest) (*emptypb.Empty, error) {
	if !utils.IsValidEmail(req.Email) {
		return nil, pkg.ErrWishlistInvalidEmail
	}

	wishlist := models.NewWishlist(req.Email)
	if err := s.handler.CreateWishlist(ctx, *wishlist); err != nil {
		// Database ignores duplicate emails
		s.logger.Errorf("failed to create wishlist for %s: %v", req.Email, err)
		return nil, pkg.InternalError // return generic error message
	}
	return &emptypb.Empty{}, nil
}

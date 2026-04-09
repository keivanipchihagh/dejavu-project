package api

import (
	"context"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	"google.golang.org/protobuf/types/known/emptypb"
)

// CreateNewsletter creates a new newsletter subscription
func (s *Server) CreateNewsletter(ctx context.Context, req *pb.CreateNewsletterRequest) (*emptypb.Empty, error) {
	if !utils.IsValidEmail(req.Email) {
		return nil, pkg.ErrNewsletterInvalidEmail
	}

	newsletter := models.NewNewsletter(req.Email)
	if err := s.handler.CreateNewsletter(ctx, *newsletter); err != nil {
		// Database ignores duplicate emails
		s.logger.Errorf("failed to create newsletter subscription for %s: %v", req.Email, err)
		return nil, pkg.InternalError // return generic error message
	}
	return &emptypb.Empty{}, nil
}

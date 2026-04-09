package handler

import (
	"context"

	"github.com/dejavu-project/services/artemis/pkg/models"
)

// CreateNewsletter creates a new newsletter subscription
func (h *Handler) CreateNewsletter(ctx context.Context, newsletter models.Newsletter) error {
	return h.newsletterRepo.Create(ctx, newsletter)
}

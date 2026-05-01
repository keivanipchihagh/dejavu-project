package handler

import (
	"context"

	"github.com/dejavu-project/services/artemis/pkg/models"
)

// ListMarkets returns all enabled markets.
func (h *Handler) ListMarkets(ctx context.Context) ([]models.Market, error) {
	return h.marketRepo.List(ctx)
}

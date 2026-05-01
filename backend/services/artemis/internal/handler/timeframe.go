package handler

import (
	"context"

	"github.com/dejavu-project/services/artemis/pkg/models"
)

// ListTimeframes returns all enabled timeframes (1m, 5m, 1h, …).
func (h *Handler) ListTimeframes(ctx context.Context) ([]models.Timeframe, error) {
	return h.timeframeRepo.List(ctx)
}

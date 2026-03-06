package handler

import (
	"context"

	"github.com/dejavu-project/services/artemis/pkg/models"
)

// ListIntervals returns a list of intervals
func (h *Handler) ListIntervals(ctx context.Context) ([]models.Interval, error) {
	return h.intervalRepo.List(ctx)
}

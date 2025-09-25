package handlers

import (
	"context"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
)

// GetOptimization returns an optimization
func (h *Handler) GetOptimization(ctx context.Context, id uuid.UUID) (*models.Optimization, error) {
	return h.optimizationRepo.Get(ctx, id)
}

// ListOptimizations returns a list of optimizations
func (h *Handler) ListOptimizations(ctx context.Context) ([]models.Optimization, error) {
	return h.optimizationRepo.List(ctx)
}

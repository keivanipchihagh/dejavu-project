package handler

import (
	"context"

	"github.com/dejavu-project/services/artemis/pkg/models"
)

// ListSymbols returns a list of symbols
func (h *Handler) ListSymbols(ctx context.Context) ([]models.Symbol, error) {
	return h.symbolRepo.List(ctx)
}

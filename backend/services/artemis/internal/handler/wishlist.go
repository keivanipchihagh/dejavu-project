package handler

import (
	"context"

	"github.com/dejavu-project/services/artemis/pkg/models"
)

// CreateWishlist creates a new wishlist entry
func (h *Handler) CreateWishlist(ctx context.Context, wishlist models.Wishlist) error {
	return h.wishlistRepo.Create(ctx, wishlist)
}

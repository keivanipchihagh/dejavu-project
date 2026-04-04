package handler

import (
	"context"

	"github.com/dejavu-project/services/artemis/pkg/models"
)

// ListBrokers returns a list of brokers
func (h *Handler) ListBrokers(ctx context.Context) ([]models.Broker, error) {
	return h.brokerRepo.List(ctx)
}

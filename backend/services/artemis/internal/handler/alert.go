package handler

import (
	"context"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
)

// CreateAlert creates a new alert under the given user.
func (h *Handler) CreateAlert(ctx context.Context, userId int32, alert models.Alert) (*models.Alert, error) {
	if broker, err := h.brokerRepo.Get(ctx, alert.BrokerId); err != nil {
		h.logger.WithError(err).Error("failed to get broker")
		return nil, err
	} else if broker == nil {
		return nil, pkg.ErrBrokerNotFound
	}

	if market, err := h.marketRepo.Get(ctx, alert.MarketId); err != nil {
		h.logger.WithError(err).Error("failed to get market")
		return nil, err
	} else if market == nil {
		return nil, pkg.ErrMarketNotFound
	}

	if timeframe, err := h.timeframeRepo.Get(ctx, alert.TimeframeId); err != nil {
		h.logger.WithError(err).Error("failed to get timeframe")
		return nil, err
	} else if timeframe == nil {
		return nil, pkg.ErrTimeframeNotFound
	}

	alert.Id = uuid.New()
	alert.UserId = userId
	if err := h.alertRepo.Create(ctx, alert); err != nil {
		h.logger.WithError(err).Error("failed to create alert")
		return nil, err
	}
	return &alert, nil
}

// ListAlerts returns the user's alerts (optionally filtered by active flag).
func (h *Handler) ListAlerts(ctx context.Context, userId int32, active *bool) ([]models.Alert, error) {
	alerts, err := h.alertRepo.List(ctx, userId, active)
	if err != nil {
		h.logger.WithError(err).Error("failed to list alerts")
		return nil, err
	}
	return alerts, nil
}

// GetAlert returns the user's alert by id.
func (h *Handler) GetAlert(ctx context.Context, id uuid.UUID, userId int32) (*models.Alert, error) {
	alert, err := h.alertRepo.Get(ctx, id, userId)
	if err != nil {
		h.logger.WithError(err).Error("failed to get alert")
		return nil, err
	}
	return alert, nil
}

// UpdateAlert updates an existing alert. The alert must already carry
// the right UserId (callers reload the row first to verify ownership).
func (h *Handler) UpdateAlert(ctx context.Context, userId int32, alert models.Alert) (*models.Alert, error) {
	// Make sure the row belongs to this user before overwriting.
	existing, err := h.alertRepo.Get(ctx, alert.Id, userId)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, pkg.ErrAlertNotFound
	}
	alert.UserId = userId
	if err := h.alertRepo.Update(ctx, alert); err != nil {
		h.logger.WithError(err).Error("failed to update alert")
		return nil, err
	}
	return &alert, nil
}

// DeleteAlert deletes the user's alert by id.
func (h *Handler) DeleteAlert(ctx context.Context, id uuid.UUID, userId int32) error {
	if err := h.alertRepo.Delete(ctx, id, userId); err != nil {
		h.logger.WithError(err).Error("failed to delete alert")
		return err
	}
	return nil
}

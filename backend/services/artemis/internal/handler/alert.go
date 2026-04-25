package handler

import (
	"context"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
)

// CreateAlert creates a new alert
func (h *Handler) CreateAlert(ctx context.Context, alert models.Alert) (*models.Alert, error) {
	alert.Id = uuid.New()
	if err := h.alertRepo.Create(ctx, alert); err != nil {
		h.logger.WithError(err).Error("failed to create alert")
		return nil, err
	}
	return &alert, nil
}

// ListAlerts returns all alerts
func (h *Handler) ListAlerts(ctx context.Context, active *bool) ([]models.Alert, error) {
	alerts, err := h.alertRepo.List(ctx, active)
	if err != nil {
		h.logger.WithError(err).Error("failed to list alerts")
		return nil, err
	}
	return alerts, nil
}

// GetAlert returns an alert by id
func (h *Handler) GetAlert(ctx context.Context, id uuid.UUID) (*models.Alert, error) {
	alert, err := h.alertRepo.Get(ctx, id)
	if err != nil {
		h.logger.WithError(err).Error("failed to get alert")
		return nil, err
	}
	return alert, nil
}

// UpdateAlert updates an existing alert
func (h *Handler) UpdateAlert(ctx context.Context, alert models.Alert) (*models.Alert, error) {
	if err := h.alertRepo.Update(ctx, alert); err != nil {
		h.logger.WithError(err).Error("failed to update alert")
		return nil, err
	}
	return &alert, nil
}

// DeleteAlert deletes an alert by id
func (h *Handler) DeleteAlert(ctx context.Context, id uuid.UUID) error {
	if err := h.alertRepo.Delete(ctx, id); err != nil {
		h.logger.WithError(err).Error("failed to delete alert")
		return err
	}
	return nil
}

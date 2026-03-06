package handler

import (
	"context"
	"testing"

	"github.com/dejavu-project/services/artemis/internal/indicators"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

// TestListIndicators tests ListIndicators handler
func (h *Handler) TestListIndicators(t *testing.T) {
	// Setup test suite
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Call the handler
	indicatorsCount := len(indicators.Registry)
	indicators := h.ListIndicators(context.Background())

	// Verify results
	assert.NotNil(t, indicators)
	assert.Equal(t, indicatorsCount, len(indicators))
	for _, indicator := range indicators {
		assert.NotEmpty(t, indicator.Id)
		assert.NotEmpty(t, indicator.Name)
		assert.NotEmpty(t, indicator.Description)
		assert.NotEmpty(t, indicator.Acronym)
		assert.NotEmpty(t, indicator.Category)
		assert.NotEmpty(t, indicator.Tags)
	}
}

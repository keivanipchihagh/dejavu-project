package handler

import (
	"context"
	"testing"

	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

// TestListStrategies tests ListStrategies handler
func (h *Handler) TestListStrategies(t *testing.T) {
	// Setup test suite
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Call the handler
	strategiesCount := len(strategies.Registry)
	strategies := h.ListStrategies(context.Background())

	// Verify results
	assert.NotNil(t, strategies)
	assert.Equal(t, strategiesCount, len(strategies))
	for _, strategy := range strategies {
		assert.NotEmpty(t, strategy.Id)
		assert.NotEmpty(t, strategy.Name)
		assert.NotEmpty(t, strategy.Description)
		assert.NotEmpty(t, strategy.Acronym)
		assert.NotEmpty(t, strategy.Category)
		assert.NotEmpty(t, strategy.Tags)
	}
}

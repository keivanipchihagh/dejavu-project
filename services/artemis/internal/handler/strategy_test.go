package handler

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ListStrategies tests the ListStrategis handler
func TestListStrategies(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return all strategies", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations
		mockStrategis := getMockStrategies()
		ts.indicatorRepo.EXPECT().List(ctx).Return(mockStrategis, nil).Times(1)

		// Call the handler
		strategies, err := ts.handler.ListStrategies(ctx)

		// Verify results
		require.NoError(t, err)
		assert.Len(t, strategies, len(mockStrategis))
	})

	t.Run("should return empty list when no strategies exist", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations - return empty slice
		ts.indicatorRepo.EXPECT().List(ctx).Return([]models.Strategy{}, nil).Times(1)

		// Call the handler
		strategies, err := ts.handler.ListStrategies(ctx)

		// Verify results
		require.NoError(t, err)
		assert.NotNil(t, strategies)
		assert.Len(t, strategies, 0)
		assert.IsType(t, []models.Strategy{}, strategies)
	})
}

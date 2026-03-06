package handler

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestListIndicators tests the ListIndicators handler
func TestListIndicators(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return all indicators", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations
		mockIndicators := getMockIndicators()
		ts.indicatorRepo.EXPECT().List(ctx).Return(mockIndicators, nil).Times(1)

		// Call the handler
		indicators, err := ts.handler.ListIndicators(ctx)

		// Verify results
		require.NoError(t, err)
		assert.Len(t, indicators, len(mockIndicators))
	})

	t.Run("should return empty list when no indicators exist", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations - return empty slice
		ts.indicatorRepo.EXPECT().List(ctx).Return([]models.Indicator{}, nil).Times(1)

		// Call the handler
		indicators, err := ts.handler.ListIndicators(ctx)

		// Verify results
		require.NoError(t, err)
		assert.NotNil(t, indicators)
		assert.Len(t, indicators, 0)
		assert.IsType(t, []models.Indicator{}, indicators)
	})
}

package handler

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestListIntervals tests the ListIntervals handler
func TestListIntervals(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return all intervals", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations
		mockIntervals := getMockIntervals()
		ts.intervalRepo.EXPECT().List(ctx).Return(mockIntervals, nil).Times(1)

		// Call the handler
		intervals, err := ts.handler.ListIntervals(ctx)

		// Verify results
		require.NoError(t, err)
		assert.Len(t, intervals, len(mockIntervals))
	})

	t.Run("should return empty list when no intervals exist", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations - return empty slice
		ts.intervalRepo.EXPECT().List(ctx).Return([]models.Interval{}, nil).Times(1)

		// Call the handler
		intervals, err := ts.handler.ListIntervals(ctx)

		// Verify results
		require.NoError(t, err)
		assert.NotNil(t, intervals)
		assert.Len(t, intervals, 0)
		assert.IsType(t, []models.Interval{}, intervals)
	})
}

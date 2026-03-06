package handler

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestGetBacktest tests the GetBacktest handler
func TestGetBacktest(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return backtest by id", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup test data using helper functions
		testID := uuid.New()
		mockBacktest := getMockBacktest(testID)

		// Setup mock expectations
		ts.backtestRepo.EXPECT().Get(ctx, testID).Return(mockBacktest, nil).Times(1)

		// Call the handler
		backtest, err := ts.handler.GetBacktest(ctx, testID)

		// Verify results
		require.NoError(t, err)
		assert.Equal(t, testID, backtest.Id)
	})
}

// TestListBacktests tests the ListBacktests handler
func TestListBacktests(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return all backtests", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations
		mockBacktests := getMockBacktests()
		ts.backtestRepo.EXPECT().List(ctx).Return(mockBacktests, nil).Times(1)

		// Call the handler
		backtests, err := ts.handler.ListBacktests(ctx)

		// Verify results
		require.NoError(t, err)
		assert.Len(t, backtests, len(mockBacktests))
	})

	t.Run("should return empty list when no backtests exist", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations - return empty slice
		ts.backtestRepo.EXPECT().List(ctx).Return([]models.Backtest{}, nil).Times(1)

		// Call the handler
		backtests, err := ts.handler.ListBacktests(ctx)

		// Verify results
		require.NoError(t, err)
		assert.NotNil(t, backtests)
		assert.Len(t, backtests, 0)
		assert.IsType(t, []models.Backtest{}, backtests)
	})
}

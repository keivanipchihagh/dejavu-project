package handler

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestGetOptimization tests the GetOptimization handler
func TestGetOptimization(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return optimization by id", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup test data using helper functions
		testID := uuid.New()
		mockOptimization := getMockOptimization(testID)

		// Setup mock expectations
		ts.optimizationRepo.EXPECT().Get(ctx, testID).Return(mockOptimization, nil).Times(1)

		// Call the handler
		optimization, err := ts.handler.GetOptimization(ctx, testID)

		// Verify results
		require.NoError(t, err)
		assert.Equal(t, testID, optimization.Id)
	})

	t.Run("should return error when optimization not found", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup test data
		testID := uuid.New()

		// Setup mock expectations
		ts.optimizationRepo.EXPECT().Get(ctx, testID).Return(nil, assert.AnError).Times(1)

		// Call the handler
		optimization, err := ts.handler.GetOptimization(ctx, testID)

		// Verify results
		require.Error(t, err)
		assert.Nil(t, optimization)
	})
}

// TestListOptimizations tests the ListOptimizations handler
func TestListOptimizations(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return all optimizations", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations
		mockOptimizations := getMockOptimizations()
		ts.optimizationRepo.EXPECT().List(ctx).Return(mockOptimizations, nil).Times(1)

		// Call the handler
		optimizations, err := ts.handler.ListOptimizations(ctx)

		// Verify results
		require.NoError(t, err)
		assert.Len(t, optimizations, len(mockOptimizations))
	})

	t.Run("should return empty list when no optimizations exist", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations - return empty slice
		ts.optimizationRepo.EXPECT().List(ctx).Return([]models.Optimization{}, nil).Times(1)

		// Call the handler
		optimizations, err := ts.handler.ListOptimizations(ctx)

		// Verify results
		require.NoError(t, err)
		assert.NotNil(t, optimizations)
		assert.Len(t, optimizations, 0)
		assert.IsType(t, []models.Optimization{}, optimizations)
	})
}

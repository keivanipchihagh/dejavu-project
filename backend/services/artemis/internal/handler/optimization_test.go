package handler

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func getMockOptimization(id uuid.UUID) *models.Optimization {
	return &models.Optimization{Id: id}
}

func getMockOptimizations() []models.Optimization {
	id, _ := uuid.NewUUID()
	return []models.Optimization{
		*getMockOptimization(id),
		*getMockOptimization(id),
		*getMockOptimization(id),
	}
}

func TestGetOptimization(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return optimization by id", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		testID := uuid.New()
		mockOptimization := getMockOptimization(testID)

		ts.optimizationRepo.EXPECT().Get(ctx, testID).Return(mockOptimization, nil).Times(1)

		optimization, err := ts.handler.GetOptimization(ctx, testID)

		require.NoError(t, err)
		assert.Equal(t, testID, optimization.Id)
	})

	t.Run("should return error when optimization not found", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		testID := uuid.New()

		ts.optimizationRepo.EXPECT().Get(ctx, testID).Return(nil, assert.AnError).Times(1)

		optimization, err := ts.handler.GetOptimization(ctx, testID)

		require.Error(t, err)
		assert.Nil(t, optimization)
	})
}

func TestListOptimizations(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return all optimizations", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		mockOptimizations := getMockOptimizations()
		ts.optimizationRepo.EXPECT().List(ctx).Return(mockOptimizations, nil).Times(1)

		optimizations, err := ts.handler.ListOptimizations(ctx)

		require.NoError(t, err)
		assert.Len(t, optimizations, len(mockOptimizations))
	})

	t.Run("should return empty list when no optimizations exist", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		ts.optimizationRepo.EXPECT().List(ctx).Return([]models.Optimization{}, nil).Times(1)

		optimizations, err := ts.handler.ListOptimizations(ctx)

		require.NoError(t, err)
		assert.NotNil(t, optimizations)
		assert.Len(t, optimizations, 0)
		assert.IsType(t, []models.Optimization{}, optimizations)
	})
}

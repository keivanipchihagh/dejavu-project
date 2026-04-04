package handler

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func getMockBacktest(id uuid.UUID) *models.Backtest {
	return &models.Backtest{Id: id}
}

func getMockBacktests() []models.Backtest {
	id, _ := uuid.NewUUID()
	return []models.Backtest{
		*getMockBacktest(id),
		*getMockBacktest(id),
		*getMockBacktest(id),
	}
}

func TestGetBacktest(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return backtest by id", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		testID := uuid.New()
		mockBacktest := getMockBacktest(testID)

		ts.backtestRepo.EXPECT().Get(ctx, testID).Return(mockBacktest, nil).Times(1)

		bt, err := ts.handler.GetBacktest(ctx, testID)

		require.NoError(t, err)
		assert.Equal(t, testID, bt.Id)
	})
}

func TestListBacktests(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return all backtests", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		mockBacktests := getMockBacktests()
		ts.backtestRepo.EXPECT().List(ctx).Return(mockBacktests, nil).Times(1)

		backtests, err := ts.handler.ListBacktests(ctx)

		require.NoError(t, err)
		assert.Len(t, backtests, len(mockBacktests))
	})

	t.Run("should return empty list when no backtests exist", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		ts.backtestRepo.EXPECT().List(ctx).Return([]models.Backtest{}, nil).Times(1)

		backtests, err := ts.handler.ListBacktests(ctx)

		require.NoError(t, err)
		assert.NotNil(t, backtests)
		assert.Len(t, backtests, 0)
		assert.IsType(t, []models.Backtest{}, backtests)
	})
}

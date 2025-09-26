package tests

import (
	"context"
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestListBacktests tests the ListBrokers handler
func TestListBacktests(t *testing.T) {
	ctx := context.Background()

	t.Run("should return all backtests", func(t *testing.T) {

		// Setup mock expectations
		mockBrokers := GetMockBrokers()
		service.BacktestRepo.EXPECT().
			List(ctx).
			Return(mockBrokers, nil).
			Times(1)

		// Call the handler
		brokers, err := service.Handler.ListBacktests(ctx)

		// Verify results
		require.NoError(t, err)
		assert.Len(t, brokers, len(mockBrokers))
	})

	t.Run("should return empty list when no backtests exist", func(t *testing.T) {

		// Setup mock expectations for empty result
		service.BacktestRepo.EXPECT().
			List(ctx).
			Return([]models.Backtest{}, nil).
			Times(1)

		// Call the handler
		brokers, err := service.Handler.ListBacktests(ctx)

		// Verify results
		require.NoError(t, err)
		assert.Empty(t, brokers)
	})
}

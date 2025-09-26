package tests

import (
	"context"
	"testing"

	"github.com/dejavu-project/services/apollo/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestListBrokers tests the ListBrokers handler
func TestListBrokers(t *testing.T) {
	ctx := context.Background()

	t.Run("should return all brokers", func(t *testing.T) {

		// Setup mock expectations
		mockBrokers := GetMockBrokers()
		service.MockBrokerRepo.EXPECT().
			List(ctx).
			Return(mockBrokers, nil).
			Times(1)

		// Call the handler
		brokers, err := service.Handler.ListBrokers(ctx)

		// Verify results
		require.NoError(t, err)
		assert.Len(t, brokers, len(mockBrokers))
	})

	t.Run("should return empty list when no brokers exist", func(t *testing.T) {

		// Setup mock expectations for empty result
		service.MockBrokerRepo.EXPECT().
			List(ctx).
			Return([]models.Broker{}, nil).
			Times(1)

		// Call the handler
		brokers, err := service.Handler.ListBrokers(ctx)

		// Verify results
		require.NoError(t, err)
		assert.Empty(t, brokers)
	})
}

// TestListSymbols tests the ListSymbols handler
func TestListSymbols(t *testing.T) {
	ctx := context.Background()

	t.Run("should return all symbols", func(t *testing.T) {

		// Setup mock expectations
		mockSymbols := GetMockSymbols()
		service.MockSymbolRepo.EXPECT().
			List(ctx).
			Return(mockSymbols, nil).
			Times(1)

		// Call the handler
		symbols, err := service.Handler.ListSymbols(ctx)

		// Verify results
		require.NoError(t, err)
		assert.Len(t, symbols, len(mockSymbols))
	})

	t.Run("should return empty list when no symbols exist", func(t *testing.T) {

		// Setup mock expectations for empty result
		service.MockSymbolRepo.EXPECT().
			List(ctx).
			Return([]models.Symbol{}, nil).
			Times(1)

		// Call the handler
		symbols, err := service.Handler.ListSymbols(ctx)

		// Verify results
		require.NoError(t, err)
		assert.Empty(t, symbols)
	})
}

// TestListIntervals tests the ListSymbols handler
func TestListIntervals(t *testing.T) {
	ctx := context.Background()

	t.Run("should return all intervals", func(t *testing.T) {

		// Setup mock expectations
		mockSymbols := GetMockIntervals()
		service.MockIntervalRepo.EXPECT().
			List(ctx).
			Return(mockSymbols, nil).
			Times(1)

		// Call the handler
		intervals, err := service.Handler.ListIntervals(ctx)

		// Verify results
		require.NoError(t, err)
		assert.Len(t, intervals, len(mockSymbols))
	})

	t.Run("should return empty list when no intervals exist", func(t *testing.T) {

		// Setup mock expectations for empty result
		service.MockIntervalRepo.EXPECT().
			List(ctx).
			Return([]models.Interval{}, nil).
			Times(1)

		// Call the handler
		intervals, err := service.Handler.ListIntervals(ctx)

		// Verify results
		require.NoError(t, err)
		assert.Empty(t, intervals)
	})
}

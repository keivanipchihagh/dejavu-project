package handler

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestListSymbols tests the ListSymbols handler
func TestListSymbols(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return all symbols", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations
		mockSymbols := getMockSymbols()
		ts.symbolRepo.EXPECT().List(ctx).Return(mockSymbols, nil).Times(1)

		// Call the handler
		symbols, err := ts.handler.ListSymbols(ctx)

		// Verify results
		require.NoError(t, err)
		assert.Len(t, symbols, len(mockSymbols))
	})

	t.Run("should return empty list when no symbols exist", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations - return empty slice
		ts.symbolRepo.EXPECT().List(ctx).Return([]models.Symbol{}, nil).Times(1)

		// Call the handler
		symbols, err := ts.handler.ListSymbols(ctx)

		// Verify results
		require.NoError(t, err)
		assert.NotNil(t, symbols)
		assert.Len(t, symbols, 0)
		assert.IsType(t, []models.Symbol{}, symbols)
	})
}

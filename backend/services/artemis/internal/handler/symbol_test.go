package handler

import (
	"math/rand"
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func getMockSymbol(id int32) *models.Symbol {
	return &models.Symbol{Id: id}
}

func getMockSymbols() []models.Symbol {
	id := int32(rand.Int31())
	return []models.Symbol{
		*getMockSymbol(id),
		*getMockSymbol(id),
		*getMockSymbol(id),
	}
}

func TestListSymbols(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return all symbols", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		mockSymbols := getMockSymbols()
		ts.symbolRepo.EXPECT().List(ctx).Return(mockSymbols, nil).Times(1)

		symbols, err := ts.handler.ListSymbols(ctx)

		require.NoError(t, err)
		assert.Len(t, symbols, len(mockSymbols))
	})

	t.Run("should return empty list when no symbols exist", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		ts.symbolRepo.EXPECT().List(ctx).Return([]models.Symbol{}, nil).Times(1)

		symbols, err := ts.handler.ListSymbols(ctx)

		require.NoError(t, err)
		assert.NotNil(t, symbols)
		assert.Len(t, symbols, 0)
		assert.IsType(t, []models.Symbol{}, symbols)
	})
}

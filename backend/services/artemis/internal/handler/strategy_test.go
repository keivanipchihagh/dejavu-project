package handler

import (
	"testing"

	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListStrategies(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return all strategies from registry", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		strategies.InitRegistry()

		result, err := ts.handler.ListStrategies(ctx)

		require.NoError(t, err)
		assert.Greater(t, len(result), 0)

		found := false
		for _, s := range result {
			if s.Acronym == "RSI" {
				found = true
				break
			}
		}
		assert.True(t, found, "RSI strategy should be in the list")
	})
}

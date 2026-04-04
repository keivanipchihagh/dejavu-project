package handler

import (
	"testing"

	"github.com/dejavu-project/services/artemis/internal/indicators"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListIndicators(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return all indicators from registry", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		indicators.InitRegistry()

		result, err := ts.handler.ListIndicators(ctx)

		require.NoError(t, err)
		assert.Greater(t, len(result), 0)
	})
}

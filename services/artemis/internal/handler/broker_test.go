package handler

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestListBrokers tests the ListBrokers handler
func TestListBrokers(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return all brokers", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations
		mockBrokers := getMockBrokers()
		ts.brokerRepo.EXPECT().List(ctx).Return(mockBrokers, nil).Times(1)

		// Call the handler
		brokers, err := ts.handler.ListBrokers(ctx)

		// Verify results
		require.NoError(t, err)
		assert.Len(t, brokers, len(mockBrokers))
	})

	t.Run("should return empty list when no brokers exist", func(t *testing.T) {
		// Setup test suite
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		// Setup mock expectations - return empty slice
		ts.brokerRepo.EXPECT().List(ctx).Return([]models.Broker{}, nil).Times(1)

		// Call the handler
		brokers, err := ts.handler.ListBrokers(ctx)

		// Verify results
		require.NoError(t, err)
		assert.NotNil(t, brokers)
		assert.Len(t, brokers, 0)
		assert.IsType(t, []models.Broker{}, brokers)
	})
}

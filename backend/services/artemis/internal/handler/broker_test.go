package handler

import (
	"math/rand"
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func getMockBroker(id int32) *models.Broker {
	return &models.Broker{Id: id}
}

func getMockBrokers() []models.Broker {
	id := int32(rand.Int31())
	return []models.Broker{
		*getMockBroker(id),
		*getMockBroker(id),
		*getMockBroker(id),
	}
}

func TestListBrokers(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return all brokers", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		mockBrokers := getMockBrokers()
		ts.brokerRepo.EXPECT().List(ctx).Return(mockBrokers, nil).Times(1)

		brokers, err := ts.handler.ListBrokers(ctx)

		require.NoError(t, err)
		assert.Len(t, brokers, len(mockBrokers))
	})

	t.Run("should return empty list when no brokers exist", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		ts.brokerRepo.EXPECT().List(ctx).Return([]models.Broker{}, nil).Times(1)

		brokers, err := ts.handler.ListBrokers(ctx)

		require.NoError(t, err)
		assert.NotNil(t, brokers)
		assert.Len(t, brokers, 0)
		assert.IsType(t, []models.Broker{}, brokers)
	})
}

package handler

import (
	"testing"

	pkgUtils "github.com/dejavu-project/pkg/utils"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func getMockInterval(id string) *models.Interval {
	return &models.Interval{Id: id}
}

func getMockIntervals() []models.Interval {
	id := pkgUtils.RandomString()
	return []models.Interval{
		*getMockInterval(id),
		*getMockInterval(id),
		*getMockInterval(id),
	}
}

func TestListIntervals(t *testing.T) {
	ctx := getTestContext()

	t.Run("should return all intervals", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		mockIntervals := getMockIntervals()
		ts.intervalRepo.EXPECT().List(ctx).Return(mockIntervals, nil).Times(1)

		intervals, err := ts.handler.ListIntervals(ctx)

		require.NoError(t, err)
		assert.Len(t, intervals, len(mockIntervals))
	})

	t.Run("should return empty list when no intervals exist", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		ts.intervalRepo.EXPECT().List(ctx).Return([]models.Interval{}, nil).Times(1)

		intervals, err := ts.handler.ListIntervals(ctx)

		require.NoError(t, err)
		assert.NotNil(t, intervals)
		assert.Len(t, intervals, 0)
		assert.IsType(t, []models.Interval{}, intervals)
	})
}

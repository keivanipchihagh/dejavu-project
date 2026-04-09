package handler

import (
	"errors"
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateNewsletter(t *testing.T) {
	ctx := getTestContext()

	t.Run("should create newsletter subscription successfully", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		newsletter := *models.NewNewsletter("test@example.com")
		ts.newsletterRepo.EXPECT().Create(ctx, newsletter).Return(nil).Times(1)

		err := ts.handler.CreateNewsletter(ctx, newsletter)

		require.NoError(t, err)
	})

	t.Run("should return error when repository fails", func(t *testing.T) {
		ts := setupHandlerTestSuite(t)
		defer ts.teardown()

		newsletter := *models.NewNewsletter("test@example.com")
		expectedErr := errors.New("database error")
		ts.newsletterRepo.EXPECT().Create(ctx, newsletter).Return(expectedErr).Times(1)

		err := ts.handler.CreateNewsletter(ctx, newsletter)

		assert.Error(t, err)
		assert.Equal(t, expectedErr, err)
	})
}

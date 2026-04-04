package repositories

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestWishlistRepositoryImpl_Create(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockWishlistRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		wishlist  models.Wishlist
		setupMock func()
		wantErr   bool
	}{
		{
			name: "successful create",
			wishlist: models.Wishlist{
				Id:        uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				Email:     "user@example.com",
				CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
			},
			setupMock: func() {
				mockRepo.EXPECT().
					Create(ctx, gomock.Any()).
					Return(nil).
					Times(1)
			},
			wantErr: false,
		},
		{
			name: "create with error",
			wishlist: models.Wishlist{
				Id:        uuid.MustParse("550e8400-e29b-41d4-a716-446655440001"),
				Email:     "duplicate@example.com",
				CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
			},
			setupMock: func() {
				mockRepo.EXPECT().
					Create(ctx, gomock.Any()).
					Return(errors.New("database error")).
					Times(1)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			err := mockRepo.Create(ctx, tt.wishlist)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

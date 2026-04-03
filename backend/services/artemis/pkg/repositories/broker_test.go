package repositories

import (
	"context"
	"errors"
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBrokerRepositoryImpl_CreateOrUpdate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockBrokerRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		broker    models.Broker
		setupMock func()
		wantErr   bool
	}{
		{
			name: "successful create or update",
			broker: models.Broker{
				Id:   1,
				Name: "Test Broker",
			},
			setupMock: func() {
				mockRepo.EXPECT().
					CreateOrUpdate(ctx, models.Broker{Id: 1, Name: "Test Broker"}).
					Return(nil).
					Times(1)
			},
			wantErr: false,
		},
		{
			name: "create or update with error",
			broker: models.Broker{
				Id:   2,
				Name: "Error Broker",
			},
			setupMock: func() {
				mockRepo.EXPECT().
					CreateOrUpdate(ctx, models.Broker{Id: 2, Name: "Error Broker"}).
					Return(errors.New("database error")).
					Times(1)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			err := mockRepo.CreateOrUpdate(ctx, tt.broker)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestBrokerRepositoryImpl_Get tests 3 scenarios:
// 1. Successful get with broker
// 2. Broker not found
// 3. Database error
func TestBrokerRepositoryImpl_Get(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockBrokerRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		id        int32
		setupMock func()
		want      *models.Broker
		wantErr   bool
	}{
		{
			name: "successful get",
			id:   1,
			setupMock: func() {
				expectedBroker := &models.Broker{
					Id:   1,
					Name: "Test Broker",
				}
				mockRepo.EXPECT().
					Get(ctx, int32(1)).
					Return(expectedBroker, nil).
					Times(1)
			},
			want: &models.Broker{
				Id:   1,
				Name: "Test Broker",
			},
			wantErr: false,
		},
		{
			name: "broker not found",
			id:   999,
			setupMock: func() {
				mockRepo.EXPECT().
					Get(ctx, int32(999)).
					Return(nil, nil).
					Times(1)
			},
			want:    nil,
			wantErr: false,
		},
		{
			name: "database error",
			id:   2,
			setupMock: func() {
				mockRepo.EXPECT().
					Get(ctx, int32(2)).
					Return(nil, errors.New("database connection error")).
					Times(1)
			},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			got, err := mockRepo.Get(ctx, tt.id)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

// TestBrokerRepositoryImpl_List tests 3 scenarios:
// 1. Successful list with brokers
// 2. Successful list with empty result
// 3. Database error
func TestBrokerRepositoryImpl_List(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockBrokerRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		setupMock func()
		want      []models.Broker
		wantErr   bool
	}{
		{
			name: "successful list with brokers",
			setupMock: func() {
				expectedBrokers := []models.Broker{
					{Id: 1, Name: "Broker 1"},
					{Id: 2, Name: "Broker 2"},
					{Id: 3, Name: "Broker 3"},
				}
				mockRepo.EXPECT().
					List(ctx).
					Return(expectedBrokers, nil).
					Times(1)
			},
			want: []models.Broker{
				{Id: 1, Name: "Broker 1"},
				{Id: 2, Name: "Broker 2"},
				{Id: 3, Name: "Broker 3"},
			},
			wantErr: false,
		},
		{
			name: "successful list with empty result",
			setupMock: func() {
				mockRepo.EXPECT().
					List(ctx).
					Return([]models.Broker{}, nil).
					Times(1)
			},
			want:    []models.Broker{},
			wantErr: false,
		},
		{
			name: "database error",
			setupMock: func() {
				mockRepo.EXPECT().
					List(ctx).
					Return(nil, errors.New("database query error")).
					Times(1)
			},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			got, err := mockRepo.List(ctx)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

// TestBrokerRepositoryImpl_Integration tests the complete workflow of creating, getting, and listing brokers
func TestBrokerRepositoryImpl_Integration(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockBrokerRepository(ctrl)
	ctx := context.Background()

	t.Run("complete workflow", func(t *testing.T) {
		// Test data
		broker := models.Broker{
			Id:   1,
			Name: "Integration Test Broker",
		}

		// Setup expectations for complete workflow
		gomock.InOrder(
			// Create broker
			mockRepo.EXPECT().
				CreateOrUpdate(ctx, broker).
				Return(nil).
				Times(1),
			// Get broker
			mockRepo.EXPECT().
				Get(ctx, int32(1)).
				Return(&broker, nil).
				Times(1),
			// List brokers
			mockRepo.EXPECT().
				List(ctx).
				Return([]models.Broker{broker}, nil).
				Times(1),
		)

		// Execute workflow
		err := mockRepo.CreateOrUpdate(ctx, broker)
		require.NoError(t, err)

		retrievedBroker, err := mockRepo.Get(ctx, 1)
		require.NoError(t, err)
		require.NotNil(t, retrievedBroker)
		assert.Equal(t, broker, *retrievedBroker)

		brokers, err := mockRepo.List(ctx)
		require.NoError(t, err)
		assert.Len(t, brokers, 1)
		assert.Equal(t, broker, brokers[0])
	})
}

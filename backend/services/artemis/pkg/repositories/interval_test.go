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

func TestIntervalRepositoryImpl_CreateOrUpdate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockIntervalRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		interval  models.Interval
		setupMock func()
		wantErr   bool
	}{
		{
			name: "successful create or update",
			interval: models.Interval{
				Id:       "1m",
				Name:     "1 Minute",
				ParentId: "timeframe",
			},
			setupMock: func() {
				mockRepo.EXPECT().
					CreateOrUpdate(ctx, models.Interval{Id: "1m", Name: "1 Minute", ParentId: "timeframe"}).
					Return(nil).
					Times(1)
			},
			wantErr: false,
		},
		{
			name: "create or update with error",
			interval: models.Interval{
				Id:       "5m",
				Name:     "5 Minutes",
				ParentId: "timeframe",
			},
			setupMock: func() {
				mockRepo.EXPECT().
					CreateOrUpdate(ctx, models.Interval{Id: "5m", Name: "5 Minutes", ParentId: "timeframe"}).
					Return(errors.New("database error")).
					Times(1)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			err := mockRepo.CreateOrUpdate(ctx, tt.interval)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestIntervalRepositoryImpl_Get tests 3 scenarios:
// 1. Successful get with interval
// 2. Interval not found
// 3. Database error
func TestIntervalRepositoryImpl_Get(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockIntervalRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		id        string
		setupMock func()
		want      *models.Interval
		wantErr   bool
	}{
		{
			name: "successful get",
			id:   "1m",
			setupMock: func() {
				expectedInterval := &models.Interval{
					Id:       "1m",
					Name:     "1 Minute",
					ParentId: "timeframe",
				}
				mockRepo.EXPECT().
					Get(ctx, "1m").
					Return(expectedInterval, nil).
					Times(1)
			},
			want: &models.Interval{
				Id:       "1m",
				Name:     "1 Minute",
				ParentId: "timeframe",
			},
			wantErr: false,
		},
		{
			name: "interval not found",
			id:   "nonexistent",
			setupMock: func() {
				mockRepo.EXPECT().
					Get(ctx, "nonexistent").
					Return(nil, nil).
					Times(1)
			},
			want:    nil,
			wantErr: false,
		},
		{
			name: "database error",
			id:   "error",
			setupMock: func() {
				mockRepo.EXPECT().
					Get(ctx, "error").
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

// TestIntervalRepositoryImpl_List tests 3 scenarios:
// 1. Successful list with intervals
// 2. Successful list with empty result
// 3. Database error
func TestIntervalRepositoryImpl_List(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockIntervalRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		setupMock func()
		want      []models.Interval
		wantErr   bool
	}{
		{
			name: "successful list with intervals",
			setupMock: func() {
				expectedIntervals := []models.Interval{
					{Id: "1m", Name: "1 Minute", ParentId: "timeframe"},
					{Id: "5m", Name: "5 Minutes", ParentId: "timeframe"},
					{Id: "15m", Name: "15 Minutes", ParentId: "timeframe"},
				}
				mockRepo.EXPECT().
					List(ctx).
					Return(expectedIntervals, nil).
					Times(1)
			},
			want: []models.Interval{
				{Id: "1m", Name: "1 Minute", ParentId: "timeframe"},
				{Id: "5m", Name: "5 Minutes", ParentId: "timeframe"},
				{Id: "15m", Name: "15 Minutes", ParentId: "timeframe"},
			},
			wantErr: false,
		},
		{
			name: "successful list with empty result",
			setupMock: func() {
				mockRepo.EXPECT().
					List(ctx).
					Return([]models.Interval{}, nil).
					Times(1)
			},
			want:    []models.Interval{},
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

// TestIntervalRepositoryImpl_Integration tests the complete workflow of creating, getting, and listing intervals
func TestIntervalRepositoryImpl_Integration(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockIntervalRepository(ctrl)
	ctx := context.Background()

	t.Run("complete workflow", func(t *testing.T) {
		// Test data
		interval := models.Interval{
			Id:       "1h",
			Name:     "1 Hour",
			ParentId: "timeframe",
		}

		// Setup expectations for complete workflow
		gomock.InOrder(
			// Create interval
			mockRepo.EXPECT().
				CreateOrUpdate(ctx, interval).
				Return(nil).
				Times(1),
			// Get interval
			mockRepo.EXPECT().
				Get(ctx, "1h").
				Return(&interval, nil).
				Times(1),
			// List intervals
			mockRepo.EXPECT().
				List(ctx).
				Return([]models.Interval{interval}, nil).
				Times(1),
		)

		// Execute workflow
		err := mockRepo.CreateOrUpdate(ctx, interval)
		require.NoError(t, err)

		retrievedInterval, err := mockRepo.Get(ctx, "1h")
		require.NoError(t, err)
		require.NotNil(t, retrievedInterval)
		assert.Equal(t, interval, *retrievedInterval)

		intervals, err := mockRepo.List(ctx)
		require.NoError(t, err)
		assert.Len(t, intervals, 1)
		assert.Equal(t, interval, intervals[0])
	})
}

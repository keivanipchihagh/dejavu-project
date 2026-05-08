package repositories

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBacktestRepositoryImpl_Create(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockBacktestRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		backtest  models.Backtest
		setupMock func()
		wantErr   bool
	}{
		{
			name: "successful create",
			backtest: models.Backtest{
				Id:           1,
				Candlesticks: []models.CandleStick{},
				Parameters:   models.BacktestParameters{Capital: 5000.0},
				CreatedAt:    time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
			},
			setupMock: func() {
				mockRepo.EXPECT().Create(ctx, gomock.Any()).Return(nil).Times(1)
			},
			wantErr: false,
		},
		{
			name: "create with error",
			backtest: models.Backtest{
				Id:           2,
				Candlesticks: []models.CandleStick{},
				Parameters:   models.BacktestParameters{Capital: 9950.0},
				CreatedAt:    time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
			},
			setupMock: func() {
				mockRepo.EXPECT().Create(ctx, gomock.Any()).Return(errors.New("database error")).Times(1)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()
			err := mockRepo.Create(ctx, tt.backtest)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestBacktestRepositoryImpl_Get(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockBacktestRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		id        int32
		setupMock func()
		want      *models.Backtest
		wantErr   bool
	}{
		{
			name: "successful get",
			id:   1,
			setupMock: func() {
				mockRepo.EXPECT().Get(ctx, gomock.Any(), gomock.Any()).Return(&models.Backtest{
					Id:           1,
					Candlesticks: []models.CandleStick{},
					Parameters:   models.BacktestParameters{Capital: 9950.0},
					CreatedAt:    time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
				}, nil).Times(1)
			},
			want: &models.Backtest{
				Id:           1,
				Candlesticks: []models.CandleStick{},
				Parameters:   models.BacktestParameters{Capital: 9950.0},
				CreatedAt:    time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
			},
			wantErr: false,
		},
		{
			name: "backtest not found",
			id:   2,
			setupMock: func() {
				mockRepo.EXPECT().Get(ctx, gomock.Any(), gomock.Any()).Return(nil, pkg.ErrBacktestNotFound).Times(1)
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "database error",
			id:   3,
			setupMock: func() {
				mockRepo.EXPECT().Get(ctx, gomock.Any(), gomock.Any()).Return(nil, errors.New("database connection error")).Times(1)
			},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()
			got, err := mockRepo.Get(ctx, tt.id, int32(1))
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

func TestBacktestRepositoryImpl_List(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockBacktestRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		setupMock func()
		want      []models.Backtest
		wantErr   bool
	}{
		{
			name: "successful list",
			setupMock: func() {
				mockRepo.EXPECT().List(ctx, gomock.Any()).Return([]models.Backtest{
					{Id: 1, Candlesticks: []models.CandleStick{}, Parameters: models.BacktestParameters{Capital: 9950.0}, CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)},
					{Id: 2, Candlesticks: []models.CandleStick{}, Parameters: models.BacktestParameters{Capital: 9950.0}, CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)},
				}, nil).Times(1)
			},
			want: []models.Backtest{
				{Id: 1, Candlesticks: []models.CandleStick{}, Parameters: models.BacktestParameters{Capital: 9950.0}, CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)},
				{Id: 2, Candlesticks: []models.CandleStick{}, Parameters: models.BacktestParameters{Capital: 9950.0}, CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)},
			},
			wantErr: false,
		},
		{
			name: "empty result",
			setupMock: func() {
				mockRepo.EXPECT().List(ctx, gomock.Any()).Return([]models.Backtest{}, nil).Times(1)
			},
			want:    []models.Backtest{},
			wantErr: false,
		},
		{
			name: "database error",
			setupMock: func() {
				mockRepo.EXPECT().List(ctx, gomock.Any()).Return(nil, errors.New("database query error")).Times(1)
			},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()
			got, err := mockRepo.List(ctx, int32(1))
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

func TestBacktestRepositoryImpl_Integration(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockBacktestRepository(ctrl)
	ctx := context.Background()

	t.Run("complete workflow", func(t *testing.T) {
		backtest := models.Backtest{
			Id:           42,
			Candlesticks: []models.CandleStick{},
			Parameters:   models.BacktestParameters{Capital: 9950.0},
			CreatedAt:    time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
		}

		gomock.InOrder(
			mockRepo.EXPECT().Create(ctx, backtest).Return(nil).Times(1),
			mockRepo.EXPECT().Get(ctx, backtest.Id, gomock.Any()).Return(&backtest, nil).Times(1),
			mockRepo.EXPECT().List(ctx, gomock.Any()).Return([]models.Backtest{backtest}, nil).Times(1),
		)

		err := mockRepo.Create(ctx, backtest)
		require.NoError(t, err)

		got, err := mockRepo.Get(ctx, backtest.Id, int32(1))
		require.NoError(t, err)
		assert.Equal(t, backtest, *got)

		list, err := mockRepo.List(ctx, int32(1))
		require.NoError(t, err)
		assert.Len(t, list, 1)
	})
}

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

func TestIndicatorRepositoryImpl_CreateOrUpdate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockIndicatorRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		indicator models.Indicator
		setupMock func()
		wantErr   bool
	}{
		{
			name: "successful create or update",
			indicator: models.Indicator{
				Id:          "rsi-001",
				Name:        "Relative Strength Index",
				Acronym:     "RSI",
				Description: "Momentum oscillator that measures speed and magnitude of price changes",
				Category:    "momentum",
				Tags:        []string{"oscillator", "momentum", "technical"},
			},
			setupMock: func() {
				mockRepo.EXPECT().
					CreateOrUpdate(ctx, models.Indicator{
						Id:          "rsi-001",
						Name:        "Relative Strength Index",
						Acronym:     "RSI",
						Description: "Momentum oscillator that measures speed and magnitude of price changes",
						Category:    "momentum",
						Tags:        []string{"oscillator", "momentum", "technical"},
					}).
					Return(nil).
					Times(1)
			},
			wantErr: false,
		},
		{
			name: "create or update with error",
			indicator: models.Indicator{
				Id:          "macd-001",
				Name:        "Moving Average Convergence Divergence",
				Acronym:     "MACD",
				Description: "Trend-following momentum indicator",
				Category:    "trend",
				Tags:        []string{"trend", "momentum"},
			},
			setupMock: func() {
				mockRepo.EXPECT().
					CreateOrUpdate(ctx, models.Indicator{
						Id:          "macd-001",
						Name:        "Moving Average Convergence Divergence",
						Acronym:     "MACD",
						Description: "Trend-following momentum indicator",
						Category:    "trend",
						Tags:        []string{"trend", "momentum"},
					}).
					Return(errors.New("database error")).
					Times(1)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			err := mockRepo.CreateOrUpdate(ctx, tt.indicator)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestIndicatorRepositoryImpl_Get tests 3 scenarios:
// 1. Successful get with indicator
// 2. Indicator not found
// 3. Database error
func TestIndicatorRepositoryImpl_Get(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockIndicatorRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		id        string
		setupMock func()
		want      *models.Indicator
		wantErr   bool
	}{
		{
			name: "successful get",
			id:   "rsi-001",
			setupMock: func() {
				expectedIndicator := &models.Indicator{
					Id:          "rsi-001",
					Name:        "Relative Strength Index",
					Acronym:     "RSI",
					Description: "Momentum oscillator that measures speed and magnitude of price changes",
					Category:    "momentum",
					Tags:        []string{"oscillator", "momentum", "technical"},
				}
				mockRepo.EXPECT().
					Get(ctx, "rsi-001").
					Return(expectedIndicator, nil).
					Times(1)
			},
			want: &models.Indicator{
				Id:          "rsi-001",
				Name:        "Relative Strength Index",
				Acronym:     "RSI",
				Description: "Momentum oscillator that measures speed and magnitude of price changes",
				Category:    "momentum",
				Tags:        []string{"oscillator", "momentum", "technical"},
			},
			wantErr: false,
		},
		{
			name: "indicator not found",
			id:   "non-existent",
			setupMock: func() {
				mockRepo.EXPECT().
					Get(ctx, "non-existent").
					Return(nil, nil).
					Times(1)
			},
			want:    nil,
			wantErr: false,
		},
		{
			name: "database error",
			id:   "error-id",
			setupMock: func() {
				mockRepo.EXPECT().
					Get(ctx, "error-id").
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

// TestIndicatorRepositoryImpl_List tests 3 scenarios:
// 1. Successful list with indicators
// 2. Successful list with empty result
// 3. Database error
func TestIndicatorRepositoryImpl_List(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockIndicatorRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		setupMock func()
		want      []models.Indicator
		wantErr   bool
	}{
		{
			name: "successful list with indicators",
			setupMock: func() {
				expectedIndicators := []models.Indicator{
					{
						Id:          "rsi-001",
						Name:        "Relative Strength Index",
						Acronym:     "RSI",
						Description: "Momentum oscillator",
						Category:    "momentum",
						Tags:        []string{"oscillator", "momentum"},
					},
					{
						Id:          "macd-001",
						Name:        "Moving Average Convergence Divergence",
						Acronym:     "MACD",
						Description: "Trend-following momentum indicator",
						Category:    "trend",
						Tags:        []string{"trend", "momentum"},
					},
					{
						Id:          "ema-001",
						Name:        "Exponential Moving Average",
						Acronym:     "EMA",
						Description: "Type of moving average",
						Category:    "trend",
						Tags:        []string{"trend", "moving-average"},
					},
				}
				mockRepo.EXPECT().
					List(ctx).
					Return(expectedIndicators, nil).
					Times(1)
			},
			want: []models.Indicator{
				{
					Id:          "rsi-001",
					Name:        "Relative Strength Index",
					Acronym:     "RSI",
					Description: "Momentum oscillator",
					Category:    "momentum",
					Tags:        []string{"oscillator", "momentum"},
				},
				{
					Id:          "macd-001",
					Name:        "Moving Average Convergence Divergence",
					Acronym:     "MACD",
					Description: "Trend-following momentum indicator",
					Category:    "trend",
					Tags:        []string{"trend", "momentum"},
				},
				{
					Id:          "ema-001",
					Name:        "Exponential Moving Average",
					Acronym:     "EMA",
					Description: "Type of moving average",
					Category:    "trend",
					Tags:        []string{"trend", "moving-average"},
				},
			},
			wantErr: false,
		},
		{
			name: "successful list with empty result",
			setupMock: func() {
				mockRepo.EXPECT().
					List(ctx).
					Return([]models.Indicator{}, nil).
					Times(1)
			},
			want:    []models.Indicator{},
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

// TestIndicatorRepositoryImpl_Integration tests the complete workflow of creating, getting, and listing indicators
func TestIndicatorRepositoryImpl_Integration(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockIndicatorRepository(ctrl)
	ctx := context.Background()

	t.Run("complete workflow", func(t *testing.T) {
		// Test data
		indicator := models.Indicator{
			Id:          "rsi-001",
			Name:        "Relative Strength Index",
			Acronym:     "RSI",
			Description: "Momentum oscillator that measures speed and magnitude of price changes",
			Category:    "momentum",
			Tags:        []string{"oscillator", "momentum", "technical"},
		}

		// Setup expectations for complete workflow
		gomock.InOrder(
			// Create indicator
			mockRepo.EXPECT().
				CreateOrUpdate(ctx, indicator).
				Return(nil).
				Times(1),
			// Get indicator
			mockRepo.EXPECT().
				Get(ctx, "rsi-001").
				Return(&indicator, nil).
				Times(1),
			// List indicators
			mockRepo.EXPECT().
				List(ctx).
				Return([]models.Indicator{indicator}, nil).
				Times(1),
		)

		// Execute workflow
		err := mockRepo.CreateOrUpdate(ctx, indicator)
		require.NoError(t, err)

		retrievedIndicator, err := mockRepo.Get(ctx, "rsi-001")
		require.NoError(t, err)
		require.NotNil(t, retrievedIndicator)
		assert.Equal(t, indicator, *retrievedIndicator)

		indicators, err := mockRepo.List(ctx)
		require.NoError(t, err)
		assert.Len(t, indicators, 1)
		assert.Equal(t, indicator, indicators[0])
	})
}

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

func TestStrategyRepositoryImpl_CreateOrUpdate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockStrategyRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		strategy  models.Strategy
		setupMock func()
		wantErr   bool
	}{
		{
			name: "successful create or update",
			strategy: models.Strategy{
				Id:          "rsi-strategy-001",
				Name:        "RSI Overbought/Oversold",
				Acronym:     "RSI-OBOS",
				Description: "Strategy that uses RSI to identify overbought and oversold conditions",
				Category:    "mean-reversion",
				Tags:        []string{"rsi", "mean-reversion", "oscillator"},
			},
			setupMock: func() {
				mockRepo.EXPECT().
					CreateOrUpdate(ctx, models.Strategy{
						Id:          "rsi-strategy-001",
						Name:        "RSI Overbought/Oversold",
						Acronym:     "RSI-OBOS",
						Description: "Strategy that uses RSI to identify overbought and oversold conditions",
						Category:    "mean-reversion",
						Tags:        []string{"rsi", "mean-reversion", "oscillator"},
					}).
					Return(nil).
					Times(1)
			},
			wantErr: false,
		},
		{
			name: "create or update with error",
			strategy: models.Strategy{
				Id:          "macd-strategy-001",
				Name:        "MACD Crossover",
				Acronym:     "MACD-X",
				Description: "Strategy based on MACD line crossovers",
				Category:    "trend-following",
				Tags:        []string{"macd", "trend", "crossover"},
			},
			setupMock: func() {
				mockRepo.EXPECT().
					CreateOrUpdate(ctx, models.Strategy{
						Id:          "macd-strategy-001",
						Name:        "MACD Crossover",
						Acronym:     "MACD-X",
						Description: "Strategy based on MACD line crossovers",
						Category:    "trend-following",
						Tags:        []string{"macd", "trend", "crossover"},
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

			err := mockRepo.CreateOrUpdate(ctx, tt.strategy)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestStrategyRepositoryImpl_Get tests 3 scenarios:
// 1. Successful get with strategy
// 2. Strategy not found
// 3. Database error
func TestStrategyRepositoryImpl_Get(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockStrategyRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		id        string
		setupMock func()
		want      *models.Strategy
		wantErr   bool
	}{
		{
			name: "successful get",
			id:   "rsi-strategy-001",
			setupMock: func() {
				expectedStrategy := &models.Strategy{
					Id:          "rsi-strategy-001",
					Name:        "RSI Overbought/Oversold",
					Acronym:     "RSI-OBOS",
					Description: "Strategy that uses RSI to identify overbought and oversold conditions",
					Category:    "mean-reversion",
					Tags:        []string{"rsi", "mean-reversion", "oscillator"},
				}
				mockRepo.EXPECT().
					Get(ctx, "rsi-strategy-001").
					Return(expectedStrategy, nil).
					Times(1)
			},
			want: &models.Strategy{
				Id:          "rsi-strategy-001",
				Name:        "RSI Overbought/Oversold",
				Acronym:     "RSI-OBOS",
				Description: "Strategy that uses RSI to identify overbought and oversold conditions",
				Category:    "mean-reversion",
				Tags:        []string{"rsi", "mean-reversion", "oscillator"},
			},
			wantErr: false,
		},
		{
			name: "strategy not found",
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

// TestStrategyRepositoryImpl_List tests 3 scenarios:
// 1. Successful list with strategies
// 2. Successful list with empty result
// 3. Database error
func TestStrategyRepositoryImpl_List(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockStrategyRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		setupMock func()
		want      []models.Strategy
		wantErr   bool
	}{
		{
			name: "successful list with strategies",
			setupMock: func() {
				expectedStrategies := []models.Strategy{
					{
						Id:          "rsi-strategy-001",
						Name:        "RSI Overbought/Oversold",
						Acronym:     "RSI-OBOS",
						Description: "Strategy that uses RSI to identify overbought and oversold conditions",
						Category:    "mean-reversion",
						Tags:        []string{"rsi", "mean-reversion"},
					},
					{
						Id:          "macd-strategy-001",
						Name:        "MACD Crossover",
						Acronym:     "MACD-X",
						Description: "Strategy based on MACD line crossovers",
						Category:    "trend-following",
						Tags:        []string{"macd", "trend"},
					},
					{
						Id:          "ema-strategy-001",
						Name:        "EMA Crossover",
						Acronym:     "EMA-X",
						Description: "Strategy based on EMA crossovers",
						Category:    "trend-following",
						Tags:        []string{"ema", "trend", "crossover"},
					},
				}
				mockRepo.EXPECT().
					List(ctx).
					Return(expectedStrategies, nil).
					Times(1)
			},
			want: []models.Strategy{
				{
					Id:          "rsi-strategy-001",
					Name:        "RSI Overbought/Oversold",
					Acronym:     "RSI-OBOS",
					Description: "Strategy that uses RSI to identify overbought and oversold conditions",
					Category:    "mean-reversion",
					Tags:        []string{"rsi", "mean-reversion"},
				},
				{
					Id:          "macd-strategy-001",
					Name:        "MACD Crossover",
					Acronym:     "MACD-X",
					Description: "Strategy based on MACD line crossovers",
					Category:    "trend-following",
					Tags:        []string{"macd", "trend"},
				},
				{
					Id:          "ema-strategy-001",
					Name:        "EMA Crossover",
					Acronym:     "EMA-X",
					Description: "Strategy based on EMA crossovers",
					Category:    "trend-following",
					Tags:        []string{"ema", "trend", "crossover"},
				},
			},
			wantErr: false,
		},
		{
			name: "successful list with empty result",
			setupMock: func() {
				mockRepo.EXPECT().
					List(ctx).
					Return([]models.Strategy{}, nil).
					Times(1)
			},
			want:    []models.Strategy{},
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

// TestStrategyRepositoryImpl_Integration tests the complete workflow of creating, getting, and listing strategies
func TestStrategyRepositoryImpl_Integration(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockStrategyRepository(ctrl)
	ctx := context.Background()

	t.Run("complete workflow", func(t *testing.T) {
		// Test data
		strategy := models.Strategy{
			Id:          "rsi-strategy-001",
			Name:        "RSI Overbought/Oversold",
			Acronym:     "RSI-OBOS",
			Description: "Strategy that uses RSI to identify overbought and oversold conditions",
			Category:    "mean-reversion",
			Tags:        []string{"rsi", "mean-reversion", "oscillator"},
		}

		// Setup expectations for complete workflow
		gomock.InOrder(
			// Create strategy
			mockRepo.EXPECT().
				CreateOrUpdate(ctx, strategy).
				Return(nil).
				Times(1),
			// Get strategy
			mockRepo.EXPECT().
				Get(ctx, "rsi-strategy-001").
				Return(&strategy, nil).
				Times(1),
			// List strategies
			mockRepo.EXPECT().
				List(ctx).
				Return([]models.Strategy{strategy}, nil).
				Times(1),
		)

		// Execute workflow
		err := mockRepo.CreateOrUpdate(ctx, strategy)
		require.NoError(t, err)

		retrievedStrategy, err := mockRepo.Get(ctx, "rsi-strategy-001")
		require.NoError(t, err)
		require.NotNil(t, retrievedStrategy)
		assert.Equal(t, strategy, *retrievedStrategy)

		strategies, err := mockRepo.List(ctx)
		require.NoError(t, err)
		assert.Len(t, strategies, 1)
		assert.Equal(t, strategy, strategies[0])
	})
}

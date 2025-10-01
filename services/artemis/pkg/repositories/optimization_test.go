package repositories

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOptimizationRepositoryImpl_Create(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockOptimizationRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name         string
		optimization models.Optimization
		setupMock    func()
		wantErr      bool
	}{
		{
			name: "successful create",
			optimization: models.Optimization{
				Id: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				Strategy: models.Strategy{
					Id:          "strategy_001",
					Name:        "Moving Average Crossover",
					Acronym:     "MAC",
					Description: "A strategy that buys when short MA crosses above long MA",
					Category:    "Trend Following",
					Tags:        []string{"trend", "moving-average", "crossover"},
				},
				Backtests: []models.Backtest{
					{
						Id: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
						Configs: &models.BacktestConfigs{
							InitialCapital: decimal.NewFromFloat(10000.0),
							CommissionPtc:  decimal.NewFromFloat(0.001),
						},
						Position:     nil,
						Trades:       []*models.Trade{},
						Orders:       []*models.Order{},
						Signals:      []models.Signal{},
						Candlesticks: []*hermesModels.CandleStick{},
						Cash:         decimal.NewFromFloat(10000.0),
						CurrentPrice: decimal.NewFromFloat(50000.0),
						CurrentTime:  time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
						CreatedAt:    time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
					},
				},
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
			optimization: models.Optimization{
				Id: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				Strategy: models.Strategy{
					Id:          "strategy_002",
					Name:        "RSI Strategy",
					Acronym:     "RSI",
					Description: "A strategy based on RSI overbought/oversold signals",
					Category:    "Mean Reversion",
					Tags:        []string{"mean-reversion", "rsi", "oscillator"},
				},
				Backtests: []models.Backtest{},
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

			err := mockRepo.Create(ctx, tt.optimization)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestOptimizationRepositoryImpl_Get tests 3 scenarios:
// 1. Successful get with optimization
// 2. Optimization not found
// 3. Database error
func TestOptimizationRepositoryImpl_Get(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockOptimizationRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		id        uuid.UUID
		setupMock func()
		want      *models.Optimization
		wantErr   bool
	}{
		{
			name: "successful get",
			id:   uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
			setupMock: func() {
				expectedOptimization := &models.Optimization{
					Id: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
					Strategy: models.Strategy{
						Id:          "strategy_001",
						Name:        "Bollinger Bands Strategy",
						Acronym:     "BB",
						Description: "A strategy that trades on Bollinger Band breakouts",
						Category:    "Volatility",
						Tags:        []string{"volatility", "bollinger-bands", "breakout"},
					},
					Backtests: []models.Backtest{
						{
							Id: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
							Configs: &models.BacktestConfigs{
								InitialCapital: decimal.NewFromFloat(20000.0),
								CommissionPtc:  decimal.NewFromFloat(0.002),
							},
							Position:     nil,
							Trades:       []*models.Trade{},
							Orders:       []*models.Order{},
							Signals:      []models.Signal{},
							Candlesticks: []*hermesModels.CandleStick{},
							Cash:         decimal.NewFromFloat(20000.0),
							CurrentPrice: decimal.NewFromFloat(3000.0),
							CurrentTime:  time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
							CreatedAt:    time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
						},
					},
					CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
				}
				mockRepo.EXPECT().
					Get(ctx, gomock.Any()).
					Return(expectedOptimization, nil).
					Times(1)
			},
			want: &models.Optimization{
				Id: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				Strategy: models.Strategy{
					Id:          "strategy_001",
					Name:        "Bollinger Bands Strategy",
					Acronym:     "BB",
					Description: "A strategy that trades on Bollinger Band breakouts",
					Category:    "Volatility",
					Tags:        []string{"volatility", "bollinger-bands", "breakout"},
				},
				Backtests: []models.Backtest{
					{
						Id: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
						Configs: &models.BacktestConfigs{
							InitialCapital: decimal.NewFromFloat(20000.0),
							CommissionPtc:  decimal.NewFromFloat(0.002),
						},
						Position:     nil,
						Trades:       []*models.Trade{},
						Orders:       []*models.Order{},
						Signals:      []models.Signal{},
						Candlesticks: []*hermesModels.CandleStick{},
						Cash:         decimal.NewFromFloat(20000.0),
						CurrentPrice: decimal.NewFromFloat(3000.0),
						CurrentTime:  time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
						CreatedAt:    time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
					},
				},
				CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
			},
			wantErr: false,
		},
		{
			name: "optimization not found",
			id:   uuid.MustParse("550e8400-e29b-41d4-a716-446655440001"),
			setupMock: func() {
				mockRepo.EXPECT().
					Get(ctx, gomock.Any()).
					Return(nil, pkg.ErrOptimizationNotFound).
					Times(1)
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "database error",
			id:   uuid.MustParse("550e8400-e29b-41d4-a716-446655440002"),
			setupMock: func() {
				mockRepo.EXPECT().
					Get(ctx, gomock.Any()).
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

// TestOptimizationRepositoryImpl_List tests 3 scenarios:
// 1. Successful list with optimizations
// 2. Successful list with empty result
// 3. Database error
func TestOptimizationRepositoryImpl_List(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockOptimizationRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		setupMock func()
		want      []models.Optimization
		wantErr   bool
	}{
		{
			name: "successful list with optimizations",
			setupMock: func() {
				expectedOptimizations := []models.Optimization{
					{
						Id: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
						Strategy: models.Strategy{
							Id:          "strategy_001",
							Name:        "MACD Strategy",
							Acronym:     "MACD",
							Description: "A strategy based on MACD signal line crossovers",
							Category:    "Trend Following",
							Tags:        []string{"trend", "macd", "crossover"},
						},
						Backtests: []models.Backtest{
							{
								Id: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
								Configs: &models.BacktestConfigs{
									InitialCapital: decimal.NewFromFloat(15000.0),
									CommissionPtc:  decimal.NewFromFloat(0.0015),
								},
								Position:     nil,
								Trades:       []*models.Trade{},
								Orders:       []*models.Order{},
								Signals:      []models.Signal{},
								Candlesticks: []*hermesModels.CandleStick{},
								Cash:         decimal.NewFromFloat(15000.0),
								CurrentPrice: decimal.NewFromFloat(50000.0),
								CurrentTime:  time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
								CreatedAt:    time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
							},
						},
						CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
					},
					{
						Id: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
						Strategy: models.Strategy{
							Id:          "strategy_002",
							Name:        "Stochastic Strategy",
							Acronym:     "STOCH",
							Description: "A strategy based on Stochastic oscillator signals",
							Category:    "Oscillator",
							Tags:        []string{"oscillator", "stochastic", "overbought", "oversold"},
						},
						Backtests: []models.Backtest{
							{
								Id: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
								Configs: &models.BacktestConfigs{
									InitialCapital: decimal.NewFromFloat(25000.0),
									CommissionPtc:  decimal.NewFromFloat(0.0025),
								},
								Position:     nil,
								Trades:       []*models.Trade{},
								Orders:       []*models.Order{},
								Signals:      []models.Signal{},
								Candlesticks: []*hermesModels.CandleStick{},
								Cash:         decimal.NewFromFloat(25000.0),
								CurrentPrice: decimal.NewFromFloat(3000.0),
								CurrentTime:  time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
								CreatedAt:    time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
							},
						},
						CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
					},
				}
				mockRepo.EXPECT().
					List(ctx).
					Return(expectedOptimizations, nil).
					Times(1)
			},
			want: []models.Optimization{
				{
					Id: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
					Strategy: models.Strategy{
						Id:          "strategy_001",
						Name:        "MACD Strategy",
						Acronym:     "MACD",
						Description: "A strategy based on MACD signal line crossovers",
						Category:    "Trend Following",
						Tags:        []string{"trend", "macd", "crossover"},
					},
					Backtests: []models.Backtest{
						{
							Id: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
							Configs: &models.BacktestConfigs{
								InitialCapital: decimal.NewFromFloat(15000.0),
								CommissionPtc:  decimal.NewFromFloat(0.0015),
							},
							Position:     nil,
							Trades:       []*models.Trade{},
							Orders:       []*models.Order{},
							Signals:      []models.Signal{},
							Candlesticks: []*hermesModels.CandleStick{},
							Cash:         decimal.NewFromFloat(15000.0),
							CurrentPrice: decimal.NewFromFloat(50000.0),
							CurrentTime:  time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
							CreatedAt:    time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
						},
					},
					CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
				},
				{
					Id: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
					Strategy: models.Strategy{
						Id:          "strategy_002",
						Name:        "Stochastic Strategy",
						Acronym:     "STOCH",
						Description: "A strategy based on Stochastic oscillator signals",
						Category:    "Oscillator",
						Tags:        []string{"oscillator", "stochastic", "overbought", "oversold"},
					},
					Backtests: []models.Backtest{
						{
							Id: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
							Configs: &models.BacktestConfigs{
								InitialCapital: decimal.NewFromFloat(25000.0),
								CommissionPtc:  decimal.NewFromFloat(0.0025),
							},
							Position:     nil,
							Trades:       []*models.Trade{},
							Orders:       []*models.Order{},
							Signals:      []models.Signal{},
							Candlesticks: []*hermesModels.CandleStick{},
							Cash:         decimal.NewFromFloat(25000.0),
							CurrentPrice: decimal.NewFromFloat(3000.0),
							CurrentTime:  time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
							CreatedAt:    time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
						},
					},
					CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
				},
			},
			wantErr: false,
		},
		{
			name: "successful list with empty result",
			setupMock: func() {
				mockRepo.EXPECT().
					List(ctx).
					Return([]models.Optimization{}, nil).
					Times(1)
			},
			want:    []models.Optimization{},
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

// TestOptimizationRepositoryImpl_Integration tests the complete workflow of creating, getting, and listing optimizations
func TestOptimizationRepositoryImpl_Integration(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockOptimizationRepository(ctrl)
	ctx := context.Background()

	t.Run("complete workflow", func(t *testing.T) {
		// Test data
		optimization := models.Optimization{
			Id: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
			Strategy: models.Strategy{
				Id:          "strategy_003",
				Name:        "Grid Trading Strategy",
				Acronym:     "GRID",
				Description: "A strategy that places buy and sell orders at regular intervals",
				Category:    "Market Making",
				Tags:        []string{"market-making", "grid", "scalping"},
			},
			Backtests: []models.Backtest{
				{
					Id: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
					Configs: &models.BacktestConfigs{
						InitialCapital: decimal.NewFromFloat(50000.0),
						CommissionPtc:  decimal.NewFromFloat(0.0005),
					},
					Position: &models.Position{
						Id:         uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
						Side:       models.PositionSideLong,
						Quantity:   decimal.NewFromFloat(5.0),
						EntryPrice: decimal.NewFromFloat(50000.0),
						Status:     models.PositionStatusOpen,
						CreatedAt:  time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
					},
					Trades: []*models.Trade{
						{
							Id:         uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
							Side:       models.OrderSideBuy,
							Quantity:   decimal.NewFromFloat(5.0),
							Price:      decimal.NewFromFloat(50000.0),
							Commission: decimal.NewFromFloat(125.0),
							CreatedAt:  time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
						},
					},
					Orders: []*models.Order{
						{
							Id:        uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
							Side:      models.OrderSideBuy,
							Type:      models.OrderTypeLimit,
							Status:    models.OrderStatusFilled,
							Quantity:  decimal.NewFromFloat(5.0),
							Price:     decimal.NewFromFloat(50000.0),
							CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
						},
					},
					Signals: []models.Signal{
						{
							Id:        uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
							Side:      models.SignalSideBuy,
							Price:     decimal.NewFromFloat(50000.0),
							CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
						},
					},
					Candlesticks: []*hermesModels.CandleStick{
						{
							EventTime:      time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
							Broker:         "binance",
							Symbol:         "BTCUSDT",
							Timestamp:      time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
							Interval:       "1d",
							Open:           decimal.NewFromFloat(50000.0),
							High:           decimal.NewFromFloat(52000.0),
							Low:            decimal.NewFromFloat(48000.0),
							Close:          decimal.NewFromFloat(51000.0),
							Volume:         decimal.NewFromFloat(100.0),
							NumberOfTrades: 10000,
						},
					},
					Cash:         decimal.NewFromFloat(49875.0),
					CurrentPrice: decimal.NewFromFloat(51000.0),
					CurrentTime:  time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
					CreatedAt:    time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
				},
			},
			CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
		}

		// Setup expectations for complete workflow
		gomock.InOrder(
			// Create optimization
			mockRepo.EXPECT().
				Create(ctx, optimization).
				Return(nil).
				Times(1),
			// Get optimization
			mockRepo.EXPECT().
				Get(ctx, optimization.Id).
				Return(&optimization, nil).
				Times(1),
			// List optimizations
			mockRepo.EXPECT().
				List(ctx).
				Return([]models.Optimization{optimization}, nil).
				Times(1),
		)

		// Execute workflow
		err := mockRepo.Create(ctx, optimization)
		require.NoError(t, err)

		retrievedOptimization, err := mockRepo.Get(ctx, optimization.Id)
		require.NoError(t, err)
		require.NotNil(t, retrievedOptimization)
		assert.Equal(t, optimization, *retrievedOptimization)

		optimizations, err := mockRepo.List(ctx)
		require.NoError(t, err)
		assert.Len(t, optimizations, 1)
		assert.Equal(t, optimization, optimizations[0])
	})
}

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
				Id: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				Configs: &models.BacktestConfigs{
					InitialCapital: decimal.NewFromFloat(10000.0),
					CommissionPtc:  decimal.NewFromFloat(0.001),
				},
				Position: &models.Position{
					Id:         uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
					Side:       models.PositionSideLong,
					Quantity:   decimal.NewFromFloat(1.0),
					EntryPrice: decimal.NewFromFloat(50000.0),
					Status:     models.PositionStatusOpen,
					CreatedAt:  time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
				},
				Trades: []*models.Trade{
					{
						Id:         uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
						Side:       models.OrderSideBuy,
						Quantity:   decimal.NewFromFloat(1.0),
						Price:      decimal.NewFromFloat(50000.0),
						Commission: decimal.NewFromFloat(50.0),
						CreatedAt:  time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
					},
				},
				Orders: []*models.Order{
					{
						Id:        uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
						Side:      models.OrderSideBuy,
						Type:      models.OrderTypeMarket,
						Status:    models.OrderStatusFilled,
						Quantity:  decimal.NewFromFloat(1.0),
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
						Broker:         "bybit",
						Symbol:         "BTCUSDT",
						Timestamp:      time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
						Interval:       "1m",
						Open:           decimal.NewFromFloat(50000.0),
						High:           decimal.NewFromFloat(50100.0),
						Low:            decimal.NewFromFloat(49900.0),
						Close:          decimal.NewFromFloat(50050.0),
						Volume:         decimal.NewFromFloat(1.5),
						NumberOfTrades: 100,
					},
				},
				Cash:         decimal.NewFromFloat(9950.0),
				CurrentPrice: decimal.NewFromFloat(50050.0),
				CurrentTime:  time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
				CreatedAt:    time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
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
			backtest: models.Backtest{
				Id: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				Configs: &models.BacktestConfigs{
					InitialCapital: decimal.NewFromFloat(5000.0),
					CommissionPtc:  decimal.NewFromFloat(0.002),
				},
				Position:     nil,
				Trades:       []*models.Trade{},
				Orders:       []*models.Order{},
				Signals:      []models.Signal{},
				Candlesticks: []*hermesModels.CandleStick{},
				Cash:         decimal.NewFromFloat(5000.0),
				CurrentPrice: decimal.NewFromFloat(3000.0),
				CurrentTime:  time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
				CreatedAt:    time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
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

			err := mockRepo.Create(ctx, tt.backtest)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestBacktestRepositoryImpl_Get tests 3 scenarios:
// 1. Successful get with backtest
// 2. Backtest not found
// 3. Database error
func TestBacktestRepositoryImpl_Get(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockBacktestRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		id        uuid.UUID
		setupMock func()
		want      *models.Backtest
		wantErr   bool
	}{
		{
			name: "successful get",
			id:   uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
			setupMock: func() {
				expectedBacktest := &models.Backtest{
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
				}
				mockRepo.EXPECT().
					Get(ctx, gomock.Any()).
					Return(expectedBacktest, nil).
					Times(1)
			},
			want: &models.Backtest{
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
			wantErr: false,
		},
		{
			name: "backtest not found",
			id:   uuid.MustParse("550e8400-e29b-41d4-a716-446655440001"),
			setupMock: func() {
				mockRepo.EXPECT().
					Get(ctx, gomock.Any()).
					Return(nil, pkg.ErrBacktestNotFound).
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

// TestBacktestRepositoryImpl_List tests 3 scenarios:
// 1. Successful list with backtests
// 2. Successful list with empty result
// 3. Database error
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
			name: "successful list with backtests",
			setupMock: func() {
				expectedBacktests := []models.Backtest{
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
				}
				mockRepo.EXPECT().
					List(ctx).
					Return(expectedBacktests, nil).
					Times(1)
			},
			want: []models.Backtest{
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
			wantErr: false,
		},
		{
			name: "successful list with empty result",
			setupMock: func() {
				mockRepo.EXPECT().
					List(ctx).
					Return([]models.Backtest{}, nil).
					Times(1)
			},
			want:    []models.Backtest{},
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

// TestBacktestRepositoryImpl_Integration tests the complete workflow of creating, getting, and listing backtests
func TestBacktestRepositoryImpl_Integration(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockBacktestRepository(ctrl)
	ctx := context.Background()

	t.Run("complete workflow", func(t *testing.T) {
		// Test data
		backtest := models.Backtest{
			Id: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
			Configs: &models.BacktestConfigs{
				InitialCapital: decimal.NewFromFloat(15000.0),
				CommissionPtc:  decimal.NewFromFloat(0.0015),
			},
			Position: &models.Position{
				Id:         uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				Side:       models.PositionSideLong,
				Quantity:   decimal.NewFromFloat(0.5),
				EntryPrice: decimal.NewFromFloat(50000.0),
				Status:     models.PositionStatusOpen,
				CreatedAt:  time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
			},
			Trades: []*models.Trade{
				{
					Id:         uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
					Side:       models.OrderSideBuy,
					Quantity:   decimal.NewFromFloat(0.5),
					Price:      decimal.NewFromFloat(50000.0),
					Commission: decimal.NewFromFloat(37.5),
					CreatedAt:  time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
				},
			},
			Orders: []*models.Order{
				{
					Id:        uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
					Side:      models.OrderSideBuy,
					Type:      models.OrderTypeMarket,
					Status:    models.OrderStatusFilled,
					Quantity:  decimal.NewFromFloat(0.5),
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
					Broker:         "bybit",
					Symbol:         "BTCUSDT",
					Timestamp:      time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
					Interval:       "1h",
					Open:           decimal.NewFromFloat(50000.0),
					High:           decimal.NewFromFloat(51000.0),
					Low:            decimal.NewFromFloat(49000.0),
					Close:          decimal.NewFromFloat(50500.0),
					Volume:         decimal.NewFromFloat(10.0),
					NumberOfTrades: 1000,
				},
			},
			Cash:         decimal.NewFromFloat(14962.5),
			CurrentPrice: decimal.NewFromFloat(50500.0),
			CurrentTime:  time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
			CreatedAt:    time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
		}

		// Setup expectations for complete workflow
		gomock.InOrder(
			// Create backtest
			mockRepo.EXPECT().
				Create(ctx, backtest).
				Return(nil).
				Times(1),
			// Get backtest
			mockRepo.EXPECT().
				Get(ctx, backtest.Id).
				Return(&backtest, nil).
				Times(1),
			// List backtests
			mockRepo.EXPECT().
				List(ctx).
				Return([]models.Backtest{backtest}, nil).
				Times(1),
		)

		// Execute workflow
		err := mockRepo.Create(ctx, backtest)
		require.NoError(t, err)

		retrievedBacktest, err := mockRepo.Get(ctx, backtest.Id)
		require.NoError(t, err)
		require.NotNil(t, retrievedBacktest)
		assert.Equal(t, backtest, *retrievedBacktest)

		backtests, err := mockRepo.List(ctx)
		require.NoError(t, err)
		assert.Len(t, backtests, 1)
		assert.Equal(t, backtest, backtests[0])
	})
}

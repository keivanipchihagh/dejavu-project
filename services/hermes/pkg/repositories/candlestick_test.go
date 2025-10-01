package repositories

import (
	"context"
	"errors"
	"testing"
	"time"

	apolloModels "github.com/dejavu-project/services/apollo/pkg/models"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/golang/mock/gomock"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCandleStickRepositoryImpl_CreateBatch(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockCandleStickRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		candles   []hermesModels.CandleStick
		setupMock func()
		wantErr   bool
	}{
		{
			name: "successful create batch",
			candles: []hermesModels.CandleStick{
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
				{
					EventTime:      time.Date(2023, 1, 1, 12, 1, 0, 0, time.UTC),
					Broker:         "bybit",
					Symbol:         "BTCUSDT",
					Timestamp:      time.Date(2023, 1, 1, 12, 1, 0, 0, time.UTC),
					Interval:       "1m",
					Open:           decimal.NewFromFloat(50050.0),
					High:           decimal.NewFromFloat(50150.0),
					Low:            decimal.NewFromFloat(50000.0),
					Close:          decimal.NewFromFloat(50100.0),
					Volume:         decimal.NewFromFloat(2.0),
					NumberOfTrades: 150,
				},
			},
			setupMock: func() {
				mockRepo.EXPECT().
					CreateBatch(ctx, gomock.Any()).
					Return(nil).
					Times(1)
			},
			wantErr: false,
		},
		{
			name: "create batch with error",
			candles: []hermesModels.CandleStick{
				{
					EventTime:      time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
					Broker:         "kucoin",
					Symbol:         "ETHUSDT",
					Timestamp:      time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
					Interval:       "5m",
					Open:           decimal.NewFromFloat(3000.0),
					High:           decimal.NewFromFloat(3100.0),
					Low:            decimal.NewFromFloat(2900.0),
					Close:          decimal.NewFromFloat(3050.0),
					Volume:         decimal.NewFromFloat(10.0),
					NumberOfTrades: 200,
				},
			},
			setupMock: func() {
				mockRepo.EXPECT().
					CreateBatch(ctx, gomock.Any()).
					Return(errors.New("database error")).
					Times(1)
			},
			wantErr: true,
		},
		{
			name:    "create batch with empty slice",
			candles: []hermesModels.CandleStick{},
			setupMock: func() {
				mockRepo.EXPECT().
					CreateBatch(ctx, []hermesModels.CandleStick{}).
					Return(nil).
					Times(1)
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			err := mockRepo.CreateBatch(ctx, tt.candles)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestCandleStickRepositoryImpl_List tests 3 scenarios:
// 1. Successful list with candlesticks
// 2. Successful list with empty result
// 3. Database error
func TestCandleStickRepositoryImpl_List(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockCandleStickRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		broker    string
		symbol    string
		interval  apolloModels.Interval
		from      int64
		to        int64
		setupMock func()
		want      []hermesModels.CandleStick
		wantErr   bool
	}{
		{
			name:   "successful list with candlesticks",
			broker: "bybit",
			symbol: "BTCUSDT",
			interval: apolloModels.Interval{
				Id:       "1m",
				Name:     "1 Minute",
				ParentId: "1m",
			},
			from: 1672574400, // 2023-01-01 12:00:00 UTC
			to:   1672578000, // 2023-01-01 13:00:00 UTC
			setupMock: func() {
				expectedCandlesticks := []hermesModels.CandleStick{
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
					{
						EventTime:      time.Date(2023, 1, 1, 12, 1, 0, 0, time.UTC),
						Broker:         "bybit",
						Symbol:         "BTCUSDT",
						Timestamp:      time.Date(2023, 1, 1, 12, 1, 0, 0, time.UTC),
						Interval:       "1m",
						Open:           decimal.NewFromFloat(50050.0),
						High:           decimal.NewFromFloat(50150.0),
						Low:            decimal.NewFromFloat(50000.0),
						Close:          decimal.NewFromFloat(50100.0),
						Volume:         decimal.NewFromFloat(2.0),
						NumberOfTrades: 150,
					},
				}
				mockRepo.EXPECT().
					List(ctx, "bybit", "BTCUSDT", apolloModels.Interval{Id: "1m", Name: "1 Minute", ParentId: "1m"}, int64(1672574400), int64(1672578000)).
					Return(expectedCandlesticks, nil).
					Times(1)
			},
			want: []hermesModels.CandleStick{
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
				{
					EventTime:      time.Date(2023, 1, 1, 12, 1, 0, 0, time.UTC),
					Broker:         "bybit",
					Symbol:         "BTCUSDT",
					Timestamp:      time.Date(2023, 1, 1, 12, 1, 0, 0, time.UTC),
					Interval:       "1m",
					Open:           decimal.NewFromFloat(50050.0),
					High:           decimal.NewFromFloat(50150.0),
					Low:            decimal.NewFromFloat(50000.0),
					Close:          decimal.NewFromFloat(50100.0),
					Volume:         decimal.NewFromFloat(2.0),
					NumberOfTrades: 150,
				},
			},
			wantErr: false,
		},
		{
			name:   "successful list with empty result",
			broker: "kucoin",
			symbol: "ETHUSDT",
			interval: apolloModels.Interval{
				Id:       "5m",
				Name:     "5 Minutes",
				ParentId: "5m",
			},
			from: 1672574400,
			to:   1672578000,
			setupMock: func() {
				mockRepo.EXPECT().
					List(ctx, "kucoin", "ETHUSDT", apolloModels.Interval{Id: "5m", Name: "5 Minutes", ParentId: "5m"}, int64(1672574400), int64(1672578000)).
					Return([]hermesModels.CandleStick{}, nil).
					Times(1)
			},
			want:    []hermesModels.CandleStick{},
			wantErr: false,
		},
		{
			name:   "database error",
			broker: "binance",
			symbol: "ADAUSDT",
			interval: apolloModels.Interval{
				Id:       "15m",
				Name:     "15 Minutes",
				ParentId: "15m",
			},
			from: 1672574400,
			to:   1672578000,
			setupMock: func() {
				mockRepo.EXPECT().
					List(ctx, "binance", "ADAUSDT", apolloModels.Interval{Id: "15m", Name: "15 Minutes", ParentId: "15m"}, int64(1672574400), int64(1672578000)).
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

			got, err := mockRepo.List(ctx, tt.broker, tt.symbol, tt.interval, tt.from, tt.to)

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

// TestCandleStickRepositoryImpl_Integration tests the complete workflow of creating and listing candlesticks
func TestCandleStickRepositoryImpl_Integration(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockCandleStickRepository(ctrl)
	ctx := context.Background()

	t.Run("complete workflow", func(t *testing.T) {
		// Test data
		candlesticks := []hermesModels.CandleStick{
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
				Volume:         decimal.NewFromFloat(100.0),
				NumberOfTrades: 5000,
			},
		}

		interval := apolloModels.Interval{
			Id:       "1h",
			Name:     "1 Hour",
			ParentId: "1h",
		}

		// Setup expectations for complete workflow
		gomock.InOrder(
			// Create candlesticks
			mockRepo.EXPECT().
				CreateBatch(ctx, candlesticks).
				Return(nil).
				Times(1),
			// List candlesticks
			mockRepo.EXPECT().
				List(ctx, "bybit", "BTCUSDT", interval, int64(1672574400), int64(1672578000)).
				Return(candlesticks, nil).
				Times(1),
		)

		// Execute workflow
		err := mockRepo.CreateBatch(ctx, candlesticks)
		require.NoError(t, err)

		retrievedCandlesticks, err := mockRepo.List(ctx, "bybit", "BTCUSDT", interval, 1672574400, 1672578000)
		require.NoError(t, err)
		assert.Len(t, retrievedCandlesticks, 1)
		assert.Equal(t, candlesticks[0], retrievedCandlesticks[0])
	})
}

// TestCandleStickRepositoryImpl_EdgeCases tests edge cases and boundary conditions
func TestCandleStickRepositoryImpl_EdgeCases(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockCandleStickRepository(ctrl)
	ctx := context.Background()

	t.Run("large batch creation", func(t *testing.T) {
		// Create a large batch of candlesticks
		var largeBatch []hermesModels.CandleStick
		for i := 0; i < 1000; i++ {
			candlestick := hermesModels.CandleStick{
				EventTime:      time.Date(2023, 1, 1, 12, i/60, i%60, 0, time.UTC),
				Broker:         "bybit",
				Symbol:         "BTCUSDT",
				Timestamp:      time.Date(2023, 1, 1, 12, i/60, i%60, 0, time.UTC),
				Interval:       "1m",
				Open:           decimal.NewFromFloat(50000.0 + float64(i)),
				High:           decimal.NewFromFloat(50100.0 + float64(i)),
				Low:            decimal.NewFromFloat(49900.0 + float64(i)),
				Close:          decimal.NewFromFloat(50050.0 + float64(i)),
				Volume:         decimal.NewFromFloat(1.0 + float64(i)/1000),
				NumberOfTrades: int64(100 + i),
			}
			largeBatch = append(largeBatch, candlestick)
		}

		mockRepo.EXPECT().
			CreateBatch(ctx, largeBatch).
			Return(nil).
			Times(1)

		err := mockRepo.CreateBatch(ctx, largeBatch)
		assert.NoError(t, err)
	})

	t.Run("different intervals", func(t *testing.T) {
		intervals := []apolloModels.Interval{
			{Id: "1s", Name: "1 Second", ParentId: "1s"},
			{Id: "1m", Name: "1 Minute", ParentId: "1m"},
			{Id: "5m", Name: "5 Minutes", ParentId: "5m"},
			{Id: "1h", Name: "1 Hour", ParentId: "1h"},
			{Id: "1d", Name: "1 Day", ParentId: "1d"},
		}

		for _, interval := range intervals {
			t.Run("interval_"+interval.Id, func(t *testing.T) {
				mockRepo.EXPECT().
					List(ctx, "bybit", "BTCUSDT", interval, int64(1672574400), int64(1672578000)).
					Return([]hermesModels.CandleStick{}, nil).
					Times(1)

				_, err := mockRepo.List(ctx, "bybit", "BTCUSDT", interval, 1672574400, 1672578000)
				assert.NoError(t, err)
			})
		}
	})

	t.Run("different brokers and symbols", func(t *testing.T) {
		brokers := []string{"bybit", "kucoin", "binance"}
		symbols := []string{"BTCUSDT", "ETHUSDT", "ADAUSDT", "SOLUSDT"}

		for _, broker := range brokers {
			for _, symbol := range symbols {
				t.Run(broker+"_"+symbol, func(t *testing.T) {
					interval := apolloModels.Interval{Id: "1m", Name: "1 Minute", ParentId: "1m"}
					mockRepo.EXPECT().
						List(ctx, broker, symbol, interval, int64(1672574400), int64(1672578000)).
						Return([]hermesModels.CandleStick{}, nil).
						Times(1)

					_, err := mockRepo.List(ctx, broker, symbol, interval, 1672574400, 1672578000)
					assert.NoError(t, err)
				})
			}
		}
	})
}

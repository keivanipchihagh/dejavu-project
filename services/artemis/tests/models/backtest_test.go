package tests

import (
	"testing"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestNewBacktest(t *testing.T) {
	tests := []struct {
		name     string
		config   *models.BacktestConfigs
		validate func(t *testing.T, bt *models.Backtest)
	}{
		{
			name: "valid config with initial capital",
			config: &models.BacktestConfigs{
				InitialCapital: decimal.NewFromInt(10000),
				CommissionPtc:  decimal.NewFromFloat(0.001),
			},
			validate: func(t *testing.T, bt *models.Backtest) {
				assert.NotEqual(t, uuid.Nil, bt.Id)
				assert.Equal(t, decimal.NewFromInt(10000), bt.Configs.InitialCapital)
				assert.Equal(t, decimal.NewFromFloat(0.001), bt.Configs.CommissionPtc)
				assert.Equal(t, decimal.NewFromInt(10000), bt.Cash)
				assert.Nil(t, bt.Position)
				assert.Empty(t, bt.Trades)
				assert.Empty(t, bt.Orders)
				assert.Empty(t, bt.Signals)
				assert.Empty(t, bt.Candlesticks)
				assert.Equal(t, decimal.Zero, bt.CurrentPrice)
				assert.False(t, bt.CreatedAt.IsZero())
				assert.False(t, bt.CurrentTime.IsZero())
			},
		},
		{
			name: "zero initial capital",
			config: &models.BacktestConfigs{
				InitialCapital: decimal.Zero,
				CommissionPtc:  decimal.NewFromFloat(0.001),
			},
			validate: func(t *testing.T, bt *models.Backtest) {
				assert.Equal(t, decimal.Zero, bt.Cash)
				assert.Equal(t, decimal.Zero, bt.Configs.InitialCapital)
			},
		},
		{
			name: "high commission rate",
			config: &models.BacktestConfigs{
				InitialCapital: decimal.NewFromInt(5000),
				CommissionPtc:  decimal.NewFromFloat(0.05), // 5% commission
			},
			validate: func(t *testing.T, bt *models.Backtest) {
				assert.Equal(t, decimal.NewFromFloat(0.05), bt.Configs.CommissionPtc)
				assert.Equal(t, decimal.NewFromInt(5000), bt.Cash)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bt := models.NewBacktest(tt.config)
			assert.NotNil(t, bt)
			tt.validate(t, bt)
		})
	}
}

func TestBacktest_GetCash(t *testing.T) {
	config := &models.BacktestConfigs{
		InitialCapital: decimal.NewFromInt(10000),
		CommissionPtc:  decimal.NewFromFloat(0.001),
	}
	bt := models.NewBacktest(config)

	// Test initial cash
	cash := bt.GetCash()
	assert.Equal(t, decimal.NewFromInt(10000), cash)

	// Test that GetCash returns the current cash balance
	bt.Cash = decimal.NewFromInt(5000)
	cash = bt.GetCash()
	assert.Equal(t, decimal.NewFromInt(5000), cash)
}

func TestBacktest_AddCash(t *testing.T) {
	tests := []struct {
		name          string
		initialCash   decimal.Decimal
		amountToAdd   decimal.Decimal
		expectedCash  decimal.Decimal
		expectedError bool
	}{
		{
			name:          "add positive amount",
			initialCash:   decimal.NewFromInt(1000),
			amountToAdd:   decimal.NewFromInt(500),
			expectedCash:  decimal.NewFromInt(1500),
			expectedError: false,
		},
		{
			name:          "add zero amount",
			initialCash:   decimal.NewFromInt(1000),
			amountToAdd:   decimal.Zero,
			expectedCash:  decimal.NewFromInt(1000),
			expectedError: false,
		},
		{
			name:          "add negative amount",
			initialCash:   decimal.NewFromInt(1000),
			amountToAdd:   decimal.NewFromInt(-500),
			expectedCash:  decimal.NewFromInt(1000), // Should remain unchanged
			expectedError: true,
		},
		{
			name:          "add decimal amount",
			initialCash:   decimal.NewFromInt(1000),
			amountToAdd:   decimal.NewFromFloat(123.45),
			expectedCash:  decimal.NewFromFloat(1123.45),
			expectedError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &models.BacktestConfigs{
				InitialCapital: tt.initialCash,
				CommissionPtc:  decimal.NewFromFloat(0.001),
			}
			bt := models.NewBacktest(config)

			err := bt.AddCash(tt.amountToAdd)

			if tt.expectedError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "cannot add negative amount")
			} else {
				assert.NoError(t, err)
			}

			assert.True(t, tt.expectedCash.Equal(bt.GetCash()))
		})
	}
}

func TestBacktest_DeductCash(t *testing.T) {
	tests := []struct {
		name           string
		initialCash    decimal.Decimal
		amountToDeduct decimal.Decimal
		expectedCash   decimal.Decimal
		expectedError  bool
		errorContains  string
	}{
		{
			name:           "deduct valid amount",
			initialCash:    decimal.NewFromInt(1000),
			amountToDeduct: decimal.NewFromInt(300),
			expectedCash:   decimal.NewFromInt(700),
			expectedError:  false,
		},
		{
			name:           "deduct all cash",
			initialCash:    decimal.NewFromInt(1000),
			amountToDeduct: decimal.NewFromInt(1000),
			expectedCash:   decimal.Zero,
			expectedError:  false,
		},
		{
			name:           "deduct zero amount",
			initialCash:    decimal.NewFromInt(1000),
			amountToDeduct: decimal.Zero,
			expectedCash:   decimal.NewFromInt(1000),
			expectedError:  false,
		},
		{
			name:           "deduct negative amount",
			initialCash:    decimal.NewFromInt(1000),
			amountToDeduct: decimal.NewFromInt(-100),
			expectedCash:   decimal.NewFromInt(1000), // Should remain unchanged
			expectedError:  true,
			errorContains:  "cannot deduct negative amount",
		},
		{
			name:           "insufficient cash",
			initialCash:    decimal.NewFromInt(1000),
			amountToDeduct: decimal.NewFromInt(1500),
			expectedCash:   decimal.NewFromInt(1000), // Should remain unchanged
			expectedError:  true,
			errorContains:  "insufficient cash",
		},
		{
			name:           "deduct decimal amount",
			initialCash:    decimal.NewFromFloat(1000.50),
			amountToDeduct: decimal.NewFromFloat(123.25),
			expectedCash:   decimal.NewFromFloat(877.25),
			expectedError:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &models.BacktestConfigs{
				InitialCapital: tt.initialCash,
				CommissionPtc:  decimal.NewFromFloat(0.001),
			}
			bt := models.NewBacktest(config)

			err := bt.DeductCash(tt.amountToDeduct)

			if tt.expectedError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorContains)
			} else {
				assert.NoError(t, err)
			}

			assert.True(t, tt.expectedCash.Equal(bt.GetCash()))
		})
	}
}

func TestBacktest_CashOperations(t *testing.T) {
	config := &models.BacktestConfigs{
		InitialCapital: decimal.NewFromInt(1000),
		CommissionPtc:  decimal.NewFromFloat(0.001),
	}
	bt := models.NewBacktest(config)

	// Test multiple operations in sequence
	err := bt.AddCash(decimal.NewFromInt(500))
	assert.NoError(t, err)
	assert.True(t, decimal.NewFromInt(1500).Equal(bt.GetCash()))

	err = bt.DeductCash(decimal.NewFromInt(200))
	assert.NoError(t, err)
	assert.True(t, decimal.NewFromInt(1300).Equal(bt.GetCash()))

	err = bt.AddCash(decimal.NewFromInt(100))
	assert.NoError(t, err)
	assert.True(t, decimal.NewFromInt(1400).Equal(bt.GetCash()))

	err = bt.DeductCash(decimal.NewFromInt(400))
	assert.NoError(t, err)
	assert.True(t, decimal.NewFromInt(1000).Equal(bt.GetCash()))
}

func TestBacktest_BasicStructure(t *testing.T) {
	config := &models.BacktestConfigs{
		InitialCapital: decimal.NewFromInt(10000),
		CommissionPtc:  decimal.NewFromFloat(0.001),
	}
	bt := models.NewBacktest(config)

	// Test initial structure
	assert.NotNil(t, bt.Configs)
	assert.Nil(t, bt.Position)
	assert.Empty(t, bt.Trades)
	assert.Empty(t, bt.Orders)
	assert.Empty(t, bt.Signals)
	assert.Empty(t, bt.Candlesticks)
	assert.Equal(t, decimal.Zero, bt.CurrentPrice)

	// Test that we can set current price and time
	bt.CurrentPrice = decimal.NewFromInt(100)
	assert.Equal(t, decimal.NewFromInt(100), bt.CurrentPrice)
}

func TestBacktestConfigs(t *testing.T) {
	tests := []struct {
		name   string
		config *models.BacktestConfigs
	}{
		{
			name: "normal config",
			config: &models.BacktestConfigs{
				InitialCapital: decimal.NewFromInt(10000),
				CommissionPtc:  decimal.NewFromFloat(0.001),
			},
		},
		{
			name: "zero values",
			config: &models.BacktestConfigs{
				InitialCapital: decimal.Zero,
				CommissionPtc:  decimal.Zero,
			},
		},
		{
			name: "high commission",
			config: &models.BacktestConfigs{
				InitialCapital: decimal.NewFromInt(1000),
				CommissionPtc:  decimal.NewFromFloat(0.05),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bt := models.NewBacktest(tt.config)
			assert.NotNil(t, bt)
			assert.Equal(t, tt.config.InitialCapital, bt.Configs.InitialCapital)
			assert.Equal(t, tt.config.CommissionPtc, bt.Configs.CommissionPtc)
			assert.Equal(t, tt.config.InitialCapital, bt.Cash)
		})
	}
}

func TestBacktest_TotalValue(t *testing.T) {
	tests := []struct {
		name          string
		initialCash   decimal.Decimal
		position      *models.Position
		currentPrice  decimal.Decimal
		expectedValue decimal.Decimal
	}{
		{
			name:          "cash only - no position",
			initialCash:   decimal.NewFromInt(10000),
			position:      nil,
			currentPrice:  decimal.NewFromInt(100),
			expectedValue: decimal.NewFromInt(10000),
		},
		{
			name:        "cash with open long position",
			initialCash: decimal.NewFromInt(5000),
			position: &models.Position{
				Id:         uuid.New(),
				Side:       models.PositionSideLong,
				Quantity:   decimal.NewFromInt(10),
				EntryPrice: decimal.NewFromInt(50),
				Status:     models.PositionStatusOpen,
				CreatedAt:  time.Now(),
			},
			currentPrice:  decimal.NewFromInt(60),
			expectedValue: decimal.NewFromInt(5600), // 5000 cash + (10 * 60) position value
		},
		{
			name:        "cash with open short position",
			initialCash: decimal.NewFromInt(8000),
			position: &models.Position{
				Id:         uuid.New(),
				Side:       models.PositionSideShort,
				Quantity:   decimal.NewFromInt(20),
				EntryPrice: decimal.NewFromInt(100),
				Status:     models.PositionStatusOpen,
				CreatedAt:  time.Now(),
			},
			currentPrice:  decimal.NewFromInt(90),
			expectedValue: decimal.NewFromInt(6200), // 8000 cash - (20 * 90) short exposure
		},
		{
			name:        "cash with closed position",
			initialCash: decimal.NewFromInt(12000),
			position: &models.Position{
				Id:         uuid.New(),
				Side:       models.PositionSideLong,
				Quantity:   decimal.NewFromInt(5),
				EntryPrice: decimal.NewFromInt(200),
				Status:     models.PositionStatusClosed,
				CreatedAt:  time.Now(),
			},
			currentPrice:  decimal.NewFromInt(250),
			expectedValue: decimal.NewFromInt(12000), // Only cash, closed position not counted
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &models.BacktestConfigs{
				InitialCapital: tt.initialCash,
				CommissionPtc:  decimal.NewFromFloat(0.001),
			}
			bt := models.NewBacktest(config)
			bt.Position = tt.position
			bt.CurrentPrice = tt.currentPrice

			totalValue := bt.TotalValue()
			assert.True(t, tt.expectedValue.Equal(totalValue),
				"Expected %s, got %s", tt.expectedValue.String(), totalValue.String())
		})
	}
}

func TestBacktest_TotalPnL(t *testing.T) {
	tests := []struct {
		name        string
		setup       func(*models.Backtest)
		expectedPnL decimal.Decimal
	}{
		{
			name: "no trades - zero PnL",
			setup: func(bt *models.Backtest) {
				// No trades, no position changes
			},
			expectedPnL: decimal.Zero,
		},
		{
			name: "profitable trades with commissions",
			setup: func(bt *models.Backtest) {
				// Add some trades
				trade1, _ := models.NewTrade(models.OrderSideBuy, decimal.NewFromInt(10), decimal.NewFromInt(50), decimal.NewFromFloat(5), time.Now())
				trade2, _ := models.NewTrade(models.OrderSideSell, decimal.NewFromInt(10), decimal.NewFromInt(60), decimal.NewFromFloat(6), time.Now())
				bt.Trades = []*models.Trade{trade1, trade2}

				// Simulate the cash changes from trades
				bt.Cash = decimal.NewFromInt(10000).Sub(decimal.NewFromInt(500)).Add(decimal.NewFromInt(600)).Sub(decimal.NewFromFloat(11)) // initial - buy + sell - commissions
			},
			expectedPnL: decimal.NewFromInt(89), // (600-500) profit - 11 total commissions
		},
		{
			name: "loss with open position",
			setup: func(bt *models.Backtest) {
				// Add a losing trade
				trade1, _ := models.NewTrade(models.OrderSideBuy, decimal.NewFromInt(5), decimal.NewFromInt(100), decimal.NewFromFloat(5), time.Now())
				bt.Trades = []*models.Trade{trade1}

				// Open position at loss
				bt.Position = &models.Position{
					Id:         uuid.New(),
					Side:       models.PositionSideLong,
					Quantity:   decimal.NewFromInt(5),
					EntryPrice: decimal.NewFromInt(100),
					Status:     models.PositionStatusOpen,
					CreatedAt:  time.Now(),
				}
				bt.CurrentPrice = decimal.NewFromInt(80) // Position at loss
				bt.Cash = decimal.NewFromInt(9495)       // 10000 - 500 - 5 commission
			},
			expectedPnL: decimal.NewFromInt(-105), // (5*80 + 9495) - 10000 - 5 commission = -105
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &models.BacktestConfigs{
				InitialCapital: decimal.NewFromInt(10000),
				CommissionPtc:  decimal.NewFromFloat(0.001),
			}
			bt := models.NewBacktest(config)
			tt.setup(bt)

			totalPnL := bt.TotalPnL()
			assert.True(t, tt.expectedPnL.Equal(totalPnL),
				"Expected PnL %s, got %s", tt.expectedPnL.String(), totalPnL.String())
		})
	}
}

func TestBacktest_MaxDrawDown(t *testing.T) {
	tests := []struct {
		name             string
		setup            func(*models.Backtest)
		expectedDrawdown decimal.Decimal
	}{
		{
			name: "no trades - zero drawdown",
			setup: func(bt *models.Backtest) {
				// No trades
			},
			expectedDrawdown: decimal.Zero,
		},
		{
			name: "profitable trades only - no drawdown",
			setup: func(bt *models.Backtest) {
				// Only profitable trades
				trade1, _ := models.NewTrade(models.OrderSideBuy, decimal.NewFromInt(10), decimal.NewFromInt(50), decimal.NewFromFloat(5), time.Now())
				trade2, _ := models.NewTrade(models.OrderSideSell, decimal.NewFromInt(10), decimal.NewFromInt(60), decimal.NewFromFloat(6), time.Now())
				bt.Trades = []*models.Trade{trade1, trade2}
				bt.Cash = decimal.NewFromInt(10089) // Profitable scenario
			},
			expectedDrawdown: decimal.NewFromInt(5), // Temporary drawdown during buy trade
		},
		{
			name: "losing trades - drawdown calculated",
			setup: func(bt *models.Backtest) {
				// Sequence: Buy at 100, price drops to 80, then recovers to 90
				trade1, _ := models.NewTrade(models.OrderSideBuy, decimal.NewFromInt(10), decimal.NewFromInt(100), decimal.NewFromFloat(10), time.Now())
				bt.Trades = []*models.Trade{trade1}

				// Current position at 90 (better than 80 but still below entry)
				bt.Position = &models.Position{
					Id:         uuid.New(),
					Side:       models.PositionSideLong,
					Quantity:   decimal.NewFromInt(10),
					EntryPrice: decimal.NewFromInt(100),
					Status:     models.PositionStatusOpen,
					CreatedAt:  time.Now(),
				}
				bt.CurrentPrice = decimal.NewFromInt(90)
				bt.Cash = decimal.NewFromInt(8990) // 10000 - 1000 - 10 commission
			},
			expectedDrawdown: decimal.NewFromInt(110), // Peak was initial 10000, current total is 8990 + 900 = 9890, drawdown = 110
		},
		{
			name: "multiple trades with varying drawdowns",
			setup: func(bt *models.Backtest) {
				// Simulate a sequence that creates drawdown
				trade1, _ := models.NewTrade(models.OrderSideBuy, decimal.NewFromInt(20), decimal.NewFromInt(50), decimal.NewFromFloat(10), time.Now().Add(-3*time.Hour))
				trade2, _ := models.NewTrade(models.OrderSideSell, decimal.NewFromInt(10), decimal.NewFromInt(40), decimal.NewFromFloat(4), time.Now().Add(-2*time.Hour))
				trade3, _ := models.NewTrade(models.OrderSideSell, decimal.NewFromInt(10), decimal.NewFromInt(45), decimal.NewFromFloat(4.5), time.Now().Add(-1*time.Hour))
				bt.Trades = []*models.Trade{trade1, trade2, trade3}
				bt.Cash = decimal.NewFromInt(9831) // 10000 - 1000 + 400 + 450 - 18.5 commissions
			},
			expectedDrawdown: decimal.NewFromInt(214), // The maximum drawdown during the sequence
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &models.BacktestConfigs{
				InitialCapital: decimal.NewFromInt(10000),
				CommissionPtc:  decimal.NewFromFloat(0.001),
			}
			bt := models.NewBacktest(config)
			tt.setup(bt)

			maxDrawdown := bt.MaxDrawdown()
			assert.True(t, tt.expectedDrawdown.Equal(maxDrawdown),
				"Expected drawdown %s, got %s", tt.expectedDrawdown.String(), maxDrawdown.String())
		})
	}
}

func TestBacktest_AverageTradeReturn(t *testing.T) {
	tests := []struct {
		name     string
		setup    func(bt *models.Backtest)
		expected decimal.Decimal
	}{
		{
			name: "no trades",
			setup: func(bt *models.Backtest) {
				// No trades added
			},
			expected: decimal.Zero,
		},
		{
			name: "single profitable trade pair",
			setup: func(bt *models.Backtest) {
				// Buy at 100, sell at 110 (10% return)
				trade1, _ := models.NewTrade(models.OrderSideBuy, decimal.NewFromInt(10), decimal.NewFromInt(100), decimal.NewFromFloat(1), time.Now().Add(-1*time.Hour))
				trade2, _ := models.NewTrade(models.OrderSideSell, decimal.NewFromInt(10), decimal.NewFromInt(110), decimal.NewFromFloat(1.1), time.Now())
				bt.Trades = []*models.Trade{trade1, trade2}
			},
			expected: decimal.NewFromFloat(0.1), // 10% return
		},
		{
			name: "single losing trade pair",
			setup: func(bt *models.Backtest) {
				// Buy at 100, sell at 90 (-10% return)
				trade1, _ := models.NewTrade(models.OrderSideBuy, decimal.NewFromInt(10), decimal.NewFromInt(100), decimal.NewFromFloat(1), time.Now().Add(-1*time.Hour))
				trade2, _ := models.NewTrade(models.OrderSideSell, decimal.NewFromInt(10), decimal.NewFromInt(90), decimal.NewFromFloat(0.9), time.Now())
				bt.Trades = []*models.Trade{trade1, trade2}
			},
			expected: decimal.NewFromFloat(-0.1), // -10% return
		},
		{
			name: "multiple trade pairs",
			setup: func(bt *models.Backtest) {
				// Trade 1: Buy at 100, sell at 110 (10% return)
				trade1, _ := models.NewTrade(models.OrderSideBuy, decimal.NewFromInt(10), decimal.NewFromInt(100), decimal.NewFromFloat(1), time.Now().Add(-2*time.Hour))
				trade2, _ := models.NewTrade(models.OrderSideSell, decimal.NewFromInt(10), decimal.NewFromInt(110), decimal.NewFromFloat(1.1), time.Now().Add(-1*time.Hour))
				// Trade 2: Buy at 200, sell at 180 (-10% return)
				trade3, _ := models.NewTrade(models.OrderSideBuy, decimal.NewFromInt(5), decimal.NewFromInt(200), decimal.NewFromFloat(1), time.Now().Add(-30*time.Minute))
				trade4, _ := models.NewTrade(models.OrderSideSell, decimal.NewFromInt(5), decimal.NewFromInt(180), decimal.NewFromFloat(0.9), time.Now())
				bt.Trades = []*models.Trade{trade1, trade2, trade3, trade4}
			},
			expected: decimal.Zero, // (10% + (-10%)) / 2 = 0%
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &models.BacktestConfigs{
				InitialCapital: decimal.NewFromInt(10000),
				CommissionPtc:  decimal.NewFromFloat(0.001),
			}
			bt := models.NewBacktest(config)
			tt.setup(bt)

			avgReturn := bt.AverageTradeReturn()
			assert.True(t, tt.expected.Equal(avgReturn),
				"Expected average return %s, got %s", tt.expected.String(), avgReturn.String())
		})
	}
}

func TestBacktest_WinRate(t *testing.T) {
	tests := []struct {
		name     string
		setup    func(bt *models.Backtest)
		expected decimal.Decimal
	}{
		{
			name: "no trades",
			setup: func(bt *models.Backtest) {
				// No trades added
			},
			expected: decimal.Zero,
		},
		{
			name: "all profitable trades",
			setup: func(bt *models.Backtest) {
				// Two profitable trades
				trade1, _ := models.NewTrade(models.OrderSideBuy, decimal.NewFromInt(10), decimal.NewFromInt(100), decimal.NewFromFloat(1), time.Now().Add(-2*time.Hour))
				trade2, _ := models.NewTrade(models.OrderSideSell, decimal.NewFromInt(10), decimal.NewFromInt(110), decimal.NewFromFloat(1.1), time.Now().Add(-1*time.Hour))
				trade3, _ := models.NewTrade(models.OrderSideBuy, decimal.NewFromInt(5), decimal.NewFromInt(200), decimal.NewFromFloat(1), time.Now().Add(-30*time.Minute))
				trade4, _ := models.NewTrade(models.OrderSideSell, decimal.NewFromInt(5), decimal.NewFromInt(220), decimal.NewFromFloat(1.1), time.Now())
				bt.Trades = []*models.Trade{trade1, trade2, trade3, trade4}
			},
			expected: decimal.NewFromInt(1), // 100% win rate
		},
		{
			name: "all losing trades",
			setup: func(bt *models.Backtest) {
				// Two losing trades
				trade1, _ := models.NewTrade(models.OrderSideBuy, decimal.NewFromInt(10), decimal.NewFromInt(100), decimal.NewFromFloat(1), time.Now().Add(-2*time.Hour))
				trade2, _ := models.NewTrade(models.OrderSideSell, decimal.NewFromInt(10), decimal.NewFromInt(90), decimal.NewFromFloat(0.9), time.Now().Add(-1*time.Hour))
				trade3, _ := models.NewTrade(models.OrderSideBuy, decimal.NewFromInt(5), decimal.NewFromInt(200), decimal.NewFromFloat(1), time.Now().Add(-30*time.Minute))
				trade4, _ := models.NewTrade(models.OrderSideSell, decimal.NewFromInt(5), decimal.NewFromInt(180), decimal.NewFromFloat(0.9), time.Now())
				bt.Trades = []*models.Trade{trade1, trade2, trade3, trade4}
			},
			expected: decimal.Zero, // 0% win rate
		},
		{
			name: "mixed trades",
			setup: func(bt *models.Backtest) {
				// One profitable, one losing trade
				trade1, _ := models.NewTrade(models.OrderSideBuy, decimal.NewFromInt(10), decimal.NewFromInt(100), decimal.NewFromFloat(1), time.Now().Add(-2*time.Hour))
				trade2, _ := models.NewTrade(models.OrderSideSell, decimal.NewFromInt(10), decimal.NewFromInt(110), decimal.NewFromFloat(1.1), time.Now().Add(-1*time.Hour))
				trade3, _ := models.NewTrade(models.OrderSideBuy, decimal.NewFromInt(5), decimal.NewFromInt(200), decimal.NewFromFloat(1), time.Now().Add(-30*time.Minute))
				trade4, _ := models.NewTrade(models.OrderSideSell, decimal.NewFromInt(5), decimal.NewFromInt(180), decimal.NewFromFloat(0.9), time.Now())
				bt.Trades = []*models.Trade{trade1, trade2, trade3, trade4}
			},
			expected: decimal.NewFromFloat(0.5), // 50% win rate
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &models.BacktestConfigs{
				InitialCapital: decimal.NewFromInt(10000),
				CommissionPtc:  decimal.NewFromFloat(0.001),
			}
			bt := models.NewBacktest(config)
			tt.setup(bt)

			winRate := bt.WinRate()
			assert.True(t, tt.expected.Equal(winRate),
				"Expected win rate %s, got %s", tt.expected.String(), winRate.String())
		})
	}
}

func TestBacktest_ProfitFactor(t *testing.T) {
	tests := []struct {
		name     string
		setup    func(bt *models.Backtest)
		expected decimal.Decimal
	}{
		{
			name: "no trades",
			setup: func(bt *models.Backtest) {
				// No trades added
			},
			expected: decimal.Zero,
		},
		{
			name: "only profitable trades",
			setup: func(bt *models.Backtest) {
				// Two profitable trades
				trade1, _ := models.NewTrade(models.OrderSideBuy, decimal.NewFromInt(10), decimal.NewFromInt(100), decimal.NewFromFloat(1), time.Now().Add(-2*time.Hour))
				trade2, _ := models.NewTrade(models.OrderSideSell, decimal.NewFromInt(10), decimal.NewFromInt(110), decimal.NewFromFloat(1.1), time.Now().Add(-1*time.Hour))
				trade3, _ := models.NewTrade(models.OrderSideBuy, decimal.NewFromInt(5), decimal.NewFromInt(200), decimal.NewFromFloat(1), time.Now().Add(-30*time.Minute))
				trade4, _ := models.NewTrade(models.OrderSideSell, decimal.NewFromInt(5), decimal.NewFromInt(220), decimal.NewFromFloat(1.1), time.Now())
				bt.Trades = []*models.Trade{trade1, trade2, trade3, trade4}
			},
			expected: decimal.NewFromInt(999), // High profit factor when no losses
		},
		{
			name: "only losing trades",
			setup: func(bt *models.Backtest) {
				// Two losing trades
				trade1, _ := models.NewTrade(models.OrderSideBuy, decimal.NewFromInt(10), decimal.NewFromInt(100), decimal.NewFromFloat(1), time.Now().Add(-2*time.Hour))
				trade2, _ := models.NewTrade(models.OrderSideSell, decimal.NewFromInt(10), decimal.NewFromInt(90), decimal.NewFromFloat(0.9), time.Now().Add(-1*time.Hour))
				trade3, _ := models.NewTrade(models.OrderSideBuy, decimal.NewFromInt(5), decimal.NewFromInt(200), decimal.NewFromFloat(1), time.Now().Add(-30*time.Minute))
				trade4, _ := models.NewTrade(models.OrderSideSell, decimal.NewFromInt(5), decimal.NewFromInt(180), decimal.NewFromFloat(0.9), time.Now())
				bt.Trades = []*models.Trade{trade1, trade2, trade3, trade4}
			},
			expected: decimal.Zero, // 0 profit factor when no profits
		},
		{
			name: "mixed trades - profitable overall",
			setup: func(bt *models.Backtest) {
				// One profitable (10% return), one losing (-5% return)
				trade1, _ := models.NewTrade(models.OrderSideBuy, decimal.NewFromInt(10), decimal.NewFromInt(100), decimal.NewFromFloat(1), time.Now().Add(-2*time.Hour))
				trade2, _ := models.NewTrade(models.OrderSideSell, decimal.NewFromInt(10), decimal.NewFromInt(110), decimal.NewFromFloat(1.1), time.Now().Add(-1*time.Hour))
				trade3, _ := models.NewTrade(models.OrderSideBuy, decimal.NewFromInt(10), decimal.NewFromInt(200), decimal.NewFromFloat(2), time.Now().Add(-30*time.Minute))
				trade4, _ := models.NewTrade(models.OrderSideSell, decimal.NewFromInt(10), decimal.NewFromInt(190), decimal.NewFromFloat(1.9), time.Now())
				bt.Trades = []*models.Trade{trade1, trade2, trade3, trade4}
			},
			expected: decimal.NewFromFloat(2.0), // 10% / 5% = 2.0
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &models.BacktestConfigs{
				InitialCapital: decimal.NewFromInt(10000),
				CommissionPtc:  decimal.NewFromFloat(0.001),
			}
			bt := models.NewBacktest(config)
			tt.setup(bt)

			profitFactor := bt.ProfitFactor()
			assert.True(t, tt.expected.Equal(profitFactor),
				"Expected profit factor %s, got %s", tt.expected.String(), profitFactor.String())
		})
	}
}

func TestBacktest_TotalReturn(t *testing.T) {
	tests := []struct {
		name     string
		setup    func(bt *models.Backtest)
		expected decimal.Decimal
	}{
		{
			name: "no trades - zero return",
			setup: func(bt *models.Backtest) {
				// No trades, cash equals initial capital
			},
			expected: decimal.Zero,
		},
		{
			name: "profitable scenario",
			setup: func(bt *models.Backtest) {
				// Buy at 100, sell at 110, with commission
				trade1, _ := models.NewTrade(models.OrderSideBuy, decimal.NewFromInt(10), decimal.NewFromInt(100), decimal.NewFromFloat(1), time.Now().Add(-1*time.Hour))
				trade2, _ := models.NewTrade(models.OrderSideSell, decimal.NewFromInt(10), decimal.NewFromInt(110), decimal.NewFromFloat(1.1), time.Now())
				bt.Trades = []*models.Trade{trade1, trade2}
				// Cash = 10000 - 1000 - 1 + 1100 - 1.1 = 10097.9
				bt.Cash = decimal.NewFromFloat(10097.9)
			},
			expected: decimal.NewFromFloat(0.979), // (10097.9 - 10000) / 10000 * 100 = 0.979%
		},
		{
			name: "losing scenario",
			setup: func(bt *models.Backtest) {
				// Buy at 100, sell at 90, with commission
				trade1, _ := models.NewTrade(models.OrderSideBuy, decimal.NewFromInt(10), decimal.NewFromInt(100), decimal.NewFromFloat(1), time.Now().Add(-1*time.Hour))
				trade2, _ := models.NewTrade(models.OrderSideSell, decimal.NewFromInt(10), decimal.NewFromInt(90), decimal.NewFromFloat(0.9), time.Now())
				bt.Trades = []*models.Trade{trade1, trade2}
				// Cash = 10000 - 1000 - 1 + 900 - 0.9 = 9898.1
				bt.Cash = decimal.NewFromFloat(9898.1)
			},
			expected: decimal.NewFromFloat(-1.019), // (9898.1 - 10000) / 10000 * 100 = -1.019%
		},
		{
			name: "zero initial capital",
			setup: func(bt *models.Backtest) {
				bt.Configs.InitialCapital = decimal.Zero
			},
			expected: decimal.Zero,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &models.BacktestConfigs{
				InitialCapital: decimal.NewFromInt(10000),
				CommissionPtc:  decimal.NewFromFloat(0.001),
			}
			bt := models.NewBacktest(config)
			tt.setup(bt)

			totalReturn := bt.TotalReturn()
			assert.True(t, tt.expected.Equal(totalReturn),
				"Expected total return %s, got %s", tt.expected.String(), totalReturn.String())
		})
	}
}

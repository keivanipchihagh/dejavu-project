package backtest

import (
	"testing"
	"time"

	"github.com/dejavu-project/services/athena/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewBacktest(t *testing.T) {
	config := &BacktestConfig{
		InitialCapital:  10000,
		Commission:      0.1,
		Slippage:        0.05,
		MaxPositionSize: 10,
		StartDate:       time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:         time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC),
		StrategyName:    "Test Strategy",
		Symbol:          "BTC/USD",
	}

	backtest := NewBacktest(config)

	assert.NotNil(t, backtest)
	assert.Equal(t, config, backtest.config)
	assert.Equal(t, 10000.0, backtest.portfolio.Cash)
	assert.Equal(t, 10000.0, backtest.peak)
	assert.Equal(t, config.StartDate, backtest.currentDate)
	assert.Empty(t, backtest.positions)
	assert.Empty(t, backtest.trades)
	assert.Empty(t, backtest.orders)
	assert.Empty(t, backtest.signals)
}

func TestAddSignal(t *testing.T) {
	config := &BacktestConfig{
		InitialCapital:  10000,
		Commission:      0.1,
		Slippage:        0.05,
		MaxPositionSize: 10,
		StartDate:       time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:         time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC),
		StrategyName:    "Test Strategy",
		Symbol:          "BTC/USD",
	}

	backtest := NewBacktest(config)

	signal := models.NewSignal("strategy1", "BTC/USD", models.SignalTypeBuy, 50000)
	backtest.AddSignal(signal)

	assert.Len(t, backtest.signals, 1)
	assert.Equal(t, signal, backtest.signals[0])
}

func TestSetCurrentPrice(t *testing.T) {
	config := &BacktestConfig{
		InitialCapital:  10000,
		Commission:      0.1,
		Slippage:        0.05,
		MaxPositionSize: 10,
		StartDate:       time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:         time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC),
		StrategyName:    "Test Strategy",
		Symbol:          "BTC/USD",
	}

	backtest := NewBacktest(config)

	// Create a position first
	signal := models.NewSignal("strategy1", "BTC/USD", models.SignalTypeBuy, 50000)
	position := models.NewPosition("BTC/USD", models.PositionSideLong, 1, 50000, *signal)
	backtest.positions["BTC/USD"] = position

	// Set current price
	backtest.SetCurrentPrice(51000)

	assert.Equal(t, 51000.0, backtest.currentPrice)
	assert.Equal(t, 51000.0, position.CurrentPrice)
}

func TestCalculatePositionSize(t *testing.T) {
	config := &BacktestConfig{
		InitialCapital:  10000,
		Commission:      0.1,
		Slippage:        0.05,
		MaxPositionSize: 10, // 10% of capital
		StartDate:       time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:         time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC),
		StrategyName:    "Test Strategy",
		Symbol:          "BTC/USD",
	}

	backtest := NewBacktest(config)

	// Calculate position size for $50,000 price
	positionSize := backtest.calculatePositionSize(50000)

	// Expected: 10% of $10,000 = $1,000 / $50,000 = 0.02 BTC
	expectedSize := 1000.0 / 50000.0
	assert.Equal(t, expectedSize, positionSize)
}

func TestExecuteTrade(t *testing.T) {
	config := &BacktestConfig{
		InitialCapital:  10000,
		Commission:      0.1,  // 0.1%
		Slippage:        0.05, // 0.05%
		MaxPositionSize: 10,
		StartDate:       time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:         time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC),
		StrategyName:    "Test Strategy",
		Symbol:          "BTC/USD",
	}

	backtest := NewBacktest(config)

	signal := models.NewSignal("strategy1", "BTC/USD", models.SignalTypeBuy, 50000)
	order := models.NewOrder("BTC/USD", models.OrderSideBuy, models.OrderTypeMarket, 0.1, 50000, *signal)

	trade := backtest.executeTrade(order, 0.1, 50000)

	assert.NotNil(t, trade)
	assert.Equal(t, "BTC/USD", trade.Symbol)
	assert.Equal(t, models.OrderSideBuy, trade.Side)
	assert.Equal(t, 0.1, trade.Quantity)

	// Check slippage application for buy order
	expectedPrice := 50000 * (1 + 0.05/100) // 50000 * 1.0005 = 50025
	assert.Equal(t, expectedPrice, trade.Price)

	// Check commission calculation
	expectedCommission := 0.1 * expectedPrice * 0.1 / 100
	assert.Equal(t, expectedCommission, trade.Commission)
}

func TestOpenPosition(t *testing.T) {
	config := &BacktestConfig{
		InitialCapital:  10000,
		Commission:      0.1,
		Slippage:        0.05,
		MaxPositionSize: 10,
		StartDate:       time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:         time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC),
		StrategyName:    "Test Strategy",
		Symbol:          "BTC/USD",
	}

	backtest := NewBacktest(config)

	signal := models.NewSignal("strategy1", "BTC/USD", models.SignalTypeBuy, 50000)

	err := backtest.openPosition(signal, models.PositionSideLong)

	assert.NoError(t, err)
	assert.Len(t, backtest.positions, 1)
	assert.Len(t, backtest.trades, 1)
	assert.Len(t, backtest.orders, 1)

	position := backtest.positions["BTC/USD"]
	assert.Equal(t, models.PositionSideLong, position.Side)
	assert.False(t, position.IsClosed())
}

func TestClosePosition(t *testing.T) {
	config := &BacktestConfig{
		InitialCapital:  10000,
		Commission:      0.1,
		Slippage:        0.05,
		MaxPositionSize: 10,
		StartDate:       time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:         time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC),
		StrategyName:    "Test Strategy",
		Symbol:          "BTC/USD",
	}

	backtest := NewBacktest(config)

	// Create a position
	signal := models.NewSignal("strategy1", "BTC/USD", models.SignalTypeBuy, 50000)
	position := models.NewPosition("BTC/USD", models.PositionSideLong, 1, 50000, *signal)
	backtest.positions["BTC/USD"] = position

	// Set current price higher for profit
	backtest.SetCurrentPrice(51000)

	err := backtest.closePosition(position)

	assert.NoError(t, err)
	assert.True(t, position.IsClosed())
	assert.Len(t, backtest.trades, 1)
	assert.Len(t, backtest.orders, 1)
	assert.Equal(t, 1, backtest.totalTrades)
	assert.Equal(t, 1, backtest.winningTrades)
	assert.True(t, backtest.totalPnL > 0)
}

func TestProcessSignal(t *testing.T) {
	config := &BacktestConfig{
		InitialCapital:  10000,
		Commission:      0.1,
		Slippage:        0.05,
		MaxPositionSize: 10,
		StartDate:       time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:         time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC),
		StrategyName:    "Test Strategy",
		Symbol:          "BTC/USD",
	}

	backtest := NewBacktest(config)

	// Test buy signal
	buySignal := models.NewSignal("strategy1", "BTC/USD", models.SignalTypeBuy, 50000)
	buySignal.Timestamp = time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	backtest.SetCurrentDate(buySignal.Timestamp)
	backtest.SetCurrentPrice(buySignal.Price)

	err := backtest.processSignal(buySignal)

	assert.NoError(t, err)
	assert.Len(t, backtest.positions, 1)
	assert.Len(t, backtest.trades, 1)

	position := backtest.positions["BTC/USD"]
	assert.Equal(t, models.PositionSideLong, position.Side)
	assert.False(t, position.IsClosed())

	// Test sell signal (should close long position and open short)
	sellSignal := models.NewSignal("strategy1", "BTC/USD", models.SignalTypeSell, 51000)
	sellSignal.Timestamp = time.Date(2023, 1, 2, 0, 0, 0, 0, time.UTC)
	backtest.SetCurrentDate(sellSignal.Timestamp)
	backtest.SetCurrentPrice(sellSignal.Price)

	err = backtest.processSignal(sellSignal)

	assert.NoError(t, err)
	assert.Len(t, backtest.trades, 2) // Opening and closing trades
	assert.Equal(t, models.PositionSideShort, position.Side)
	assert.False(t, position.IsClosed())
}

func TestProcessHoldSignal(t *testing.T) {
	config := &BacktestConfig{
		InitialCapital:  10000,
		Commission:      0.1,
		Slippage:        0.05,
		MaxPositionSize: 10,
		StartDate:       time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:         time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC),
		StrategyName:    "Test Strategy",
		Symbol:          "BTC/USD",
	}

	backtest := NewBacktest(config)

	holdSignal := models.NewSignal("strategy1", "BTC/USD", models.SignalTypeHold, 50000)
	holdSignal.Timestamp = time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	backtest.SetCurrentDate(holdSignal.Timestamp)
	backtest.SetCurrentPrice(holdSignal.Price)

	err := backtest.processSignal(holdSignal)

	assert.NoError(t, err)
	assert.Empty(t, backtest.positions)
	assert.Empty(t, backtest.trades)
}

func TestRunBacktest(t *testing.T) {
	config := &BacktestConfig{
		InitialCapital:  10000,
		Commission:      0.1,
		Slippage:        0.05,
		MaxPositionSize: 10,
		StartDate:       time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:         time.Date(2023, 1, 10, 0, 0, 0, 0, time.UTC),
		StrategyName:    "Test Strategy",
		Symbol:          "BTC/USD",
	}

	backtest := NewBacktest(config)

	// Add signals
	signals := []*models.Signal{
		models.NewSignal("strategy1", "BTC/USD", models.SignalTypeBuy, 50000),
		models.NewSignal("strategy1", "BTC/USD", models.SignalTypeSell, 51000),
		models.NewSignal("strategy1", "BTC/USD", models.SignalTypeBuy, 49000),
		models.NewSignal("strategy1", "BTC/USD", models.SignalTypeSell, 52000),
	}

	// Set timestamps
	signals[0].Timestamp = time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	signals[1].Timestamp = time.Date(2023, 1, 3, 0, 0, 0, 0, time.UTC)
	signals[2].Timestamp = time.Date(2023, 1, 5, 0, 0, 0, 0, time.UTC)
	signals[3].Timestamp = time.Date(2023, 1, 7, 0, 0, 0, 0, time.UTC)

	for _, signal := range signals {
		backtest.AddSignal(signal)
	}

	result, err := backtest.RunBacktest()

	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, config.StartDate, result.StartDate)
	assert.Equal(t, config.EndDate, result.EndDate)
	assert.Equal(t, config.InitialCapital, result.InitialCapital)
	assert.Greater(t, result.TotalTrades, 0)
	assert.Greater(t, result.TotalPnL, 0.0)
	assert.Greater(t, result.FinalCapital, result.InitialCapital)
	assert.Greater(t, result.TotalReturn, 0.0)
	assert.NotNil(t, result.Analytics)
}

func TestRunBacktestWithLoss(t *testing.T) {
	config := &BacktestConfig{
		InitialCapital:  10000,
		Commission:      0.1,
		Slippage:        0.05,
		MaxPositionSize: 10,
		StartDate:       time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:         time.Date(2023, 1, 10, 0, 0, 0, 0, time.UTC),
		StrategyName:    "Test Strategy",
		Symbol:          "BTC/USD",
	}

	backtest := NewBacktest(config)

	// Add signals that result in a loss
	signals := []*models.Signal{
		models.NewSignal("strategy1", "BTC/USD", models.SignalTypeBuy, 50000),
		models.NewSignal("strategy1", "BTC/USD", models.SignalTypeSell, 49000), // Sell at lower price
	}

	signals[0].Timestamp = time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	signals[1].Timestamp = time.Date(2023, 1, 3, 0, 0, 0, 0, time.UTC)

	for _, signal := range signals {
		backtest.AddSignal(signal)
	}

	result, err := backtest.RunBacktest()

	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Less(t, result.TotalPnL, 0.0)
	assert.Less(t, result.FinalCapital, result.InitialCapital)
	assert.Less(t, result.TotalReturn, 0.0)
}

func TestRunBacktestWithInsufficientCapital(t *testing.T) {
	config := &BacktestConfig{
		InitialCapital:  100, // Very low capital
		Commission:      0.1,
		Slippage:        0.05,
		MaxPositionSize: 10,
		StartDate:       time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:         time.Date(2023, 1, 10, 0, 0, 0, 0, time.UTC),
		StrategyName:    "Test Strategy",
		Symbol:          "BTC/USD",
	}

	backtest := NewBacktest(config)

	signal := models.NewSignal("strategy1", "BTC/USD", models.SignalTypeBuy, 50000)
	signal.Timestamp = time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	backtest.AddSignal(signal)

	// This should fail due to insufficient capital
	err := backtest.processSignal(signal)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "insufficient capital")
}

func TestGetEquityCurve(t *testing.T) {
	config := &BacktestConfig{
		InitialCapital:  10000,
		Commission:      0.1,
		Slippage:        0.05,
		MaxPositionSize: 10,
		StartDate:       time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:         time.Date(2023, 1, 10, 0, 0, 0, 0, time.UTC),
		StrategyName:    "Test Strategy",
		Symbol:          "BTC/USD",
	}

	backtest := NewBacktest(config)

	// Add some signals to generate equity curve
	signal := models.NewSignal("strategy1", "BTC/USD", models.SignalTypeBuy, 50000)
	signal.Timestamp = time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	backtest.AddSignal(signal)

	backtest.SetCurrentDate(signal.Timestamp)
	backtest.SetCurrentPrice(signal.Price)
	backtest.processSignal(signal)
	backtest.updateEquity()

	equityCurve := backtest.GetEquityCurve()

	assert.NotEmpty(t, equityCurve)
	assert.Equal(t, config.InitialCapital, equityCurve[0])
}

func TestGetDrawdownCurve(t *testing.T) {
	config := &BacktestConfig{
		InitialCapital:  10000,
		Commission:      0.1,
		Slippage:        0.05,
		MaxPositionSize: 10,
		StartDate:       time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:         time.Date(2023, 1, 10, 0, 0, 0, 0, time.UTC),
		StrategyName:    "Test Strategy",
		Symbol:          "BTC/USD",
	}

	backtest := NewBacktest(config)

	// Add some signals to generate drawdown curve
	signal := models.NewSignal("strategy1", "BTC/USD", models.SignalTypeBuy, 50000)
	signal.Timestamp = time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	backtest.AddSignal(signal)

	backtest.SetCurrentDate(signal.Timestamp)
	backtest.SetCurrentPrice(signal.Price)
	backtest.processSignal(signal)
	backtest.updateEquity()

	drawdownCurve := backtest.GetDrawdownCurve()

	assert.NotEmpty(t, drawdownCurve)
	assert.Equal(t, 0.0, drawdownCurve[0]) // Initial drawdown should be 0
}

func TestBacktestResultValidation(t *testing.T) {
	config := &BacktestConfig{
		InitialCapital:  10000,
		Commission:      0.1,
		Slippage:        0.05,
		MaxPositionSize: 10,
		StartDate:       time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:         time.Date(2023, 1, 10, 0, 0, 0, 0, time.UTC),
		StrategyName:    "Test Strategy",
		Symbol:          "BTC/USD",
	}

	backtest := NewBacktest(config)

	// Add profitable signals
	signals := []*models.Signal{
		models.NewSignal("strategy1", "BTC/USD", models.SignalTypeBuy, 50000),
		models.NewSignal("strategy1", "BTC/USD", models.SignalTypeSell, 51000),
	}

	signals[0].Timestamp = time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	signals[1].Timestamp = time.Date(2023, 1, 3, 0, 0, 0, 0, time.UTC)

	for _, signal := range signals {
		backtest.AddSignal(signal)
	}

	result, err := backtest.RunBacktest()

	require.NoError(t, err)

	// Validate result structure
	assert.Equal(t, config.StrategyName, result.StrategyName)
	assert.Equal(t, config.Symbol, result.Symbol)
	assert.Equal(t, config.InitialCapital, result.InitialCapital)
	assert.Greater(t, result.FinalCapital, 0)
	assert.Greater(t, result.TotalTrades, 0)
	assert.GreaterOrEqual(t, result.WinRate, 0.0)
	assert.LessOrEqual(t, result.WinRate, 1.0)
	assert.NotNil(t, result.Analytics)
	assert.NotEmpty(t, result.Trades)
	assert.NotEmpty(t, result.Orders)

	// Validate analytics
	assert.GreaterOrEqual(t, result.Analytics.TotalTrades, 0)
	assert.GreaterOrEqual(t, result.Analytics.WinRate, 0.0)
	assert.LessOrEqual(t, result.Analytics.WinRate, 1.0)
}

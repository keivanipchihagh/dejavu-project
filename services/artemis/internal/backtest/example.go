package backtest

import (
	"fmt"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
)

// ExampleBacktest demonstrates how to use the backtesting engine
func ExampleBacktest() {
	// Create backtest configuration
	config := &BacktestConfig{
		InitialCapital:  10000, // $10,000 starting capital
		Commission:      0.1,   // 0.1% commission
		Slippage:        0.05,  // 0.05% slippage
		MaxPositionSize: 10,    // 10% max position size
		StartDate:       time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:         time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC),
		StrategyName:    "Simple Buy and Hold",
		Symbol:          "BTC/USD",
	}

	// Create backtest instance
	backtest := NewBacktest(config)

	// Add trading signals
	signals := []*models.Signal{
		// Buy signals
		models.NewSignal("strategy1", "BTC/USD", models.SignalTypeBuy, 50000),
		models.NewSignal("strategy1", "BTC/USD", models.SignalTypeBuy, 48000),
		models.NewSignal("strategy1", "BTC/USD", models.SignalTypeBuy, 52000),

		// Sell signals
		models.NewSignal("strategy1", "BTC/USD", models.SignalTypeSell, 55000),
		models.NewSignal("strategy1", "BTC/USD", models.SignalTypeSell, 53000),
		models.NewSignal("strategy1", "BTC/USD", models.SignalTypeSell, 58000),

		// Hold signals (will be ignored)
		models.NewSignal("strategy1", "BTC/USD", models.SignalTypeHold, 54000),
	}

	// Set timestamps for signals
	signals[0].Timestamp = time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	signals[1].Timestamp = time.Date(2023, 2, 1, 0, 0, 0, 0, time.UTC)
	signals[2].Timestamp = time.Date(2023, 3, 1, 0, 0, 0, 0, time.UTC)
	signals[3].Timestamp = time.Date(2023, 4, 1, 0, 0, 0, 0, time.UTC)
	signals[4].Timestamp = time.Date(2023, 5, 1, 0, 0, 0, 0, time.UTC)
	signals[5].Timestamp = time.Date(2023, 6, 1, 0, 0, 0, 0, time.UTC)
	signals[6].Timestamp = time.Date(2023, 7, 1, 0, 0, 0, 0, time.UTC)

	// Add signals to backtest
	for _, signal := range signals {
		backtest.AddSignal(signal)
	}

	// Run the backtest
	result, err := backtest.RunBacktest()
	if err != nil {
		fmt.Printf("Error running backtest: %v\n", err)
		return
	}

	// Print results
	fmt.Printf("=== Backtest Results ===\n")
	fmt.Printf("Strategy: %s\n", result.StrategyName)
	fmt.Printf("Symbol: %s\n", result.Symbol)
	fmt.Printf("Period: %s to %s\n", result.StartDate.Format("2006-01-02"), result.EndDate.Format("2006-01-02"))
	fmt.Printf("Duration: %v\n", result.Duration)

	fmt.Printf("\n=== Performance ===\n")
	fmt.Printf("Initial Capital: $%.2f\n", result.InitialCapital)
	fmt.Printf("Final Capital: $%.2f\n", result.FinalCapital)
	fmt.Printf("Total Return: %.2f%%\n", result.TotalReturn*100)
	fmt.Printf("Total PnL: $%.2f\n", result.TotalPnL)

	fmt.Printf("\n=== Risk Metrics ===\n")
	fmt.Printf("Max Drawdown: %.2f%%\n", result.MaxDrawdown*100)
	fmt.Printf("Sharpe Ratio: %.2f\n", result.SharpeRatio)
	fmt.Printf("Sortino Ratio: %.2f\n", result.SortinoRatio)
	fmt.Printf("Volatility: %.2f%%\n", result.Volatility*100)

	fmt.Printf("\n=== Trade Statistics ===\n")
	fmt.Printf("Total Trades: %d\n", result.TotalTrades)
	fmt.Printf("Win Rate: %.2f%%\n", result.WinRate*100)
	fmt.Printf("Profit Factor: %.2f\n", result.ProfitFactor)
	fmt.Printf("Average Win: $%.2f\n", result.AvgWin)
	fmt.Printf("Average Loss: $%.2f\n", result.AvgLoss)
	fmt.Printf("Largest Win: $%.2f\n", result.LargestWin)
	fmt.Printf("Largest Loss: $%.2f\n", result.LargestLoss)

	fmt.Printf("\n=== Position Summary ===\n")
	fmt.Printf("Open Positions: %d\n", len(result.OpenPositions))
	fmt.Printf("Closed Positions: %d\n", len(result.ClosedPositions))

	fmt.Printf("\n=== Trade History ===\n")
	for i, trade := range result.Trades {
		fmt.Printf("Trade %d: %s %s %.8f @ $%.2f (PnL: $%.2f)\n",
			i+1,
			trade.GetTradeDirection(),
			trade.Symbol,
			trade.Quantity,
			trade.Price,
			trade.PnL,
		)
	}
}

// ExampleBacktestWithMultipleSymbols demonstrates backtesting with multiple symbols
func ExampleBacktestWithMultipleSymbols() {
	// Create backtest configuration
	config := &BacktestConfig{
		InitialCapital:  50000, // $50,000 starting capital
		Commission:      0.1,   // 0.1% commission
		Slippage:        0.05,  // 0.05% slippage
		MaxPositionSize: 5,     // 5% max position size per symbol
		StartDate:       time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:         time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC),
		StrategyName:    "Multi-Asset Strategy",
		Symbol:          "MULTI", // Placeholder for multi-symbol
	}

	// Create backtest instance
	backtest := NewBacktest(config)

	// Add signals for different symbols
	signals := []*models.Signal{
		// BTC signals
		models.NewSignal("strategy1", "BTC/USD", models.SignalTypeBuy, 50000),
		models.NewSignal("strategy1", "BTC/USD", models.SignalTypeSell, 55000),

		// ETH signals
		models.NewSignal("strategy1", "ETH/USD", models.SignalTypeBuy, 3000),
		models.NewSignal("strategy1", "ETH/USD", models.SignalTypeSell, 3500),

		// AAPL signals
		models.NewSignal("strategy1", "AAPL", models.SignalTypeBuy, 150),
		models.NewSignal("strategy1", "AAPL", models.SignalTypeSell, 170),
	}

	// Set timestamps
	signals[0].Timestamp = time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	signals[1].Timestamp = time.Date(2023, 3, 1, 0, 0, 0, 0, time.UTC)
	signals[2].Timestamp = time.Date(2023, 2, 1, 0, 0, 0, 0, time.UTC)
	signals[3].Timestamp = time.Date(2023, 4, 1, 0, 0, 0, 0, time.UTC)
	signals[4].Timestamp = time.Date(2023, 5, 1, 0, 0, 0, 0, time.UTC)
	signals[5].Timestamp = time.Date(2023, 7, 1, 0, 0, 0, 0, time.UTC)

	// Add signals to backtest
	for _, signal := range signals {
		backtest.AddSignal(signal)
	}

	// Run the backtest
	result, err := backtest.RunBacktest()
	if err != nil {
		fmt.Printf("Error running backtest: %v\n", err)
		return
	}

	// Print results
	fmt.Printf("=== Multi-Asset Backtest Results ===\n")
	fmt.Printf("Strategy: %s\n", result.StrategyName)
	fmt.Printf("Initial Capital: $%.2f\n", result.InitialCapital)
	fmt.Printf("Final Capital: $%.2f\n", result.FinalCapital)
	fmt.Printf("Total Return: %.2f%%\n", result.TotalReturn*100)
	fmt.Printf("Total Trades: %d\n", result.TotalTrades)
	fmt.Printf("Win Rate: %.2f%%\n", result.WinRate*100)
	fmt.Printf("Max Drawdown: %.2f%%\n", result.MaxDrawdown*100)
	fmt.Printf("Sharpe Ratio: %.2f\n", result.SharpeRatio)

	// Print positions by symbol
	positions := backtest.GetPositions()
	fmt.Printf("\n=== Final Positions ===\n")
	for symbol, position := range positions {
		if !position.IsClosed() {
			fmt.Printf("%s: %s %d @ $%.2f (Current: $%.2f, PnL: $%.2f)\n",
				symbol,
				position.Side.String(),
				position.Quantity,
				position.EntryPrice,
				position.CurrentPrice,
				position.PnL,
			)
		}
	}
}

// ExampleBacktestWithRiskManagement demonstrates backtesting with risk management
func ExampleBacktestWithRiskManagement() {
	// Create backtest configuration with conservative risk settings
	config := &BacktestConfig{
		InitialCapital:  100000, // $100,000 starting capital
		Commission:      0.1,    // 0.1% commission
		Slippage:        0.05,   // 0.05% slippage
		MaxPositionSize: 2,      // 2% max position size (conservative)
		StopLoss:        5,      // 5% stop loss
		TakeProfit:      10,     // 10% take profit
		StartDate:       time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:         time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC),
		StrategyName:    "Conservative Strategy",
		Symbol:          "BTC/USD",
	}

	// Create backtest instance
	backtest := NewBacktest(config)

	// Add signals with more realistic price movements
	signals := []*models.Signal{
		// Buy at 50,000
		models.NewSignal("strategy1", "BTC/USD", models.SignalTypeBuy, 50000),
		// Sell at 52,500 (5% profit)
		models.NewSignal("strategy1", "BTC/USD", models.SignalTypeSell, 52500),
		// Buy at 51,000
		models.NewSignal("strategy1", "BTC/USD", models.SignalTypeBuy, 51000),
		// Sell at 48,000 (6% loss - would trigger stop loss)
		models.NewSignal("strategy1", "BTC/USD", models.SignalTypeSell, 48000),
		// Buy at 49,000
		models.NewSignal("strategy1", "BTC/USD", models.SignalTypeBuy, 49000),
		// Sell at 54,000 (10% profit)
		models.NewSignal("strategy1", "BTC/USD", models.SignalTypeSell, 54000),
	}

	// Set timestamps
	signals[0].Timestamp = time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	signals[1].Timestamp = time.Date(2023, 2, 1, 0, 0, 0, 0, time.UTC)
	signals[2].Timestamp = time.Date(2023, 3, 1, 0, 0, 0, 0, time.UTC)
	signals[3].Timestamp = time.Date(2023, 4, 1, 0, 0, 0, 0, time.UTC)
	signals[4].Timestamp = time.Date(2023, 5, 1, 0, 0, 0, 0, time.UTC)
	signals[5].Timestamp = time.Date(2023, 6, 1, 0, 0, 0, 0, time.UTC)

	// Add signals to backtest
	for _, signal := range signals {
		backtest.AddSignal(signal)
	}

	// Run the backtest
	result, err := backtest.RunBacktest()
	if err != nil {
		fmt.Printf("Error running backtest: %v\n", err)
		return
	}

	// Print results
	fmt.Printf("=== Conservative Strategy Results ===\n")
	fmt.Printf("Strategy: %s\n", result.StrategyName)
	fmt.Printf("Initial Capital: $%.2f\n", result.InitialCapital)
	fmt.Printf("Final Capital: $%.2f\n", result.FinalCapital)
	fmt.Printf("Total Return: %.2f%%\n", result.TotalReturn*100)
	fmt.Printf("Total Trades: %d\n", result.TotalTrades)
	fmt.Printf("Win Rate: %.2f%%\n", result.WinRate*100)
	fmt.Printf("Profit Factor: %.2f\n", result.ProfitFactor)
	fmt.Printf("Max Drawdown: %.2f%%\n", result.MaxDrawdown*100)
	fmt.Printf("Sharpe Ratio: %.2f\n", result.SharpeRatio)

	// Print equity curve summary
	equityCurve := backtest.GetEquityCurve()
	if len(equityCurve) > 0 {
		fmt.Printf("Equity Curve Points: %d\n", len(equityCurve))
		fmt.Printf("Peak Equity: $%.2f\n", equityCurve[len(equityCurve)-1])
	}
}

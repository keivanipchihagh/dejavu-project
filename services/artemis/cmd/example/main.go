package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/dejavu-project/pkg/configs"
	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/artemis/internal/backtest"
	"github.com/dejavu-project/services/artemis/internal/indicators"
	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/repositories"
	hermes "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"
)

func main() {
	fmt.Println("=== DejaVu Trading Strategy Backtest Example ===")

	// Initialize PostgreSQL client
	postgresClient, err := postgres.NewPostgresClient(context.Background(), configs.PostgresConfig{
		Host:     "localhost",
		Port:     5433,
		Username: "postgres",
		Password: "9vd7S8LEQrjBhTgNsxwsfsWM2acJUmhb",
		Database: "postgres",
		SSLMode:  "disable",
		MinConns: 3,
		MaxConns: 10,
	})
	if err != nil {
		logrus.Fatalf("failed to create postgres client: %v", err)
	}

	// Initialize repositories
	backtestRepo := repositories.NewBacktestRepository("artemis", postgresClient)

	// 1. Create mock list of Candlesticks
	candlesticks := createMockCandlesticks()
	fmt.Printf("Created %d mock candlesticks\n", len(candlesticks))
	fmt.Printf("Price range: $%.2f - $%.2f\n\n",
		getMinPrice(candlesticks), getMaxPrice(candlesticks))

	// 2. Create and run the MA crossover strategy
	signals, err := runMACrossoverStrategy(candlesticks)
	if err != nil {
		log.Fatalf("Failed to run MA crossover strategy: %v", err)
	}
	fmt.Printf("Generated %d trading signals\n", len(signals))
	printSignals(signals)

	// 3. Create backtest configuration and run backtest
	backtestConfig := &models.BacktestConfig{
		InitialCapital: decimal.NewFromFloat(10000.0), // $10,000 starting capital
		CommissionPtc:  decimal.NewFromFloat(0.001),   // 0.1% commission
		SlippagePtc:    decimal.NewFromFloat(0.0005),  // 0.05% slippage
	}

	bt, err := backtest.NewBacktest(backtestConfig)
	if err != nil {
		log.Fatalf("Failed to create backtest: %v", err)
	}

	// Convert signals to pointers for the backtest
	signalPtrs := make([]*models.Signal, len(signals))
	for i := range signals {
		signalPtrs[i] = &signals[i]
	}

	fmt.Println("\n=== Running Backtest ===")
	err = bt.RunBacktest(signalPtrs)
	if err != nil {
		log.Fatalf("Failed to run backtest: %v", err)
	}

	// 4. Print portfolio results
	fmt.Println("\n=== Backtest Results ===")
	printPortfolioResults(bt)
	printTradeHistory(bt)

	err = backtestRepo.Create(context.Background(), *bt.Backtest)
	if err != nil {
		log.Fatalf("Failed to create backtest: %v", err)
	}

	fmt.Println("Backtest created successfully")
}

// createMockCandlesticks creates realistic mock candlestick data
func createMockCandlesticks() []hermes.CandleStick {
	// Start with a base price and create realistic price movements
	basePrice := decimal.NewFromFloat(50000.0) // $50,000 starting price
	currentPrice := basePrice

	// Create candlesticks with realistic price movements
	candlesticks := make([]hermes.CandleStick, 100)
	startTime := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	for i := 0; i < 100; i++ {
		// Simulate realistic price movements with some volatility
		priceChange := decimal.NewFromFloat(0.02)                  // 2% max change
		randomFactor := decimal.NewFromFloat(float64(i%20) / 20.0) // 0 to 1

		// Create some trending behavior
		trend := decimal.NewFromFloat(0.001) // Small upward trend
		if i > 50 {
			trend = decimal.NewFromFloat(-0.001) // Downward trend after midpoint
		}

		// Calculate price change
		change := priceChange.Mul(randomFactor).Mul(trend)
		if i%3 == 0 { // Every 3rd candle, reverse direction
			change = change.Neg()
		}

		// Apply price change
		currentPrice = currentPrice.Add(currentPrice.Mul(change))

		// Ensure price doesn't go negative
		if currentPrice.LessThan(decimal.NewFromFloat(1000.0)) {
			currentPrice = decimal.NewFromFloat(1000.0)
		}

		// Create OHLC values
		open := currentPrice
		high := currentPrice.Add(currentPrice.Mul(decimal.NewFromFloat(0.01)))
		low := currentPrice.Sub(currentPrice.Mul(decimal.NewFromFloat(0.01)))
		close := currentPrice.Add(currentPrice.Mul(change))

		// Ensure high >= low and high >= open, close
		if high.LessThan(open) {
			high = open
		}
		if high.LessThan(close) {
			high = close
		}
		if low.GreaterThan(open) {
			low = open
		}
		if low.GreaterThan(close) {
			low = close
		}

		// Create candlestick
		candlesticks[i] = hermes.CandleStick{
			EventTime:      startTime.Add(time.Duration(i) * time.Hour),
			Broker:         "mock",
			Symbol:         "BTCUSDT",
			Timestamp:      startTime.Add(time.Duration(i) * time.Hour),
			Interval:       "1h",
			Open:           open,
			High:           high,
			Low:            low,
			Close:          close,
			Volume:         decimal.NewFromFloat(100.0 + float64(i)),
			NumberOfTrades: int64(1000 + i*10),
		}
	}

	return candlesticks
}

// runMACrossoverStrategy creates and runs the moving average crossover strategy
func runMACrossoverStrategy(candlesticks []hermes.CandleStick) ([]models.Signal, error) {
	// Create a Simple Moving Average indicator with 20-period
	smaParams := indicators.SMAParams{Period: 20}
	sma, err := indicators.NewSMA(smaParams)
	if err != nil {
		return nil, fmt.Errorf("failed to create SMA indicator: %w", err)
	}

	// Create the Moving Average Crossover strategy
	strategy := strategies.NewMovingAverageCrossover(sma)

	// Calculate signals
	signals, err := strategy.Calculate(candlesticks)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate signals: %w", err)
	}

	return signals, nil
}

// Helper functions
func getMinPrice(candlesticks []hermes.CandleStick) float64 {
	if len(candlesticks) == 0 {
		return 0
	}
	min := candlesticks[0].Low
	for _, cs := range candlesticks {
		if cs.Low.LessThan(min) {
			min = cs.Low
		}
	}
	f, _ := min.Float64()
	return f
}

func getMaxPrice(candlesticks []hermes.CandleStick) float64 {
	if len(candlesticks) == 0 {
		return 0
	}
	max := candlesticks[0].High
	for _, cs := range candlesticks {
		if cs.High.GreaterThan(max) {
			max = cs.High
		}
	}
	f, _ := max.Float64()
	return f
}

func printSignals(signals []models.Signal) {
	fmt.Println("Sample signals:")
	for i, signal := range signals {
		if i >= 5 { // Show only first 5 signals
			break
		}
		signalType := "BUY"
		if signal.Type == models.SignalTypeSell {
			signalType = "SELL"
		}
		price, _ := signal.Price.Float64()
		fmt.Printf("  %s: %s at $%.2f on %s\n",
			signalType, signalType, price, signal.Timestamp.Format("2006-01-02 15:04"))
	}
}

func printPortfolioResults(bt *backtest.Runner) {
	fmt.Println("Backtest completed successfully!")
	fmt.Printf("Total trades executed: %d\n", len(bt.Trades))
	fmt.Printf("Total orders placed: %d\n", len(bt.Orders))

	// Show current position if any
	position := bt.Position
	if position != nil {
		fmt.Printf("Current position: %s\n", position.Side)
		quantity, _ := position.Quantity.Float64()
		fmt.Printf("Position size: %.4f\n", quantity)
	} else {
		fmt.Println("No current position")
	}
}

func printTradeHistory(bt *backtest.Runner) {
	trades := bt.Trades
	if len(trades) == 0 {
		fmt.Println("No trades executed")
		return
	}

	fmt.Println("\nTrade History:")
	for i, trade := range trades {
		side := "BUY"
		if trade.Side == models.OrderSideSell {
			side = "SELL"
		}
		quantity, _ := trade.Quantity.Float64()
		price, _ := trade.Price.Float64()
		commission, _ := trade.Commission.Float64()

		fmt.Printf("  Trade %d: %s %.4f @ $%.2f (Commission: $%.2f)\n",
			i+1, side, quantity, price, commission)
	}
}

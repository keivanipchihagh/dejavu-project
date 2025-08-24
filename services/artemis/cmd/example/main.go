package main

import (
	"context"
	"fmt"
	"log"
	"math/rand/v2"
	"time"

	"github.com/dejavu-project/pkg/configs"
	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/repositories"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/google/uuid"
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

	backtest := CreateMockBacktest()

	err = backtestRepo.Create(context.Background(), *backtest)
	if err != nil {
		log.Fatalf("Failed to create backtest: %v", err)
	}
}

func generateRandomSignal(baseTime time.Time, offsetHours int) *models.Signal {
	price := decimal.NewFromFloat(140.0 + rand.Float64()*60.0) // Price between 140-200
	var stopLoss, takeProfit *decimal.Decimal

	signalSide := models.SignalSideBuy
	if rand.Float64() > 0.5 {
		signalSide = models.SignalSideSell
	}

	if rand.Float64() > 0.3 { // 70% chance of having stop loss
		sl := decimal.NewFromFloat(0.03 + rand.Float64()*0.07) // 3-10% stop loss
		stopLoss = &sl
	}

	if rand.Float64() > 0.4 { // 60% chance of having take profit
		tp := decimal.NewFromFloat(0.05 + rand.Float64()*0.15) // 5-20% take profit
		takeProfit = &tp
	}

	timestamp := baseTime.Add(time.Duration(offsetHours) * time.Hour)
	return &models.Signal{
		Id:         uuid.New(),
		Side:       signalSide,
		Timestamp:  timestamp,
		Price:      price,
		StopLoss:   stopLoss,
		TakeProfit: takeProfit,
		CreatedAt:  timestamp,
	}
}

func generateRandomOrder(baseTime time.Time, offsetHours int) *models.Order {
	side := models.OrderSideBuy
	if rand.Float64() > 0.5 {
		side = models.OrderSideSell
	}

	orderTypes := []models.OrderType{models.OrderTypeMarket, models.OrderTypeLimit, models.OrderTypeStop}
	orderType := orderTypes[rand.IntN(len(orderTypes))]

	statuses := []models.OrderStatus{models.OrderStatusFilled, models.OrderStatusPending, models.OrderStatusCancelled}
	status := statuses[rand.IntN(len(statuses))]

	quantity := decimal.NewFromFloat(50 + rand.Float64()*200) // 50-250 shares
	price := decimal.NewFromFloat(140.0 + rand.Float64()*60.0)

	var filledQty decimal.Decimal
	if status == models.OrderStatusFilled {
		filledQty = quantity
	} else if status == models.OrderStatusPending {
		filledQty = quantity.Mul(decimal.NewFromFloat(rand.Float64() * 0.5)) // 0-50% filled
	}

	timestamp := baseTime.Add(time.Duration(offsetHours) * time.Hour)

	order := &models.Order{
		Id:                uuid.New(),
		Side:              side,
		Type:              orderType,
		Status:            status,
		Quantity:          quantity,
		Price:             price,
		StopPrice:         decimal.Zero,
		StopLoss:          nil,
		TakeProfit:        nil,
		FilledQuantity:    filledQty,
		RemainingQuantity: quantity.Sub(filledQty),
		CreatedAt:         timestamp,
		UpdatedAt:         timestamp.Add(time.Minute * time.Duration(rand.IntN(30))),
		FilledAt:          timestamp.Add(time.Minute * time.Duration(rand.IntN(10))),
		ExpiresAt:         nil,
	}

	if rand.Float64() > 0.7 { // 30% chance of having stop loss
		sl := price.Mul(decimal.NewFromFloat(0.95 + rand.Float64()*0.1))
		order.StopLoss = &sl
	}

	if rand.Float64() > 0.6 { // 40% chance of having take profit
		tp := price.Mul(decimal.NewFromFloat(1.05 + rand.Float64()*0.1))
		order.TakeProfit = &tp
	}

	return order
}

func generateRandomTrade(baseTime time.Time, offsetHours int, orderId uuid.UUID) *models.Trade {
	side := models.OrderSideBuy
	if rand.Float64() > 0.5 {
		side = models.OrderSideSell
	}

	orderTypes := []models.OrderType{models.OrderTypeMarket, models.OrderTypeLimit, models.OrderTypeStop}
	orderType := orderTypes[rand.IntN(len(orderTypes))]

	quantity := decimal.NewFromFloat(25 + rand.Float64()*150) // 25-175 shares
	price := decimal.NewFromFloat(140.0 + rand.Float64()*60.0)
	commission := price.Mul(quantity).Mul(decimal.NewFromFloat(0.001)) // 0.1% commission

	// Calculate random P&L
	pnl := decimal.NewFromFloat((rand.Float64() - 0.5) * 1000) // -500 to +500

	timestamp := baseTime.Add(time.Duration(offsetHours) * time.Hour)

	return &models.Trade{
		Id:         uuid.New(),
		Side:       side,
		Type:       orderType,
		Quantity:   quantity,
		Price:      price,
		Commission: commission,
		Timestamp:  timestamp,
		PnL:        pnl,
		OrderId:    orderId,
		CreatedAt:  timestamp,
		UpdatedAt:  timestamp.Add(time.Second * time.Duration(rand.IntN(300))),
	}
}

func generateRandomCandlestick(baseTime time.Time, offsetHours int, prevClose decimal.Decimal) hermesModels.CandleStick {
	// Generate realistic OHLC data
	openPrice := prevClose.Add(decimal.NewFromFloat((rand.Float64() - 0.5) * 2)) // +/- $2 from prev close

	highOffset := rand.Float64() * 3 // up to $3 higher than open
	lowOffset := rand.Float64() * 3  // up to $3 lower than open

	high := openPrice.Add(decimal.NewFromFloat(highOffset))
	low := openPrice.Sub(decimal.NewFromFloat(lowOffset))

	// Close price somewhere between low and high
	closeRange := high.Sub(low)
	closePct := decimal.NewFromFloat(rand.Float64())
	close := low.Add(closeRange.Mul(closePct))

	volume := decimal.NewFromFloat(500000 + rand.Float64()*2000000) // 500k-2.5M volume

	return hermesModels.CandleStick{
		Timestamp:      baseTime.Add(time.Duration(offsetHours) * time.Hour),
		EventTime:      baseTime.Add(time.Duration(offsetHours) * time.Hour),
		Interval:       "1m",
		Broker:         "binance",
		Symbol:         "btcusdt",
		Open:           openPrice,
		High:           high,
		Low:            low,
		Close:          close,
		Volume:         volume,
		NumberOfTrades: rand.Int64N(100),
	}
}

func generateRandomPosition(baseTime time.Time, offsetHours int) *models.Position {
	positionSide := models.PositionSideLong
	if rand.Float64() > 0.5 {
		positionSide = models.PositionSideShort
	}

	price := decimal.NewFromFloat(140.0 + rand.Float64()*60.0) // Price between 140-200
	size := decimal.NewFromFloat(0.01 + rand.Float64()*0.1)    // Size between 0.01-0.1 BTC

	return &models.Position{
		Id:           uuid.New(),
		Side:         positionSide,
		Quantity:     size.Mul(decimal.NewFromInt(1e8)),
		EntryPrice:   price,
		CurrentPrice: price,
		Status:       models.PositionStatusOpen,
		CreatedAt:    baseTime.Add(time.Duration(offsetHours) * time.Hour),
		UpdatedAt:    baseTime.Add(time.Duration(offsetHours) * time.Hour),
	}
}

func CreateMockBacktest() *models.Backtest {
	now := time.Now()
	baseTime := now.AddDate(0, -1, 0) // 1 month ago

	// Generate multiple signals (15 items)
	var signals []*models.Signal
	for i := 0; i < 15; i++ {
		signal := generateRandomSignal(baseTime, i*12+rand.IntN(12)) // Every ~12 hours with randomness
		signals = append(signals, signal)
	}

	// Generate multiple orders (12 items)
	var orders []*models.Order
	for i := 0; i < 12; i++ {
		order := generateRandomOrder(baseTime, i*15+rand.IntN(10))
		orders = append(orders, order)
	}

	// Generate multiple trades (10 items)
	var trades []*models.Trade
	for i := 0; i < 10; i++ {
		orderIdx := rand.IntN(len(orders))
		trade := generateRandomTrade(baseTime, i*18+rand.IntN(8), orders[orderIdx].Id)
		trades = append(trades, trade)
	}

	// Generate candlesticks (30 items - daily data for a month)
	var candlesticks []hermesModels.CandleStick
	currentClose := decimal.NewFromFloat(150.0)
	for i := 0; i < 30; i++ {
		candle := generateRandomCandlestick(baseTime, i*24, currentClose) // Daily candles
		candlesticks = append(candlesticks, candle)
		currentClose = candle.Close
	}

	// Generate positions (10 items - daily data for a month)
	var positions []*models.Position
	for i := 0; i < 10; i++ {
		position := generateRandomPosition(baseTime, i*24)
		positions = append(positions, position)
	}

	// Calculate portfolio metrics from generated trades
	var totalPnL decimal.Decimal
	var totalCommission decimal.Decimal
	for _, trade := range trades {
		totalPnL = totalPnL.Add(trade.PnL)
		totalCommission = totalCommission.Add(trade.Commission)
	}

	initialCash := decimal.NewFromFloat(10000)
	finalCash := initialCash.Add(totalPnL)

	// Create portfolio with calculated metrics
	portfolio := &models.Portfolio{
		Id:              uuid.New(),
		Cash:            finalCash,
		TotalValue:      finalCash,
		PeakValue:       finalCash.Add(decimal.NewFromFloat(500)),       // Simulate peak
		UnrealizedPnL:   decimal.NewFromFloat(rand.Float64()*200 - 100), // -100 to +100
		RealizedPnL:     totalPnL,
		TotalPnL:        totalPnL,
		CurrentDrawdown: decimal.NewFromFloat(-0.02 - rand.Float64()*0.03), // -2% to -5%
		MaxDrawdown:     decimal.NewFromFloat(-0.05 - rand.Float64()*0.05), // -5% to -10%
		Position:        positions[len(positions)-1],
	}
	// Create config
	config := &models.BacktestConfig{
		InitialCapital: decimal.NewFromFloat(10000.0), // $10,000 starting capital
		CommissionPtc:  decimal.NewFromFloat(0.001),   // 0.1% commission
		SlippagePtc:    decimal.NewFromFloat(0.0005),  // 0.05% slippage
	}

	// Create the main backtest object
	backtest := &models.Backtest{
		Id:           uuid.New(),
		Config:       config,
		Portfolio:    portfolio,
		Position:     positions[len(positions)-1],
		Positions:    positions,
		Trades:       trades,
		Orders:       orders,
		Signals:      signals,
		Candlesticks: candlesticks,
		CurrentPrice: candlesticks[len(candlesticks)-1].Close,
		CreatedAt:    baseTime,
	}

	return backtest
}

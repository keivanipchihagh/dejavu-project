package api

import (
	"time"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/internal/indicators"
	"github.com/dejavu-project/services/artemis/pkg/models"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/shopspring/decimal"
)

// brokerToProto converts a broker to a proto broker
func brokerToProto(broker *hermesModels.Broker) *pb.Broker {
	if broker == nil {
		return &pb.Broker{}
	}
	return &pb.Broker{
		Id:   broker.Id,
		Name: broker.Name,
	}
}

// symbolToProto converts a symbol to a proto symbol
func symbolToProto(symbol *hermesModels.Symbol) *pb.Symbol {
	if symbol == nil {
		return &pb.Symbol{}
	}
	return &pb.Symbol{
		Id:   symbol.Id,
		Name: symbol.Name,
	}
}

// candlestickToProto converts a candlestick to a proto candlestick
func candlestickToProto(candlestick *hermesModels.CandleStick) *pb.Candlestick {
	if candlestick == nil {
		return &pb.Candlestick{}
	}
	return &pb.Candlestick{
		Timestamp: candlestick.Timestamp.Unix(),
		Broker:    candlestick.Broker,
		Symbol:    candlestick.Symbol,
		Interval:  candlestick.Interval,
		Open:      candlestick.Open.String(),
		High:      candlestick.High.String(),
		Low:       candlestick.Low.String(),
		Close:     candlestick.Close.String(),
		Volume:    candlestick.Volume.String(),
	}
}

// candlestickFromProto converts a proto candlestick to a candlestick
func candlestickFromProto(candlestick *pb.Candlestick) *hermesModels.CandleStick {
	if candlestick == nil {
		return &hermesModels.CandleStick{}
	}

	timestamp := time.Unix(candlestick.Timestamp, 0)
	open, _ := decimal.NewFromString(candlestick.Open)
	high, _ := decimal.NewFromString(candlestick.High)
	low, _ := decimal.NewFromString(candlestick.Low)
	closeVal, _ := decimal.NewFromString(candlestick.Close)
	volume, _ := decimal.NewFromString(candlestick.Volume)

	return &hermesModels.CandleStick{
		Timestamp: timestamp,
		Broker:    candlestick.Broker,
		Symbol:    candlestick.Symbol,
		Interval:  candlestick.Interval,
		Open:      open,
		High:      high,
		Low:       low,
		Close:     closeVal,
		Volume:    volume,
	}
}

// tradeToProto converts a trade to a proto trade
func tradeToProto(trade *models.Trade) *pb.Trade {
	if trade == nil {
		return &pb.Trade{}
	}
	return &pb.Trade{
		Id:         trade.Id.String(),
		Side:       pb.OrderSide(trade.Side),
		Quantity:   trade.Quantity.String(),
		Price:      trade.Price.String(),
		Commission: trade.Commission.String(),
		CreatedAt:  trade.CreatedAt.Unix(),
	}
}

// signalToProto converts a signal to a proto signal
func signalToProto(signal *models.Signal) *pb.Signal {
	if signal == nil {
		return &pb.Signal{}
	}
	return &pb.Signal{
		Id:        signal.Id.String(),
		Side:      pb.SignalSide(signal.Side),
		Price:     signal.Price.String(),
		CreatedAt: signal.CreatedAt.Unix(),
	}
}

// orderToProto converts an order to a proto order
func orderToProto(order *models.Order) *pb.Order {
	if order == nil {
		return &pb.Order{}
	}

	var filledAt int64
	if order.FilledAt != nil {
		filledAt = order.FilledAt.Unix()
	}

	var expiresAt int64
	if order.ExpiresAt != nil {
		expiresAt = order.ExpiresAt.Unix()
	}

	return &pb.Order{
		Id:        order.Id.String(),
		Side:      pb.OrderSide(order.Side),
		Type:      pb.OrderType(order.Type),
		Status:    pb.OrderStatus(order.Status),
		Quantity:  order.Quantity.String(),
		Price:     order.Price.String(),
		CreatedAt: order.CreatedAt.Unix(),
		FilledAt:  filledAt,
		ExpiresAt: expiresAt,
	}
}

// positionToProto converts a position to a proto position
func positionToProto(position *models.Position) *pb.Position {
	if position == nil {
		return &pb.Position{}
	}

	var closedAt int64
	if position.ClosedAt != nil {
		closedAt = position.ClosedAt.Unix()
	}

	var exitPrice string
	if position.ExitPrice != nil {
		exitPrice = position.ExitPrice.String()
	}

	return &pb.Position{
		Id:         position.Id.String(),
		Side:       pb.PositionSide(position.Side),
		Quantity:   position.Quantity.String(),
		EntryPrice: position.EntryPrice.String(),
		Status:     pb.PositionStatus(position.Status),
		CreatedAt:  position.CreatedAt.Unix(),
		ClosedAt:   closedAt,
		ExitPrice:  exitPrice,
	}
}

// backtestToProto converts a backtest to a proto backtest
func backtestToProto(backtest *models.Backtest) *pb.Backtest {
	if backtest == nil {
		return &pb.Backtest{}
	}

	var orders []*pb.Order
	for _, order := range backtest.Orders {
		orders = append(orders, orderToProto(order))
	}

	var trades []*pb.Trade
	for _, trade := range backtest.Trades {
		trades = append(trades, tradeToProto(trade))
	}

	var signals []*pb.Signal
	for _, signal := range backtest.Signals {
		signals = append(signals, signalToProto(signal))
	}

	var candlesticks []*pb.Candlestick
	for _, candlestick := range backtest.Candlesticks {
		candlesticks = append(candlesticks, candlestickToProto(candlestick))
	}

	return &pb.Backtest{
		Id:           backtest.Id.String(),
		Position:     positionToProto(backtest.Position),
		Trades:       trades,
		Orders:       orders,
		Signals:      signals,
		Candlesticks: candlesticks,
		Cash:         backtest.Cash.String(),
		CreatedAt:    backtest.CreatedAt.Unix(),
	}
}

// strategyToProto converts a strategy to a proto strategy
func strategyToProto(strategy *models.Strategy) *pb.Strategy {
	return &pb.Strategy{
		Id:          strategy.Id,
		Name:        strategy.Name,
		Acronym:     strategy.Acronym,
		Description: strategy.Description,
		Category:    strategy.Category,
		Tags:        strategy.Tags,
	}
}

// strategyFromProto converts a proto strategy to a strategy
func strategyFromProto(strategy *pb.Strategy) models.Strategy {
	return models.Strategy{
		Id:          strategy.Id,
		Name:        strategy.Name,
		Acronym:     strategy.Acronym,
		Description: strategy.Description,
		Category:    strategy.Category,
		Tags:        strategy.Tags,
	}
}

// optimizationToProto converts an optimization to a proto optimization
func optimizationToProto(optimization *models.Optimization) *pb.Optimization {
	var backtests []*pb.Backtest
	for _, backtest := range optimization.Backtests {
		backtests = append(backtests, backtestToProto(&backtest))
	}
	return &pb.Optimization{
		Id:        optimization.Id.String(),
		Strategy:  strategyToProto(&optimization.Strategy),
		Backtests: backtests,
		CreatedAt: optimization.CreatedAt.Unix(),
	}
}

// indicatorToProto converts an indicator to a proto indicator
func indicatorToProto(indicator *models.Indicator) *pb.Indicator {
	parameters, err := indicators.BuildParameters(indicator.Parameters)
	if err != nil {
		return nil
	}

	return &pb.Indicator{
		Id:          indicator.Id,
		Name:        indicator.Name,
		Acronym:     indicator.Acronym,
		Description: indicator.Description,
		Category:    indicator.Category,
		Tags:        indicator.Tags,
		Parameters:  parameters,
	}
}

// ValuesToProto converts a list of decimal.Decimal to a proto series
func ValuesToProto(values []decimal.Decimal) *pb.Series {
	series := make([]float64, len(values))
	for i, v := range values {
		series[i], _ = v.Float64()
	}
	return &pb.Series{
		Values: series,
	}
}

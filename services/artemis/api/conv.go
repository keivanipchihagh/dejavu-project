package api

import (
	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/models/order"
	"github.com/dejavu-project/services/artemis/pkg/models/position"
	"github.com/dejavu-project/services/artemis/pkg/models/trade"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
)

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
		Open:      candlestick.Open,
		High:      candlestick.High,
		Low:       candlestick.Low,
		Close:     candlestick.Close,
		Volume:    candlestick.Volume,
	}
}

// tradeToProto converts a trade to a proto trade
func tradeToProto(trade *trade.Trade) *pb.Trade {
	if trade == nil {
		return nil
	}
	return &pb.Trade{
		Id:         trade.Id.String(),
		Quantity:   trade.Quantity,
		Price:      trade.Price,
		Commission: trade.Commission,
		CreatedAt:  trade.CreatedAt.Unix(),
	}
}

// signalToProto converts a signal to a proto signal
func signalToProto(signal models.Signal) *pb.Signal {
	return &pb.Signal{
		Id:        signal.Id.String(),
		Side:      pb.SignalSide(signal.Side),
		CreatedAt: signal.CreatedAt.Unix(),
	}
}

// orderToProto converts an order to a proto order
func orderToProto(order *order.Order) *pb.Order {
	if order == nil {
		return &pb.Order{}
	}

	var filledAt int64
	if order.FilledAt != nil {
		filledAt = order.FilledAt.Unix()
	}

	return &pb.Order{
		Id:        order.Id.String(),
		Side:      pb.OrderSide(order.Side),
		Type:      pb.OrderType(order.Type),
		Status:    pb.OrderStatus(order.Status),
		Quantity:  order.Quantity,
		Price:     order.Price,
		CreatedAt: order.CreatedAt.Unix(),
		FilledAt:  filledAt,
	}
}

// positionToProto converts a position to a proto position
func positionToProto(position *position.Position) *pb.Position {
	if position == nil {
		return &pb.Position{}
	}

	var closedAt int64
	if position.ClosedAt != nil {
		closedAt = position.ClosedAt.Unix()
	}

	return &pb.Position{
		Id:         position.Id.String(),
		Side:       pb.PositionSide(position.Side),
		Quantity:   position.Quantity,
		EntryPrice: position.EntryPrice,
		Status:     pb.PositionStatus(position.Status),
		CreatedAt:  position.CreatedAt.Unix(),
		ClosedAt:   closedAt,
		ExitPrice:  *position.ExitPrice,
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
		Cash:         backtest.Cash,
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
	return &pb.Indicator{
		Id:          indicator.Id,
		Name:        indicator.Name,
		Acronym:     indicator.Acronym,
		Description: indicator.Description,
		Category:    indicator.Category,
		Tags:        indicator.Tags,
	}
}

// ValuesToProto converts a list of float64 to a proto series
func ValuesToProto(values []float64) *pb.Series {
	return &pb.Series{
		Values: values,
	}
}

// backtestConfigsFromProto converts a proto backtest config to a backtest config
func backtestConfigsFromProto(configs *pb.BacktestConfigs) *models.BacktestConfigs {
	return &models.BacktestConfigs{
		InitialCapital: configs.InitialCapital,
		CommissionPtc:  configs.CommissionPtc,
	}
}

// brokerToProto converts a broker to a proto broker
func brokerToProto(broker *models.Broker) *pb.Broker {
	if broker == nil {
		return &pb.Broker{}
	}
	return &pb.Broker{
		Id:   broker.Id,
		Name: broker.Name,
	}
}

// symbolToProto converts a symbol to a proto symbol
func symbolToProto(symbol *models.Symbol) *pb.Symbol {
	if symbol == nil {
		return &pb.Symbol{}
	}
	return &pb.Symbol{
		Id:   symbol.Id,
		Name: symbol.Name,
	}
}

// intervalToProto converts an interval to a proto interval
func intervalToProto(interval *models.Interval) *pb.Interval {
	if interval == nil {
		return &pb.Interval{}
	}
	return &pb.Interval{
		Id:   interval.Id,
		Name: interval.Name,
	}
}

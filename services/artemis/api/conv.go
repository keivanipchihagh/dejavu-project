package api

import (
	"time"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/samber/lo"
)

// candlestickToProto converts a candlestick to a proto candlestick
func candlestickToProto(candlestick *models.CandleStick) *pb.Candlestick {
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

// candlesticksToProtos converts a list of candlesticks to a list of proto candlesticks
func candlesticksToProtos(candlesticks []models.CandleStick) []*pb.Candlestick {
	if candlesticks == nil {
		return []*pb.Candlestick{}
	}
	return lo.Map(candlesticks, func(candlestick models.CandleStick, _ int) *pb.Candlestick {
		return candlestickToProto(&candlestick)
	})
}

// candlestickToModel converts a proto candlestick to a candlestick model
func candlestickToModel(candlestick *pb.Candlestick) models.CandleStick {
	if candlestick == nil {
		return models.CandleStick{}
	}
	return models.CandleStick{
		Timestamp: time.Unix(candlestick.Timestamp, 0),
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

// candlesticksToModels converts a list of proto candlesticks to a list of candlestick models
func candlesticksToModels(candlesticks []*pb.Candlestick) []models.CandleStick {
	if candlesticks == nil {
		return []models.CandleStick{}
	}
	return lo.Map(candlesticks, func(candlestick *pb.Candlestick, _ int) models.CandleStick {
		return candlestickToModel(candlestick)
	})
}

// tradeToProto converts a trade to a proto trade
func tradeToProto(trade *models.Trade) *pb.Trade {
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

// signalsToProtos converts a list of signals to a list of proto signals
func signalsToProtos(signals []models.Signal) []*pb.Signal {
	if signals == nil {
		return []*pb.Signal{}
	}
	return lo.Map(signals, func(signal models.Signal, _ int) *pb.Signal {
		return signalToProto(signal)
	})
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
func positionToProto(position *models.Position) *pb.Position {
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

// backtestsToProtos converts a list of backtests to a list of proto backtests
func backtestsToProtos(backtests []models.Backtest) []*pb.Backtest {
	if backtests == nil {
		return []*pb.Backtest{}
	}
	return lo.Map(backtests, func(backtest models.Backtest, _ int) *pb.Backtest {
		return backtestToProto(&backtest)
	})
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

// strategiesToProtos converts a list of strategies to a list of proto strategies
func strategiesToProtos(strategies []models.Strategy) []*pb.Strategy {
	if strategies == nil {
		return []*pb.Strategy{}
	}
	return lo.Map(strategies, func(strategy models.Strategy, _ int) *pb.Strategy {
		return strategyToProto(&strategy)
	})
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

// optimizationsToProtos converts a list of optimizations to a list of proto optimizations
func optimizationsToProtos(optimizations []models.Optimization) []*pb.Optimization {
	if optimizations == nil {
		return []*pb.Optimization{}
	}
	return lo.Map(optimizations, func(optimization models.Optimization, _ int) *pb.Optimization {
		return optimizationToProto(&optimization)
	})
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

// indicatorsToProtos converts a list of indicators to a list of proto indicators
func indicatorsToProtos(indicators []models.Indicator) []*pb.Indicator {
	if indicators == nil {
		return []*pb.Indicator{}
	}
	return lo.Map(indicators, func(indicator models.Indicator, _ int) *pb.Indicator {
		return indicatorToProto(&indicator)
	})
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

// brokersToProtos converts a list of brokers to a list of proto brokers
func brokersToProtos(brokers []models.Broker) []*pb.Broker {
	if brokers == nil {
		return []*pb.Broker{}
	}
	return lo.Map(brokers, func(broker models.Broker, _ int) *pb.Broker {
		return brokerToProto(&broker)
	})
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

// symbolsToProtos converts a list of symbols to a list of proto symbols
func symbolsToProtos(symbols []models.Symbol) []*pb.Symbol {
	if symbols == nil {
		return []*pb.Symbol{}
	}
	return lo.Map(symbols, func(symbol models.Symbol, _ int) *pb.Symbol {
		return symbolToProto(&symbol)
	})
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

// intervalsToProtos converts a list of intervals to a list of proto intervals
func intervalsToProtos(intervals []models.Interval) []*pb.Interval {
	if intervals == nil {
		return []*pb.Interval{}
	}
	return lo.Map(intervals, func(interval models.Interval, _ int) *pb.Interval {
		return intervalToProto(&interval)
	})
}

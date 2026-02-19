package api

import (
	"time"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/samber/lo"
)

func candlestickToProto(candlestick models.CandleStick) *pb.Candlestick {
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

func candlesticksToProto(candlesticks []models.CandleStick) []*pb.Candlestick {
	if candlesticks == nil {
		return []*pb.Candlestick{}
	}
	return lo.Map(candlesticks, func(candlestick models.CandleStick, _ int) *pb.Candlestick {
		return candlestickToProto(candlestick)
	})
}

func candlestickToModel(candlestick *pb.Candlestick) models.CandleStick {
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

func candlesticksToModels(candlesticks []*pb.Candlestick) []models.CandleStick {
	if candlesticks == nil {
		return []models.CandleStick{}
	}
	return lo.Map(candlesticks, func(candlestick *pb.Candlestick, _ int) models.CandleStick {
		return candlestickToModel(candlestick)
	})
}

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

func signalToProto(signal models.Signal) *pb.Signal {
	return &pb.Signal{
		Id:        signal.Id.String(),
		Side:      pb.SignalSide(signal.Side),
		Timestamp: signal.Timestamp.Unix(),
	}
}

func signalsToProto(signals []models.Signal) []*pb.Signal {
	if signals == nil {
		return []*pb.Signal{}
	}
	return lo.Map(signals, func(signal models.Signal, _ int) *pb.Signal {
		return signalToProto(signal)
	})
}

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

func backtestToProto(backtest *models.Backtest) *pb.Backtest {
	if backtest == nil {
		return &pb.Backtest{}
	}

	var candlesticks []*pb.Candlestick
	for _, candlestick := range backtest.Candlesticks {
		candlesticks = append(candlesticks, candlestickToProto(candlestick))
	}

	return &pb.Backtest{
		Id:                 backtest.Id.String(),
		Candlesticks:       candlesticks,
		BacktestParameters: backtestParametersToProto(backtest.Parameters),
		CreatedAt:          backtest.CreatedAt.Unix(),
	}
}

func backtestsToProto(backtests []models.Backtest) []*pb.Backtest {
	if backtests == nil {
		return []*pb.Backtest{}
	}
	return lo.Map(backtests, func(backtest models.Backtest, _ int) *pb.Backtest {
		return backtestToProto(&backtest)
	})
}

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

func strategiesToProto(strategies []models.Strategy) []*pb.Strategy {
	if strategies == nil {
		return []*pb.Strategy{}
	}
	return lo.Map(strategies, func(strategy models.Strategy, _ int) *pb.Strategy {
		return strategyToProto(&strategy)
	})
}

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

func optimizationsToProto(optimizations []models.Optimization) []*pb.Optimization {
	if optimizations == nil {
		return []*pb.Optimization{}
	}
	return lo.Map(optimizations, func(optimization models.Optimization, _ int) *pb.Optimization {
		return optimizationToProto(&optimization)
	})
}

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

func indicatorsToProto(indicators []models.Indicator) []*pb.Indicator {
	if indicators == nil {
		return []*pb.Indicator{}
	}
	return lo.Map(indicators, func(indicator models.Indicator, _ int) *pb.Indicator {
		return indicatorToProto(&indicator)
	})
}

func ValuesToProto(values []float64) *pb.Series {
	return &pb.Series{
		Values: values,
	}
}

func brokerToProto(broker *models.Broker) *pb.Broker {
	if broker == nil {
		return &pb.Broker{}
	}
	return &pb.Broker{
		Id:   broker.Id,
		Name: broker.Name,
	}
}

func brokersToProto(brokers []models.Broker) []*pb.Broker {
	if brokers == nil {
		return []*pb.Broker{}
	}
	return lo.Map(brokers, func(broker models.Broker, _ int) *pb.Broker {
		return brokerToProto(&broker)
	})
}

func symbolToProto(symbol *models.Symbol) *pb.Symbol {
	if symbol == nil {
		return &pb.Symbol{}
	}
	return &pb.Symbol{
		Id:   symbol.Id,
		Name: symbol.Name,
	}
}

func symbolsToProto(symbols []models.Symbol) []*pb.Symbol {
	if symbols == nil {
		return []*pb.Symbol{}
	}
	return lo.Map(symbols, func(symbol models.Symbol, _ int) *pb.Symbol {
		return symbolToProto(&symbol)
	})
}

func intervalToProto(interval *models.Interval) *pb.Interval {
	if interval == nil {
		return &pb.Interval{}
	}
	return &pb.Interval{
		Id:   interval.Id,
		Name: interval.Name,
	}
}

func intervalsToProto(intervals []models.Interval) []*pb.Interval {
	if intervals == nil {
		return []*pb.Interval{}
	}
	return lo.Map(intervals, func(interval models.Interval, _ int) *pb.Interval {
		return intervalToProto(&interval)
	})
}

func backtestParametersToModel(backtestParameters *pb.BacktestParameters) models.BacktestParameters {
	return models.BacktestParameters{
		Capital:       backtestParameters.Capital,
		CommissionPtc: backtestParameters.CommissionPtc,
	}
}

func backtestParametersToProto(backtestParameters models.BacktestParameters) *pb.BacktestParameters {
	return &pb.BacktestParameters{
		Capital:       backtestParameters.Capital,
		CommissionPtc: backtestParameters.CommissionPtc,
	}
}

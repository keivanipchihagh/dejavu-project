package api

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/pb/v1"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
)

// brokerToProto converts a broker to a proto broker
func brokerToProto(broker hermesModels.Broker) *pb.Broker {
	return &pb.Broker{
		Id:   broker.Id,
		Name: broker.Name,
	}
}

// symbolToProto converts a symbol to a proto symbol
func symbolToProto(symbol hermesModels.Symbol) *pb.Symbol {
	return &pb.Symbol{
		Id:   symbol.Id,
		Name: symbol.Name,
	}
}

// candlestickToProto converts a candlestick to a proto candlestick
func candlestickToProto(candlestick hermesModels.CandleStick) *pb.Candlestick {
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

// tradeToProto converts a trade to a proto trade
func tradeToProto(trade models.Trade) *pb.Trade {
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
func signalToProto(signal models.Signal) *pb.Signal {
	return &pb.Signal{
		Id:        signal.Id.String(),
		Side:      pb.SignalSide(signal.Side),
		Price:     signal.Price.String(),
		CreatedAt: signal.CreatedAt.Unix(),
	}
}

// orderToProto converts an order to a proto order
func orderToProto(order models.Order) *pb.Order {
	return &pb.Order{
		Id:        order.Id.String(),
		Side:      pb.OrderSide(order.Side),
		Type:      pb.OrderType(order.Type),
		Status:    pb.OrderStatus(order.Status),
		Quantity:  order.Quantity.String(),
		Price:     order.Price.String(),
		CreatedAt: order.CreatedAt.Unix(),
		FilledAt:  order.FilledAt.Unix(),
		ExpiresAt: order.ExpiresAt.Unix(),
	}
}

// positionToProto converts a position to a proto position
func positionToProto(position models.Position) *pb.Position {
	return &pb.Position{
		Id:         position.Id.String(),
		Side:       pb.PositionSide(position.Side),
		Quantity:   position.Quantity.String(),
		EntryPrice: position.EntryPrice.String(),
		Status:     pb.PositionStatus(position.Status),
		CreatedAt:  position.CreatedAt.Unix(),
		ClosedAt:   position.ClosedAt.Unix(),
		ExitPrice:  position.ExitPrice.String(),
	}
}

// backtestToProto converts a backtest to a proto backtest
func backtestToProto(backtest models.Backtest) *pb.Backtest {
	return &pb.Backtest{
		Id:           backtest.Id.String(),
		Position:     positionToProto(*backtest.Position),
		Trades:       []*pb.Trade{},
		Orders:       []*pb.Order{},
		Signals:      []*pb.Signal{},
		Candlesticks: []*pb.Candlestick{},
		Cash:         backtest.Cash.String(),
		CreatedAt:    backtest.CreatedAt.Unix(),
	}
}

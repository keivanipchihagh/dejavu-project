package pkg

import (
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrInvalidQuantity   = errors.New("invalid quantity")
	ErrInvalidPrice      = errors.New("invalid price")
	ErrInvalidCommission = errors.New("invalid commission")
	// Order Status
	ErrInvalidOrderStatus = errors.New("invalid order status")
	// Order Side
	ErrInvalidOrderSide = errors.New("invalid order side")
	ErrUnknownOrderSide = errors.New("unknown order side value")
	// Order Type
	ErrInvalidOrderType = errors.New("invalid order type")
	ErrUnknownOrderType = errors.New("unknown order type value")
	// Position Side
	ErrInvalidPositionSide = errors.New("invalid position side")
	ErrUnknownPositionSide = errors.New("unknown position side value")
	// Position Status
	ErrInvalidPositionStatus = errors.New("invalid position status")
	ErrUnknownPositionStatus = errors.New("unknown position status value")
	// Signal Side
	ErrInvalidSignalSide = errors.New("invalid signal side")
	ErrUnknownSignalSide = errors.New("unknown signal side value")
	// Position
	ErrInvalidPosition = errors.New("invalid position")
	ErrClosedPosition  = errors.New("position is closed")
	// Stop-loss
	ErrInvalidStopLoss      = errors.New("invalid stop-loss")
	ErrInvalidStopLossPrice = errors.New("invalid stop-loss price")
	// Take-profit
	ErrInvalidTakeProfit      = errors.New("invalid take-profit")
	ErrInvalidTakeProfitPrice = errors.New("invalid take-profit price")
	// Indicators
	ErrIndicatorNotFound   = status.Error(codes.NotFound, "indicator not found")
	ErrInsufficientCandles = status.Error(codes.InvalidArgument, "insufficient candles")
	ErrInvalidParameters   = status.Error(codes.InvalidArgument, "invalid parameters")
	// Strategies
	ErrStrategyNotFound = status.Error(codes.NotFound, "strategy not found")
	// Backtests
	ErrBacktestNotFound = status.Error(codes.NotFound, "backtest not found")
	// Optimizations
	ErrOptimizationNotFound = status.Error(codes.NotFound, "optimization not found")
	// Brokers
	ErrBrokerNotFound = status.Error(codes.NotFound, "broker not found")
	// Symbols
	ErrSymbolNotFound = status.Error(codes.NotFound, "symbol not found")
	// Intervals
	ErrIntervalNotFound = status.Error(codes.NotFound, "interval not found")
)

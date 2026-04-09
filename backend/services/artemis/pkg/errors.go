package pkg

import (
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	InternalError = status.Error(codes.Internal, "oops! something went wrong")
	// Parameter
	ErrInvalidParameters = status.Error(codes.InvalidArgument, "invalid parameters")
	// OrderStatus
	ErrInvalidOrderStatus = errors.New("invalid order status")
	ErrUnknownOrderStatus = errors.New("unknown order status value")
	// OrderSide
	ErrUnknownOrderSide = errors.New("unknown order side value")
	// OrderType
	ErrUnknownOrderType = errors.New("unknown order type value")
	// Indicator
	ErrIndicatorNotFound   = status.Error(codes.NotFound, "indicator not found")
	ErrInsufficientCandles = status.Error(codes.InvalidArgument, "insufficient candles")
	// Strategy
	ErrStrategyNotFound = status.Error(codes.NotFound, "strategy not found")
	// Backtest
	ErrBacktestInvalidId = status.Error(codes.InvalidArgument, "invalud backtest id")
	ErrBacktestNotFound  = status.Error(codes.NotFound, "backtest not found")
	// Optimization
	ErrOptimizationInvalidId = status.Error(codes.InvalidArgument, "invalid optimization id")
	ErrOptimizationNotFound  = status.Error(codes.NotFound, "optimization not found")
	// Broker
	ErrBrokerNotFound = status.Error(codes.NotFound, "broker not found")
	// Symbol
	ErrSymbolNotFound = status.Error(codes.NotFound, "symbol not found")
	// Interval
	ErrIntervalNotFound = status.Error(codes.NotFound, "interval not found")
	// Wishlist
	ErrWishlistInvalidEmail = status.Error(codes.InvalidArgument, "invalid email address")
	// Newsletter
	ErrNewsletterInvalidEmail = status.Error(codes.InvalidArgument, "invalid email address")
	// Auth
	ErrAuthInvalidEmail       = status.Error(codes.InvalidArgument, "invalid email address")
	ErrAuthInvalidPassword    = status.Error(codes.InvalidArgument, "password must be at least 8 characters with uppercase, lowercase, number, and special character")
	ErrAuthInvalidName        = status.Error(codes.InvalidArgument, "first name and last name are required")
	ErrAuthEmailExists        = status.Error(codes.AlreadyExists, "email already exists")
	ErrAuthInvalidCredentials = status.Error(codes.Unauthenticated, "invalid email or password")
)

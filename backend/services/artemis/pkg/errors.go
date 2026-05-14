package pkg

import (
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	InternalError             = status.Error(codes.Internal, "internal server error")
	ErrInvalidParameters      = status.Error(codes.InvalidArgument, "invalid parameters")
	ErrInvalidOrderStatus     = errors.New("invalid order status")
	ErrUnknownOrderStatus     = errors.New("unknown order status value")
	ErrUnknownOrderSide       = errors.New("unknown order side value")
	ErrUnknownOrderType       = errors.New("unknown order type value")
	ErrIndicatorNotFound      = status.Error(codes.NotFound, "indicator not found")
	ErrInsufficientCandles    = status.Error(codes.InvalidArgument, "insufficient candles")
	ErrStrategyNotFound       = status.Error(codes.NotFound, "strategy not found")
	ErrBacktestNotFound       = status.Error(codes.NotFound, "backtest not found")
	ErrOptimizationInvalidId  = status.Error(codes.InvalidArgument, "invalid optimization id")
	ErrOptimizationNotFound   = status.Error(codes.NotFound, "optimization not found")
	ErrBrokerNotFound         = status.Error(codes.NotFound, "broker not found")
	ErrMarketNotFound         = status.Error(codes.NotFound, "market not found")
	ErrTimeframeNotFound      = status.Error(codes.NotFound, "timeframe not found")
	ErrWishlistInvalidEmail   = status.Error(codes.InvalidArgument, "invalid email address")
	ErrNewsletterInvalidEmail = status.Error(codes.InvalidArgument, "invalid email address")
	ErrAuthInvalidEmail       = status.Error(codes.InvalidArgument, "invalid email address")
	ErrAuthInvalidPassword    = status.Error(codes.InvalidArgument, "password must be at least 8 characters with uppercase, lowercase, number, and special character")
	ErrAuthInvalidName        = status.Error(codes.InvalidArgument, "first name and last name are required")
	ErrAuthEmailExists        = status.Error(codes.AlreadyExists, "email already exists")
	ErrAuthInvalidCredentials = status.Error(codes.Unauthenticated, "invalid email or password")
	ErrJwtUnauthenticated     = status.Error(codes.Unauthenticated, "unauthenticated")
	ErrJwtUnauthorized        = status.Error(codes.Unauthenticated, "unauthorized")
	ErrAlertNotFound          = status.Error(codes.NotFound, "alert not found")
	ErrAlertInvalidId         = status.Error(codes.InvalidArgument, "invalid alert id")
	ErrWalkForwardNotFound    = status.Error(codes.NotFound, "walk-forward not found")
	ErrWalkForwardInvalidConfig = status.Error(codes.InvalidArgument, "invalid walk-forward config: is, oos, step must be > 0 and mode must be rolling or anchored")
	ErrWalkForwardNoSegments    = status.Error(codes.InvalidArgument, "walk-forward window schedule produces no segments for the given candle range")
)

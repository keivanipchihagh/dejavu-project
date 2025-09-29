package pkg

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	// Brokers
	ErrBrokerNotFound = status.Error(codes.NotFound, "broker not found")
	// Symbols
	ErrSymbolNotFound = status.Error(codes.NotFound, "symbol not found")
	// Intervals
	ErrIntervalNotFound = status.Error(codes.NotFound, "interval not found")
	// Users
	ErrUserNotFound = status.Error(codes.NotFound, "user not found")
)

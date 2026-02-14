package websocket

import (
	"math"
	"time"
)

type RetryStrategy struct {
	initialDelay      time.Duration // The initial delay for the first attempt.
	maxDelay          time.Duration // The maximum delay for all attempts.
	backoffMultiplier float64       // The multiplier for the exponential backoff delay calculation.
	attempts          int           // The number of attempts.
}

// NewRetryStrategy creates a new RetryStrategy with the given parameters.
func NewRetryStrategy(maxDelay time.Duration, backoffMultiplier float64) *RetryStrategy {
	return &RetryStrategy{
		initialDelay:      time.Second,
		maxDelay:          maxDelay,
		backoffMultiplier: backoffMultiplier,
		attempts:          0,
	}
}

// CalculateBackoffDelay calculates the next reconnection delay with exponential backoff
func (b *RetryStrategy) CalculateBackoffDelay() time.Duration {
	// Increment the number of attempts
	b.attempts++
	// Calculate the delay using the exponential backoff formula
	delay := float64(b.initialDelay) * math.Pow(b.backoffMultiplier, float64(b.attempts))
	// If the delay is greater than the maximum delay, set it to the maximum delay
	delay = math.Min(delay, float64(b.maxDelay))

	return time.Duration(delay)
}

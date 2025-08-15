package websocket

import "time"

type BackoffStrategy struct {
	initialDelay      time.Duration // The initial delay for the first attempt.
	maxDelay          time.Duration // The maximum delay for all attempts.
	backoffMultiplier float64       // The multiplier for the exponential backoff delay calculation.
}

// NewBackoffStrategy creates a new BackoffStrategy with the given parameters.
func NewBackoffStrategy(initialDelay, maxDelay time.Duration, backoffMultiplier float64) *BackoffStrategy {
	return &BackoffStrategy{
		initialDelay:      initialDelay,
		maxDelay:          maxDelay,
		backoffMultiplier: backoffMultiplier,
	}
}

// CalculateBackoffDelay calculates the next reconnection delay with exponential backoff
func (b *BackoffStrategy) CalculateBackoffDelay(attempt int64) time.Duration {
	delay := float64(b.initialDelay) * b.backoffMultiplier * float64(attempt)
	if delay > float64(b.maxDelay) {
		return b.maxDelay
	}
	return time.Duration(delay)
}

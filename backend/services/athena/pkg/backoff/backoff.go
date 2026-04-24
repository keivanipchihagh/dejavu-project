// Package backoff provides exponential backoff with jitter for WebSocket reconnect loops.
//
// Each call to Next returns the delay to sleep before the next reconnect attempt.
// The delay starts at Min, scales by Factor on every call (up to Max), and has ±JitterFraction
// random jitter applied to avoid thundering-herd when multiple brokers reconnect at once.
//
// Call Reset after a connection has been stable for at least StableThreshold so that
// a brief drop doesn't penalise the next reconnect with a long wait.

package backoff

import (
	"math/rand"
	"time"
)

const (
	Min             = 1 * time.Second  // Initial and minimum delay
	Max             = 60 * time.Second // Maximum delay
	Factor          = 1.5              // Multiplier per attempt
	StableThreshold = 30 * time.Second // Connection age that warrants a Reset
	JitterFraction  = 0.2              // ±20% jitter applied to each delay
)

type Backoff struct {
	current        time.Duration
	min            time.Duration
	max            time.Duration
	factor         float64
	jitterFraction float64
}

type Option func(*Backoff)

func WithMin(d time.Duration) Option {
	return func(b *Backoff) { b.min = d }
}

func WithMax(d time.Duration) Option {
	return func(b *Backoff) { b.max = d }
}

func WithFactor(f float64) Option {
	return func(b *Backoff) { b.factor = f }
}

func WithJitterFraction(f float64) Option {
	return func(b *Backoff) { b.jitterFraction = f }
}

func New(opts ...Option) *Backoff {
	backoff := &Backoff{
		min:            Min,
		max:            Max,
		factor:         Factor,
		jitterFraction: JitterFraction,
	}
	for _, opt := range opts {
		opt(backoff)
	}
	backoff.current = backoff.min
	return backoff
}

// Next returns the next sleep duration (with jitter) and advances the state.
func (b *Backoff) Next() time.Duration {
	jitter := time.Duration((rand.Float64()*b.jitterFraction*2 - b.jitterFraction) * float64(b.current))
	d := max(b.current+jitter, b.min)
	b.current = min(time.Duration(float64(b.current)*b.factor), b.max)
	return d
}

// Reset sets the delay back to min.
func (b *Backoff) Reset() { b.current = b.min }

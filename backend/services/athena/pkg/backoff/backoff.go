// Package backoff provides exponential backoff with jitter for WebSocket reconnect loops.
//
// Each call to Next returns the delay to sleep before the next reconnect attempt.
// The delay starts at Min, doubles on every call (up to Max), and has ±20% random
// jitter applied to avoid thundering-herd when multiple brokers reconnect at once.
//
// Call Reset after a connection has been stable for at least StableThreshold so that
// a brief drop doesn't penalise the next reconnect with a long wait.
package backoff

import (
	"math/rand"
	"time"
)

const (
	Min             = 1 * time.Second  // initial and minimum delay
	Max             = 60 * time.Second // delay cap
	Factor          = 2.0              // multiplier per attempt
	StableThreshold = 30 * time.Second // connection age that warrants a Reset
)

// Backoff holds the current delay state. Use New to create one.
type Backoff struct {
	current time.Duration
}

func New() *Backoff { return &Backoff{current: Min} }

// Next returns the next sleep duration (with jitter) and advances the state.
func (b *Backoff) Next() time.Duration {
	jitter := time.Duration((rand.Float64()*0.4 - 0.2) * float64(b.current))
	d := max(b.current+jitter, Min)
	b.current = min(time.Duration(float64(b.current)*Factor), Max)
	return d
}

// Reset sets the delay back to Min. Call this after a stable connection.
func (b *Backoff) Reset() { b.current = Min }

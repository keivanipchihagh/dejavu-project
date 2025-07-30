package pool

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/panjf2000/ants/v2"
	"github.com/sirupsen/logrus"
)

// WorkerPool handles concurrent processing of items of type T.
// The user provides a handler function to process each item.
type WorkerPool[T any] struct {
	pool   *ants.PoolWithFunc
	wg     sync.WaitGroup
	ctx    context.Context
	cancel context.CancelFunc
}

// NewWorkPool creates a WorkerPool with a given size and idle expiry duration.
//
// poolSize: 		number of workers available for processing
// expiryDuration:  duration after which idle workers are released
// handler:   		function to process each item of type T
func NewWorkPool[T any](poolSize int, expiryDuration time.Duration, handler func(ctx context.Context, item T)) (*WorkerPool[T], error) {
	ctx, cancel := context.WithCancel(context.Background())

	// Wrap handler to match ants.PoolWithFunc signature (func(interface{}))
	var wp *WorkerPool[T]
	poolFunc := func(i any) {
		// Mark work done when finished
		d := wp
		d.wg.Done()

		// Type assert to T
		item, ok := i.(T)
		if !ok {
			logrus.Errorf("workerpool: invalid type %T, expected %T", i, item)
			return
		}

		// Call user-provided handler
		handler(d.ctx, item)
	}

	antsPool, err := ants.NewPoolWithFunc(poolSize, poolFunc,
		ants.WithExpiryDuration(expiryDuration), // Expiry time for unused workers
		ants.WithPreAlloc(true),                 // preallocate to avoid allocation overhead
		ants.WithNonblocking(false),             // block when pool is full instead of returning an error
		ants.WithLogger(logrus.StandardLogger()),
		ants.WithPanicHandler(func(e any) {
			logrus.Errorf("workerpool panic: %v", e)
		}))
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to create worker pool: %w", err)
	}

	wp = &WorkerPool[T]{
		pool:   antsPool,
		ctx:    ctx,
		cancel: cancel,
	}
	return wp, nil
}

// Submit enqueues an item for processing.
// It blocks if the pool is full, applying backpressure.
func (wp *WorkerPool[T]) Submit(item T) error {
	// Do not accept new work if shutting down
	select {
	case <-wp.ctx.Done():
		return fmt.Errorf("workerpool is shutting down")
	default:
	}

	wp.wg.Add(1)
	if err := wp.pool.Invoke(item); err != nil {
		wp.wg.Done()
		logrus.WithError(err).Warn("workerpool: pool is full, backpressure applied")
		return err
	}
	return nil
}

// Running returns the number of workers currently processing items.
func (wp *WorkerPool[T]) Running() int {
	return wp.pool.Running()
}

// Waiting returns the number of items waiting in the queue.
func (wp *WorkerPool[T]) Waiting() int {
	return wp.pool.Waiting()
}

// Close gracefully shuts down the pool, waiting up to timeout for tasks to finish.
// It stops accepting new items, waits for in-flight tasks, then releases resources.
func (wp *WorkerPool[T]) Close(timeout time.Duration) {
	// Prevent new submissions
	wp.cancel()

	// Wait for current tasks or timeout
	done := make(chan struct{})
	go func() {
		wp.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		logrus.Info("workerpool: all tasks completed gracefully")
	case <-time.After(timeout):
		logrus.Warnf("workerpool: timeout %v reached, forcing shutdown", timeout)
	}

	wp.pool.Release()
}

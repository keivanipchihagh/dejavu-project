package websocket

import (
	"context"
	"sync"
	"time"

	"github.com/dejavu-project/services/hermes/internal/config"
	"github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/dejavu-project/services/hermes/pkg/repositories"
	"github.com/sirupsen/logrus"
)

// CandleStickQueue manages a thread-safe queue of candlesticks for batch processing.
// It provides automatic flushing based on queue size and time intervals to optimize
// database write performance while maintaining low latency for incoming data.
type CandleStickQueue struct {
	repo         repositories.CandleStickRepo
	queue        []models.CandleStick
	queueMu      sync.RWMutex
	maxQueueSize int
	flushTimer   *time.Timer
	ctx          context.Context
	cancel       context.CancelFunc
	logger       *logrus.Entry
}

// NewCandleStickQueue creates a new candlestick queue with the given configuration.
// The queue will automatically flush when it reaches maxQueueSize or after flushInterval.
func NewCandleStickQueue(ctx context.Context, repo repositories.CandleStickRepo, cfg *config.WebsocketConfig) *CandleStickQueue {
	ctx, cancel := context.WithCancel(ctx)

	cq := &CandleStickQueue{
		repo:         repo,
		queue:        make([]models.CandleStick, 0, cfg.QueueMaxSize), // Pre-allocate capacity
		maxQueueSize: cfg.QueueMaxSize,
		ctx:          ctx,
		cancel:       cancel,
		logger: logrus.WithFields(logrus.Fields{
			"max_size":       cfg.QueueMaxSize,
			"flush_interval": cfg.QueueFlushInterval.String(),
		}),
	}

	cq.startFlushTimer(cfg.QueueFlushInterval)
	return cq
}

// startFlushTimer starts a background goroutine that periodically flushes the queue.
// The timer automatically resets after each flush operation.
func (cq *CandleStickQueue) startFlushTimer(interval time.Duration) {
	cq.flushTimer = time.NewTimer(interval)

	go func() {
		defer cq.flushTimer.Stop()

		for {
			select {
			case <-cq.flushTimer.C:
				cq.logger.Debug("auto flushing queue")
				cq.Flush()
				cq.flushTimer.Reset(interval)
			case <-cq.ctx.Done():
				cq.logger.Debug("flush timer stopped")
				return
			}
		}
	}()
}

// Add appends a candlestick to the queue and triggers an immediate flush if the queue is full.
// This method is thread-safe and uses a read lock for better concurrency.
func (cq *CandleStickQueue) Add(candleStick models.CandleStick) {
	cq.queueMu.Lock()
	defer cq.queueMu.Unlock()

	cq.queue = append(cq.queue, candleStick)

	// Trigger immediate flush if queue reaches capacity
	if len(cq.queue) >= cq.maxQueueSize {
		cq.logger.Debug("queue at capacity, triggering flush")
		go cq.Flush()
	}
}

// Flush extracts all candlesticks from the queue and persists them to the database.
// The mutex is released immediately after copying the data to avoid blocking
// other operations during the potentially slow database write.
func (cq *CandleStickQueue) Flush() {
	// Extract data under lock
	candles := cq.extractQueueData()

	if len(candles) == 0 {
		return
	}

	logger := cq.logger.WithField("batch_size", len(candles))

	// Persist data without holding the lock
	if err := cq.persistBatch(candles); err != nil {
		logger.WithError(err).Error("failed to flush")
	} else {
		logger.Debug("successfully flushed")
	}
}

// extractQueueData safely extracts all data from the queue and resets it.
// This method must be called while holding the write lock.
func (cq *CandleStickQueue) extractQueueData() []models.CandleStick {
	cq.queueMu.Lock()
	defer cq.queueMu.Unlock()

	if len(cq.queue) == 0 {
		return nil
	}

	// Create a copy of the current queue and reset the original
	candles := make([]models.CandleStick, len(cq.queue))
	copy(candles, cq.queue)
	cq.queue = cq.queue[:0] // Reset slice while preserving capacity

	return candles
}

// persistBatch persists the given candlesticks to the database.
// This method is called without holding any locks to avoid blocking other operations.
func (cq *CandleStickQueue) persistBatch(candles []models.CandleStick) error {
	return cq.repo.CreateBatch(cq.ctx, candles)
}

// Close gracefully shuts down the queue, ensuring all remaining data is flushed.
// This method should be called when the service is shutting down.
func (cq *CandleStickQueue) Close() {
	cq.logger.Debug("shutting down queue")

	// Stop the flush timer goroutine
	cq.cancel()

	// Flush any remaining items in the queue
	cq.Flush()

	cq.logger.Debug("queue shutdown complete")
}

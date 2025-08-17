package repositories

import (
	"context"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/sirupsen/logrus"
)

type CandleStick struct {
	client *postgres.PostgresClient
	logger *logrus.Entry
}

type CandleStickRepo interface {
	InitSchema(ctx context.Context) error
	Create(ctx context.Context, candle models.CandleStick) error
	CreateBatch(ctx context.Context, candles []models.CandleStick) error
	Update(ctx context.Context, symbol *models.CandleStick) error
	Upsert(ctx context.Context, candle *models.CandleStick) error
}

func NewCandleStickRepo(client *postgres.PostgresClient) CandleStickRepo {
	candleStick := &CandleStick{
		client: client,
		logger: logrus.WithField("module", "candlestick_repo"),
	}
	if err := candleStick.InitSchema(context.Background()); err != nil {
		panic(err)
	}
	return candleStick
}

func (r *CandleStick) InitSchema(ctx context.Context) error {
	// Create table
	query := `
		CREATE TABLE IF NOT EXISTS candlesticks_ticks (
			event_time TIMESTAMPTZ NOT NULL,
			broker VARCHAR(16) NOT NULL,	-- Denormalized for performance
			symbol VARCHAR(16) NOT NULL,	-- Denormalized for performance
			interval VARCHAR(4) NOT NULL,	-- Denormalized for performance
			timestamp TIMESTAMPTZ NOT NULL,	
			open DECIMAL(20,8) NOT NULL,
			high DECIMAL(20,8) NOT NULL,
			low DECIMAL(20,8) NOT NULL,
			close DECIMAL(20,8) NOT NULL,
			volume DECIMAL(20,8) NOT NULL,
			number_of_trades BIGINT NOT NULL,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		);
	`
	_, err := r.client.Exec(ctx, query)
	if err != nil {
		return err
	}

	// Create hypertable
	_, err = r.client.Exec(ctx, "SELECT create_hypertable('candlesticks_ticks', 'timestamp', if_not_exists => TRUE);")
	if err != nil {
		return err
	}

	// Add retention policy
	_, err = r.client.Exec(ctx, "SELECT add_retention_policy('candlesticks_ticks', INTERVAL '1 hour');")
	if err != nil {
		return err
	}

	return nil
}

func (r *CandleStick) Create(ctx context.Context, candle models.CandleStick) error {
	query := `
		INSERT INTO candlesticks_ticks (event_time, broker, symbol, timestamp, interval, open, high, low, close, volume, number_of_trades)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := r.client.Exec(ctx, query,
		candle.EventTime, candle.Broker, candle.Symbol, candle.Timestamp, candle.Interval,
		candle.Open, candle.High, candle.Low, candle.Close, candle.Volume, candle.NumberOfTrades)

	if err != nil {
		r.logger.WithError(err).Error("failed to insert candlestick")
		return err
	}
	return nil
}

func (r *CandleStick) CreateBatch(ctx context.Context, candles []models.CandleStick) error {
	// Start a transaction for batch insert
	tx, err := r.client.Begin(ctx)
	if err != nil {
		r.logger.WithError(err).Error("failed to begin transaction for batch insert")
		return err
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil {
			r.logger.WithError(err).Error("failed to rollback transaction")
		}
	}()

	// Prepare the batch insert statement
	query := `
		INSERT INTO candlesticks_ticks (event_time, broker, symbol, timestamp, interval, open, high, low, close, volume, number_of_trades)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	// Execute batch insert
	for _, candle := range candles {
		_, err := tx.Exec(ctx, query,
			candle.EventTime, candle.Broker, candle.Symbol, candle.Timestamp, candle.Interval,
			candle.Open, candle.High, candle.Low, candle.Close, candle.Volume, candle.NumberOfTrades)
		if err != nil {
			r.logger.WithError(err).Error("failed to insert candlestick in batch")
			return err
		}
	}

	// Commit the transaction
	if err := tx.Commit(ctx); err != nil {
		r.logger.WithError(err).Error("failed to commit batch insert transaction")
		return err
	}

	r.logger.WithField("count", len(candles)).Debug("successfully inserted candlesticks batch")
	return nil
}

func (r *CandleStick) Update(ctx context.Context, candle *models.CandleStick) error {
	query := `
		UPDATE candlesticks_ticks
		SET event_time = $1, interval = $2, open = $3, high = $4, low = $5, close = $6, volume = $7, number_of_trades = $8
		WHERE broker = $9 AND symbol = $10 AND timestamp = $11
	`
	_, err := r.client.Exec(ctx, query,
		candle.EventTime, candle.Interval, candle.Open, candle.High, candle.Low, candle.Close, candle.Volume, candle.NumberOfTrades,
		candle.Broker, candle.Symbol, candle.Timestamp)
	return err
}

func (r *CandleStick) Upsert(ctx context.Context, candle *models.CandleStick) error {
	query := `
		INSERT INTO candlesticks_ticks (event_time, broker, symbol, timestamp, interval, open, high, low, close, volume, number_of_trades)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (broker, symbol, timestamp)
		DO UPDATE SET event_time = $1, interval = $5, open = $6, high = $7, low = $8, close = $9, volume = $10, number_of_trades = $11
	`
	_, err := r.client.Exec(ctx, query,
		candle.EventTime, candle.Broker, candle.Symbol, candle.Timestamp, candle.Interval,
		candle.Open, candle.High, candle.Low, candle.Close, candle.Volume, candle.NumberOfTrades)
	return err
}

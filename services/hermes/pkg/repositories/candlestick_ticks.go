package repositories

import (
	"context"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/sirupsen/logrus"
)

type CandleStick struct {
	client *postgres.PostgresClient
}

type CandleStickRepo interface {
	InitSchema(ctx context.Context) error
	Create(ctx context.Context, candle models.CandleStick) error
	Update(ctx context.Context, symbol *models.CandleStick) error
	Upsert(ctx context.Context, candle *models.CandleStick) error
}

func NewCandleStickRepo(client *postgres.PostgresClient) CandleStickRepo {
	candleStick := &CandleStick{
		client: client,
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
			broker VARCHAR(256) NOT NULL,	-- Denormalized for performance
			symbol VARCHAR(256) NOT NULL,	-- Denormalized for performance
			interval VARCHAR(256) NOT NULL,	-- Denormalized for performance
			timestamp TIMESTAMPTZ NOT NULL,	
			close_time TIMESTAMPTZ NOT NULL,
			open DECIMAL(20,8) NOT NULL,
			high DECIMAL(20,8) NOT NULL,
			low DECIMAL(20,8) NOT NULL,
			close DECIMAL(20,8) NOT NULL,
			volume DECIMAL(20,8) NOT NULL,
			number_of_trades BIGINT NOT NULL,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW(),
			PRIMARY KEY (broker, symbol, timestamp)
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
	return err
}

func (r *CandleStick) Create(ctx context.Context, candle models.CandleStick) error {
	query := `
		INSERT INTO candlesticks_ticks (event_time, broker, symbol, timestamp, close_time, interval, open, high, low, close, volume, number_of_trades)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`
	_, err := r.client.Exec(ctx, query,
		candle.EventTime, candle.Broker, candle.Symbol, candle.Timestamp, candle.CloseTime, candle.Interval,
		candle.Open, candle.High, candle.Low, candle.Close, candle.Volume, candle.NumberOfTrades)

	if err != nil {
		logrus.WithError(err).Error("failed to insert candlestick")
		return err
	}
	return nil
}

func (r *CandleStick) Update(ctx context.Context, candle *models.CandleStick) error {
	query := `
		UPDATE candlesticks_ticks
		SET event_time = $1, close_time = $2, interval = $3, open = $4, high = $5, low = $6, close = $7, volume = $8, number_of_trades = $9
		WHERE broker = $10 AND symbol = $11 AND timestamp = $12
	`
	_, err := r.client.Exec(ctx, query,
		candle.EventTime, candle.CloseTime, candle.Interval, candle.Open, candle.High, candle.Low, candle.Close, candle.Volume, candle.NumberOfTrades,
		candle.Broker, candle.Symbol, candle.Timestamp)
	return err
}

func (r *CandleStick) Upsert(ctx context.Context, candle *models.CandleStick) error {
	query := `
		INSERT INTO candlesticks_ticks (event_time, broker, symbol, timestamp, close_time, interval, open, high, low, close, volume, number_of_trades)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		ON CONFLICT (broker, symbol, timestamp)
		DO UPDATE SET event_time = $1, close_time = $5, interval = $6, open = $7, high = $8, low = $9, close = $10, volume = $11, number_of_trades = $12
	`
	_, err := r.client.Exec(ctx, query,
		candle.EventTime, candle.Broker, candle.Symbol, candle.Timestamp, candle.CloseTime, candle.Interval,
		candle.Open, candle.High, candle.Low, candle.Close, candle.Volume, candle.NumberOfTrades)
	return err
}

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
	Insert(ctx context.Context, candle models.CandleStick) error
}

func NewCandleStickRepo(client *postgres.PostgresClient) CandleStickRepo {
	return &CandleStick{
		client: client,
	}
}

func (r *CandleStick) InitSchema(ctx context.Context) error {
	query := `
		CREATE TABLE IF NOT EXISTS candlesticks (
			event_time BIGINT NOT NULL,
			broker VARCHAR(20) NOT NULL,
			symbol VARCHAR(20) NOT NULL,
			timestamp BIGINT NOT NULL,
			close_time BIGINT NOT NULL,
			interval VARCHAR(5) NOT NULL,
			open DECIMAL(20,8) NOT NULL,
			high DECIMAL(20,8) NOT NULL,
			low DECIMAL(20,8) NOT NULL,
			close DECIMAL(20,8) NOT NULL,
			volume DECIMAL(20,8) NOT NULL,
			number_of_trades BIGINT NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			PRIMARY KEY (broker, symbol, timestamp)
		);

		CREATE INDEX IF NOT EXISTS idx_candlesticks_symbol ON candlesticks(symbol, broker, timestamp);
	`
	_, err := r.client.Exec(ctx, query)
	return err
}

func (r *CandleStick) Insert(ctx context.Context, candle models.CandleStick) error {
	query := `
		INSERT INTO candlesticks (event_time, broker, symbol, timestamp, close_time, interval, open, high, low, close, volume, number_of_trades)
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

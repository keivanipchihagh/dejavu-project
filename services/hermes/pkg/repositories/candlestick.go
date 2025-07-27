package repositories

import (
	"context"

	kafka_models "github.com/dejavu-project/pkg/kafka/models"
	"github.com/dejavu-project/pkg/postgres"
)

type CandleStick struct {
	client *postgres.PostgresClient
}

type CandleStickRepo interface {
	InitSchema(ctx context.Context) error
	Insert(ctx context.Context, candle kafka_models.CandleStick) error
	InsertBatch(ctx context.Context, candles []kafka_models.CandleStick) error
	Upsert(ctx context.Context, candle kafka_models.CandleStick) error
	Update(ctx context.Context, candle kafka_models.CandleStick) error
}

func NewCandleStickRepo(client *postgres.PostgresClient) CandleStickRepo {
	return &CandleStick{client: client}
}

func (r *CandleStick) InitSchema(ctx context.Context) error {
	query := `
		CREATE TABLE IF NOT EXISTS candlesticks (
			time BIGINT NOT NULL,
			broker VARCHAR(20) NOT NULL,
			symbol VARCHAR(20) NOT NULL,
			timestamp BIGINT NOT NULL,
			timeframe VARCHAR(5) NOT NULL,
			open DECIMAL(20,8) NOT NULL,
			high DECIMAL(20,8) NOT NULL,
			low DECIMAL(20,8) NOT NULL,
			close DECIMAL(20,8) NOT NULL,
			volume DECIMAL(20,8) NOT NULL,
			PRIMARY KEY (broker, symbol, timeframe)
		);

		CREATE INDEX IF NOT EXISTS idx_candlesticks_symbol ON candlesticks(symbol);
		CREATE INDEX IF NOT EXISTS idx_candlesticks_broker ON candlesticks(broker);
		CREATE INDEX IF NOT EXISTS idx_candlesticks_timestamp ON candlesticks(timestamp);

		ALTER TABLE candlesticks ADD CONSTRAINT unique_candlestick
		UNIQUE (time, broker, symbol, timeframe);
	`
	_, err := r.client.Exec(ctx, query)
	return err
}

func (r *CandleStick) Insert(ctx context.Context, candle kafka_models.CandleStick) error {
	return nil
}

func (r *CandleStick) InsertBatch(ctx context.Context, candles []kafka_models.CandleStick) error {
	return nil
}

func (r *CandleStick) Upsert(ctx context.Context, candle kafka_models.CandleStick) error {
	return nil
}

func (r *CandleStick) Update(ctx context.Context, candle kafka_models.CandleStick) error {
	return nil
}

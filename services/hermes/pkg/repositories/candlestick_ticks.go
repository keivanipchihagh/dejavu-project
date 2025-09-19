package repositories

import (
	"context"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/sirupsen/logrus"
)

type CandleStickRepoImpl struct {
	repo   *postgres.RepoImpl[models.CandleStick]
	logger *logrus.Entry
}

type CandleStickRepo interface {
	CreateBatch(ctx context.Context, candles []models.CandleStick) error
}

var (
	candlestickColumns = []string{
		"event_time", "broker", "symbol", "timestamp", "interval", "open",
		"high", "low", "close", "volume", "number_of_trades",
	}
	candlestickPrimaryKeys = []string{"id"}
	candlestickTableName   = "candlesticks_ticks"
	candlestickTableSchema = `
		CREATE TABLE IF NOT EXISTS candlesticks_ticks (
			event_time TIMESTAMPT NOT NULL,
			broker VARCHAR(16) NOT NULL,
			symbol VARCHAR(16) NOT NULL,
			interval VARCHAR(4) NOT NULL,
			timestamp TIMESTAMPT NOT NULL,	
			open DECIMAL(20,8) NOT NULL,
			high DECIMAL(20,8) NOT NULL,
			low DECIMAL(20,8) NOT NULL,
			close DECIMAL(20,8) NOT NULL,
			volume DECIMAL(20,8) NOT NULL,
			number_of_trades BIGINT NOT NULL
		);
		SELECT create_hypertable('candlesticks_ticks', 'timestamp', if_not_exists => TRUE);
		SELECT add_retention_policy('candlesticks_ticks', INTERVAL '1 hour', if_not_exists => TRUE);
	`
)

func NewCandleStickRepo(serviceName string, client *postgres.PostgresClient) CandleStickRepo {
	repo := CandleStickRepoImpl{
		repo: &postgres.RepoImpl[models.CandleStick]{
			ServiceName: serviceName,
			Client:      client,
			TableName:   candlestickTableName,
			Columns:     candlestickColumns,
			PrimaryKeys: candlestickPrimaryKeys,
			TableSchema: candlestickTableSchema,
		},
		logger: logrus.WithField("repository", candlestickTableName),
	}
	// Initialize table
	if err := repo.repo.InitTable(context.Background()); err != nil {
		panic(err)
	}
	return &repo
}

func (r *CandleStickRepoImpl) CreateBatch(ctx context.Context, candles []models.CandleStick) error {
	return r.repo.CreateBatch(ctx, candles)
}

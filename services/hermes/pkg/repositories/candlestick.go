package repositories

//go:generate mockgen -source=candlestick.go -destination=candlestick_mock.go -package=repositories

import (
	"context"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/sirupsen/logrus"
)

type CandleStickRepositoryImpl struct {
	repo   *postgres.RepositoryImpl[models.CandleStick]
	logger *logrus.Entry
}

type CandleStickRepository interface {
	CreateBatch(ctx context.Context, candles []models.CandleStick) error
	List(ctx context.Context, broker, symbol, interval string, from, to int64) ([]models.CandleStick, error)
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
			event_time TIMESTAMP WITHOUT TIME ZONE NOT NULL,
			broker VARCHAR(16) NOT NULL,
			symbol VARCHAR(16) NOT NULL,
			interval VARCHAR(4) NOT NULL,
			timestamp TIMESTAMP WITHOUT TIME ZONE NOT NULL,	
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
	candlestickAggregateTableSchema = `
		DO $$
		DECLARE
			intervals JSONB := '[
				{"name": "candlesticks_1m",  "bucket": "1 minute",   "source": "candlesticks_ticks", "compress_after": "3 day",    "secs": 60},
				{"name": "candlesticks_2m",  "bucket": "2 minute",   "source": "candlesticks_1m",    "compress_after": "3 day",    "secs": 120},
				{"name": "candlesticks_3m",  "bucket": "3 minutes",  "source": "candlesticks_1m",    "compress_after": "7 days",   "secs": 180},
				{"name": "candlesticks_5m",  "bucket": "5 minutes",  "source": "candlesticks_1m",    "compress_after": "7 days",   "secs": 300},
				{"name": "candlesticks_10m", "bucket": "10 minutes", "source": "candlesticks_1m",    "compress_after": "10 days",  "secs": 600},
				{"name": "candlesticks_15m", "bucket": "15 minutes", "source": "candlesticks_1m",    "compress_after": "10 days",  "secs": 900},
				{"name": "candlesticks_30m", "bucket": "30 minutes", "source": "candlesticks_2m",    "compress_after": "15 days",  "secs": 1800},
				{"name": "candlesticks_45m", "bucket": "45 minutes", "source": "candlesticks_3m",    "compress_after": "20 days",  "secs": 2700},
				{"name": "candlesticks_1h",  "bucket": "1 hour",     "source": "candlesticks_3m",    "compress_after": "30 days",  "secs": 3600},
				{"name": "candlesticks_2h",  "bucket": "2 hours",    "source": "candlesticks_3m",    "compress_after": "60 days",  "secs": 7200},
				{"name": "candlesticks_3h",  "bucket": "3 hours",    "source": "candlesticks_5m",    "compress_after": "90 days",  "secs": 10800},
				{"name": "candlesticks_4h",  "bucket": "4 hours",    "source": "candlesticks_5m",    "compress_after": "90 days",  "secs": 14400},
				{"name": "candlesticks_6h",  "bucket": "6 hours",    "source": "candlesticks_10m",   "compress_after": "180 days", "secs": 21600},
				{"name": "candlesticks_8h",  "bucket": "8 hours",    "source": "candlesticks_10m",   "compress_after": "180 days", "secs": 28800},
				{"name": "candlesticks_12h", "bucket": "12 hours",   "source": "candlesticks_15m",   "compress_after": "180 days", "secs": 43200},
				{"name": "candlesticks_1d",  "bucket": "1 day",      "source": "candlesticks_15m",   "compress_after": "180 days", "secs": 86400},
				{"name": "candlesticks_1w",  "bucket": "1 week",     "source": "candlesticks_1h",    "compress_after": "180 days", "secs": 604800}
			]'::jsonb;

			v RECORD;
			start_off INTERVAL;
			sched_int INTERVAL;
		BEGIN
			FOR v IN SELECT * FROM jsonb_to_recordset(intervals)
				AS (name TEXT, bucket TEXT, source TEXT, compress_after TEXT, secs INT)
			LOOP
				RAISE NOTICE 'Creating % from %', v.name, v.source;

				-- Create continuous aggregate
				EXECUTE format($sql$
					CREATE MATERIALIZED VIEW IF NOT EXISTS %I
					WITH (timescaledb.continuous) AS
					SELECT
						time_bucket('%s', timestamp) AS timestamp,
						broker,
						symbol,
						interval,
						FIRST(open, timestamp) AS open,
						MAX(high) AS high,
						MIN(low) AS low,
						LAST(close, timestamp) AS close,
						SUM(volume) AS volume,
						SUM(number_of_trades) AS number_of_trades,
						MIN(event_time) AS event_time
					FROM %I
					GROUP BY time_bucket('%s', timestamp), broker, symbol, interval
					WITH NO DATA;
				$sql$, v.name, v.bucket, v.source, v.bucket);

				-- "Start offset" must be x3 the interval to allow for late arrivals
				-- "end offset" must be the same as interval to disallow partial buckets
				-- "schedule interval" must be 1/2th the interval to allow for late arrivals
				start_off := make_interval(secs => v.secs * 3);
				sched_int := make_interval(secs => GREATEST(1, v.secs / 2));

				EXECUTE format(
					'SELECT add_continuous_aggregate_policy(%L,
						start_offset => %L::interval,
						end_offset => %L::interval,
						schedule_interval => %L::interval,
						if_not_exists => TRUE
					);',
					v.name, start_off::text, v.bucket, sched_int::text
				);

				-- Enable compression
				EXECUTE format(
					'ALTER MATERIALIZED VIEW %I
						SET (timescaledb.compress = true, timescaledb.compress_segmentby = ''broker, symbol'');
					', v.name
				);

				-- Add compression policy
				EXECUTE format(
					'SELECT add_compression_policy(%L, INTERVAL %L, if_not_exists => TRUE);',
					v.name, v.compress_after
				);

			END LOOP;
		END$$;
	`
)

func NewCandleStickRepository(serviceName string, client *postgres.PostgresClient) CandleStickRepository {
	repo := CandleStickRepositoryImpl{
		repo: &postgres.RepositoryImpl[models.CandleStick]{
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
	// Create aggregation tables
	if _, err := repo.repo.Client.Exec(context.Background(), candlestickAggregateTableSchema); err != nil {
		panic(err)
	}
	return &repo
}

func (r *CandleStickRepositoryImpl) List(ctx context.Context, broker, symbol, interval string, from, to int64) ([]models.CandleStick, error) {
	var candlesticks []models.CandleStick
	query := `
		SELECT event_time, broker, symbol, interval, timestamp, open, high, low, close, volume, number_of_trades
		FROM candlesticks_ticks
		WHERE broker = $1 AND symbol = $2 AND interval = $3
		AND timestamp >= to_timestamp($4) AND timestamp <= to_timestamp($5)
		ORDER BY timestamp ASC
		LIMIT 1000
	`
	rows, err := r.repo.Client.Query(ctx, query, broker, symbol, interval, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var candlestick models.CandleStick
		if err := rows.Scan(
			&candlestick.EventTime,
			&candlestick.Broker,
			&candlestick.Symbol,
			&candlestick.Interval,
			&candlestick.Timestamp,
			&candlestick.Open,
			&candlestick.High,
			&candlestick.Low,
			&candlestick.Close,
			&candlestick.Volume,
			&candlestick.NumberOfTrades,
		); err != nil {
			return nil, err
		}
		if rows.Err() != nil {
			return nil, rows.Err()
		}
		candlesticks = append(candlesticks, candlestick)
	}
	return candlesticks, nil
}

func (r *CandleStickRepositoryImpl) CreateBatch(ctx context.Context, candles []models.CandleStick) error {
	return r.repo.CreateBatch(ctx, candles)
}

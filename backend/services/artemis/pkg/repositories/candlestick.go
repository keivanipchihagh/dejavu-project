package repositories

//go:generate mockgen -source=candlestick.go -destination=candlestick_mock.go -package=repositories

import (
	"context"
	"fmt"
	"strings"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/artemis/pkg/models"
	artemisModels "github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/sirupsen/logrus"
)

type CandleStickRepositoryImpl struct {
	repo   *postgres.RepositoryImpl[models.CandleStick]
	logger *logrus.Entry
}

type CandleStickRepository interface {
	CreateBatch(ctx context.Context, candles []models.CandleStick) error
	UpsertBatch(ctx context.Context, candles []models.CandleStick) error
	List(ctx context.Context, brokerId, marketId int32, timeframe artemisModels.Timeframe, from, to *int64) ([]models.CandleStick, error)
	Count(ctx context.Context, brokerId, marketId int32, timeframe artemisModels.Timeframe, from, to *int64) (int64, error)
}

var (
	candlestickColumns = []string{
		"broker_id",
		"market_id",
		"timeframe_id",
		"timestamp",
		"open",
		"high",
		"low",
		"close",
		"volume",
	}
	candlestickPrimaryKeys = []string{"broker_id", "market_id", "timeframe_id", "timestamp"}
	candlestickTableName   = "candlesticks"
	candlestickTableSchema = `
		CREATE TABLE IF NOT EXISTS candlesticks (
			broker_id        INTEGER                     NOT NULL,
			market_id        INTEGER                     NOT NULL,
			timeframe_id     INTEGER                     NOT NULL,
			timestamp        TIMESTAMP WITHOUT TIME ZONE NOT NULL,
			open             DECIMAL(20,8)               NOT NULL,
			high             DECIMAL(20,8)               NOT NULL,
			low              DECIMAL(20,8)               NOT NULL,
			close            DECIMAL(20,8)               NOT NULL,
			volume           DECIMAL(20,8)               NOT NULL
		);
		SELECT create_hypertable('candlesticks', 'timestamp', if_not_exists => TRUE);
		SELECT add_retention_policy('candlesticks', INTERVAL '1 day', if_not_exists => TRUE);
		CREATE UNIQUE INDEX IF NOT EXISTS candlesticks_uq ON candlesticks (broker_id, market_id, timeframe_id, timestamp);
	`
	// Continuous-aggregate views are still named candlesticks_<acronym> (e.g.
	// candlesticks_1m). The acronym is a stable display tag from the
	// timeframes table; using it keeps the existing query path intact.
	candlestickAggregateTableSchema = `
		DO $$
		DECLARE
			intervals JSONB := '[
				{"name": "candlesticks_1m",  "bucket": "1 minute",   "source": "candlesticks",     "compress_after": "3 day",    "secs": 60},
				{"name": "candlesticks_5m",  "bucket": "5 minutes",  "source": "candlesticks_1m",  "compress_after": "7 days",   "secs": 300},
				{"name": "candlesticks_15m", "bucket": "15 minutes", "source": "candlesticks_5m",  "compress_after": "10 days",  "secs": 900},
				{"name": "candlesticks_1h",  "bucket": "1 hour",     "source": "candlesticks_15m", "compress_after": "30 days",  "secs": 3600},
				{"name": "candlesticks_4h",  "bucket": "4 hours",    "source": "candlesticks_1h",  "compress_after": "90 days",  "secs": 14400},
				{"name": "candlesticks_1d",  "bucket": "1 day",      "source": "candlesticks_4h",  "compress_after": "180 days", "secs": 86400}
			]'::jsonb;

			v RECORD;
			start_off INTERVAL;
			sched_int INTERVAL;
		BEGIN
			FOR v IN SELECT * FROM jsonb_to_recordset(intervals)
				AS (name TEXT, bucket TEXT, source TEXT, compress_after TEXT, secs INT)
			LOOP
				RAISE NOTICE 'Creating % from %', v.name, v.source;

				-- Create continuous aggregate. The timeframe_id is intentionally
				-- omitted from the aggregate view: rows in candlesticks_5m
				-- represent 5-minute bars regardless of the source timeframe,
				-- and the caller knows the timeframe from the view it queried.
				EXECUTE format($sql$
					CREATE MATERIALIZED VIEW IF NOT EXISTS %I
					WITH (timescaledb.continuous) AS
					SELECT
						time_bucket('%s', timestamp) AS timestamp,
						broker_id,
						market_id,
						FIRST(open, timestamp) AS open,
						MAX(high) AS high,
						MIN(low) AS low,
						LAST(close, timestamp) AS close,
						SUM(volume) AS volume
					FROM %I
					GROUP BY time_bucket('%s', timestamp), broker_id, market_id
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
						SET (timescaledb.compress = true, timescaledb.compress_segmentby = ''broker_id,market_id'');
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
	if err := repo.repo.InitTable(context.Background()); err != nil {
		panic(err)
	}
	if _, err := repo.repo.Client.Exec(context.Background(), candlestickAggregateTableSchema); err != nil {
		panic(err)
	}
	return &repo
}

// List returns candles for the given (broker, market, timeframe) tuple,
// optionally bounded by from/to (unix seconds). The view name is derived
// from the timeframe's acronym (e.g. "1m" → candlesticks_1m). The
// continuous-aggregate views don't carry a timeframe_id column (each
// view *is* the timeframe), so we tag the returned rows with the
// caller's timeframe.Id.
func (r *CandleStickRepositoryImpl) List(ctx context.Context, brokerId, marketId int32, timeframe artemisModels.Timeframe, from, to *int64) ([]models.CandleStick, error) {
	var candlesticks []models.CandleStick

	conditions := []string{`broker_id = $1`, `market_id = $2`}
	args := []any{brokerId, marketId}

	if from != nil {
		args = append(args, *from)
		conditions = append(conditions, fmt.Sprintf(`"timestamp" >= TO_TIMESTAMP($%d)`, len(args)))
	}
	if to != nil {
		args = append(args, *to)
		conditions = append(conditions, fmt.Sprintf(`"timestamp" <= TO_TIMESTAMP($%d)`, len(args)))
	}

	query := fmt.Sprintf(`
		SELECT
			timestamp,
			broker_id,
			market_id,
			open,
			high,
			low,
			close,
			volume
		FROM candlesticks_%s
		WHERE %s
		ORDER BY timestamp ASC
		LIMIT 1000;
	`, timeframe.Acronym, strings.Join(conditions, " AND "))

	rows, err := r.repo.Client.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		candlestick := models.CandleStick{TimeframeId: timeframe.Id}
		if err := rows.Scan(
			&candlestick.Timestamp,
			&candlestick.BrokerId,
			&candlestick.MarketId,
			&candlestick.Open,
			&candlestick.High,
			&candlestick.Low,
			&candlestick.Close,
			&candlestick.Volume,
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

// Count returns the number of candles for the given selector without fetching
// the rows themselves. Uses the same continuous-aggregate view as List.
func (r *CandleStickRepositoryImpl) Count(ctx context.Context, brokerId, marketId int32, timeframe artemisModels.Timeframe, from, to *int64) (int64, error) {
	conditions := []string{`broker_id = $1`, `market_id = $2`}
	args := []any{brokerId, marketId}

	if from != nil {
		args = append(args, *from)
		conditions = append(conditions, fmt.Sprintf(`"timestamp" >= TO_TIMESTAMP($%d)`, len(args)))
	}
	if to != nil {
		args = append(args, *to)
		conditions = append(conditions, fmt.Sprintf(`"timestamp" <= TO_TIMESTAMP($%d)`, len(args)))
	}

	query := fmt.Sprintf(
		`SELECT COUNT(*) FROM candlesticks_%s WHERE %s`,
		timeframe.Acronym, strings.Join(conditions, " AND "),
	)

	var count int64
	if err := r.repo.Client.QueryRow(ctx, query, args...).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (r *CandleStickRepositoryImpl) CreateBatch(ctx context.Context, candles []models.CandleStick) error {
	return r.repo.CreateBatch(ctx, candles)
}

func (r *CandleStickRepositoryImpl) UpsertBatch(ctx context.Context, candles []models.CandleStick) error {
	if len(candles) == 0 {
		return nil
	}

	// Each row needs 9 parameters; args grows as ($1..$9), ($10..$18), ...
	args := make([]any, 0, len(candles)*9)
	placeholders := make([]string, 0, len(candles))
	for i, c := range candles {
		base := i * 9
		placeholders = append(placeholders, fmt.Sprintf(
			"($%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d)",
			base+1, base+2, base+3, base+4, base+5,
			base+6, base+7, base+8, base+9,
		))
		args = append(args,
			c.BrokerId, c.MarketId, c.TimeframeId, c.Timestamp,
			c.Open, c.High, c.Low, c.Close, c.Volume,
		)
	}

	query := fmt.Sprintf(`
		INSERT INTO candlesticks
			(broker_id, market_id, timeframe_id, timestamp, open, high, low, close, volume)
		VALUES %s
		ON CONFLICT (broker_id, market_id, timeframe_id, timestamp)
		DO UPDATE SET
			open   = EXCLUDED.open,
			high   = EXCLUDED.high,
			low    = EXCLUDED.low,
			close  = EXCLUDED.close,
			volume = EXCLUDED.volume
		WHERE
			candlesticks.close  != EXCLUDED.close
			OR candlesticks.volume != EXCLUDED.volume
			OR candlesticks.high   != EXCLUDED.high
			OR candlesticks.low    != EXCLUDED.low
	`, strings.Join(placeholders, ","))

	_, err := r.repo.Client.Exec(ctx, query, args...)
	return err
}

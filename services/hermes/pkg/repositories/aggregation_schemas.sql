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
                schedule_interval => %L::interval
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
            'SELECT add_compression_policy(%L, INTERVAL %L);',
            v.name, v.compress_after
        );

    END LOOP;
END$$;

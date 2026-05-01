-- Migration: intervals -> timeframes (with int32 PK), broker-scoped markets,
-- candlesticks/alerts switched from interval_id (varchar) to timeframe_id (int).
--
-- Run order:
--   1. Stop artemis + athena.
--   2. Apply this script via psql.
--   3. Start artemis (it recreates candlesticks + continuous aggregates).
--   4. Start athena (it resumes publishing candles).
--
-- Idempotent: safe to re-run.

BEGIN;

------------------------------------------------------------------------
-- 1) timeframes table
------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS timeframes (
    id      BIGINT       PRIMARY KEY,
    acronym VARCHAR(8)   NOT NULL UNIQUE,
    name    VARCHAR(255) NOT NULL UNIQUE,
    seconds BIGINT       NOT NULL DEFAULT 0,
    enabled BOOLEAN      NOT NULL DEFAULT true
);

-- Seed timeframes from the legacy `intervals` table when present.
-- Otherwise seed the canonical set so artemis has data to serve.
DO $$
DECLARE
    n INT;
BEGIN
    SELECT COUNT(*) INTO n FROM timeframes;
    IF n = 0 THEN
        IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'intervals') THEN
            INSERT INTO timeframes (id, acronym, name, seconds, enabled)
            SELECT
                ROW_NUMBER() OVER (ORDER BY seconds) AS id,
                id      AS acronym,
                name,
                seconds,
                true    AS enabled
            FROM intervals
            ON CONFLICT (id) DO NOTHING;
        ELSE
            INSERT INTO timeframes (id, acronym, name, seconds, enabled) VALUES
                (1, '1m',  '1 Minute',   60,     true),
                (2, '5m',  '5 Minutes',  300,    true),
                (3, '15m', '15 Minutes', 900,    true),
                (4, '30m', '30 Minutes', 1800,   true),
                (5, '1h',  '1 Hour',     3600,   true),
                (6, '4h',  '4 Hours',    14400,  true),
                (7, '12h', '12 Hours',   43200,  true),
                (8, '1d',  '1 Day',      86400,  true),
                (9, '1w',  '1 Week',     604800, true)
            ON CONFLICT (id) DO NOTHING;
        END IF;
    END IF;
END $$;

------------------------------------------------------------------------
-- 2) Markets: scope to a broker. Nobitex keeps its existing rows; KuCoin
--    gets a fresh copy of the same symbols.
------------------------------------------------------------------------

-- Add broker_id column if missing.
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'markets' AND column_name = 'broker_id'
    ) THEN
        ALTER TABLE markets ADD COLUMN broker_id INTEGER;
    END IF;
END $$;

-- Make sure both brokers exist in the brokers table.
-- The brokers table uses a manually-managed BIGINT PK (no sequence), so
-- assign a fresh id by max+1 when inserting new rows.
DO $$
DECLARE
    nobitex_id INT;
    kucoin_id  INT;
    next_id    INT;
BEGIN
    SELECT id INTO nobitex_id FROM brokers WHERE name = 'Nobitex' LIMIT 1;
    IF nobitex_id IS NULL THEN
        SELECT COALESCE(MAX(id), 0) + 1 INTO next_id FROM brokers;
        INSERT INTO brokers (id, name, enabled) VALUES (next_id, 'Nobitex', true)
            RETURNING id INTO nobitex_id;
    END IF;

    SELECT id INTO kucoin_id FROM brokers WHERE name = 'KuCoin' LIMIT 1;
    IF kucoin_id IS NULL THEN
        SELECT COALESCE(MAX(id), 0) + 1 INTO next_id FROM brokers;
        INSERT INTO brokers (id, name, enabled) VALUES (next_id, 'KuCoin', true)
            RETURNING id INTO kucoin_id;
    END IF;

    -- Assign every existing market row that has no broker_id to Nobitex.
    UPDATE markets SET broker_id = nobitex_id WHERE broker_id IS NULL;

    -- Drop the old (symbol, base) unique constraint if it exists, so we
    -- can re-add a (broker_id, symbol, base) one.
    IF EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conrelid = 'markets'::regclass
          AND conname = 'markets_symbol_base_key'
    ) THEN
        ALTER TABLE markets DROP CONSTRAINT markets_symbol_base_key;
    END IF;

    ALTER TABLE markets ALTER COLUMN broker_id SET NOT NULL;

    -- Add the new uniqueness constraint if missing.
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conrelid = 'markets'::regclass
          AND conname = 'markets_broker_id_symbol_base_key'
    ) THEN
        ALTER TABLE markets ADD CONSTRAINT markets_broker_id_symbol_base_key
            UNIQUE (broker_id, symbol, base);
    END IF;

    -- Duplicate every Nobitex market for KuCoin (skip if already there).
    INSERT INTO markets (id, broker_id, symbol, base, enabled)
    SELECT
        m.id + 10000 AS id,           -- shift Nobitex ids out of the way
        kucoin_id,
        m.symbol,
        m.base,
        m.enabled
    FROM markets m
    WHERE m.broker_id = nobitex_id
    ON CONFLICT (broker_id, symbol, base) DO NOTHING;
END $$;

------------------------------------------------------------------------
-- 3) Alerts: replace varchar interval_id with int timeframe_id, looking
--    up by acronym.
------------------------------------------------------------------------

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'alerts' AND column_name = 'interval_id'
    ) THEN
        ALTER TABLE alerts ADD COLUMN IF NOT EXISTS timeframe_id INTEGER;
        UPDATE alerts a
           SET timeframe_id = t.id
          FROM timeframes t
         WHERE t.acronym = a.interval_id
           AND a.timeframe_id IS NULL;
        ALTER TABLE alerts DROP COLUMN interval_id;
        ALTER TABLE alerts ALTER COLUMN timeframe_id SET NOT NULL;
    END IF;
END $$;

------------------------------------------------------------------------
-- 4) Candlesticks: drop and let artemis recreate with timeframe_id INT
--    plus unique index (broker_id, market_id, timeframe_id, timestamp).
------------------------------------------------------------------------

DROP MATERIALIZED VIEW IF EXISTS candlesticks_1d  CASCADE;
DROP MATERIALIZED VIEW IF EXISTS candlesticks_4h  CASCADE;
DROP MATERIALIZED VIEW IF EXISTS candlesticks_1h  CASCADE;
DROP MATERIALIZED VIEW IF EXISTS candlesticks_15m CASCADE;
DROP MATERIALIZED VIEW IF EXISTS candlesticks_5m  CASCADE;
DROP MATERIALIZED VIEW IF EXISTS candlesticks_1m  CASCADE;
DROP TABLE IF EXISTS candlesticks CASCADE;

------------------------------------------------------------------------
-- 5) Drop the legacy intervals table — no readers left.
------------------------------------------------------------------------

DROP TABLE IF EXISTS intervals;

COMMIT;

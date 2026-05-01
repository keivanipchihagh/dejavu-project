-- Migration: symbols -> markets
--
-- Run order:
--   1. Stop artemis + athena (so no writers race the rename).
--   2. Apply this script via psql.
--   3. Start artemis (it will recreate candlesticks + continuous aggregates
--      using the new market_id column).
--   4. Start athena (it will resume publishing candles).
--
-- Drop strategy is destructive for the candlesticks history and aggregates.
-- This is intentional for dev: renaming the column underneath continuous
-- aggregates would invalidate them and require re-creation anyway.
--
-- Idempotent: safe to re-run.

BEGIN;

-- 1) Make sure the markets table exists (artemis creates it on boot, but
--    this script may run before artemis is fully up).
CREATE TABLE IF NOT EXISTS markets (
    id      BIGINT      PRIMARY KEY,
    symbol  VARCHAR(16) NOT NULL,
    base    VARCHAR(8)  NOT NULL,
    enabled BOOLEAN     NOT NULL DEFAULT false,
    UNIQUE  (symbol, base)
);

-- 2) Copy data from symbols → markets, mapping acronym → symbol, base = USDT.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'symbols') THEN
        INSERT INTO markets (id, symbol, base, enabled)
        SELECT id, acronym, 'USDT', enabled
        FROM   symbols
        ON CONFLICT (id) DO NOTHING;
    END IF;
END $$;

-- 3) Rename alerts.symbol_id -> alerts.market_id (preserves all rows).
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'alerts' AND column_name = 'symbol_id'
    ) THEN
        ALTER TABLE alerts RENAME COLUMN symbol_id TO market_id;
    END IF;
END $$;

-- 4) Drop the candlesticks hypertable and its continuous aggregates so
--    artemis can recreate them with market_id. Loses historical candles —
--    fine for dev; athena re-fills via WebSocket.
DROP MATERIALIZED VIEW IF EXISTS candlesticks_1d  CASCADE;
DROP MATERIALIZED VIEW IF EXISTS candlesticks_4h  CASCADE;
DROP MATERIALIZED VIEW IF EXISTS candlesticks_1h  CASCADE;
DROP MATERIALIZED VIEW IF EXISTS candlesticks_15m CASCADE;
DROP MATERIALIZED VIEW IF EXISTS candlesticks_5m  CASCADE;
DROP MATERIALIZED VIEW IF EXISTS candlesticks_1m  CASCADE;
DROP TABLE IF EXISTS candlesticks CASCADE;

-- 5) Drop the legacy symbols table.
DROP TABLE IF EXISTS symbols;

COMMIT;

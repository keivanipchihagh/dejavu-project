-- Migration: backfill broker_id / market_id / timeframe_id and the
-- legacy-empty strategy.id on existing backtest rows. The RunBacktest
-- proto added these fields; older rows had them missing, so the
-- frontend rendered "—" for broker / market / timeframe.
--
-- Idempotent: only touches rows where the keys are missing or zero,
-- and the strategy.id is empty.
--
-- Defaults pick a known-good (Nobitex, BTC/USDT, 15m) tuple plus the
-- real "rsi" registry id (the legacy rows were all RSI by acronym).

BEGIN;

UPDATE backtests
SET parameters = jsonb_set(
    jsonb_set(
        jsonb_set(
            jsonb_set(
                parameters,
                '{broker_id}',     to_jsonb(1::int),     true),
            '{market_id}',         to_jsonb(1::int),     true),
        '{timeframe_id}',          to_jsonb(3::int),     true),
    '{strategy,id}',               to_jsonb('rsi'::text), true)
WHERE COALESCE(parameters->>'broker_id',      '0') = '0'
   OR COALESCE(parameters->>'market_id',      '0') = '0'
   OR COALESCE(parameters->>'timeframe_id',   '0') = '0'
   OR COALESCE(parameters->'strategy'->>'id', '')  = '';

COMMIT;

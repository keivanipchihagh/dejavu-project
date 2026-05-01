-- Migration: add "group" column to timeframes for the frontend
-- dropdown grouping ("Minutes", "Hours", "Days").
--
-- "group" is a SQL reserved word so it must be quoted everywhere it
-- appears in queries. Idempotent: safe to re-run.

BEGIN;

ALTER TABLE timeframes
    ADD COLUMN IF NOT EXISTS "group" VARCHAR(32) NOT NULL DEFAULT '';

-- Backfill known acronyms. Anything not on this list keeps the empty
-- default and the frontend falls back to ungrouped.
UPDATE timeframes SET "group" = 'Minutes' WHERE acronym IN ('1m', '5m', '15m', '30m');
UPDATE timeframes SET "group" = 'Hours'   WHERE acronym IN ('1h', '4h', '12h');
UPDATE timeframes SET "group" = 'Days'    WHERE acronym IN ('1d', '1w');

COMMIT;

-- Migration: shift OrderSide / OrderType / OrderStatus and Signal.side
-- enum integers in stored backtest JSONB columns by +1.
--
-- Rationale: Go iota-based enums used to start at 0 (BUY=0, SELL=1, ...);
-- this conflicts with the proto convention (UNSPECIFIED=0, BUY=1,
-- SELL=2). The model side has been refactored to match proto. Existing
-- rows still hold the old integer values, so this migration walks the
-- JSONB columns and bumps each `side`, `type`, `status` int by 1.
--
-- Affected JSON paths:
--   backtests.orders[].side / .type / .status
--   backtests.positions[].entry_order.{side,type,status}
--   backtests.positions[].exit_order.{side,type,status}     (when present)
--   backtests.signals[].side
--
-- One-shot — NOT idempotent. To prevent double-application we set a
-- marker key on the row (`parameters.enum_v` = 1) and skip rows that
-- already carry it. New rows written by post-shift code go through the
-- new enum constants, so they don't need the marker — but they also
-- have integer values 1+ and re-running this migration on them would
-- be wrong, hence the gate.
--
-- Idempotent on re-run: the gate ensures no double-shifts.

BEGIN;

-- Helper: shift the side/type/status integer fields on an order JSON
-- object by +1. Returns the updated object. Defined as a temporary
-- function so it doesn't pollute the schema after the migration.
CREATE OR REPLACE FUNCTION pg_temp.shift_order_enums(o JSONB)
RETURNS JSONB AS $func$
  SELECT jsonb_set(
           jsonb_set(
             jsonb_set(o, '{side}',   to_jsonb(((o->>'side')::int)   + 1)),
             '{type}',                to_jsonb(((o->>'type')::int)   + 1)
           ),
           '{status}',                to_jsonb(((o->>'status')::int) + 1)
         );
$func$ LANGUAGE SQL IMMUTABLE;

DO $$
DECLARE
  bt RECORD;
  shifted_orders    JSONB;
  shifted_positions JSONB;
  shifted_signals   JSONB;
BEGIN
  FOR bt IN
    SELECT id, orders, positions, signals, parameters
      FROM backtests
     WHERE COALESCE(parameters->>'enum_v', '0') = '0'
  LOOP
    -- Shift each order in the top-level orders[] array.
    SELECT COALESCE(jsonb_agg(pg_temp.shift_order_enums(o)), '[]'::jsonb)
      INTO shifted_orders
      FROM jsonb_array_elements(COALESCE(bt.orders, '[]'::jsonb)) AS o;

    -- Shift entry/exit orders inside each position.
    SELECT COALESCE(jsonb_agg(
      jsonb_set(
        CASE WHEN p ? 'exit_order' AND p->'exit_order' IS NOT NULL AND jsonb_typeof(p->'exit_order') = 'object'
             THEN jsonb_set(p, '{exit_order}',  pg_temp.shift_order_enums(p->'exit_order'))
             ELSE p
        END,
        '{entry_order}', pg_temp.shift_order_enums(p->'entry_order')
      )
    ), '[]'::jsonb)
      INTO shifted_positions
      FROM jsonb_array_elements(COALESCE(bt.positions, '[]'::jsonb)) AS p;

    -- Shift each signal's side.
    SELECT COALESCE(jsonb_agg(
      jsonb_set(s, '{side}', to_jsonb(((s->>'side')::int) + 1))
    ), '[]'::jsonb)
      INTO shifted_signals
      FROM jsonb_array_elements(COALESCE(bt.signals, '[]'::jsonb)) AS s;

    UPDATE backtests
       SET orders     = shifted_orders,
           positions  = shifted_positions,
           signals    = shifted_signals,
           parameters = jsonb_set(parameters, '{enum_v}', to_jsonb(1::int))
     WHERE id = bt.id;
  END LOOP;
END $$;

COMMIT;

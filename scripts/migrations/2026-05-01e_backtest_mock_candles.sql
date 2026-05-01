-- Migration: mock-generate candlesticks + signals for legacy backtest
-- rows that have positions but no candles. The replay-mode chart needs
-- both arrays to render anything; without this it shows an empty pane.
--
-- Approach (CTE-based; deterministic enough for demo data):
--   - For each row whose candlesticks[] is empty:
--   - Compute a candle-aligned time window covering the position range,
--     padded by ±N bars and capped at MAX_CANDLES so we don't blow up
--     memory with multi-month series.
--   - generate_series produces candle timestamps; a random walk anchored
--     to the first position's entry price fills OHLCV.
--   - Signals: BUY at each opened_at, SELL at each closed_at, snapped
--     to the candle grid so the frontend's exact-match findIndex hits.
--
-- Tunables: STEP_SECONDS = 900 (15m, matches timeframe_id=3),
--           MAX_CANDLES  = 500.
--
-- Idempotent: only touches rows whose candlesticks[] is empty. If a
-- prior partial run wrote signals[] without writing candlesticks[],
-- this resets signals before regenerating.

BEGIN;

DO $$
DECLARE
  STEP_SECONDS CONSTANT INT := 900;
  PAD_BARS     CONSTANT INT := 96;     -- ±1 day at 15m
  MAX_CANDLES  CONSTANT INT := 5000;   -- ~52 days at 15m; comfortably covers
                                       -- multi-month backtests without OOM.
  bt           RECORD;
  start_epoch  BIGINT;
  end_epoch    BIGINT;
  pos_min_ep   BIGINT;
  pos_max_ep   BIGINT;
  anchor_price NUMERIC;
  v_candles    JSONB;
  v_signals    JSONB;
BEGIN
  FOR bt IN
    SELECT id, positions
      FROM backtests
     WHERE jsonb_array_length(COALESCE(candlesticks, '[]'::jsonb)) = 0
       AND jsonb_array_length(COALESCE(positions,    '[]'::jsonb)) > 0
  LOOP
    -- Reset any stale signals[] from a prior partial run.
    UPDATE backtests SET signals = '[]'::jsonb WHERE id = bt.id;

    -- Position time range as epoch seconds.
    SELECT min(extract(epoch FROM (p->>'opened_at')::TIMESTAMPTZ))::BIGINT,
           max(extract(epoch FROM (p->>'closed_at')::TIMESTAMPTZ))::BIGINT
      INTO pos_min_ep, pos_max_ep
      FROM jsonb_array_elements(bt.positions) AS p;

    -- Candle-aligned window with padding.
    start_epoch := (pos_min_ep / STEP_SECONDS) * STEP_SECONDS - PAD_BARS * STEP_SECONDS;
    end_epoch   := (pos_max_ep / STEP_SECONDS) * STEP_SECONDS + PAD_BARS * STEP_SECONDS;
    -- Cap to MAX_CANDLES, anchored to the right edge so the most recent
    -- positions stay inside the window. Signals outside the window are
    -- dropped — losing a few old ones is better than losing them all.
    IF (end_epoch - start_epoch) / STEP_SECONDS > MAX_CANDLES THEN
      start_epoch := end_epoch - MAX_CANDLES * STEP_SECONDS;
    END IF;

    anchor_price := (bt.positions->0->'entry_order'->>'price')::NUMERIC;

    -- Candles: build all rows in one pass, jsonb_agg to a single array.
    -- Random walk: each candle's close drifts ±0.6% from the previous;
    -- the running product is computed via window-function exp(sum(ln(...))).
    -- It's a random walk in close-prices; the open of bar N is the close of
    -- bar N-1 (modulo a tiny gap from drift ordering — close enough for demo).
    WITH series AS (
      SELECT
        gs                                      AS epoch,
        row_number() OVER (ORDER BY gs)         AS i,
        (random() - 0.5) * 0.012                AS drift
      FROM generate_series(start_epoch, end_epoch - STEP_SECONDS, STEP_SECONDS) AS gs
    ),
    walked AS (
      SELECT
        epoch,
        i,
        drift,
        anchor_price * exp(sum(ln(1 + drift)) OVER (ORDER BY i)) AS close_p
      FROM series
    ),
    bars AS (
      SELECT
        epoch,
        close_p,
        lag(close_p, 1, anchor_price) OVER (ORDER BY epoch) AS open_p
      FROM walked
    )
    SELECT jsonb_agg(jsonb_build_object(
        'broker_id',    1,
        'market_id',    1,
        'timeframe_id', 3,
        'timestamp',    to_char(to_timestamp(epoch) AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
        'open',         round(open_p::numeric,  4),
        'high',         round((GREATEST(open_p, close_p) * (1 + random() * 0.003))::numeric, 4),
        'low',          round((LEAST(open_p, close_p)    * (1 - random() * 0.003))::numeric, 4),
        'close',        round(close_p::numeric, 4),
        'volume',       round((50000 + random() * 50000)::numeric, 4)
      ) ORDER BY epoch)
      INTO v_candles
      FROM bars;

    -- Signals: BUY at opened_at, SELL at closed_at; snap to grid.
    -- Drop any whose snapped epoch falls outside the candle window
    -- (otherwise the frontend's findIndex won't match → invisible signal).
    WITH s_buy AS (
      SELECT
        ((extract(epoch FROM (p->>'opened_at')::TIMESTAMPTZ)::BIGINT / STEP_SECONDS) * STEP_SECONDS) AS epoch,
        (p->'entry_order'->>'price')::NUMERIC AS price
      FROM jsonb_array_elements(bt.positions) AS p
    ),
    s_sell AS (
      SELECT
        ((extract(epoch FROM (p->>'closed_at')::TIMESTAMPTZ)::BIGINT / STEP_SECONDS) * STEP_SECONDS) AS epoch,
        (p->'exit_order'->>'price')::NUMERIC AS price
      FROM jsonb_array_elements(bt.positions) AS p
      WHERE p ? 'closed_at' AND p->>'closed_at' IS NOT NULL
    ),
    all_sigs AS (
      -- side values match the model enum constants: 1 = OrderSideBuy,
      -- 2 = OrderSideSell. Zero is reserved for OrderSideUnspecified.
      SELECT epoch, price, 1 AS side FROM s_buy
      UNION ALL
      SELECT epoch, price, 2 AS side FROM s_sell
    )
    SELECT jsonb_agg(jsonb_build_object(
        'id',        gen_random_uuid()::text,
        'side',      side,
        'price',     price,
        'timestamp', to_char(to_timestamp(epoch) AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
      ) ORDER BY epoch)
      INTO v_signals
      FROM all_sigs
     WHERE epoch >= start_epoch AND epoch < end_epoch;

    UPDATE backtests
       SET candlesticks = COALESCE(v_candles, '[]'::jsonb),
           signals      = COALESCE(v_signals, '[]'::jsonb)
     WHERE id = bt.id;
  END LOOP;
END $$;

COMMIT;

/**
 * OHLCV candle generation + live-tick simulation.
 *
 * Real backend will deliver these via the `Candlestick` proto + a websocket
 * push for live updates. Here we fabricate a deterministic-ish history
 * (seeded random walk per market) and animate the most recent candle
 * by mutating its high/low/close every tick.
 *
 * For demo ergonomics, the wall-clock duration of a "candle" is capped
 * so even "1d" produces a fresh candle every few seconds — otherwise
 * you'd never see the tail update.
 */

import { mockStartingPrice } from './syntheticPrice';

const HISTORY_LEN = 260;
const DEMO_CANDLE_MS = 5500;        // every timeframe emits a new candle this often
const TICK_MS = 600;                // how often the in-progress candle mutates

function seededRand(seed) {
  let s = seed * 9301 + 49297;
  return () => {
    s = (s * 9301 + 49297) % 233280;
    return s / 233280;
  };
}

/**
 * Build a stable candle history for a given (market, timeframe). The
 * shape is deterministic per (marketId, timeframeId) so switching back
 * shows the same chart you left.
 *
 * Timestamps are spaced by the timeframe's *actual* seconds (so the
 * x-axis reflects the chosen timeframe). The live-tick demo cadence
 * is independent — see subscribeCandleStream.
 */
export function buildHistory(market, timeframe, count = HISTORY_LEN) {
  const seed = market.id * 31 + hashTimeframeId(timeframe.id);
  const rand = seededRand(seed);
  const startPrice = mockStartingPrice(market.symbol);

  const out = [];
  let close = startPrice * (0.85 + rand() * 0.15);   // start a bit below base
  const now = Date.now();
  const candleMs = (timeframe.seconds || 60) * 1000;

  for (let i = count - 1; i >= 0; i -= 1) {
    const open = close;
    // small drift, occasional big move
    const driftMag = 0.004 + (rand() < 0.05 ? 0.02 : 0);
    const drift = (rand() - 0.5) * driftMag;
    close = Math.max(0.0001, open * (1 + drift));

    const range = Math.abs(close - open);
    const wickUp = range + open * (rand() * 0.004);
    const wickDn = range + open * (rand() * 0.004);
    const high = Math.max(open, close) + wickUp;
    const low = Math.max(0.0001, Math.min(open, close) - wickDn);

    const baseVol = startPrice * 1000;
    const volume = baseVol * (0.4 + rand() * 1.6);

    out.push({
      timestamp: now - i * candleMs,
      open,
      high,
      low,
      close,
      volume,
    });
  }
  return out;
}

function hashTimeframeId(id) {
  // id is now an int32; mix it into the seed directly. Stringify so we
  // also handle the legacy string-id path during rollout.
  const s = String(id);
  let h = 0;
  for (let i = 0; i < s.length; i += 1) h = (h * 31 + s.charCodeAt(i)) | 0;
  return h;
}

/**
 * Subscribe to a live OHLCV stream for a given symbol/timeframe.
 *
 * The callback receives a payload of one of two shapes:
 *   { kind: 'tick',  candle }       — last candle's high/low/close moved
 *   { kind: 'close', candle, next } — last candle finalized; `next` is the new in-progress one
 *
 * Returns an unsubscribe fn.
 */
export function subscribeCandleStream(market, timeframe, onUpdate) {
  let cancelled = false;
  let history = buildHistory(market, timeframe);
  let candle = { ...history[history.length - 1] };
  const timeframeMs = (timeframe.seconds || 60) * 1000;
  const startPrice = mockStartingPrice(market.symbol);
  const rand = seededRand(market.id * 7 + Date.now());

  const tick = () => {
    if (cancelled) return;
    const drift = (rand() - 0.5) * 0.0035;
    const next = Math.max(0.0001, candle.close * (1 + drift));
    candle = {
      ...candle,
      close: next,
      high: Math.max(candle.high, next),
      low: Math.min(candle.low, next),
      volume: candle.volume + startPrice * (rand() * 8),
    };
    onUpdate({ kind: 'tick', candle });
  };

  const closeCurrent = () => {
    if (cancelled) return;
    const finalized = candle;
    const open = finalized.close;
    // Keep the new candle on the timeframe grid so the x-axis spacing
    // stays consistent across the boundary between history and live.
    candle = {
      timestamp: finalized.timestamp + timeframeMs,
      open,
      high: open,
      low: open,
      close: open,
      volume: 0,
    };
    onUpdate({ kind: 'close', candle: finalized, next: candle });
  };

  const tickerId = setInterval(tick, TICK_MS);
  const candleId = setInterval(closeCurrent, DEMO_CANDLE_MS);

  return {
    history,
    unsubscribe: () => {
      cancelled = true;
      clearInterval(tickerId);
      clearInterval(candleId);
    },
  };
}

export const CHART_CONSTANTS = { HISTORY_LEN, DEMO_CANDLE_MS, TICK_MS };

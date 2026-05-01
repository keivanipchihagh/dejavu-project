/**
 * Mock real-time alert stream. Replace with a real WebSocket client when
 * the backend ships. Same subscribe/unsubscribe shape so the consumer
 * (AlertsContext) doesn't change.
 */

import { BROKERS } from './brokers';
import { TIMEFRAMES } from './timeframes';
import { STRATEGIES } from './strategies';
import { mockStartingPrice } from './syntheticPrice';

let nextId = 1;

const SIDES = ['BUY', 'SELL'];
const REASONS = [
  'Bullish crossover on signal line',
  'Oversold bounce — RSI < 30',
  'Volatility squeeze breakout',
  'Three EMAs stacked bullish',
  'Stochastic %K crossed %D from below',
  'Bearish divergence detected',
  'Price closed below mid-band',
  'Fast EMA crossed slow EMA',
];

function pick(arr) {
  return arr[Math.floor(Math.random() * arr.length)];
}

function randomAlert() {
  const broker = pick(BROKERS);
  const market = pick(broker.markets);
  const timeframe = pick(TIMEFRAMES);
  const strategy = pick(STRATEGIES);
  const side = pick(SIDES);
  const drift = (Math.random() - 0.5) * 0.01;
  const price = mockStartingPrice(market.symbol) * (1 + drift);

  return {
    id: `alert-${nextId++}`,
    timestamp: Date.now(),
    side,
    strategy,
    broker: { id: broker.id, name: broker.name },
    market: { id: market.id, symbol: market.symbol, base: market.base, pair: market.pair },
    timeframe: { id: timeframe.id, acronym: timeframe.acronym, name: timeframe.name },
    price,
    payload: {
      reason: pick(REASONS),
      candle: {
        open: price * (1 - Math.random() * 0.005),
        high: price * (1 + Math.random() * 0.005),
        low:  price * (1 - Math.random() * 0.008),
        close: price,
        volume: Math.round(Math.random() * 1_000_000),
      },
      indicatorSnapshot: {
        rsi: +(40 + Math.random() * 30).toFixed(2),
        macd: +(Math.random() * 4 - 2).toFixed(3),
        signal: +(Math.random() * 4 - 2).toFixed(3),
      },
    },
  };
}

/**
 * Subscribe to the mock alert stream. Returns an unsubscribe fn.
 *
 *   const unsub = subscribeAlertStream((alert) => { ... });
 *
 * @param {(alert: object) => void} onAlert
 * @param {{ minDelayMs?: number, maxDelayMs?: number }} [opts]
 */
export function subscribeAlertStream(onAlert, opts = {}) {
  const { minDelayMs = 4000, maxDelayMs = 9000 } = opts;
  let timer = null;
  let cancelled = false;

  const schedule = () => {
    if (cancelled) return;
    const delay = minDelayMs + Math.random() * (maxDelayMs - minDelayMs);
    timer = setTimeout(() => {
      if (cancelled) return;
      onAlert(randomAlert());
      schedule();
    }, delay);
  };

  // first one comes quickly so the demo is alive
  timer = setTimeout(() => {
    if (cancelled) return;
    onAlert(randomAlert());
    schedule();
  }, 1500);

  return () => {
    cancelled = true;
    if (timer) clearTimeout(timer);
  };
}

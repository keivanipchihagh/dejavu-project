/**
 * Mock real-time alert stream. Replace with a real WebSocket client when
 * the backend ships. Same subscribe/unsubscribe shape so the consumer
 * (AlertsContext) doesn't change.
 *
 * Brokers, markets, timeframes, and strategies are passed in by the
 * caller — the canonical lists live in MarketContext / the strategies
 * catalog. The stream stays idle until those lists are non-empty.
 */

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

function randomAlert({ brokers, markets, timeframes, strategies }) {
  const broker = pick(brokers);
  const brokerMarkets = markets.filter((m) => m.brokerId === broker.id);
  const market = pick(brokerMarkets.length ? brokerMarkets : markets);
  const timeframe = pick(timeframes);
  const strategy = pick(strategies);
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
 *   const unsub = subscribeAlertStream((alert) => { ... }, {
 *     sources: { brokers, markets, timeframes, strategies },
 *   });
 *
 * If any source list is empty, the stream stays idle (re-subscribe
 * once data arrives).
 *
 * @param {(alert: object) => void} onAlert
 * @param {{ minDelayMs?: number, maxDelayMs?: number, sources: { brokers: any[], markets: any[], timeframes: any[], strategies: any[] } }} opts
 */
export function subscribeAlertStream(onAlert, opts) {
  const { minDelayMs = 4000, maxDelayMs = 9000, sources } = opts;
  const { brokers, markets, timeframes, strategies } = sources;
  if (!brokers?.length || !markets?.length || !timeframes?.length || !strategies?.length) {
    return () => {};
  }

  let timer = null;
  let cancelled = false;

  const schedule = () => {
    if (cancelled) return;
    const delay = minDelayMs + Math.random() * (maxDelayMs - minDelayMs);
    timer = setTimeout(() => {
      if (cancelled) return;
      onAlert(randomAlert({ brokers, markets, timeframes, strategies }));
      schedule();
    }, delay);
  };

  // first one comes quickly so the demo is alive
  timer = setTimeout(() => {
    if (cancelled) return;
    onAlert(randomAlert({ brokers, markets, timeframes, strategies }));
    schedule();
  }, 1500);

  return () => {
    cancelled = true;
    if (timer) clearTimeout(timer);
  };
}

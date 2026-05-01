/**
 * Procedurally generate BUY/SELL signals for a strategy instance over a
 * candle window. Real backend will return these via RunStrategy.
 *
 * The output is alternating BUY → SELL → BUY → … so consumers can pair
 * them into round-trip "trades" for the PnL ribbon.
 *
 * Returned shape:
 *   {
 *     signals: [{ index, side: 'BUY'|'SELL', price }],
 *     trades:  [{ entryIndex, exitIndex, side, entryPrice, exitPrice, pnl, pnlPct }],
 *   }
 */

function hashCode(str) {
  let h = 0;
  for (let i = 0; i < str.length; i += 1) h = (h * 31 + str.charCodeAt(i)) | 0;
  return Math.abs(h) || 1;
}

function seededRand(seed) {
  let s = seed * 9301 + 49297;
  return () => {
    s = (s * 9301 + 49297) % 233280;
    return s / 233280;
  };
}

export function computeStrategySignals(candles, instance) {
  if (!candles?.length) return { signals: [], trades: [] };

  const seed = hashCode(`${instance.strategyId}|${instance.instanceId}`);
  const rand = seededRand(seed);

  const signals = [];
  const minSpacing = 6;
  const expectedSignals = Math.floor(candles.length / 14);

  let lastIdx = -minSpacing;
  let nextSide = rand() < 0.5 ? 'BUY' : 'SELL';

  for (let i = 0; i < expectedSignals; i += 1) {
    // pick a candle index, with random spacing
    const idx = Math.min(
      candles.length - 1,
      lastIdx + minSpacing + Math.floor(rand() * 12),
    );
    if (idx <= lastIdx) break;
    if (idx >= candles.length) break;

    const candle = candles[idx];
    signals.push({
      index: idx,
      side: nextSide,
      price: candle.close,
    });
    lastIdx = idx;
    nextSide = nextSide === 'BUY' ? 'SELL' : 'BUY';
  }

  // Pair into trades (BUY → next SELL, SELL → next BUY for shorts).
  const trades = [];
  for (let i = 0; i + 1 < signals.length; i += 1) {
    const entry = signals[i];
    const exit = signals[i + 1];
    const isLong = entry.side === 'BUY';
    const pnl = isLong
      ? exit.price - entry.price
      : entry.price - exit.price;
    const pnlPct = (pnl / entry.price) * 100;
    trades.push({
      entryIndex: entry.index,
      exitIndex: exit.index,
      side: entry.side,
      entryPrice: entry.price,
      exitPrice: exit.price,
      pnl,
      pnlPct,
    });
  }

  return { signals, trades };
}

/**
 * Synthetic starting price per market symbol — display-only fixture.
 *
 * Used by:
 *  - the broker/market dropdown's price preview column,
 *  - the chart's mock candle generator (mocks/candles.js),
 *  - the topbar's mock live price ticker (MarketContext).
 *
 * Goes away when a real ticker feed lands. Keeping it in `mocks/` so
 * its provisional nature is obvious from the import path.
 */

const KNOWN = {
  BTC: 67_452.31,
  ETH: 3_478.12,
  SOL: 184.55,
  BNB: 612.40,
  XRP: 0.612,
  KCS: 9.48,
  AVAX: 36.21,
  DOGE: 0.142,
  ADA: 0.452,
  LTC: 84.7,
  DOT: 7.21,
};

/**
 * Stable per-symbol starting price. Known symbols return their canonical
 * price; unknown symbols hash-derive a price between 0.5 and 5000 so
 * different markets don't all start at the same number.
 */
export function mockStartingPrice(symbol) {
  if (!symbol) return 100;
  if (KNOWN[symbol]) return KNOWN[symbol];
  let h = 0;
  for (let i = 0; i < symbol.length; i += 1) h = (h * 31 + symbol.charCodeAt(i)) | 0;
  const norm = ((Math.abs(h) % 100000) / 100000);
  return 0.5 + norm * 4999.5;
}

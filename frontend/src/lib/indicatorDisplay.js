/**
 * Client-side display metadata for indicators that the backend doesn't
 * carry (yet) on the proto: which pane to render in (overlay on the
 * price chart vs. its own oscillator sub-pane), and a default color.
 *
 * Falls back to "price" + a deterministic palette pick by id hash.
 * When the proto adds these fields, kill this file.
 */

// Indicators that should render in their own sub-pane below the price
// chart. Anything not in this set is treated as a price overlay. Backend
// indicator IDs may shift, so list both common naming styles.
const OSCILLATOR_IDS = new Set([
  'rsi',
  'macd',
  'stoch',
  'stochastic',
  'stoch-rsi',
  'stoch_rsi',
  'cci',
  'williams-r',
  'williams_r',
  'mfi',
  'roc',
  'adx',
  'atr',
  'obv',
  'ad',
  'cmf',
]);

const PALETTE = [
  '#5eead4',
  '#7df0dc',
  '#3ddc97',
  '#a78bfa',
  '#6aa9ff',
  '#f472b6',
  '#ff9f6e',
  '#f5b14b',
  '#ff6e7a',
];

const STRATEGY_PALETTE = [
  '#f5b14b',
  '#ff9f6e',
  '#ff6e7a',
  '#f472b6',
  '#a78bfa',
  '#6aa9ff',
  '#5eead4',
  '#3ddc97',
];

function hashCode(s) {
  let h = 0;
  for (let i = 0; i < s.length; i += 1) h = (h * 31 + s.charCodeAt(i)) | 0;
  return Math.abs(h);
}

export function paneFor(indicatorId) {
  return OSCILLATOR_IDS.has(indicatorId) ? 'oscillator' : 'price';
}

export function defaultIndicatorColor(indicatorId) {
  return PALETTE[hashCode(indicatorId) % PALETTE.length];
}

export function defaultStrategyColor(strategyId) {
  return STRATEGY_PALETTE[hashCode(strategyId) % STRATEGY_PALETTE.length];
}

/** Build a default param map from a normalized indicator/strategy. */
export function defaultParams(def) {
  const out = {};
  for (const p of def?.parameters ?? []) out[p.name] = p.default;
  return out;
}

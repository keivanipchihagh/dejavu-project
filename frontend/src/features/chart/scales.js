/**
 * Scale helpers for the chart. Pure functions — given a domain and a
 * pixel range, return px-coords for data points and tick values.
 */

export function makeLinearScale(domainMin, domainMax, rangeMin, rangeMax) {
  const dSpan = domainMax - domainMin || 1;
  const rSpan = rangeMax - rangeMin;
  return (v) => rangeMin + ((v - domainMin) / dSpan) * rSpan;
}

/** Pretty axis ticks ~ count steps inside [min,max], rounded to a 1/2/5×10^n step. */
export function niceTicks(min, max, count = 5) {
  if (!isFinite(min) || !isFinite(max) || min === max) return [min];
  const span = max - min;
  const rough = span / count;
  const mag = Math.pow(10, Math.floor(Math.log10(rough)));
  const norm = rough / mag;
  let step;
  if (norm < 1.5) step = 1 * mag;
  else if (norm < 3) step = 2 * mag;
  else if (norm < 7) step = 5 * mag;
  else step = 10 * mag;
  const start = Math.ceil(min / step) * step;
  const out = [];
  for (let v = start; v <= max + 1e-9; v += step) out.push(+v.toFixed(10));
  return out;
}

/** Padded [min,max] for an array of {high, low} candles, with ~5% headroom. */
export function priceDomain(candles, pad = 0.06) {
  if (!candles?.length) return [0, 1];
  let lo = Infinity, hi = -Infinity;
  for (const c of candles) {
    if (c.low  < lo) lo = c.low;
    if (c.high > hi) hi = c.high;
  }
  const span = hi - lo || 1;
  return [lo - span * pad, hi + span * pad];
}

export function volumeDomain(candles) {
  if (!candles?.length) return [0, 1];
  let hi = 0;
  for (const c of candles) if (c.volume > hi) hi = c.volume;
  return [0, hi * 1.05];
}

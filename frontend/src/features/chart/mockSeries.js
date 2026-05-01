/**
 * Procedurally fabricate "indicator output" series so the chart looks alive
 * even though no real math is happening. Each function returns one of:
 *
 *   { kind: 'line',  values: number[] }
 *   { kind: 'lines', values: { name, color, values: number[] }[] }
 *   { kind: 'band',  upper: number[], lower: number[], mid?: number[] }
 *   { kind: 'histogram', values: number[] }
 *
 * The chart layer maps these into SVG elements.
 *
 * Real backend will replace this — RunIndicator returns
 * `map<string, Series>` with the indicator's true outputs.
 */

import { paneFor } from '../../lib/indicatorDisplay';

function smoothCloses(candles, windowLen) {
  const out = new Array(candles.length).fill(NaN);
  if (!candles.length) return out;
  const w = Math.max(1, Math.min(windowLen, candles.length));
  let sum = 0;
  for (let i = 0; i < candles.length; i += 1) {
    sum += candles[i].close;
    if (i >= w) sum -= candles[i - w].close;
    if (i >= w - 1) out[i] = sum / w;
  }
  return out;
}

function offsetSeries(values, offsetPct) {
  return values.map((v) => (Number.isFinite(v) ? v * (1 + offsetPct) : NaN));
}

function bounded(values, min, max) {
  if (!values.length) return values;
  let lo = Infinity, hi = -Infinity;
  for (const v of values) { if (v < lo) lo = v; if (v > hi) hi = v; }
  if (!isFinite(lo) || hi === lo) return values.map(() => (min + max) / 2);
  return values.map((v) => min + ((v - lo) / (hi - lo)) * (max - min));
}

/**
 * @param {object} candles
 * @param {object} instance — { indicatorId, params, color }
 * @returns the series shape described above, plus `pane` ('price'|'oscillator')
 */
export function computeIndicator(candles, instance) {
  if (!candles.length || !instance?.indicatorId) return null;
  const id = instance.indicatorId;
  const params = instance.params || {};
  const len = candles.length;

  switch (id) {
    /* ---------- Price-pane overlays ---------- */
    case 'sma':
    case 'ema':
    case 'wma':
    case 'smma':
      return {
        pane: 'price',
        shape: { kind: 'line', values: smoothCloses(candles, params.length) },
      };

    case 'vwap':
      return {
        pane: 'price',
        shape: { kind: 'line', values: smoothCloses(candles, 30) },
      };

    case 'bb':
    case 'bbands': {
      const mid = smoothCloses(candles, params.length);
      const stdPct = 0.012 * (params.mult ?? 2);
      return {
        pane: 'price',
        shape: {
          kind: 'band',
          mid,
          upper: offsetSeries(mid, stdPct),
          lower: offsetSeries(mid, -stdPct),
        },
      };
    }

    case 'kc': {
      const mid = smoothCloses(candles, params.length);
      const stdPct = 0.009 * params.mult;
      return {
        pane: 'price',
        shape: {
          kind: 'band',
          mid,
          upper: offsetSeries(mid, stdPct),
          lower: offsetSeries(mid, -stdPct),
        },
      };
    }

    case 'donchian': {
      // hi/lo over a window
      const w = params.length;
      const upper = new Array(len).fill(NaN);
      const lower = new Array(len).fill(NaN);
      for (let i = w - 1; i < len; i += 1) {
        let hi = -Infinity, lo = Infinity;
        for (let j = i - w + 1; j <= i; j += 1) {
          if (candles[j].high > hi) hi = candles[j].high;
          if (candles[j].low < lo) lo = candles[j].low;
        }
        upper[i] = hi;
        lower[i] = lo;
      }
      return { pane: 'price', shape: { kind: 'band', upper, lower } };
    }

    case 'supertrend':
    case 'psar':
      return {
        pane: 'price',
        shape: { kind: 'line', values: offsetSeries(smoothCloses(candles, 14), -0.012) },
      };

    case 'ichimoku': {
      const tenkan = smoothCloses(candles, params.tenkan);
      const kijun  = smoothCloses(candles, params.kijun);
      return {
        pane: 'price',
        shape: {
          kind: 'lines',
          values: [
            { name: 'tenkan', color: '#5eead4', values: tenkan },
            { name: 'kijun',  color: '#a78bfa', values: kijun  },
          ],
        },
      };
    }

    case 'pivot': {
      const mid = smoothCloses(candles, 50);
      return {
        pane: 'price',
        shape: {
          kind: 'lines',
          values: [
            { name: 'P',  color: '#f5b14b', values: mid },
            { name: 'R1', color: '#3ddc97', values: offsetSeries(mid,  0.008) },
            { name: 'S1', color: '#ff6e7a', values: offsetSeries(mid, -0.008) },
          ],
        },
      };
    }

    /* ---------- Oscillators (sub-pane below price) ---------- */
    case 'rsi':
    case 'stoch':
    case 'stochastic':
    case 'stoch-rsi':
    case 'stoch_rsi':
    case 'mfi':
      return {
        pane: 'oscillator',
        bounds: [0, 100],
        guides: id === 'rsi'
          ? [params.oversold ?? 30, params.overbought ?? 70]
          : [20, 80],
        shape: {
          kind: 'line',
          values: bounded(smoothCloses(candles, 14), 8, 92),
        },
      };

    case 'williams-r':
      return {
        pane: 'oscillator',
        bounds: [-100, 0],
        guides: [-80, -20],
        shape: { kind: 'line', values: bounded(smoothCloses(candles, 14), -92, -8) },
      };

    case 'macd': {
      const fast = smoothCloses(candles, params.fast);
      const slow = smoothCloses(candles, params.slow);
      const macd = fast.map((v, i) => (Number.isFinite(v) && Number.isFinite(slow[i]) ? v - slow[i] : NaN));
      const signal = smoothCloses(macd.map((v, i) => ({ close: Number.isFinite(v) ? v : 0 })), params.signal);
      const hist = macd.map((v, i) => (Number.isFinite(v) && Number.isFinite(signal[i]) ? v - signal[i] : 0));
      return {
        pane: 'oscillator',
        bounds: null,
        shape: {
          kind: 'macd',
          macd,
          signal,
          histogram: hist,
        },
      };
    }

    case 'cci':
    case 'roc':
    case 'adx':
    case 'atr':
    case 'obv':
    case 'ad':
    case 'cmf': {
      // Generic oscillator: re-use the smoothed close, normalized.
      const raw = smoothCloses(candles, params.length ?? 14);
      const baseline = candles.length ? candles[Math.floor(candles.length / 2)].close : 1;
      const out = raw.map((v) => (Number.isFinite(v) ? (v - baseline) / baseline * 100 : NaN));
      return {
        pane: 'oscillator',
        bounds: null,
        shape: { kind: 'line', values: out },
      };
    }

    default: {
      // Unknown indicator id — fall back to a procedural line in the
      // pane suggested by client metadata, so the chart stays alive
      // when the backend ships an indicator we don't have a custom
      // visualization for yet.
      const pane = paneFor(id);
      const length = Number(params.length) || 14;
      const values = smoothCloses(candles, length);
      return { pane, shape: { kind: 'line', values } };
    }
  }
}

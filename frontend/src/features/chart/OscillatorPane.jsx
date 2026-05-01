import { useMemo } from 'react';
import { makeLinearScale, niceTicks } from './scales';
import { formatNumber } from '../../lib/format';

const Y_AXIS_W = 68;
const RIGHT_PAD = 18;

/**
 * Sub-pane below the price chart for one oscillator instance.
 * Supports kind: 'line' and kind: 'macd'.
 */
export default function OscillatorPane({ width, height, candles, instance, series }) {
  const padTop = 6;
  const padBot = 6;
  const innerH = height - padTop - padBot;
  const innerW = width - Y_AXIS_W;

  const [yMin, yMax] = useMemo(() => deriveBounds(series), [series]);
  const xScale = makeLinearScale(0, Math.max(candles.length - 1, 1), 4, innerW - RIGHT_PAD);
  const yScale = makeLinearScale(yMin, yMax, padTop + innerH, padTop);
  const yTicks = niceTicks(yMin, yMax, 3);

  const color = instance.color;
  const shape = series.shape;
  const candleW = Math.max(1.5, ((innerW - RIGHT_PAD) / Math.max(candles.length, 1)) * 0.55);

  return (
    <svg width={width} height={height} className="oscSvg">
      {/* horizontal divider above */}
      <line x1={0} x2={width} y1={0} y2={0} stroke="var(--c-border)" />

      {/* guides (e.g. RSI 30/70) */}
      {series.guides?.map((g) => (
        <line
          key={g}
          x1={0} x2={innerW}
          y1={yScale(g)} y2={yScale(g)}
          stroke="var(--c-divider)"
          strokeDasharray="3 3"
          strokeWidth={1}
        />
      ))}
      {/* zero line for unbounded */}
      {!series.guides && yMin < 0 && yMax > 0 && (
        <line x1={0} x2={innerW} y1={yScale(0)} y2={yScale(0)} stroke="var(--c-divider)" />
      )}

      {shape.kind === 'line' && <LinePath values={shape.values} xScale={xScale} yScale={yScale} stroke={color} />}
      {shape.kind === 'macd' && (
        <g>
          {shape.histogram.map((v, i) => {
            if (!Number.isFinite(v)) return null;
            const zero = yScale(0);
            const top = yScale(v);
            const h = top - zero;
            return (
              <rect
                key={i}
                x={xScale(i) - candleW / 2}
                y={Math.min(zero, top)}
                width={candleW}
                height={Math.max(1, Math.abs(h))}
                fill={v >= 0 ? 'var(--c-up)' : 'var(--c-down)'}
                opacity={0.5}
              />
            );
          })}
          <LinePath values={shape.macd} xScale={xScale} yScale={yScale} stroke={color} />
          <LinePath values={shape.signal} xScale={xScale} yScale={yScale} stroke="#f5b14b" />
        </g>
      )}

      {/* y axis */}
      <g transform={`translate(${innerW}, 0)`}>
        <rect x={0} y={0} width={Y_AXIS_W} height={height} fill="var(--c-bg-elev-1)" />
        <line x1={0} x2={0} y1={0} y2={height} stroke="var(--c-border)" />
        {yTicks.map((t) => (
          <text
            key={t}
            x={6}
            y={yScale(t) + 3}
            fontSize="9"
            fontFamily="var(--font-mono)"
            fill="var(--c-text-subtle)"
          >
            {formatNumber(t, 1)}
          </text>
        ))}
      </g>
    </svg>
  );
}

function deriveBounds(series) {
  if (series.bounds) return series.bounds;
  const shape = series.shape;
  let lo = Infinity, hi = -Infinity;
  const collect = (arr) => {
    for (const v of arr) {
      if (Number.isFinite(v)) { if (v < lo) lo = v; if (v > hi) hi = v; }
    }
  };
  if (shape.kind === 'line')   collect(shape.values);
  if (shape.kind === 'macd')  { collect(shape.macd); collect(shape.signal); collect(shape.histogram); }
  if (!isFinite(lo) || !isFinite(hi)) return [0, 1];
  if (lo === hi) return [lo - 1, hi + 1];
  const pad = (hi - lo) * 0.12;
  return [lo - pad, hi + pad];
}

function LinePath({ values, xScale, yScale, stroke }) {
  let d = '';
  let started = false;
  for (let i = 0; i < values.length; i += 1) {
    const v = values[i];
    if (!Number.isFinite(v)) { started = false; continue; }
    const x = xScale(i);
    const y = yScale(v);
    d += started ? ` L ${x} ${y}` : `M ${x} ${y}`;
    started = true;
  }
  if (!d) return null;
  return <path d={d} fill="none" stroke={stroke} strokeWidth={1.4} strokeLinecap="round" strokeLinejoin="round" />;
}

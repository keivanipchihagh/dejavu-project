import { useMemo, useState } from 'react';
import { makeLinearScale, niceTicks, priceDomain, volumeDomain } from './scales';
import { formatNumber } from '../../lib/format';

const Y_AXIS_W = 68;          // wide enough for 7-digit prices like "67452.31"
const X_AXIS_H = 22;          // bottom strip for date ticks
const RIGHT_PAD = 18;         // space between last candle and the y-axis
const VOLUME_FRACTION = 0.18;

/**
 * Renders candles + overlay-pane indicators + volume bars + axes.
 * `priceOverlays` is an array of { instance, series } where series.shape
 * was produced by computeIndicator().
 */
export default function PricePane({
  width,
  height,
  candles,
  priceOverlays,
  strategyOverlays = [],
  // Backtest signals shown in replay mode (see docs/replay.md). Each
  // signal already carries an `index` into the visible-candles slice so
  // we don't have to re-do the lookup here.
  backtestSignals = null,
  precision,
  hoveredIndex,
  onHoverChange,
  showLastPriceMarker = true,
  onStrategyClick,
}) {
  const padTop = 6;
  const padBot = 4;
  const innerH = height - padTop - padBot - X_AXIS_H;
  const volH = innerH * VOLUME_FRACTION;
  const priceH = innerH - volH;
  const innerW = width - Y_AXIS_W;

  // y position of the start of the x-axis strip (where the date ticks render)
  const xAxisY = padTop + priceH + volH;

  const [pMin, pMax] = useMemo(() => priceDomain(candles), [candles]);
  const [vMin, vMax] = useMemo(() => volumeDomain(candles), [candles]);

  const xScale = makeLinearScale(0, Math.max(candles.length - 1, 1), 4, innerW - RIGHT_PAD);
  const yPrice = makeLinearScale(pMin, pMax, padTop + priceH, padTop);
  const yVol   = makeLinearScale(vMin, vMax, padTop + priceH + volH, padTop + priceH);

  const candleW = Math.max(1.5, ((innerW - RIGHT_PAD) / Math.max(candles.length, 1)) * 0.6);
  const yTicks = niceTicks(pMin, pMax, 6);
  const xTicks = useMemo(() => buildXTicks(candles, xScale, innerW - RIGHT_PAD), [candles, xScale, innerW]);

  // y-pixel where the cursor currently is (within the price area).
  // Used for the horizontal crosshair + price tag on the right axis.
  const [hoverY, setHoverY] = useState(null);

  return (
    <svg width={width} height={height} className="priceSvg">
      {/* horizontal grid lines */}
      <g>
        {yTicks.map((t) => (
          <line
            key={t}
            x1={0} x2={innerW}
            y1={yPrice(t)} y2={yPrice(t)}
            stroke="var(--c-divider)"
            strokeWidth={1}
          />
        ))}
        <line
          x1={0} x2={innerW}
          y1={padTop + priceH} y2={padTop + priceH}
          stroke="var(--c-border)"
          strokeWidth={1}
        />
      </g>

      {/* overlay indicators behind candles */}
      <g>
        {priceOverlays.map(({ instance, series }) => (
          <PriceOverlay
            key={instance.instanceId}
            instance={instance}
            series={series}
            xScale={xScale}
            yScale={yPrice}
          />
        ))}
      </g>

      {/* strategy PnL ribbons (under candles) */}
      <g>
        {strategyOverlays.map(({ instance, signals }) => (
          <StrategyRibbons
            key={`ribbon-${instance.instanceId}`}
            trades={signals.trades}
            xScale={xScale}
            yPriceMin={padTop}
            yPriceMax={padTop + priceH}
          />
        ))}
      </g>

      {/* candles */}
      <g>
        {candles.map((c, i) => {
          const x = xScale(i);
          const isUp = c.close >= c.open;
          const color = isUp ? 'var(--c-up)' : 'var(--c-down)';
          const bodyTop = yPrice(Math.max(c.open, c.close));
          const bodyBot = yPrice(Math.min(c.open, c.close));
          const bodyH = Math.max(1, bodyBot - bodyTop);
          return (
            <g key={c.timestamp}>
              <line
                x1={x} x2={x}
                y1={yPrice(c.high)} y2={yPrice(c.low)}
                stroke={color}
                strokeWidth={1}
              />
              <rect
                x={x - candleW / 2}
                y={bodyTop}
                width={candleW}
                height={bodyH}
                fill={color}
                rx={0.5}
              />
            </g>
          );
        })}
      </g>

      {/* volume bars */}
      <g>
        {candles.map((c, i) => {
          const x = xScale(i);
          const isUp = c.close >= c.open;
          const top = yVol(c.volume);
          const bot = yVol(0);
          return (
            <rect
              key={c.timestamp}
              x={x - candleW / 2}
              y={top}
              width={candleW}
              height={Math.max(0, bot - top)}
              fill={isUp ? 'var(--c-up)' : 'var(--c-down)'}
              opacity={0.32}
            />
          );
        })}
      </g>


      {/* last-price marker */}
      {candles.length > 0 && showLastPriceMarker && (
        <LastPriceLine
          y={yPrice(candles[candles.length - 1].close)}
          x={innerW}
          axisX={innerW}
          axisW={Y_AXIS_W}
          isUp={candles[candles.length - 1].close >= candles[candles.length - 1].open}
          price={candles[candles.length - 1].close}
          precision={precision}
        />
      )}

      {/* y axis on the right */}
      <g transform={`translate(${innerW}, 0)`}>
        <rect x={0} y={0} width={Y_AXIS_W} height={height} fill="var(--c-bg-elev-1)" />
        <line x1={0} x2={0} y1={0} y2={height} stroke="var(--c-border)" />
        {yTicks.map((t) => (
          <text
            key={t}
            x={6}
            y={yPrice(t) + 3}
            fontSize="10"
            fontFamily="var(--font-mono)"
            fill="var(--c-text-subtle)"
          >
            {formatNumber(t, precision)}
          </text>
        ))}
        {/* volume axis label */}
        <text
          x={6}
          y={padTop + priceH + 12}
          fontSize="9"
          fill="var(--c-text-subtle)"
          letterSpacing="0.08em"
        >
          VOL
        </text>
      </g>

      {/* x axis: bottom strip with date ticks */}
      <g>
        <line
          x1={0} x2={innerW}
          y1={xAxisY} y2={xAxisY}
          stroke="var(--c-border)"
        />
        {xTicks.map((t) => (
          <g key={t.index}>
            <line
              x1={t.x} x2={t.x}
              y1={xAxisY} y2={xAxisY + 4}
              stroke="var(--c-text-subtle)"
            />
            <text
              x={t.x}
              y={xAxisY + 14}
              fontSize="10"
              fontFamily="var(--font-mono)"
              fill="var(--c-text-subtle)"
              textAnchor="middle"
            >
              {t.label}
            </text>
          </g>
        ))}
      </g>

      {/* crosshair on hovered candle (vertical) */}
      {hoveredIndex != null && hoveredIndex >= 0 && hoveredIndex < candles.length && (
        <g pointerEvents="none">
          <line
            x1={xScale(hoveredIndex)}
            x2={xScale(hoveredIndex)}
            y1={padTop}
            y2={xAxisY}
            stroke="var(--c-text-subtle)"
            strokeWidth={1}
            strokeDasharray="3 3"
            opacity={0.6}
          />
          {/* date tag at the bottom of the vertical crosshair */}
          <DateTag
            x={xScale(hoveredIndex)}
            y={xAxisY}
            label={pickXFormatter(
              (candles[candles.length - 1]?.timestamp ?? 0) - (candles[0]?.timestamp ?? 0),
            )(new Date(candles[hoveredIndex].timestamp))}
          />
        </g>
      )}

      {/* horizontal crosshair at the cursor's y position */}
      {hoverY != null && hoverY >= padTop && hoverY <= padTop + priceH && (
        <g pointerEvents="none">
          <line
            x1={0} x2={innerW}
            y1={hoverY} y2={hoverY}
            stroke="var(--c-text-subtle)"
            strokeWidth={1}
            strokeDasharray="3 3"
            opacity={0.6}
          />
          {/* price tag on the right axis */}
          <PriceTag
            x={innerW}
            y={hoverY}
            axisW={Y_AXIS_W}
            price={yPriceInverse(hoverY, padTop, priceH, pMin, pMax)}
            precision={precision}
          />
        </g>
      )}

      {/* mouse capture overlay — converts px → candle index for hover.
          We use fill=none + pointerEvents=all so the rect is invisible
          but still receives mousemove without stealing clicks from the
          markers below. */}
      <rect
        x={0}
        y={0}
        width={innerW}
        height={height}
        fill="none"
        pointerEvents="all"
        onMouseMove={(e) => {
          const rect = e.currentTarget.getBoundingClientRect();
          const x = e.clientX - rect.left;
          const y = e.clientY - rect.top;
          const span = (innerW - RIGHT_PAD) - 4;
          const ratio = (x - 4) / Math.max(span, 1);
          const idx = Math.round(ratio * Math.max(candles.length - 1, 1));
          const clamped = Math.max(0, Math.min(candles.length - 1, idx));
          onHoverChange?.(clamped);
          setHoverY(y);
        }}
        onMouseLeave={() => {
          onHoverChange?.(null);
          setHoverY(null);
        }}
      />

      {/* strategy markers — rendered last so they're clickable above the
          capture rect. Click bubbles to chart legend / detail modal. */}
      <g>
        {strategyOverlays.map(({ instance, signals }) =>
          signals.signals.map((sig, j) => {
            if (sig.index >= candles.length) return null;
            return (
              <SignalMarker
                key={`${instance.instanceId}-${j}`}
                x={xScale(sig.index)}
                y={yPrice(candles[sig.index][sig.side === 'BUY' ? 'low' : 'high'])}
                side={sig.side}
                color={instance.color}
                onClick={() => onStrategyClick?.(instance)}
              />
            );
          }),
        )}
      </g>

      {/* backtest signals (replay mode). Use the standard up/down semantic
          colors instead of a strategy-specific tint — there's only one
          strategy in play during replay so the colors do double duty as
          BUY/SELL. */}
      {backtestSignals && (
        <g>
          {backtestSignals.map((sig, j) => {
            if (sig.index >= candles.length) return null;
            return (
              <SignalMarker
                key={`bt-${sig.id ?? j}`}
                x={xScale(sig.index)}
                y={yPrice(candles[sig.index][sig.side === 'BUY' ? 'low' : 'high'])}
                side={sig.side}
                color={sig.side === 'BUY' ? 'var(--c-up)' : 'var(--c-down)'}
              />
            );
          })}
        </g>
      )}
    </svg>
  );
}

function PriceOverlay({ instance, series, xScale, yScale }) {
  const color = instance.color;
  if (!instance.visible) return null;
  const shape = series.shape;
  if (shape.kind === 'line') {
    return <Line values={shape.values} xScale={xScale} yScale={yScale} stroke={color} />;
  }
  if (shape.kind === 'lines') {
    return shape.values.map((s) => (
      <Line key={s.name} values={s.values} xScale={xScale} yScale={yScale} stroke={s.color} />
    ));
  }
  if (shape.kind === 'band') {
    const upperPath = pathFor(shape.upper, xScale, yScale);
    const lowerPath = pathFor(shape.lower, xScale, yScale);
    const fillPath = bandFill(shape.upper, shape.lower, xScale, yScale);
    return (
      <g>
        {fillPath && <path d={fillPath} fill={color} opacity={0.10} />}
        {upperPath && <path d={upperPath} fill="none" stroke={color} strokeWidth={1.2} opacity={0.75} />}
        {lowerPath && <path d={lowerPath} fill="none" stroke={color} strokeWidth={1.2} opacity={0.75} />}
        {shape.mid && (
          <Line values={shape.mid} xScale={xScale} yScale={yScale} stroke={color} dashed />
        )}
      </g>
    );
  }
  return null;
}

function Line({ values, xScale, yScale, stroke, dashed = false }) {
  const d = pathFor(values, xScale, yScale);
  if (!d) return null;
  return (
    <path
      d={d}
      fill="none"
      stroke={stroke}
      strokeWidth={1.4}
      strokeLinecap="round"
      strokeLinejoin="round"
      strokeDasharray={dashed ? '3 3' : undefined}
    />
  );
}

function pathFor(values, xScale, yScale) {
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
  return d || null;
}

function bandFill(upper, lower, xScale, yScale) {
  let d = '';
  // forward upper
  let started = false;
  let firstI = -1, lastI = -1;
  for (let i = 0; i < upper.length; i += 1) {
    const v = upper[i];
    if (!Number.isFinite(v)) continue;
    if (!started) { d += `M ${xScale(i)} ${yScale(v)}`; started = true; firstI = i; }
    else d += ` L ${xScale(i)} ${yScale(v)}`;
    lastI = i;
  }
  if (!started) return null;
  // backward lower
  for (let i = lastI; i >= firstI; i -= 1) {
    const v = lower[i];
    if (!Number.isFinite(v)) continue;
    d += ` L ${xScale(i)} ${yScale(v)}`;
  }
  d += ' Z';
  return d;
}

/** Convert a y pixel back into its price value (inverse of yPrice). */
function yPriceInverse(y, padTop, priceH, pMin, pMax) {
  const ratio = (padTop + priceH - y) / priceH;
  return pMin + ratio * (pMax - pMin);
}

/**
 * Small price label that sits inside the right y-axis at the cursor's
 * vertical position (TradingView-style crosshair readout).
 */
function PriceTag({ x, y, axisW, price, precision }) {
  return (
    <g transform={`translate(${x}, ${y})`}>
      <rect
        x={0} y={-9}
        width={axisW} height={18}
        fill="var(--c-bg-elev-3)"
        stroke="var(--c-border-strong)"
        rx={2}
      />
      <text
        x={axisW / 2}
        y={3}
        fontSize="10"
        fontFamily="var(--font-mono)"
        fontWeight="600"
        textAnchor="middle"
        fill="var(--c-text)"
      >
        {formatNumber(price, precision)}
      </text>
    </g>
  );
}

/**
 * Small date label that sits inside the bottom x-axis strip at the
 * cursor's horizontal position.
 */
function DateTag({ x, y, label }) {
  const w = Math.max(54, label.length * 7);
  return (
    <g transform={`translate(${x}, ${y})`}>
      <rect
        x={-w / 2}
        y={1}
        width={w}
        height={18}
        fill="var(--c-bg-elev-3)"
        stroke="var(--c-border-strong)"
        rx={2}
      />
      <text
        x={0}
        y={13}
        fontSize="10"
        fontFamily="var(--font-mono)"
        fontWeight="600"
        textAnchor="middle"
        fill="var(--c-text)"
      >
        {label}
      </text>
    </g>
  );
}

function LastPriceLine({ y, x, axisX, axisW, isUp, price, precision }) {
  const fill = isUp ? 'var(--c-up)' : 'var(--c-down)';
  return (
    <g pointerEvents="none">
      <line
        x1={0}
        x2={x}
        y1={y}
        y2={y}
        stroke={fill}
        strokeWidth={1}
        strokeDasharray="3 3"
        opacity={0.7}
      />
      <g transform={`translate(${axisX}, ${y})`}>
        <rect x={0} y={-9} width={axisW} height={18} fill={fill} rx={2} />
        <text
          x={axisW / 2}
          y={3}
          fontSize="10"
          fontFamily="var(--font-mono)"
          fontWeight="600"
          textAnchor="middle"
          fill="#0a0d12"
        >
          {formatNumber(price, precision)}
        </text>
      </g>
    </g>
  );
}

/**
 * BUY arrow points up from below the candle's low; SELL arrow points down
 * from above the high. Filled with the strategy's color, outlined with a
 * dark border so it pops on light themes too.
 */
function SignalMarker({ x, y, side, color, onClick }) {
  const isBuy = side === 'BUY';
  const yOffset = isBuy ? 14 : -14;
  const tipY = y + (isBuy ? 4 : -4);
  const baseY = tipY + yOffset;
  const halfW = 5;
  const path = isBuy
    ? `M ${x} ${tipY} L ${x - halfW} ${baseY} L ${x + halfW} ${baseY} Z`
    : `M ${x} ${tipY} L ${x - halfW} ${baseY} L ${x + halfW} ${baseY} Z`;
  return (
    <g
      style={{ cursor: 'pointer' }}
      onMouseDown={(e) => e.stopPropagation()}
      onClick={(e) => { e.stopPropagation(); onClick?.(); }}
    >
      <path
        d={path}
        fill={color}
        stroke="rgba(0, 0, 0, 0.35)"
        strokeWidth={0.6}
      />
      <text
        x={x}
        y={baseY + (isBuy ? 9 : -3)}
        textAnchor="middle"
        fontSize="8"
        fontFamily="var(--font-mono)"
        fontWeight="700"
        fill={color}
      >
        {isBuy ? 'B' : 'S'}
      </text>
    </g>
  );
}

/**
 * Translucent rectangles between each entry candle and its exit candle.
 * Green when the trade was profitable, red when it lost — so the
 * strategy's track record reads at a glance.
 */
function StrategyRibbons({ trades, xScale, yPriceMin, yPriceMax }) {
  return trades.map((t, i) => {
    const x1 = xScale(t.entryIndex);
    const x2 = xScale(t.exitIndex);
    const isWin = t.pnl >= 0;
    const fill = isWin ? 'var(--c-up)' : 'var(--c-down)';
    return (
      <rect
        key={i}
        x={Math.min(x1, x2)}
        y={yPriceMin}
        width={Math.abs(x2 - x1)}
        height={yPriceMax - yPriceMin}
        fill={fill}
        opacity={0.06}
        pointerEvents="none"
      />
    );
  });
}

/**
 * Pick ~6 evenly-spaced candle indices and label each with a date string.
 * Format adapts to the total span: short windows show HH:MM, longer ones
 * show the day, very long ones show month + day.
 */
function buildXTicks(candles, xScale, axisRight) {
  if (candles.length < 2) return [];
  const first = candles[0].timestamp;
  const last = candles[candles.length - 1].timestamp;
  const spanMs = last - first;
  const fmt = pickXFormatter(spanMs);

  const target = 6;
  const step = Math.max(1, Math.floor(candles.length / target));
  const ticks = [];
  for (let i = step; i < candles.length - 1; i += step) {
    ticks.push({
      index: i,
      x: xScale(i),
      label: fmt(new Date(candles[i].timestamp)),
    });
  }
  // Drop ticks that would render off the right edge.
  return ticks.filter((t) => t.x <= axisRight - 24);
}

function pickXFormatter(spanMs) {
  const dayMs = 86400000;
  if (spanMs < dayMs * 2) {
    return (d) => `${pad(d.getHours())}:${pad(d.getMinutes())}`;
  }
  if (spanMs < dayMs * 90) {
    return (d) => `${MONTHS[d.getMonth()]} ${d.getDate()}`;
  }
  return (d) => `${MONTHS[d.getMonth()]} ${String(d.getFullYear()).slice(-2)}`;
}
const MONTHS = ['Jan','Feb','Mar','Apr','May','Jun','Jul','Aug','Sep','Oct','Nov','Dec'];
const pad = (n) => (n < 10 ? `0${n}` : `${n}`);

PricePane.Y_AXIS_W = Y_AXIS_W;
PricePane.X_AXIS_H = X_AXIS_H;

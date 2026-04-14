import { useState, useRef, useCallback } from "react";
import { fmtUSD } from "../utils/format.js";

/* ── helpers ── */
function defaultFmtDate(ts) {
  if (!ts) return "—";
  const d = new Date(ts * 1000);
  return d.toLocaleDateString("en-US", { month: "short", day: "numeric", year: "numeric" }) +
    " " + d.toLocaleTimeString("en-US", { hour: "2-digit", minute: "2-digit" });
}

function defaultFmtShortDate(ts) {
  if (!ts) return "";
  return new Date(ts * 1000).toLocaleDateString("en-US", { month: "short", day: "numeric" });
}

function defaultFmtValue(v) { return fmtUSD(v); }

function defaultFmtYLabel(v) { return v >= 1000 ? (v / 1000).toFixed(1) + "k" : v.toFixed(0); }

/* ─────────────────────────────────────────────────────────
   LineChart — reusable interactive line + area chart

   Props:
     data        — number[] of y-values (required)
     timestamps  — number[] of unix-seconds, same length as data (optional)
     color       — stroke/fill color; "auto" (default) picks green/red based on first→last
     height      — container height in px (default 140)
     formatValue — (value) => string for tooltip
     formatDate  — (timestamp) => string for tooltip
     formatYLabel— (value) => string for y-axis grid labels
     formatXLabel— (timestamp) => string for x-axis labels
     className   — additional CSS class on wrapper
     gridY       — number of horizontal grid lines (default 4)
     gridX       — number of x-axis labels (default 5)
   ───────────────────────────────────────────────────────── */
export function LineChart({
  data,
  timestamps,
  color = "auto",
  height = 140,
  formatValue = defaultFmtValue,
  formatDate = defaultFmtDate,
  formatYLabel = defaultFmtYLabel,
  formatXLabel = defaultFmtShortDate,
  className = "",
  gridY = 4,
  gridX = 5,
}) {
  if (!data || data.length < 2) return null;

  const svgRef = useRef(null);
  const [hover, setHover] = useState(null);

  const w = 780, h = height, padT = 12, padB = 24, padL = 52, padR = 8;
  const chartW = w - padL - padR;
  const chartH = h - padT - padB;
  const min = Math.min(...data);
  const max = Math.max(...data);
  const range = max - min || 1;

  const resolvedColor = color === "auto"
    ? (data[data.length - 1] >= data[0] ? "var(--grn)" : "var(--red)")
    : color;

  const yScale = (v) => padT + (1 - (v - min) / range) * chartH;
  const xScale = (i) => padL + (i / (data.length - 1)) * chartW;

  const points = data.map((v, i) => `${xScale(i)},${yScale(v)}`).join(" ");
  const fillPoints = `${padL},${h - padB} ${points} ${w - padR},${h - padB}`;

  const gridValues = Array.from({ length: gridY }, (_, i) => min + (range * i) / (gridY - 1));

  const xLabelCount = Math.min(gridX, data.length);
  const xLabels = timestamps ? Array.from({ length: xLabelCount }, (_, i) => {
    const idx = Math.round((i / (xLabelCount - 1)) * (data.length - 1));
    const ts = timestamps[idx];
    if (!ts) return null;
    return { x: xScale(idx), label: formatXLabel(ts) };
  }).filter(Boolean) : [];

  const handleMouseMove = useCallback((e) => {
    const svg = svgRef.current;
    if (!svg) return;
    const rect = svg.getBoundingClientRect();
    const svgX = ((e.clientX - rect.left) / rect.width) * w;
    const rawIdx = (svgX - padL) / chartW * (data.length - 1);
    const idx = Math.max(0, Math.min(data.length - 1, Math.round(rawIdx)));
    setHover({ idx, x: xScale(idx), y: yScale(data[idx]) });
  }, [data, chartW, w]);

  const handleMouseLeave = useCallback(() => setHover(null), []);

  const hoverVal = hover ? data[hover.idx] : null;
  const hoverTs = hover && timestamps ? timestamps[hover.idx] : null;

  return (
    <div className={`line-chart ${className}`} style={{ height }}>
      <svg
        ref={svgRef}
        width="100%"
        height="100%"
        viewBox={`0 0 ${w} ${h}`}
        preserveAspectRatio="none"
        onMouseMove={handleMouseMove}
        onMouseLeave={handleMouseLeave}
        style={{ cursor: "crosshair" }}
      >
        {gridValues.map((v, i) => (
          <g key={i}>
            <line x1={padL} y1={yScale(v)} x2={w - padR} y2={yScale(v)} stroke="var(--brd2)" strokeWidth="0.5" strokeDasharray="4 3" />
            <text x={padL - 6} y={yScale(v) + 3} textAnchor="end" fill="var(--t3)" fontSize="8" fontFamily="var(--mono)">{formatYLabel(v)}</text>
          </g>
        ))}
        {xLabels.map((l, i) => (
          <text key={i} x={l.x} y={h - 4} textAnchor="middle" fill="var(--t3)" fontSize="8" fontFamily="var(--mono)">{l.label}</text>
        ))}
        <polygon points={fillPoints} fill={resolvedColor} opacity="0.06" />
        <polyline points={points} fill="none" stroke={resolvedColor} strokeWidth="2" strokeLinejoin="round" />
        {hover && (
          <>
            <line x1={hover.x} y1={padT} x2={hover.x} y2={h - padB} stroke="var(--t3)" strokeWidth="0.5" strokeDasharray="3 2" />
            <circle cx={hover.x} cy={hover.y} r="4" fill={resolvedColor} stroke="var(--bg1)" strokeWidth="2" />
          </>
        )}
      </svg>
      {hover && (
        <div className="line-chart__tooltip" style={{ left: hover.x > w / 2 ? `calc(${(hover.x / w) * 100}% - 130px)` : `${(hover.x / w) * 100}%`, top: 4 }}>
          <div className="line-chart__tooltip-value" style={{ color: resolvedColor }}>{formatValue(hoverVal)}</div>
          {hoverTs && <div className="line-chart__tooltip-date">{formatDate(hoverTs)}</div>}
        </div>
      )}
    </div>
  );
}

/* ── EquityCurve — convenience wrapper ── */
export function EquityCurve({ balanceHistory, timestamps }) {
  return (
    <LineChart
      data={balanceHistory}
      timestamps={timestamps}
      formatValue={fmtUSD}
    />
  );
}

/* ─────────────────────────────────────────────────────────
   CandlestickChart — interactive OHLCV chart

   Props:
     candlesticks — { timestamp, open, high, low, close, volume }[]
     signals      — { side: 1|2|"SIGNAL_SIDE_BUY"|…, timestamp, price? }[]
                     side 1 / BUY = buy, side 2 / SELL = sell
                     price is optional — if absent, placed at candle low/high
   ───────────────────────────────────────────────────────── */
export function CandlestickChart({ candlesticks, signals }) {
  const svgRef = useRef(null);
  const [hover, setHover] = useState(null);

  if (!candlesticks || candlesticks.length < 1) return null;

  const w = 780, h = 240, padT = 16, padB = 28, padL = 52, padR = 12;
  const chartW = w - padL - padR;
  const chartH = h - padT - padB;

  const allLows = candlesticks.map(c => c.low);
  const allHighs = candlesticks.map(c => c.high);
  const minP = Math.min(...allLows);
  const maxP = Math.max(...allHighs);
  const range = maxP - minP || 1;

  const candleW = Math.max(1, Math.min(8, (chartW / candlesticks.length) - 1));
  const gap = chartW / candlesticks.length;

  const yScale = (price) => padT + (1 - (price - minP) / range) * chartH;
  const xScale = (i) => padL + i * gap + gap / 2;

  const fmtPrice = (p) => p >= 1000 ? (p / 1000).toFixed(1) + "k" : p.toFixed(p >= 100 ? 0 : 2);

  /* Map signals to candle indices */
  const signalMarkers = (signals || []).map(s => {
    const isBuy = s.side === 1 || s.side === "SIGNAL_SIDE_BUY" || s.side === "ORDER_SIDE_BUY" || s.side === "BUY";
    let bestIdx = 0;
    let bestDist = Infinity;
    candlesticks.forEach((c, i) => {
      const d = Math.abs(c.timestamp - (s.timestamp ?? s.createdAt));
      if (d < bestDist) { bestDist = d; bestIdx = i; }
    });
    const c = candlesticks[bestIdx];
    const price = s.price ?? (isBuy ? c.low : c.high);
    return { ...s, isBuy, cx: xScale(bestIdx), price, idx: bestIdx };
  });

  const gridLines = 5;
  const gridPrices = Array.from({ length: gridLines }, (_, i) => minP + (range * i) / (gridLines - 1));

  // X-axis labels
  const xLabelCount = Math.min(6, candlesticks.length);
  const xLabels = Array.from({ length: xLabelCount }, (_, i) => {
    const idx = Math.round((i / (xLabelCount - 1)) * (candlesticks.length - 1));
    const ts = candlesticks[idx]?.timestamp;
    if (!ts) return null;
    return { x: xScale(idx), label: new Date(ts * 1000).toLocaleDateString("en-US", { month: "short", day: "numeric" }) };
  }).filter(Boolean);

  /* Hover logic */
  const handleMouseMove = useCallback((e) => {
    const svg = svgRef.current;
    if (!svg) return;
    const rect = svg.getBoundingClientRect();
    const svgX = ((e.clientX - rect.left) / rect.width) * w;
    const rawIdx = (svgX - padL) / gap;
    const idx = Math.max(0, Math.min(candlesticks.length - 1, Math.round(rawIdx)));
    setHover(idx);
  }, [candlesticks.length, gap, w]);

  const handleMouseLeave = useCallback(() => setHover(null), []);

  const hoverCandle = hover != null ? candlesticks[hover] : null;
  const hoverX = hover != null ? xScale(hover) : 0;
  // Check if any signal lands on this candle
  const hoverSignal = hover != null ? signalMarkers.find(s => s.idx === hover) : null;

  return (
    <div className="candle-chart">
      <svg
        ref={svgRef}
        width="100%"
        height={h}
        viewBox={`0 0 ${w} ${h}`}
        style={{ display: "block", cursor: "crosshair" }}
        onMouseMove={handleMouseMove}
        onMouseLeave={handleMouseLeave}
      >
        {/* Grid */}
        {gridPrices.map((p, i) => (
          <g key={i}>
            <line x1={padL} y1={yScale(p)} x2={w - padR} y2={yScale(p)} stroke="var(--brd2)" strokeWidth="0.5" />
            <text x={padL - 6} y={yScale(p) + 3} textAnchor="end" fill="var(--t3)" fontSize="9" fontFamily="var(--mono)">{fmtPrice(p)}</text>
          </g>
        ))}
        {/* X-axis */}
        {xLabels.map((l, i) => (
          <text key={i} x={l.x} y={h - 6} textAnchor="middle" fill="var(--t3)" fontSize="8" fontFamily="var(--mono)">{l.label}</text>
        ))}
        {/* Candles */}
        {candlesticks.map((c, i) => {
          const x = xScale(i);
          const isGreen = c.close >= c.open;
          const color = isGreen ? "var(--grn)" : "var(--red)";
          const bodyTop = yScale(Math.max(c.open, c.close));
          const bodyBot = yScale(Math.min(c.open, c.close));
          const bodyH = Math.max(1, bodyBot - bodyTop);
          const dimmed = hover != null && hover !== i;
          return (
            <g key={i} opacity={dimmed ? 0.4 : 0.85}>
              <line x1={x} y1={yScale(c.high)} x2={x} y2={yScale(c.low)} stroke={color} strokeWidth="1" />
              <rect x={x - candleW / 2} y={bodyTop} width={candleW} height={bodyH} fill={color} rx="0.5" />
            </g>
          );
        })}
        {/* Signal markers */}
        {signalMarkers.map((s, i) => {
          const y = s.isBuy ? yScale(candlesticks[s.idx]?.low) + 12 : yScale(candlesticks[s.idx]?.high) - 12;
          return (
            <g key={i}>
              {s.isBuy ? (
                <polygon points={`${s.cx},${y - 6} ${s.cx - 5},${y + 4} ${s.cx + 5},${y + 4}`} fill="var(--grn)" opacity="0.9" />
              ) : (
                <polygon points={`${s.cx},${y + 6} ${s.cx - 5},${y - 4} ${s.cx + 5},${y - 4}`} fill="var(--red)" opacity="0.9" />
              )}
            </g>
          );
        })}
        {/* Hover crosshair */}
        {hover != null && hoverCandle && (
          <>
            <line x1={hoverX} y1={padT} x2={hoverX} y2={h - padB} stroke="var(--t3)" strokeWidth="0.5" strokeDasharray="3 2" />
            <line x1={padL} y1={yScale(hoverCandle.close)} x2={w - padR} y2={yScale(hoverCandle.close)} stroke="var(--t3)" strokeWidth="0.5" strokeDasharray="3 2" />
          </>
        )}
      </svg>
      {/* Tooltip */}
      {hover != null && hoverCandle && (
        <div className="candle-chart__tooltip" style={{ left: hoverX > w / 2 ? `calc(${(hoverX / w) * 100}% - 160px)` : `${(hoverX / w) * 100}%`, top: 8 }}>
          <div className="candle-chart__tooltip-date">{defaultFmtDate(hoverCandle.timestamp)}</div>
          <div className="candle-chart__tooltip-grid">
            <span className="candle-chart__tooltip-label">O</span><span className="mono">{fmtUSD(hoverCandle.open)}</span>
            <span className="candle-chart__tooltip-label">H</span><span className="mono">{fmtUSD(hoverCandle.high)}</span>
            <span className="candle-chart__tooltip-label">L</span><span className="mono">{fmtUSD(hoverCandle.low)}</span>
            <span className="candle-chart__tooltip-label">C</span><span className={`mono ${hoverCandle.close >= hoverCandle.open ? "candle-chart__tooltip-pos" : "candle-chart__tooltip-neg"}`}>{fmtUSD(hoverCandle.close)}</span>
          </div>
          {hoverCandle.volume != null && (
            <div className="candle-chart__tooltip-vol">Vol: {hoverCandle.volume >= 1000 ? (hoverCandle.volume / 1000).toFixed(1) + "k" : hoverCandle.volume.toFixed(0)}</div>
          )}
          {hoverSignal && (
            <div className={`candle-chart__tooltip-signal ${hoverSignal.isBuy ? "candle-chart__tooltip-pos" : "candle-chart__tooltip-neg"}`}>
              {hoverSignal.isBuy ? "BUY" : "SELL"} Signal
            </div>
          )}
        </div>
      )}
    </div>
  );
}

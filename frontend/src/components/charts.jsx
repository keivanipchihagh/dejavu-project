export function EquityCurve({ balanceHistory }) {
  if (!balanceHistory || balanceHistory.length < 2) return null;
  const w = 680, h = 64, pad = 2;
  const min = Math.min(...balanceHistory);
  const max = Math.max(...balanceHistory);
  const range = max - min || 1;
  const points = balanceHistory.map((v, i) => {
    const x = pad + (i / (balanceHistory.length - 1)) * (w - pad * 2);
    const y = pad + (1 - (v - min) / range) * (h - pad * 2);
    return `${x},${y}`;
  }).join(" ");
  const isPositive = balanceHistory[balanceHistory.length - 1] >= balanceHistory[0];
  const color = isPositive ? "var(--grn)" : "var(--red)";
  const fillPoints = `${pad},${h - pad} ${points} ${w - pad},${h - pad}`;

  return (
    <div className="equity-curve">
      <svg width="100%" height="100%" viewBox={`0 0 ${w} ${h}`} preserveAspectRatio="none">
        <polygon points={fillPoints} fill={color} opacity="0.08" />
        <polyline points={points} fill="none" stroke={color} strokeWidth="2" strokeLinejoin="round" />
      </svg>
    </div>
  );
}

export function CandlestickChart({ candlesticks, trades }) {
  if (!candlesticks || candlesticks.length < 2) return null;

  const w = 680, h = 180, padT = 16, padB = 24, padL = 50, padR = 12;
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

  const tradeMarkers = (trades || []).map(t => {
    let bestIdx = 0;
    let bestDist = Infinity;
    candlesticks.forEach((c, i) => {
      const d = Math.abs(c.timestamp - t.createdAt);
      if (d < bestDist) { bestDist = d; bestIdx = i; }
    });
    return { ...t, cx: xScale(bestIdx), cy: yScale(t.price), idx: bestIdx };
  });

  const gridLines = 5;
  const gridPrices = Array.from({ length: gridLines }, (_, i) => minP + (range * i) / (gridLines - 1));

  return (
    <div style={{ background: "var(--bg0)", border: "1px solid var(--brd2)", borderRadius: "var(--r)", padding: "8px 0", marginBottom: 20, overflow: "hidden" }}>
      <svg width="100%" height={h} viewBox={`0 0 ${w} ${h}`} style={{ display: "block" }}>
        {gridPrices.map((p, i) => (
          <g key={i}>
            <line x1={padL} y1={yScale(p)} x2={w - padR} y2={yScale(p)} stroke="var(--brd2)" strokeWidth="0.5" />
            <text x={padL - 6} y={yScale(p) + 3} textAnchor="end" fill="var(--t3)" fontSize="9" fontFamily="var(--mono)">{p >= 1000 ? (p / 1000).toFixed(1) + "k" : p.toFixed(0)}</text>
          </g>
        ))}
        {candlesticks.map((c, i) => {
          const x = xScale(i);
          const isGreen = c.close >= c.open;
          const color = isGreen ? "var(--grn)" : "var(--red)";
          const bodyTop = yScale(Math.max(c.open, c.close));
          const bodyBot = yScale(Math.min(c.open, c.close));
          const bodyH = Math.max(1, bodyBot - bodyTop);
          return (
            <g key={i}>
              <line x1={x} y1={yScale(c.high)} x2={x} y2={yScale(c.low)} stroke={color} strokeWidth="1" />
              <rect x={x - candleW / 2} y={bodyTop} width={candleW} height={bodyH} fill={color} rx="0.5" opacity="0.85" />
            </g>
          );
        })}
        {tradeMarkers.map((t, i) => {
          const isBuy = t.side === 1;
          const y = isBuy ? yScale(candlesticks[t.idx]?.low) + 12 : yScale(candlesticks[t.idx]?.high) - 12;
          return (
            <g key={i}>
              {isBuy ? (
                <polygon points={`${t.cx},${y - 6} ${t.cx - 5},${y + 4} ${t.cx + 5},${y + 4}`} fill="var(--grn)" opacity="0.9" />
              ) : (
                <polygon points={`${t.cx},${y + 6} ${t.cx - 5},${y - 4} ${t.cx + 5},${y - 4}`} fill="var(--red)" opacity="0.9" />
              )}
            </g>
          );
        })}
      </svg>
    </div>
  );
}

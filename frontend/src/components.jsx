import { useState } from "react";
import { I, PARAM_TYPE_LABELS, backIcon } from "./constants.jsx";
export function SortableTh({ children, sortKey, currentKey, currentDir, onSort, style }) {
  const isActive = currentKey === sortKey;
  return (
    <th className={`sortable ${isActive ? "sort-active" : ""}`} onClick={() => onSort(sortKey)} style={style}>
      {children}
      <span className="sort-indicator">{isActive ? (currentDir === "asc" ? I.sortAsc : I.sortDesc) : I.sortAsc}</span>
    </th>
  );
}

export function ExportDropdown() {
  const [open, setOpen] = useState(false);
  return (
    <div className="export-wrapper" onClick={e => e.stopPropagation()}>
      <button className="btn btn-sm btn-ghost" onClick={() => setOpen(!open)} title="Export">{I.download}</button>
      {open && (
        <>
          <div style={{ position: "fixed", inset: 0, zIndex: 99 }} onClick={() => setOpen(false)} />
          <div className="export-dropdown">
            <button className="dropdown-item" onClick={() => setOpen(false)}>
              <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round"><path d="M14 2H6a2 2 0 00-2 2v16a2 2 0 002 2h12a2 2 0 002-2V8z" /><polyline points="14 2 14 8 20 8" /></svg>
              <span>CSV</span>
            </button>
            <button className="dropdown-item" onClick={() => setOpen(false)}>
              <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round"><path d="M14 2H6a2 2 0 00-2 2v16a2 2 0 002 2h12a2 2 0 002-2V8z" /><polyline points="14 2 14 8 20 8" /></svg>
              <span>JSON</span>
            </button>
          </div>
        </>
      )}
    </div>
  );
}
export function Modal({ open, onClose, title, children, footer, className = "" }) {
  if (!open) return null;
  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className={`modal ${className}`} onClick={e => e.stopPropagation()}>
        <div className="modal-header"><h3>{title}</h3><button className="modal-close" onClick={onClose}>{I.close}</button></div>
        <div className="modal-body">{children}</div>
        {footer && <div className="modal-footer">{footer}</div>}
      </div>
    </div>
  );
}

export function SearchFilterBar({ search, onSearch, placeholder, children, showAdvanced, onToggleAdvanced, activeCount }) {
  return (
    <div>
      <div className="toolbar">
        <div className="search-box">{I.search}<input type="text" placeholder={placeholder} value={search} onChange={e => onSearch(e.target.value)} /></div>
        <button className={`btn btn-sm ${showAdvanced ? "btn-primary" : ""}`} onClick={onToggleAdvanced} style={{ whiteSpace: "nowrap" }}>
          <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round"><line x1="4" y1="6" x2="20" y2="6" /><line x1="8" y1="12" x2="20" y2="12" /><line x1="12" y1="18" x2="20" y2="18" /><circle cx="6" cy="12" r="2" fill="currentColor" /><circle cx="10" cy="18" r="2" fill="currentColor" /></svg>
          Filters{activeCount > 0 ? ` (${activeCount})` : ""}
        </button>
      </div>
      {showAdvanced && children}
    </div>
  );
}

export function FilterPanel({ activeCount, onClear, children }) {
  return (
    <div style={{ background: "var(--bg1)", border: "1px solid var(--brd2)", borderRadius: "var(--rl)", padding: 16, marginBottom: 16 }}>
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 12 }}>
        <span className="section-label" style={{ marginBottom: 0 }}>Filters</span>
        {activeCount > 0 && <button className="btn btn-sm btn-ghost" onClick={onClear} style={{ color: "var(--red)", fontSize: 11 }}>Clear all</button>}
      </div>
      {children}
    </div>
  );
}

// Mini equity curve SVG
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

// Candlestick chart with buy/sell markers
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

  // Build trade markers mapped to nearest candle timestamp
  const tradeMarkers = (trades || []).map(t => {
    let bestIdx = 0;
    let bestDist = Infinity;
    candlesticks.forEach((c, i) => {
      const d = Math.abs(c.timestamp - t.createdAt);
      if (d < bestDist) { bestDist = d; bestIdx = i; }
    });
    return { ...t, cx: xScale(bestIdx), cy: yScale(t.price), idx: bestIdx };
  });

  // Price grid lines
  const gridLines = 5;
  const gridPrices = Array.from({ length: gridLines }, (_, i) => minP + (range * i) / (gridLines - 1));

  return (
    <div style={{ background: "var(--bg0)", border: "1px solid var(--brd2)", borderRadius: "var(--r)", padding: "8px 0", marginBottom: 20, overflow: "hidden" }}>
      <svg width="100%" height={h} viewBox={`0 0 ${w} ${h}`} style={{ display: "block" }}>
        {/* Grid lines */}
        {gridPrices.map((p, i) => (
          <g key={i}>
            <line x1={padL} y1={yScale(p)} x2={w - padR} y2={yScale(p)} stroke="var(--brd2)" strokeWidth="0.5" />
            <text x={padL - 6} y={yScale(p) + 3} textAnchor="end" fill="var(--t3)" fontSize="9" fontFamily="var(--mono)">{p >= 1000 ? (p / 1000).toFixed(1) + "k" : p.toFixed(0)}</text>
          </g>
        ))}

        {/* Candlesticks */}
        {candlesticks.map((c, i) => {
          const x = xScale(i);
          const isGreen = c.close >= c.open;
          const color = isGreen ? "var(--grn)" : "var(--red)";
          const bodyTop = yScale(Math.max(c.open, c.close));
          const bodyBot = yScale(Math.min(c.open, c.close));
          const bodyH = Math.max(1, bodyBot - bodyTop);

          return (
            <g key={i}>
              {/* Wick */}
              <line x1={x} y1={yScale(c.high)} x2={x} y2={yScale(c.low)} stroke={color} strokeWidth="1" />
              {/* Body */}
              <rect x={x - candleW / 2} y={bodyTop} width={candleW} height={bodyH} fill={isGreen ? color : color} rx="0.5" opacity="0.85" />
            </g>
          );
        })}

        {/* Buy/Sell markers */}
        {tradeMarkers.map((t, i) => {
          const isBuy = t.side === 1;
          const y = isBuy ? yScale(candlesticks[t.idx]?.low) + 12 : yScale(candlesticks[t.idx]?.high) - 12;
          return (
            <g key={i}>
              {isBuy ? (
                <polygon
                  points={`${t.cx},${y - 6} ${t.cx - 5},${y + 4} ${t.cx + 5},${y + 4}`}
                  fill="var(--grn)" opacity="0.9"
                />
              ) : (
                <polygon
                  points={`${t.cx},${y + 6} ${t.cx - 5},${y - 4} ${t.cx + 5},${y - 4}`}
                  fill="var(--red)" opacity="0.9"
                />
              )}
            </g>
          );
        })}
      </svg>
    </div>
  );
}

export function BackButton({ onClick }) {
  return <button className="btn btn-sm btn-ghost" onClick={onClick} style={{ padding: "4px 8px" }}>{backIcon} Back</button>;
}

export function StrategyLink({ strategy, onViewStrategy }) {
  const name = strategy?.name || "Unknown Strategy";
  if (!onViewStrategy) return <span className="tag tag-acc">{name}</span>;
  return <button className="tag tag-acc" style={{ cursor: "pointer", border: "none", fontFamily: "var(--sans)", textDecoration: "underline", textUnderlineOffset: 2 }} onClick={() => onViewStrategy(strategy)}>{name}</button>;
}

export function MetricsGrid({ metrics }) {
  return <div className="metrics-grid">{metrics.map((met, i) => <div key={i} className="metric-card"><div className="metric-label">{met.label}</div><div className={`metric-value ${met.cls}`}>{met.value}</div></div>)}</div>;
}

export function DrillOverlay({ open, onClose, title, children, drillBt, drillTitle, onBack, drillContent }) {
  if (!open) return null;
  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal modal-lg" onClick={e => e.stopPropagation()} style={{ animation: "none" }}>
        {drillBt ? (
          <>
            <div className="modal-header">
              <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
                <BackButton onClick={onBack} />
                <h3>{drillTitle}</h3>
              </div>
              <button className="modal-close" onClick={onClose}>{I.close}</button>
            </div>
            <div className="modal-body">{drillContent}</div>
          </>
        ) : (
          <>
            <div className="modal-header"><h3>{title}</h3><button className="modal-close" onClick={onClose}>{I.close}</button></div>
            <div className="modal-body">{children}</div>
          </>
        )}
      </div>
    </div>
  );
}

// --- Page-level reusable components ---
export function PageHeader({ title, count, total, label, action }) {
  return (
    <>
      {action ? (
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start", marginBottom: 2 }}>
          <div className="page-title">{title}</div>
          {action}
        </div>
      ) : (
        <div className="page-title">{title}</div>
      )}
      <div className="page-count">{count} of {total} {label}</div>
    </>
  );
}

export function DetailTagRow({ children }) {
  return <div style={{ display: "flex", gap: 12, marginBottom: 16, flexWrap: "wrap" }}>{children}</div>;
}

function paramDefault(p) {
  return p.defaultInt ?? p.defaultFloat ?? p.defaultBool ?? p.defaultString ?? "—";
}

export function ParamMeta({ param }) {
  const typeLabel = PARAM_TYPE_LABELS[param.type];
  return (
    <div className="detail-param-meta">
      {typeLabel && <span className="param-meta-type">{typeLabel}</span>}
      {param.numeric && <span className="param-meta-range">{param.numeric.min}–{param.numeric.max}</span>}
      {param.numeric?.step != null && <span className="param-meta-step">step {param.numeric.step}</span>}
    </div>
  );
}

export function ParamList({ parameters }) {
  if (!parameters?.length) return null;
  return (
    <div className="detail-section">
      <div className="detail-section-title">Parameters</div>
      {parameters.map(p => (
        <div key={p.name} className="detail-param-row">
          <div>
            <div className="detail-param-name">{p.name}</div>
            <ParamMeta param={p} />
          </div>
          <div className="detail-param-meta">default: {paramDefault(p)}</div>
        </div>
      ))}
    </div>
  );
}

export function CategoryTagFilters({ cat, setCat, tag, setTag, cats, tags }) {
  return (
    <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 12 }}>
      <div className="field" style={{ marginBottom: 0 }}>
        <label className="field-label">Category</label>
        <select value={cat} onChange={e => setCat(e.target.value)}><option value="">All categories</option>{cats.map(c => <option key={c} value={c}>{c}</option>)}</select>
      </div>
      <div className="field" style={{ marginBottom: 0 }}>
        <label className="field-label">Tag</label>
        <select value={tag} onChange={e => setTag(e.target.value)}><option value="">All tags</option>{tags.map(t => <option key={t} value={t}>{t}</option>)}</select>
      </div>
    </div>
  );
}

export function LoadingSpinner() {
  return <div className="loading"><div className="spinner" /> Loading...</div>;
}

export function EntityHeader({ acronym, description, category, tags }) {
  return (
    <>
      <div className="detail-acronym">{acronym}</div>
      <div className="detail-description">{description}</div>
      {tags?.length > 0 && (
        <div className="detail-section">
          <div className="detail-section-title">Tags</div>
          <div className="detail-tags">
            <span className="tag">{category}</span>
            {tags.map(t => <span key={t} className="tag">{t}</span>)}
          </div>
        </div>
      )}
    </>
  );
}

export function StrategyFilterField({ value, onChange, strategies }) {
  return (
    <div className="field" style={{ marginBottom: 0 }}>
      <label className="field-label">Strategy</label>
      <select value={value} onChange={e => onChange(e.target.value)}><option value="">All strategies</option>{strategies.map(s => <option key={s.id} value={s.id}>{s.name}</option>)}</select>
    </div>
  );
}

export function ParamChips({ parameters, showDefaults }) {
  return (
    <div className="params-inline">
      {parameters?.map(p => (
        <span key={p.name} className="param-chip">{showDefaults ? `${p.name}: ${p.defaultInt ?? p.defaultFloat ?? "—"}` : p.name}</span>
      ))}
    </div>
  );
}

export function FavButton({ id, favorites, onToggle }) {
  return (
    <button className="fav-btn" onClick={e => { e.stopPropagation(); onToggle(id); }}>
      {favorites.has(id) ? I.starOn : I.starOff}
    </button>
  );
}

export function ParamField({ param, value, onChange }) {
  const d = param.defaultInt ?? param.defaultFloat ?? param.defaultBool ?? param.defaultString ?? "";
  const v = value ?? d;
  if (param.type === 4 && param.options?.length) return <div className="field"><label className="field-label">{param.name}</label><select value={v} onChange={e => onChange(param.name, e.target.value)}>{param.options.map(o => <option key={o} value={o}>{o}</option>)}</select></div>;
  if (param.type === 3) return <div className="field"><label className="field-label"><input type="checkbox" checked={!!v} onChange={e => onChange(param.name, e.target.checked)} style={{ marginRight: 8 }} />{param.name}</label></div>;
  const isF = param.type === 2;
  return <div className="field"><label className="field-label">{param.name}</label><input type="number" value={v} min={param.numeric?.min} max={param.numeric?.max} step={param.numeric?.step || (isF ? 0.1 : 1)} onChange={e => onChange(param.name, isF ? parseFloat(e.target.value) : parseInt(e.target.value))} />{param.numeric && <div className="field-hint">{param.numeric.min} — {param.numeric.max}, step {param.numeric.step}</div>}</div>;
}

export function MktFields({ conf, onChange, brokers, symbols, intervals }) {
  const set = (key, val) => onChange(p => ({ ...p, [key]: val }));
  return (
    <>
      <div className="section-label">Market Data</div>
      <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr 1fr", gap: 10 }}>
        <div className="field" style={{ marginBottom: 8 }}><label className="field-label">Broker</label><select value={conf.brokerId} onChange={e => set("brokerId", e.target.value)}><option value="">Select</option>{brokers.map(b => <option key={b.id} value={b.id}>{b.name}</option>)}</select></div>
        <div className="field" style={{ marginBottom: 8 }}><label className="field-label">Symbol</label><select value={conf.symbolId} onChange={e => set("symbolId", e.target.value)}><option value="">Select</option>{symbols.map(s => <option key={s.id} value={s.id}>{s.name}</option>)}</select></div>
        <div className="field" style={{ marginBottom: 8 }}><label className="field-label">Interval</label><select value={conf.intervalId} onChange={e => set("intervalId", e.target.value)}><option value="">Select</option>{intervals.map(i => <option key={i.id} value={i.id}>{i.name}</option>)}</select></div>
      </div>
      <div className="field-row">
        <div className="field" style={{ marginBottom: 0 }}><label className="field-label">From</label><input type="date" value={conf.from} onChange={e => set("from", e.target.value)} /></div>
        <div className="field" style={{ marginBottom: 0 }}><label className="field-label">To</label><input type="date" value={conf.to} onChange={e => set("to", e.target.value)} /></div>
      </div>
    </>
  );
}

export function BtFields({ conf, onChange }) {
  const set = (key, val) => onChange(p => ({ ...p, [key]: val }));
  return (
    <>
      <div className="section-label">Backtest Parameters</div>
      <div className="field-row">
        <div className="field"><label className="field-label">Capital ($)</label><input type="number" value={conf.capital} onChange={e => set("capital", parseFloat(e.target.value))} /></div>
        <div className="field"><label className="field-label">Commission (%)</label><input type="number" step="0.01" value={conf.commissionPtc} onChange={e => set("commissionPtc", parseFloat(e.target.value))} /></div>
      </div>
    </>
  );
}

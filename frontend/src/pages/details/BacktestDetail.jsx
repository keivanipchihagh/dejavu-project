import { useState, useMemo } from "react";
import { I } from "../../constants.jsx";
import { fmtDate, fmtNum, fmtUSD } from "../../utils/format.js";
import { DetailTagRow } from "../../components/detail.jsx";
import { Modal } from "../../components/layout.jsx";
import { EquityCurve, CandlestickChart } from "../../components/charts.jsx";

/* ── tiny inline SVG icons for metric cards ── */
const MIcons = {
  dollar: <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round"><line x1="12" y1="1" x2="12" y2="23" /><path d="M17 5H9.5a3.5 3.5 0 000 7h5a3.5 3.5 0 010 7H6" /></svg>,
  target: <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round"><circle cx="12" cy="12" r="10" /><circle cx="12" cy="12" r="6" /><circle cx="12" cy="12" r="2" /></svg>,
  scale: <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round"><path d="M16 3l5 5-5 5" /><path d="M21 8H9" /><path d="M8 21l-5-5 5-5" /><path d="M3 16h12" /></svg>,
  trendDown: <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round"><polyline points="23 18 13.5 8.5 8.5 13.5 1 6" /><polyline points="17 18 23 18 23 12" /></svg>,
};

/* ── compute balance history + timestamps from positions ── */
function computeBalanceData(bt) {
  const capital = bt.backtestParameters?.capital || 10000;
  const positions = bt.positions || [];
  if (!positions.length) return { history: [capital], timestamps: [bt.createdAt || 0] };
  const history = [capital];
  const timestamps = [positions[0]?.openedAt || bt.createdAt || 0];
  let balance = capital;
  for (const pos of positions) {
    balance += pos.pnl || 0;
    history.push(balance);
    timestamps.push(pos.closedAt || pos.openedAt || 0);
  }
  return { history, timestamps };
}

/* ── Overview Tab ── */
function OverviewTab({ bt }) {
  const m = bt.metrics;
  const params = bt.backtestParameters;
  const strategy = params?.strategy;
  const positions = bt.positions || [];
  const { history: balanceHistory, timestamps: balanceTimestamps } = useMemo(() => computeBalanceData(bt), [bt]);

  const heroMetrics = m ? [
    { label: "Net P&L", value: fmtUSD(m.totalPnl), sub: m.totalReturn != null ? `${m.totalReturn >= 0 ? "+" : ""}${fmtNum(m.totalReturn, 1)}% return` : null, cls: m.totalPnl >= 0 ? "pos" : "neg", icon: MIcons.dollar },
    { label: "Win Rate", value: fmtNum(m.winRate, 1) + "%", sub: `${m.winningTrades ?? 0}W / ${m.losingTrades ?? 0}L`, cls: m.winRate >= 50 ? "pos" : "neg", icon: MIcons.target },
    { label: "Profit Factor", value: m.profitFactor === 0 ? "—" : fmtNum(m.profitFactor), sub: "Gross P / Gross L", cls: m.profitFactor >= 1 ? "pos" : "neg", icon: MIcons.scale },
    { label: "Max Drawdown", value: fmtNum(m.maxDrawdown, 2) + "%", cls: "neg", icon: MIcons.trendDown },
  ] : [];

  const riskMetrics = m ? [
    { label: "ROI", value: fmtNum(m.totalReturn, 1) + "%", cls: m.totalReturn >= 0 ? "pos" : "neg" },
    { label: "Avg Trade P&L", value: fmtUSD(m.avgTradePnl), cls: m.avgTradePnl >= 0 ? "pos" : "neg" },
    { label: "Largest Win", value: fmtUSD(m.largestWin), cls: "pos" },
    { label: "Largest Loss", value: fmtUSD(m.largestLoss), cls: "neg" },
  ] : [];

  const tradeStats = m ? [
    { label: "Total Trades", value: m.totalTrades ?? 0 },
    { label: "Winning Trades", value: m.winningTrades ?? 0, cls: "pos" },
    { label: "Losing Trades", value: m.losingTrades ?? 0, cls: "neg" },
    { label: "Win Rate", value: fmtNum(m.winRate, 1) + "%", cls: m.winRate >= 50 ? "pos" : "neg" },
  ] : [];

  return (
    <>
      {/* Strategy info tags */}
      <DetailTagRow>
        {strategy && <span className="tag tag-acc">{strategy.name}</span>}
        <span className="tag">{fmtDate(bt.createdAt)}</span>
        {params?.capital != null && <span className="tag">Capital: {fmtUSD(params.capital)}</span>}
        <span className="tag">Commission: {((params?.commissionPtc ?? 0) * 100).toFixed(2)}%</span>
        {params?.slippage != null && <span className="tag">Slippage: {((params.slippage) * 100).toFixed(2)}%</span>}
        {params?.riskPerTrade != null && <span className="tag">Risk/Trade: {((params.riskPerTrade) * 100).toFixed(0)}%</span>}
      </DetailTagRow>

      {/* Strategy params */}
      {strategy?.parameters?.length > 0 && (
        <DetailTagRow>
          {strategy.parameters.map(p => (
            <span key={p.name} className="tag">{p.name}: {p.defaultInt ?? p.defaultFloat ?? p.defaultBool?.toString() ?? p.defaultString ?? "—"}</span>
          ))}
        </DetailTagRow>
      )}

      {/* Hero metric cards */}
      {heroMetrics.length > 0 && (
        <div className="bt-hero-grid">
          {heroMetrics.map((met, i) => (
            <div key={i} className={`bt-hero-card bt-hero-card--${met.cls}`}>
              <div className="bt-hero-card__header">
                <span className="bt-hero-card__label">{met.label}</span>
                <span className={`bt-hero-card__icon bt-hero-card__icon--${met.cls}`}>{met.icon}</span>
              </div>
              <div className={`bt-hero-card__value metric-value ${met.cls}`}>{met.value}</div>
              {met.sub && <div className={`bt-hero-card__sub bt-hero-card__sub--${met.cls}`}>{met.sub}</div>}
            </div>
          ))}
        </div>
      )}

      {/* Equity Curve */}
      {balanceHistory.length > 1 && (
        <>
          <div className="section-label">Equity Curve</div>
          <EquityCurve balanceHistory={balanceHistory} timestamps={balanceTimestamps} />
        </>
      )}

      {/* Risk Metrics + Trade Statistics side-by-side */}
      {(riskMetrics.length > 0 || tradeStats.length > 0) && (
        <div className="bt-stats-row">
          {riskMetrics.length > 0 && (
            <div className="bt-stats-box">
              <div className="bt-stats-box__title">Risk Metrics</div>
              {riskMetrics.map((met, i) => (
                <div key={i} className="bt-stats-box__row">
                  <span className="bt-stats-box__label">{met.label}</span>
                  <span className={`bt-stats-box__value mono ${met.cls ? `metric-value ${met.cls}` : ""}`}>{met.value}</span>
                </div>
              ))}
            </div>
          )}
          {tradeStats.length > 0 && (
            <div className="bt-stats-box">
              <div className="bt-stats-box__title">Trade Statistics</div>
              {tradeStats.map((met, i) => (
                <div key={i} className="bt-stats-box__row">
                  <span className="bt-stats-box__label">{met.label}</span>
                  <span className={`bt-stats-box__value mono ${met.cls ? `metric-value ${met.cls}` : ""}`}>{met.value}</span>
                </div>
              ))}
            </div>
          )}
        </div>
      )}
    </>
  );
}

/* ── Mock candlestick generator (seeded from backtest id for consistency) ── */
function generateMockCandlesticks(bt) {
  const seed = (bt.id || "mock").split("").reduce((a, c) => a + c.charCodeAt(0), 0);
  const rng = (i) => { const x = Math.sin(seed + i) * 10000; return x - Math.floor(x); };
  const count = 120;
  const baseTs = (bt.createdAt || 1704067200) - count * 3600;
  const basePrice = 150 + rng(0) * 100;
  const candles = [];
  let price = basePrice;
  for (let i = 0; i < count; i++) {
    const change = (rng(i * 4 + 1) - 0.48) * 4;
    const open = price;
    const close = open + change;
    const high = Math.max(open, close) + rng(i * 4 + 2) * 2;
    const low = Math.min(open, close) - rng(i * 4 + 3) * 2;
    candles.push({ timestamp: baseTs + i * 3600, open, high, low, close, volume: 1000 + rng(i * 4 + 4) * 5000 });
    price = close;
  }
  return candles;
}

function generateMockSignals(candlesticks, seed) {
  const rng = (i) => { const x = Math.sin(seed + i) * 10000; return x - Math.floor(x); };
  const signals = [];
  const count = Math.min(8, Math.floor(candlesticks.length / 12));
  for (let i = 0; i < count; i++) {
    const idx = Math.floor(10 + rng(i * 2) * (candlesticks.length - 20));
    const c = candlesticks[idx];
    const isBuy = rng(i * 2 + 1) > 0.4;
    signals.push({ side: isBuy ? 1 : 2, timestamp: c.timestamp });
  }
  return signals;
}

/* ── Trades Tab ── */
function TradesTab({ bt }) {
  const positions = bt.positions || [];
  const trades = bt.trades || positions;

  /* Use real candlesticks or generate mock for design purposes */
  const hasCandlesticks = bt.candlesticks && bt.candlesticks.length > 0;
  const candlesticks = useMemo(
    () => hasCandlesticks ? bt.candlesticks : generateMockCandlesticks(bt),
    [bt, hasCandlesticks],
  );

  /* Build signals: use bt.signals if available, build from positions, or generate mock */
  const signals = useMemo(() => {
    const raw = bt.signals || [];
    if (raw.length > 0) return raw;
    if (positions.length > 0) {
      const sigs = [];
      for (const pos of positions) {
        if (pos.entryOrder) {
          sigs.push({
            side: pos.entryOrder.side === 2 || pos.entryOrder.side === "ORDER_SIDE_SELL" ? 2 : 1,
            timestamp: pos.openedAt || pos.entryOrder.createdAt || pos.entryOrder.filledAt,
            price: pos.entryOrder.price,
          });
        }
        if (pos.exitOrder) {
          sigs.push({
            side: pos.exitOrder.side === 2 || pos.exitOrder.side === "ORDER_SIDE_SELL" ? 2 : 1,
            timestamp: pos.closedAt || pos.exitOrder.createdAt || pos.exitOrder.filledAt,
            price: pos.exitOrder.price,
          });
        }
      }
      return sigs;
    }
    if (!hasCandlesticks) {
      const seed = (bt.id || "mock").split("").reduce((a, c) => a + c.charCodeAt(0), 0);
      return generateMockSignals(candlesticks, seed + 99);
    }
    return [];
  }, [bt.signals, positions, bt, hasCandlesticks, candlesticks]);

  return (
    <>
      {/* Candlestick chart with signals */}
      <CandlestickChart candlesticks={candlesticks} signals={signals} />

      {/* Trades table */}
      {trades.length > 0 && (
        <>
          <div className="section-label">Trades ({positions.length || trades.length})</div>
          <div className="table-container"><table><thead><tr>
            <th>#</th>
            <th>Side</th>
            <th>Entry</th>
            <th>Exit</th>
            <th>P&L</th>
            <th>Return</th>
            <th>Date</th>
          </tr></thead><tbody>
            {positions.length > 0 ? positions.map((pos, i) => {
              const entrySide = pos.entryOrder?.side;
              const isBuy = entrySide === 1 || entrySide === "ORDER_SIDE_BUY" || entrySide === "BUY";
              const side = isBuy ? "LONG" : "SHORT";
              const entryPrice = pos.entryOrder?.price;
              const exitPrice = pos.exitOrder?.price;
              const pnl = pos.pnl;
              const pnlPct = pos.pnlPct;
              return (
                <tr key={pos.id || i}>
                  <td className="mono" style={{ color: "var(--t3)" }}>{i + 1}</td>
                  <td><span className={`trade-side ${isBuy ? "buy" : "sell"}`}>{side}</span></td>
                  <td className="mono">{entryPrice != null ? fmtUSD(entryPrice) : "—"}</td>
                  <td className="mono">{exitPrice != null ? fmtUSD(exitPrice) : "—"}</td>
                  <td className="mono" style={{ color: pnl != null ? (pnl >= 0 ? "var(--grn)" : "var(--red)") : undefined }}>
                    {pnl != null ? (pnl >= 0 ? "+" : "") + fmtUSD(pnl) : "—"}
                  </td>
                  <td className="mono" style={{ color: pnlPct != null ? (pnlPct >= 0 ? "var(--grn)" : "var(--red)") : undefined }}>
                    {pnlPct != null ? (pnlPct >= 0 ? "+" : "") + fmtNum(pnlPct, 2) + "%" : "—"}
                  </td>
                  <td className="mono" style={{ color: "var(--t3)" }}>{pos.openedAt ? fmtDate(pos.openedAt) : "—"}</td>
                </tr>
              );
            }) : trades.map((t, i) => {
              const rawSide = t.side ?? t.entryOrder?.side;
              const side = rawSide === 1 || rawSide === "ORDER_SIDE_BUY" || rawSide === "BUY" || rawSide === "buy" ? "BUY" : rawSide === 2 || rawSide === "ORDER_SIDE_SELL" || rawSide === "SELL" || rawSide === "sell" ? "SELL" : rawSide;
              const isBuy = side === "BUY";
              const price = t.price ?? t.entryOrder?.price;
              const qty = t.quantity ?? t.entryOrder?.quantity;
              const pnl = t.pnl;
              const pnlPct = t.pnlPct;
              const ts = t.createdAt ?? t.openedAt ?? t.closedAt;
              return (
                <tr key={t.id || i}>
                  <td className="mono" style={{ color: "var(--t3)" }}>{i + 1}</td>
                  <td><span className={`trade-side ${isBuy ? "buy" : "sell"}`}>{side}</span></td>
                  <td className="mono">{price != null ? fmtUSD(price) : "—"}</td>
                  <td className="mono">{qty != null ? fmtNum(qty, 4) : "—"}</td>
                  <td className="mono" style={{ color: pnl != null ? (pnl >= 0 ? "var(--grn)" : "var(--red)") : undefined }}>{pnl != null ? fmtUSD(pnl) : "—"}</td>
                  <td className="mono" style={{ color: pnlPct != null ? (pnlPct >= 0 ? "var(--grn)" : "var(--red)") : undefined }}>{pnlPct != null ? fmtNum(pnlPct, 2) + "%" : "—"}</td>
                  <td className="mono" style={{ color: "var(--t3)" }}>{ts ? fmtDate(ts) : "—"}</td>
                </tr>
              );
            })}
          </tbody></table></div>
        </>
      )}
    </>
  );
}

/* ── Main content with tabs ── */
const TABS = [
  { id: "overview", label: "Overview" },
  { id: "trades", label: "Trades" },
];

export function BacktestDetailContent({ bt, notes, onUpdateNote }) {
  const [tab, setTab] = useState("overview");

  return (
    <>
      {/* Tab bar */}
      <div className="bt-tabs">
        {TABS.map(t => (
          <button key={t.id} className={`bt-tab ${tab === t.id ? "bt-tab--active" : ""}`} onClick={() => setTab(t.id)}>
            {t.label}
          </button>
        ))}
      </div>

      {tab === "overview" && <OverviewTab bt={bt} />}
      {tab === "trades" && <TradesTab bt={bt} />}

      {/* Notes always visible at bottom */}
      {onUpdateNote && (
        <div className="notes-section">
          <div className="section-label">Notes</div>
          <textarea className="notes-textarea" placeholder="Add notes about this backtest..." value={notes?.[bt.id] || ""} onChange={e => onUpdateNote(bt.id, e.target.value)} />
        </div>
      )}
    </>
  );
}

export function BacktestDetailModal({ bt, open, onClose, notes, onUpdateNote }) {
  if (!bt) return null;
  const strategy = bt.backtestParameters?.strategy;
  const title = (
    <div className="bt-modal-title">
      <span className="bt-modal-title__icon">{I.backtest}</span>
      <div>
        <div className="bt-modal-title__main">Backtest Results</div>
        <div className="bt-modal-title__sub">{strategy?.name || "—"} · {fmtDate(bt.createdAt)}</div>
      </div>
    </div>
  );
  return (
    <Modal open={open} onClose={onClose} title={title} className="modal-lg">
      <BacktestDetailContent bt={bt} notes={notes} onUpdateNote={onUpdateNote} />
    </Modal>
  );
}

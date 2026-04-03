import { fmtDate, fmtNum, fmtUSD } from "../../utils/format.js";
import { DetailTagRow, MetricsGrid, ParamList } from "../../components/detail.jsx";
import { Modal } from "../../components/layout.jsx";

export function BacktestDetailContent({ bt, notes, onUpdateNote }) {
  const m = bt.metrics;
  const params = bt.backtestParameters;
  const strategy = params?.strategy;
  const metrics = m ? [
    { label: "Net P&L", value: fmtUSD(m.totalPnl), cls: m.totalPnl >= 0 ? "pos" : "neg" },
    { label: "ROI", value: fmtNum(m.totalReturn, 1) + "%", cls: m.totalReturn >= 0 ? "pos" : "neg" },
    { label: "Win Rate", value: fmtNum(m.winRate, 1) + "%", cls: m.winRate >= 50 ? "pos" : "neg" },
    { label: "Profit Factor", value: m.profitFactor === 0 ? "—" : fmtNum(m.profitFactor), cls: m.profitFactor >= 1 ? "pos" : "neg" },
    { label: "Max Drawdown", value: fmtNum(m.maxDrawdown, 2) + "%", cls: "neg" },
    { label: "Avg Trade P&L", value: fmtUSD(m.avgTradePnl), cls: m.avgTradePnl >= 0 ? "pos" : "neg" },
    { label: "Largest Win", value: fmtUSD(m.largestWin), cls: "pos" },
    { label: "Largest Loss", value: fmtUSD(m.largestLoss), cls: "neg" },
  ] : [];
  const trades = bt.trades || bt.positions || [];
  return (
    <>
      <DetailTagRow>
        <span className="tag">{fmtDate(bt.createdAt)}</span>
        {params?.capital != null && <span className="tag">Capital: {fmtUSD(params.capital)}</span>}
        <span className="tag">Commission: {((params?.commissionPtc ?? 0) * 100).toFixed(2)}%</span>
        {params?.slippage != null && <span className="tag">Slippage: {((params.slippage) * 100).toFixed(2)}%</span>}
        {params?.riskPerTrade != null && <span className="tag">Risk/Trade: {((params.riskPerTrade) * 100).toFixed(0)}%</span>}
      </DetailTagRow>
      {strategy && (
        <div className="detail-section">
          <div className="detail-section-title">Strategy</div>
          <div className="detail-param-row">
            <div>
              <div className="detail-param-name">{strategy.name}</div>
              {strategy.acronym && <div className="detail-param-meta">{strategy.acronym}{strategy.category ? ` · ${strategy.category}` : ""}</div>}
            </div>
          </div>
          {strategy.parameters?.length > 0 && (
            <DetailTagRow>
              {strategy.parameters.map(p => (
                <span key={p.name} className="tag">{p.name}: {p.defaultInt ?? p.defaultFloat ?? p.defaultBool?.toString() ?? p.defaultString ?? "—"}</span>
              ))}
            </DetailTagRow>
          )}
        </div>
      )}
      {metrics.length > 0 && (
        <>
          <div className="section-label">Metrics</div>
          <MetricsGrid metrics={metrics} />
        </>
      )}
      {trades.length > 0 && (
        <>
          <div className="section-label" style={{ marginTop: 16 }}>Trades ({trades.length})</div>
          <div className="table-container"><table><thead><tr>
            <th>#</th>
            <th>Side</th>
            <th>Price</th>
            <th>Quantity</th>
            <th>P&L</th>
            <th>P&L %</th>
            <th>Date</th>
          </tr></thead><tbody>
            {trades.map((t, i) => {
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
                  <td><span className="tag" style={{ color: isBuy ? "var(--grn)" : "var(--red)" }}>{side}</span></td>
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
      {onUpdateNote && (<div className="notes-section"><div className="section-label">Notes</div><textarea className="notes-textarea" placeholder="Add notes about this backtest..." value={notes?.[bt.id] || ""} onChange={e => onUpdateNote(bt.id, e.target.value)} /></div>)}
    </>
  );
}

export function BacktestDetailModal({ bt, open, onClose, notes, onUpdateNote }) {
  if (!bt) return null;
  return (
    <Modal open={open} onClose={onClose} title={`Backtest — ${bt.id}`} className="modal-lg">
      <BacktestDetailContent bt={bt} notes={notes} onUpdateNote={onUpdateNote} />
    </Modal>
  );
}

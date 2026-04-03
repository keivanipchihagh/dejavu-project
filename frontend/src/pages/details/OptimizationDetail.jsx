import { useMemo } from "react";
import { calcMetrics } from "../../utils/metrics.js";
import { fmtDate, fmtNum, fmtPct, fmtUSD } from "../../utils/format.js";
import { DetailTagRow } from "../../components/detail.jsx";
import { StrategyLink } from "../../components/shared.jsx";

export function OptimizationDetailContent({ opt, onSelectBacktest, onViewStrategy }) {
  const scored = useMemo(() => {
    const s = (opt.backtests || []).map(bt => ({ bt, m: calcMetrics(bt) })).filter(x => x.m);
    s.sort((a, b) => b.m.roi - a.m.roi);
    return s;
  }, [opt]);
  const best = scored[0];
  return (
    <>
      <DetailTagRow>
        <StrategyLink strategy={opt.strategy} onViewStrategy={onViewStrategy} />
        <span className="tag">{fmtDate(opt.createdAt)}</span>
        <span className="tag">{opt.backtests?.length} configurations tested</span>
      </DetailTagRow>
      {best && (
        <div className="best-config">
          <div className="best-label"><svg width="12" height="12" viewBox="0 0 24 24" fill="var(--acc)" stroke="none"><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26" /></svg> Best Configuration</div>
          {best.bt.strategyParams && <div className="best-params">{Object.entries(best.bt.strategyParams).map(([k, v]) => <span key={k} className="best-chip">{k}: {v}</span>)}</div>}
          <div className="metrics-grid" style={{ marginTop: 12, marginBottom: 0 }}>
            <div className="metric-card"><div className="metric-label">ROI</div><div className={`metric-value ${best.m.roi >= 0 ? "pos" : "neg"}`}>{fmtNum(best.m.roi, 1)}%</div></div>
            <div className="metric-card"><div className="metric-label">Win Rate</div><div className={`metric-value ${best.m.winRate >= .5 ? "pos" : "neg"}`}>{fmtPct(best.m.winRate)}</div></div>
            <div className="metric-card"><div className="metric-label">Profit Factor</div><div className={`metric-value ${best.m.profitFactor >= 1 ? "pos" : "neg"}`}>{best.m.profitFactor === Infinity ? "∞" : fmtNum(best.m.profitFactor)}</div></div>
            <div className="metric-card"><div className="metric-label">Max DD</div><div className="metric-value neg">{fmtPct(best.m.maxDD)}</div></div>
            <div className="metric-card"><div className="metric-label">Net P&L</div><div className={`metric-value ${best.m.netPnL >= 0 ? "pos" : "neg"}`}>{fmtUSD(best.m.netPnL)}</div></div>
            <div className="metric-card"><div className="metric-label">Trades</div><div className="metric-value">{best.m.totalTrades}</div></div>
          </div>
        </div>
      )}
      <div className="section-label">All Configurations ({scored.length})</div>
      <div className="table-container"><table><thead><tr><th>#</th>{best?.bt.strategyParams && Object.keys(best.bt.strategyParams).map(k => <th key={k}>{k}</th>)}<th>ROI</th><th>Win Rate</th><th>P/F</th><th>Max DD</th><th>Trades</th></tr></thead><tbody>
        {scored.map(({ bt, m }, i) => (
          <tr key={bt.id} style={{ cursor: "pointer" }} onClick={() => onSelectBacktest(bt)}>
            <td className="mono" style={{ color: "var(--t3)" }}>{i + 1}</td>
            {bt.strategyParams && Object.values(bt.strategyParams).map((v, j) => <td key={j} className="mono">{v}</td>)}
            <td className="mono" style={{ color: m.roi >= 0 ? "var(--grn)" : "var(--red)" }}>{fmtNum(m.roi, 1)}%</td>
            <td className="mono">{fmtPct(m.winRate)}</td>
            <td className="mono">{m.profitFactor === Infinity ? "∞" : fmtNum(m.profitFactor)}</td>
            <td className="mono" style={{ color: "var(--red)" }}>{fmtPct(m.maxDD)}</td>
            <td className="mono">{m.totalTrades}</td>
          </tr>
        ))}
      </tbody></table></div>
    </>
  );
}

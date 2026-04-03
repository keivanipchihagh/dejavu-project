import { useMemo } from "react";
import { fmtDate, fmtNum, fmtPct } from "../../utils/format.js";
import { useSortable } from "../../hooks/useSortable.js";
import { SortableTh } from "../../components/table.jsx";
import { DetailTagRow } from "../../components/detail.jsx";
import { StrategyLink } from "../../components/shared.jsx";

export function WalkForwardDetailContent({ wf, onSelectWindow, onViewStrategy }) {
  const w = wf.windows || [];
  const passing = w.filter(x => x.pass).length;
  const avgRoi = w.length ? w.reduce((s, x) => s + x.roi, 0) / w.length : 0;
  const avgWR = w.length ? w.reduce((s, x) => s + x.winRate, 0) / w.length : 0;
  const avgSharpe = w.length ? w.reduce((s, x) => s + x.sharpe, 0) / w.length : 0;
  const avgDD = w.length ? w.reduce((s, x) => s + x.maxDD, 0) / w.length : 0;
  const trainM = wf.config?.trainMonths || 3;
  const testM = wf.config?.testMonths || 1;
  const trainWidth = (trainM / (trainM + testM)) * 100;
  const { sortKey, sortDir, toggleSort, sortItems } = useSortable();
  const sortedW = useMemo(() => sortItems(w, (item, key) => {
    if (key === "window") return item.window;
    if (key === "roi") return item.roi;
    if (key === "winRate") return item.winRate;
    if (key === "sharpe") return item.sharpe;
    if (key === "maxDD") return item.maxDD;
    if (key === "trades") return item.trades;
    if (key === "result") return item.pass ? 1 : 0;
    return null;
  }), [w, sortKey, sortDir]);

  return (
    <>
      <DetailTagRow>
        <StrategyLink strategy={wf.strategy} onViewStrategy={onViewStrategy} />
        <span className="tag">{fmtDate(wf.createdAt)}</span>
        <span className="tag">Train {trainM}m / Test {testM}m</span>
        <span className="tag">{w.length} windows</span>
      </DetailTagRow>

      {wf.strategyParams && (
        <div style={{ display: "flex", gap: 6, flexWrap: "wrap", marginBottom: 16 }}>
          {Object.entries(wf.strategyParams).map(([k, v]) => <span key={k} className="param-chip">{k}: {v}</span>)}
        </div>
      )}

      <div className="metrics-grid" style={{ gridTemplateColumns: "repeat(5,1fr)" }}>
        <div className="metric-card">
          <div className="metric-label">Pass Rate</div>
          <div className={`metric-value ${passing / w.length >= 0.6 ? "pos" : "neg"}`}>{passing}/{w.length}</div>
        </div>
        <div className="metric-card">
          <div className="metric-label">Avg OOS ROI</div>
          <div className={`metric-value ${avgRoi >= 0 ? "pos" : "neg"}`}>{fmtNum(avgRoi, 1)}%</div>
        </div>
        <div className="metric-card">
          <div className="metric-label">Avg Win Rate</div>
          <div className={`metric-value ${avgWR >= 0.5 ? "pos" : "neg"}`}>{fmtPct(avgWR)}</div>
        </div>
        <div className="metric-card">
          <div className="metric-label">Avg Sharpe</div>
          <div className={`metric-value ${avgSharpe >= 1 ? "pos" : avgSharpe < 0 ? "neg" : ""}`}>{fmtNum(avgSharpe, 2)}</div>
        </div>
        <div className="metric-card">
          <div className="metric-label">Avg Max DD</div>
          <div className="metric-value neg">{fmtPct(avgDD)}</div>
        </div>
      </div>

      <div className="section-label">Rolling Windows</div>
      <div className="wf-timeline">
        {w.map(win => (
          <div key={win.window} className="wf-window" style={{ cursor: "pointer" }} onClick={() => onSelectWindow(win)}>
            <div className="wf-train" style={{ width: `${trainWidth}%` }}>Train #{win.window}</div>
            <div className={`wf-test ${win.pass ? "pass" : "fail"}`} style={{ width: `${100 - trainWidth}%`, justifyContent: "space-between" }}>
              <span>ROI {fmtNum(win.roi, 1)}% · WR {fmtPct(win.winRate)} · Sharpe {fmtNum(win.sharpe, 2)}</span>
              <span className="wf-result-badge">{win.pass ? "PASS" : "FAIL"}</span>
            </div>
          </div>
        ))}
      </div>

      <div className="section-label">Window Details</div>
      <div className="table-container">
        <table>
          <thead><tr><SortableTh sortKey="window" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>#</SortableTh><th>Train</th><th>Test</th><SortableTh sortKey="roi" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>ROI</SortableTh><SortableTh sortKey="winRate" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Win Rate</SortableTh><SortableTh sortKey="sharpe" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Sharpe</SortableTh><SortableTh sortKey="maxDD" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Max DD</SortableTh><SortableTh sortKey="trades" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Trades</SortableTh><SortableTh sortKey="result" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Result</SortableTh></tr></thead>
          <tbody>
            {sortedW.map(win => (
              <tr key={win.window} style={{ cursor: "pointer" }} onClick={() => onSelectWindow(win)}>
                <td className="mono" style={{ color: "var(--t3)" }}>{win.window}</td>
                <td className="mono" style={{ fontSize: 11 }}>{win.trainPeriod}</td>
                <td className="mono" style={{ fontSize: 11 }}>{win.testPeriod}</td>
                <td className="mono" style={{ color: win.roi >= 0 ? "var(--grn)" : "var(--red)" }}>{fmtNum(win.roi, 1)}%</td>
                <td className="mono">{fmtPct(win.winRate)}</td>
                <td className="mono" style={{ color: win.sharpe >= 1 ? "var(--grn)" : win.sharpe < 0 ? "var(--red)" : "var(--t2)" }}>{fmtNum(win.sharpe, 2)}</td>
                <td className="mono" style={{ color: "var(--red)" }}>{fmtPct(win.maxDD)}</td>
                <td className="mono">{win.trades}</td>
                <td><span className={`tag ${win.pass ? "tag-acc" : ""}`} style={win.pass ? {} : { background: "var(--red1)", color: "var(--red)" }}>{win.pass ? "PASS" : "FAIL"}</span></td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </>
  );
}

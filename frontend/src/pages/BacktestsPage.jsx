import { useState, useMemo } from "react";
import { I } from "../constants.jsx";
import { fmtDate, fmtNum, fmtUSD } from "../utils/format.js";
import { useSortable } from "../hooks/useSortable.js";
import { useStrategyDrill } from "../hooks/useStrategyDrill.js";
import { SortableTh } from "../components/table.jsx";
import { PageHeader, SearchFilterBar, FilterPanel } from "../components/layout.jsx";
import { StrategyFilterField } from "../components/form.jsx";
import { LoadingSpinner } from "../components/shared.jsx";
import { BacktestDetailModal } from "./details/BacktestDetail.jsx";
import { StrategyDetailModal } from "./details/StrategyDetailModal.jsx";

export function BacktestsPage({ backtests, strategies, indicators, loading, notes, onUpdateNote, onNew }) {
  const [selected, setSelected] = useState(null);
  const { viewStrategy, closeStrategy } = useStrategyDrill(strategies);
  const [q, setQ] = useState("");
  const [strategyFilter, setStrategyFilter] = useState("");
  const [dateFilter, setDateFilter] = useState("");
  const [showAdvanced, setShowAdvanced] = useState(false);

  const filtered = useMemo(() => {
    return backtests.filter(bt => {
      if (q && !bt.id.toLowerCase().includes(q.toLowerCase())) return false;
      if (strategyFilter && bt.backtestParameters?.strategy?.id !== strategyFilter) return false;
      if (dateFilter) {
        const btDate = new Date(bt.createdAt * 1000).toISOString().slice(0, 10);
        if (btDate !== dateFilter) return false;
      }
      return true;
    });
  }, [backtests, q, strategyFilter, dateFilter]);

  const { sortKey, sortDir, toggleSort, sortItems } = useSortable("date", "desc");
  const sorted = useMemo(() => sortItems(filtered, (item, key) => {
    const m = item.metrics;
    if (key === "id") return item.id;
    if (key === "trades") return m?.totalTrades ?? 0;
    if (key === "capital") return item.backtestParameters?.capital || 0;
    if (key === "date") return item.createdAt;
    if (key === "winRate") return m?.winRate ?? -1;
    if (key === "roi") return m?.totalReturn ?? -Infinity;
    if (key === "pnl") return m?.totalPnl ?? 0;
    if (key === "profitFactor") return m?.profitFactor ?? 0;
    if (key === "maxDrawdown") return m?.maxDrawdown ?? 0;
    return null;
  }), [filtered, sortKey, sortDir]);

  const activeCount = [strategyFilter, dateFilter].filter(v => v !== "").length;
  const clearFilters = () => { setStrategyFilter(""); setDateFilter(""); };

  if (loading) return <LoadingSpinner />;

  return (
    <div>
      <PageHeader title="Backtests" count={filtered.length} total={backtests.length} label="backtests"
        action={<button className="btn btn-primary" onClick={onNew}>{I.play} New Backtest</button>} />
      <SearchFilterBar search={q} onSearch={setQ} placeholder="Search by ID..." showAdvanced={showAdvanced} onToggleAdvanced={() => setShowAdvanced(!showAdvanced)} activeCount={activeCount}>
        <FilterPanel activeCount={activeCount} onClear={clearFilters}>
          <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 12, maxWidth: 400 }}>
            <StrategyFilterField value={strategyFilter} onChange={setStrategyFilter} strategies={strategies} />
            <div className="field" style={{ marginBottom: 0 }}>
              <label className="field-label">Date</label>
              <input type="date" value={dateFilter} onChange={e => setDateFilter(e.target.value)} />
            </div>
          </div>
        </FilterPanel>
      </SearchFilterBar>
      {filtered.length === 0 ? <div className="no-results">No backtests match your filters.</div> : (
        <div className="table-container">
          <table><thead><tr>
            <SortableTh sortKey="id" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort} style={{maxWidth:120}}>ID</SortableTh>
            <SortableTh sortKey="trades" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Trades</SortableTh>
            <SortableTh sortKey="capital" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Capital</SortableTh>
            <SortableTh sortKey="pnl" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>P&L</SortableTh>
            <SortableTh sortKey="winRate" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Win Rate</SortableTh>
            <SortableTh sortKey="roi" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>ROI</SortableTh>
            <SortableTh sortKey="profitFactor" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Profit Factor</SortableTh>
            <SortableTh sortKey="maxDrawdown" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Max Drawdown</SortableTh>
            <SortableTh sortKey="date" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Date</SortableTh>
          </tr></thead><tbody>
          {sorted.map(bt => {
            const m = bt.metrics;
            return (
            <tr key={bt.id} style={{ cursor: "pointer" }} onClick={() => setSelected(bt)}>
              <td className="mono" style={{ color: "var(--t3)", maxWidth: 120, overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap" }}>{bt.id}</td>
              <td className="mono">{m?.totalTrades ?? 0}</td>
              <td className="mono">{fmtUSD(bt.backtestParameters?.capital)}</td>
              <td className="mono" style={{ color: (m?.totalPnl ?? 0) >= 0 ? "var(--grn)" : "var(--red)" }}>{m ? fmtUSD(m.totalPnl) : "—"}</td>
              <td className="mono">{m ? fmtNum(m.winRate, 1) + "%" : "—"}</td>
              <td className="mono" style={{ color: (m?.totalReturn ?? 0) >= 0 ? "var(--grn)" : "var(--red)", fontWeight: 600 }}>{m ? (m.totalReturn >= 0 ? "+" : "") + fmtNum(m.totalReturn, 1) + "%" : "—"}</td>
              <td className="mono" style={{ color: (m?.profitFactor ?? 0) >= 1 ? "var(--grn)" : "var(--red)" }}>{m ? (m.profitFactor === 0 ? "—" : fmtNum(m.profitFactor)) : "—"}</td>
              <td className="mono" style={{ color: "var(--red)" }}>{m ? fmtNum(m.maxDrawdown, 2) + "%" : "—"}</td>
              <td className="mono" style={{ color: "var(--t3)" }}>{fmtDate(bt.createdAt)}</td>
            </tr>
          );})}
          </tbody></table>
        </div>
      )}
      <BacktestDetailModal bt={selected} open={!!selected && !viewStrategy} onClose={() => setSelected(null)} notes={notes} onUpdateNote={onUpdateNote} />
      <StrategyDetailModal strategy={viewStrategy} open={!!viewStrategy} onClose={closeStrategy} indicators={indicators} onBack={closeStrategy} />
    </div>
  );
}

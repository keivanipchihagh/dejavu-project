import { useState, useMemo } from "react";
import { I } from "../constants.jsx";
import { fmtDate } from "../utils/format.js";
import { useSortable } from "../hooks/useSortable.js";
import { useStrategyDrill } from "../hooks/useStrategyDrill.js";
import { SortableTh, ExportDropdown } from "../components/table.jsx";
import { PageHeader, SearchFilterBar, FilterPanel, DrillOverlay } from "../components/layout.jsx";
import { StrategyFilterField } from "../components/form.jsx";
import { LoadingSpinner } from "../components/shared.jsx";
import { BacktestDetailContent } from "./details/BacktestDetail.jsx";
import { OptimizationDetailContent } from "./details/OptimizationDetail.jsx";
import { StrategyDetailModal } from "./details/StrategyDetailModal.jsx";

export function OptimizationsPage({ optimizations, strategies, indicators, loading, notes, onUpdateNote, onNew }) {
  const [selectedOpt, setSelectedOpt] = useState(null);
  const [drillBt, setDrillBt] = useState(null);
  const { viewStrategy, openStrategy, closeStrategy } = useStrategyDrill(strategies);
  const [q, setQ] = useState("");
  const [strategyFilter, setStrategyFilter] = useState("");
  const [showFilters, setShowFilters] = useState(false);

  const filtered = useMemo(() => {
    return optimizations.filter(o => {
      if (q && !o.strategy?.name?.toLowerCase().includes(q.toLowerCase()) && !o.id.toLowerCase().includes(q.toLowerCase())) return false;
      if (strategyFilter && o.strategy?.id !== strategyFilter) return false;
      return true;
    });
  }, [optimizations, q, strategyFilter]);

  const { sortKey, sortDir, toggleSort, sortItems } = useSortable("date", "desc");
  const sorted = useMemo(() => sortItems(filtered, (item, key) => {
    if (key === "id") return item.id;
    if (key === "strategy") return item.strategy?.name || "";
    if (key === "configs") return item.backtests?.length || 0;
    if (key === "date") return item.createdAt;
    return null;
  }), [filtered, sortKey, sortDir]);

  const activeCount = strategyFilter ? 1 : 0;
  const clearFilters = () => { setStrategyFilter(""); };

  const closeAll = () => { setDrillBt(null); setSelectedOpt(null); };
  const openBt = (bt) => setDrillBt(bt);
  const backToOpt = () => setDrillBt(null);

  const isAnyOpen = !!selectedOpt;

  if (loading) return <LoadingSpinner />;

  return (
    <div>
      <PageHeader title="Optimizations" count={filtered.length} total={optimizations.length} label="optimizations"
        action={<button className="btn btn-primary" onClick={onNew}>{I.play} New Optimization</button>} />
      <SearchFilterBar search={q} onSearch={setQ} placeholder="Search by strategy or ID..." showAdvanced={showFilters} onToggleAdvanced={() => setShowFilters(!showFilters)} activeCount={activeCount}>
        <FilterPanel activeCount={activeCount} onClear={clearFilters}>
          <div style={{ maxWidth: 300 }}>
            <StrategyFilterField value={strategyFilter} onChange={setStrategyFilter} strategies={strategies} />
          </div>
        </FilterPanel>
      </SearchFilterBar>
      {filtered.length === 0 ? <div className="no-results">No optimizations match your filters.</div> : (
      <div className="table-container">
        <table><thead><tr>
          <SortableTh sortKey="id" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>ID</SortableTh>
          <SortableTh sortKey="strategy" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Strategy</SortableTh>
          <SortableTh sortKey="configs" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Configs</SortableTh>
          <SortableTh sortKey="date" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Date</SortableTh>
          <th></th>
        </tr></thead><tbody>
        {sorted.map(opt => (
          <tr key={opt.id} style={{ cursor: "pointer" }} onClick={() => { setSelectedOpt(opt); setDrillBt(null); }}>
            <td className="mono" style={{ color: "var(--t3)" }}>{opt.id}</td>
            <td style={{ fontWeight: 500 }}>{opt.strategy?.name || "Strategy"}<div style={{ fontSize: 11, color: "var(--t3)", marginTop: 2 }}><span className="tag tag-acc" style={{ fontSize: 10 }}>{opt.strategy?.acronym}</span></div></td>
            <td className="mono">{opt.backtests?.length}</td>
            <td className="mono" style={{ color: "var(--t3)" }}>{fmtDate(opt.createdAt)}</td>
            <td style={{ textAlign: "right" }}><ExportDropdown /></td>
          </tr>
        ))}
        </tbody></table>
      </div>
      )}

      <DrillOverlay
        open={isAnyOpen && !viewStrategy}
        onClose={closeAll}
        title={`Optimization — ${selectedOpt?.id}`}
        drillBt={drillBt}
        drillTitle={`Backtest — ${drillBt?.id}`}
        onBack={backToOpt}
        drillContent={drillBt && <BacktestDetailContent bt={drillBt} notes={notes} onUpdateNote={onUpdateNote} />}
      >
        {selectedOpt && <OptimizationDetailContent opt={selectedOpt} onSelectBacktest={openBt} onViewStrategy={openStrategy} />}
      </DrillOverlay>
      <StrategyDetailModal strategy={viewStrategy} open={!!viewStrategy} onClose={closeStrategy} indicators={indicators} onBack={closeStrategy} />
    </div>
  );
}

import { useState, useMemo } from "react";
import { I } from "../constants.jsx";
import { fmtDate, fmtNum } from "../utils/format.js";
import { useSortable } from "../hooks/useSortable.js";
import { useStrategyDrill } from "../hooks/useStrategyDrill.js";
import { SortableTh } from "../components/table.jsx";
import { PageHeader, SearchFilterBar, FilterPanel, Modal, DrillOverlay } from "../components/layout.jsx";
import { StrategyFilterField, MktFields, BtFields } from "../components/form.jsx";
import { LoadingSpinner } from "../components/shared.jsx";
import { BacktestDetailContent } from "./details/BacktestDetail.jsx";
import { WalkForwardDetailContent } from "./details/WalkForwardDetail.jsx";
import { StrategyDetailModal } from "./details/StrategyDetailModal.jsx";

export function WalkForwardPage({ walkforwards, strategies, indicators, loading, notes, onUpdateNote, brokers, symbols, intervals }) {
  const [selected, setSelected] = useState(null);
  const [drillBt, setDrillBt] = useState(null);
  const { viewStrategy, openStrategy, closeStrategy } = useStrategyDrill(strategies);
  const [showRunModal, setShowRunModal] = useState(false);
  const [runStrategy, setRunStrategy] = useState("");
  const [runConfig, setRunConfig] = useState({ trainPeriod: 3, testPeriod: 1, stepPeriod: 1, timeUnit: "months", numWindows: 8, capital: 10000, commissionPtc: 0.1 });
  const [mktConf, setMktConf] = useState({ brokerId: "", symbolId: "", intervalId: "", from: "", to: "" });
  const [q, setQ] = useState("");
  const [strategyFilter, setStrategyFilter] = useState("");
  const [showFilters, setShowFilters] = useState(false);

  const selectedStrat = strategies.find(s => s.id === runStrategy);

  const filtered = useMemo(() => {
    return walkforwards.filter(wf => {
      if (q && !wf.strategy?.name?.toLowerCase().includes(q.toLowerCase()) && !wf.id.toLowerCase().includes(q.toLowerCase())) return false;
      if (strategyFilter && wf.strategy?.id !== strategyFilter) return false;
      return true;
    });
  }, [walkforwards, q, strategyFilter]);

  const activeFilterCount = strategyFilter ? 1 : 0;

  const getWfSummary = (wf) => {
    const w = wf.windows || [];
    if (!w.length) return null;
    const passing = w.filter(x => x.pass).length;
    const avgRoi = w.reduce((s, x) => s + x.roi, 0) / w.length;
    const avgWR = w.reduce((s, x) => s + x.winRate, 0) / w.length;
    const avgSharpe = w.reduce((s, x) => s + x.sharpe, 0) / w.length;
    return { passing, total: w.length, passRate: passing / w.length, avgRoi, avgWR, avgSharpe };
  };

  const { sortKey, sortDir, toggleSort, sortItems } = useSortable("date", "desc");
  const enrichedFiltered = useMemo(() => filtered.map(wf => ({ wf, summary: getWfSummary(wf) })), [filtered]);
  const sorted = useMemo(() => sortItems(enrichedFiltered, (item, key) => {
    if (key === "id") return item.wf.id;
    if (key === "strategy") return item.wf.strategy?.name || "";
    if (key === "windows") return item.wf.windows?.length || 0;
    if (key === "date") return item.wf.createdAt;
    if (key === "passRate") return item.summary?.passRate ?? -1;
    return null;
  }), [enrichedFiltered, sortKey, sortDir]);

  const closeAll = () => { setDrillBt(null); setSelected(null); };
  const backToWf = () => setDrillBt(null);

  if (loading) return <LoadingSpinner />;

  return (
    <div>
      <PageHeader title="Walk-Forward Validation" count={filtered.length} total={walkforwards.length} label="validations"
        action={<button className="btn btn-primary" onClick={() => setShowRunModal(true)}>{I.play} New Walk-Forward</button>} />

      <SearchFilterBar search={q} onSearch={setQ} placeholder="Search by strategy or ID..." showAdvanced={showFilters} onToggleAdvanced={() => setShowFilters(!showFilters)} activeCount={activeFilterCount}>
        <FilterPanel activeCount={activeFilterCount} onClear={() => setStrategyFilter("")}>
          <div style={{ maxWidth: 300 }}>
            <StrategyFilterField value={strategyFilter} onChange={setStrategyFilter} strategies={strategies} />
          </div>
        </FilterPanel>
      </SearchFilterBar>

      {filtered.length === 0 ? <div className="no-results">No validations match your filters.</div> : (
        <div className="table-container">
          <table><thead><tr>
            <SortableTh sortKey="id" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>ID</SortableTh>
            <SortableTh sortKey="strategy" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Strategy</SortableTh>
            <SortableTh sortKey="windows" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Windows</SortableTh>
            <th>Config</th>
            <SortableTh sortKey="date" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Date</SortableTh>
            <SortableTh sortKey="passRate" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Pass Rate</SortableTh>
          </tr></thead><tbody>
          {sorted.map(({ wf, summary }) => (
            <tr key={wf.id} style={{ cursor: "pointer" }} onClick={() => { setSelected(wf); setDrillBt(null); }}>
              <td className="mono" style={{ color: "var(--t3)" }}>{wf.id}</td>
              <td style={{ fontWeight: 500 }}>{wf.strategy?.name || "Strategy"}</td>
              <td className="mono">{wf.windows?.length}</td>
              <td className="mono" style={{ fontSize: 11, color: "var(--t3)" }}>Train {wf.config?.trainPeriod}{wf.config?.timeUnit?.[0]} / Test {wf.config?.testPeriod}{wf.config?.timeUnit?.[0]}</td>
              <td className="mono" style={{ color: "var(--t3)" }}>{fmtDate(wf.createdAt)}</td>
              <td>
                {summary && (
                  <div style={{ display: "flex", gap: 8, alignItems: "center" }}>
                    <span className="mono" style={{ fontSize: 11, color: "var(--t3)" }}>{summary.passing}/{summary.total}</span>
                    <span className={`tag ${summary.passRate >= 0.6 ? "tag-acc" : ""}`} style={summary.passRate < 0.6 ? { background: "var(--red1)", color: "var(--red)" } : {}}>
                      {fmtNum(summary.passRate * 100, 0)}%
                    </span>
                  </div>
                )}
              </td>
            </tr>
          ))}
          </tbody></table>
        </div>
      )}

      <Modal open={showRunModal} onClose={() => setShowRunModal(false)} title="New Walk-Forward Validation"
        footer={<><button className="btn" onClick={() => setShowRunModal(false)}>Cancel</button><button className="btn btn-primary" disabled={!runStrategy} onClick={() => setShowRunModal(false)}>{I.play} Run</button></>}>
        <div className="section-label">Strategy</div>
        <div className="field">
          <select value={runStrategy} onChange={e => setRunStrategy(e.target.value)}>
            <option value="">Select strategy</option>
            {strategies.map(s => <option key={s.id} value={s.id}>{s.name}</option>)}
          </select>
        </div>

        {selectedStrat?.parameters?.length > 0 && (
          <>
            <div className="separator" />
            <div className="section-label">Strategy Parameters</div>
            {selectedStrat.parameters.map(p => {
              const isFloat = p.type === 2;
              return (
                <div key={p.name} className="field">
                  <label className="field-label">{p.name}</label>
                  <input type="number" defaultValue={p.defaultInt ?? p.defaultFloat ?? ""} min={p.numeric?.min} max={p.numeric?.max} step={p.numeric?.step || (isFloat ? 0.1 : 1)} />
                  {p.numeric && <div className="field-hint">{p.numeric.min} — {p.numeric.max}, step {p.numeric.step}</div>}
                </div>
              );
            })}
          </>
        )}

        <div className="separator" />
        <div className="section-label">Market Data</div>
        <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr 1fr", gap: 10 }}>
          <div className="field" style={{ marginBottom: 8 }}><label className="field-label">Broker</label><select value={mktConf.brokerId} onChange={e => setMktConf(p => ({ ...p, brokerId: e.target.value }))}><option value="">Select</option>{(brokers||[]).map(b => <option key={b.id} value={b.id}>{b.name}</option>)}</select></div>
          <div className="field" style={{ marginBottom: 8 }}><label className="field-label">Symbol</label><select value={mktConf.symbolId} onChange={e => setMktConf(p => ({ ...p, symbolId: e.target.value }))}><option value="">Select</option>{(symbols||[]).map(s => <option key={s.id} value={s.id}>{s.name}</option>)}</select></div>
          <div className="field" style={{ marginBottom: 8 }}><label className="field-label">Interval</label><select value={mktConf.intervalId} onChange={e => setMktConf(p => ({ ...p, intervalId: e.target.value }))}><option value="">Select</option>{(intervals||[]).map(i => <option key={i.id} value={i.id}>{i.name}</option>)}</select></div>
        </div>
        <div className="field-row">
          <div className="field" style={{ marginBottom: 0 }}><label className="field-label">From</label><input type="date" value={mktConf.from} onChange={e => setMktConf(p => ({ ...p, from: e.target.value }))} /></div>
          <div className="field" style={{ marginBottom: 0 }}><label className="field-label">To</label><input type="date" value={mktConf.to} onChange={e => setMktConf(p => ({ ...p, to: e.target.value }))} /></div>
        </div>

        <div className="separator" />
        <div className="section-label">Walk-Forward Windows</div>
        <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr 1fr 1fr 1fr", gap: 12 }}>
          <div className="field" style={{ marginBottom: 0 }}>
            <label className="field-label">Timeframe</label>
            <select value={runConfig.timeUnit} onChange={e => setRunConfig(p => ({ ...p, timeUnit: e.target.value }))}>
              <option value="hours">Hours</option>
              <option value="days">Days</option>
              <option value="weeks">Weeks</option>
              <option value="months">Months</option>
            </select>
          </div>
          <div className="field" style={{ marginBottom: 0 }}>
            <label className="field-label">Train ({runConfig.timeUnit})</label>
            <input type="number" min={1} max={999} value={runConfig.trainPeriod} onChange={e => setRunConfig(p => ({ ...p, trainPeriod: parseInt(e.target.value) || 1 }))} />
          </div>
          <div className="field" style={{ marginBottom: 0 }}>
            <label className="field-label">Test ({runConfig.timeUnit})</label>
            <input type="number" min={1} max={999} value={runConfig.testPeriod} onChange={e => setRunConfig(p => ({ ...p, testPeriod: parseInt(e.target.value) || 1 }))} />
          </div>
          <div className="field" style={{ marginBottom: 0 }}>
            <label className="field-label">Step ({runConfig.timeUnit})</label>
            <input type="number" min={1} max={999} value={runConfig.stepPeriod} onChange={e => setRunConfig(p => ({ ...p, stepPeriod: parseInt(e.target.value) || 1 }))} />
          </div>
          <div className="field" style={{ marginBottom: 0 }}>
            <label className="field-label">Windows</label>
            <input type="number" min={2} max={50} value={runConfig.numWindows} onChange={e => setRunConfig(p => ({ ...p, numWindows: parseInt(e.target.value) || 2 }))} />
          </div>
        </div>

        <div className="separator" />
        <div className="section-label">Backtest Parameters</div>
        <div className="field-row">
          <div className="field"><label className="field-label">Capital ($)</label><input type="number" value={runConfig.capital} onChange={e => setRunConfig(p => ({ ...p, capital: parseFloat(e.target.value) }))} /></div>
          <div className="field"><label className="field-label">Commission (%)</label><input type="number" step="0.01" value={runConfig.commissionPtc} onChange={e => setRunConfig(p => ({ ...p, commissionPtc: parseFloat(e.target.value) }))} /></div>
        </div>
      </Modal>

      <DrillOverlay
        open={!!selected && !viewStrategy}
        onClose={closeAll}
        title={`Walk-Forward — ${selected?.id}`}
        drillBt={drillBt}
        drillTitle={`Window Backtest — ${drillBt?.id}`}
        onBack={backToWf}
        drillContent={drillBt && <BacktestDetailContent bt={drillBt} notes={notes} onUpdateNote={onUpdateNote} />}
      >
        {selected && <WalkForwardDetailContent wf={selected} onSelectWindow={(w) => setDrillBt(w.backtest)} onViewStrategy={openStrategy} />}
      </DrillOverlay>
      <StrategyDetailModal strategy={viewStrategy} open={!!viewStrategy} onClose={closeStrategy} indicators={indicators} onBack={closeStrategy} />
    </div>
  );
}

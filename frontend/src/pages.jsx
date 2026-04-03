import { useState, useMemo } from "react";
import { I } from "./constants.jsx";
import { calcMetrics, fmtDate, fmtNum, fmtPct, fmtUSD, getUniqueCats, getUniqueTags, filterItems } from "./utils.js";
import { useSortable, useStrategyDrill } from "./hooks.jsx";
import {
  SortableTh, ExportDropdown, Modal, SearchFilterBar, FilterPanel,
  BackButton, StrategyLink, MetricsGrid,
  DrillOverlay, PageHeader, DetailTagRow, ParamList, CategoryTagFilters,
  LoadingSpinner, EntityHeader, StrategyFilterField, ParamChips, FavButton,
  ParamField, MktFields, BtFields,
} from "./components.jsx";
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

// Optimization detail content (headless)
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

// Backtest detail modal — thin wrapper around BacktestDetailContent
export function BacktestDetailModal({ bt, open, onClose, notes, onUpdateNote }) {
  if (!bt) return null;
  return (
    <Modal open={open} onClose={onClose} title={`Backtest — ${bt.id}`} className="modal-lg">
      <BacktestDetailContent bt={bt} notes={notes} onUpdateNote={onUpdateNote} />
    </Modal>
  );
}

export function IndicatorDetailModal({ ind, open, onClose }) {
  if (!ind) return null;
  return (
    <Modal open={open} onClose={onClose} title={ind.name} className="modal-md">
      <EntityHeader acronym={ind.acronym} description={ind.description} category={ind.category} tags={ind.tags} />
      <ParamList parameters={ind.parameters} />
    </Modal>
  );
}

export function StrategyDetailModal({ strategy, open, onClose, indicators, onBack }) {
  if (!strategy) return null;
  const ind = indicators?.find(i => i.id === strategy.indicator?.id);
  const titleContent = onBack ? (
    <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
      <BackButton onClick={onBack} />
      <span>{strategy.name}</span>
    </div>
  ) : strategy.name;
  return (
    <Modal open={open} onClose={onBack || onClose} title={titleContent} className="modal-md">
      <EntityHeader acronym={strategy.acronym} description={strategy.description} category={strategy.category} tags={strategy.tags} />
      {ind && (
        <div className="detail-section">
          <div className="detail-section-title">Indicator</div>
          <div className="detail-param-row">
            <div>
              <div className="detail-param-name">{ind.name}</div>
              <div className="detail-param-meta">{ind.acronym} · {ind.category}</div>
            </div>
          </div>
        </div>
      )}
      <ParamList parameters={strategy.parameters} />
    </Modal>
  );
}

export function StrategiesPage({ strategies, indicators, loading, favorites, onToggleFav }) {
  const [q, setQ] = useState("");
  const [cat, setCat] = useState("");
  const [tag, setTag] = useState("");
  const [showFilters, setShowFilters] = useState(false);
  const [detailStrategy, setDetailStrategy] = useState(null);
  const cats = useMemo(() => getUniqueCats(strategies), [strategies]);
  const tags = useMemo(() => getUniqueTags(strategies), [strategies]);
  const filtered = useMemo(() => filterItems(strategies, q, cat, tag), [strategies, q, cat, tag]);
  const activeCount = [cat, tag].filter(Boolean).length;
  const clearFilters = () => { setCat(""); setTag(""); };
  const { sortKey, sortDir, toggleSort, sortItems } = useSortable("name", "asc");
  const sorted = useMemo(() => sortItems(filtered, (item, key) => {
    if (key === "name") return item.name;
    if (key === "acronym") return item.acronym;
    if (key === "category") return item.category;
    return null;
  }), [filtered, sortKey, sortDir]);

  if (loading) return <LoadingSpinner />;
  return (
    <div>
      <PageHeader title="Strategies" count={filtered.length} total={strategies.length} label="strategies" />
      <SearchFilterBar search={q} onSearch={setQ} placeholder="Search strategies..." showAdvanced={showFilters} onToggleAdvanced={() => setShowFilters(!showFilters)} activeCount={activeCount}>
        <FilterPanel activeCount={activeCount} onClear={clearFilters}>
          <CategoryTagFilters cat={cat} setCat={setCat} tag={tag} setTag={setTag} cats={cats} tags={tags} />
        </FilterPanel>
      </SearchFilterBar>
      {filtered.length === 0 ? <div className="no-results">No strategies match your filters.</div> : (
        <div className="table-container"><table><thead><tr><th style={{width:36}}></th><SortableTh sortKey="name" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Strategy</SortableTh><SortableTh sortKey="acronym" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Acronym</SortableTh><SortableTh sortKey="category" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Category</SortableTh><th>Parameters</th></tr></thead><tbody>
          {sorted.map(s => (
            <tr key={s.id} style={{ cursor: "pointer" }} onClick={() => setDetailStrategy(s)}>
              <td><FavButton id={s.id} favorites={favorites} onToggle={onToggleFav} /></td>
              <td><div style={{ fontWeight: 500, color: "var(--t1)" }}>{s.name}</div><div style={{ fontSize: 11, color: "var(--t3)", marginTop: 2, maxWidth: 280, overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap" }}>{s.description}</div></td>
              <td><span className="mono">{s.acronym}</span></td>
              <td><span className="tag">{s.category}</span></td>
              <td><ParamChips parameters={s.parameters} /></td>
            </tr>
          ))}
        </tbody></table></div>
      )}
      <StrategyDetailModal strategy={detailStrategy} open={!!detailStrategy} onClose={() => setDetailStrategy(null)} indicators={indicators} />
    </div>
  );
}

export function IndicatorsPage({ indicators, loading, favorites, onToggleFav }) {
  const [q, setQ] = useState("");
  const [cat, setCat] = useState("");
  const [tag, setTag] = useState("");
  const [showFilters, setShowFilters] = useState(false);
  const [detail, setDetail] = useState(null);
  const cats = useMemo(() => getUniqueCats(indicators), [indicators]);
  const tags = useMemo(() => getUniqueTags(indicators), [indicators]);
  const filtered = useMemo(() => filterItems(indicators, q, cat, tag), [indicators, q, cat, tag]);
  const activeCount = [cat, tag].filter(Boolean).length;
  const clearFilters = () => { setCat(""); setTag(""); };
  const { sortKey, sortDir, toggleSort, sortItems } = useSortable("name", "asc");
  const sorted = useMemo(() => sortItems(filtered, (item, key) => {
    if (key === "name") return item.name;
    if (key === "acronym") return item.acronym;
    if (key === "category") return item.category;
    return null;
  }), [filtered, sortKey, sortDir]);

  if (loading) return <LoadingSpinner />;
  return (
    <div>
      <PageHeader title="Indicators" count={filtered.length} total={indicators.length} label="indicators" />
      <SearchFilterBar search={q} onSearch={setQ} placeholder="Search indicators..." showAdvanced={showFilters} onToggleAdvanced={() => setShowFilters(!showFilters)} activeCount={activeCount}>
        <FilterPanel activeCount={activeCount} onClear={clearFilters}>
          <CategoryTagFilters cat={cat} setCat={setCat} tag={tag} setTag={setTag} cats={cats} tags={tags} />
        </FilterPanel>
      </SearchFilterBar>
      {filtered.length === 0 ? <div className="no-results">No indicators match your filters.</div> : (
        <div className="table-container"><table><thead><tr><th style={{width:36}}></th><SortableTh sortKey="name" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Indicator</SortableTh><SortableTh sortKey="acronym" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Acronym</SortableTh><SortableTh sortKey="category" currentKey={sortKey} currentDir={sortDir} onSort={toggleSort}>Category</SortableTh><th>Parameters</th></tr></thead><tbody>
          {sorted.map(ind => (
            <tr key={ind.id} style={{ cursor: "pointer" }} onClick={() => setDetail(ind)}>
              <td><FavButton id={ind.id} favorites={favorites} onToggle={onToggleFav} /></td>
              <td><div style={{ fontWeight: 500, color: "var(--t1)" }}>{ind.name}</div><div style={{ fontSize: 11, color: "var(--t3)", marginTop: 2, maxWidth: 280, overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap" }}>{ind.description}</div></td>
              <td><span className="mono">{ind.acronym}</span></td>
              <td><span className="tag">{ind.category}</span></td>
              <td><ParamChips parameters={ind.parameters} /></td>
            </tr>
          ))}
        </tbody></table></div>
      )}
      <IndicatorDetailModal ind={detail} open={!!detail} onClose={() => setDetail(null)} />
    </div>
  );
}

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

  // Close everything
  const closeAll = () => { setDrillBt(null); setSelectedOpt(null); };
  // Drill into a backtest from optimization
  const openBt = (bt) => setDrillBt(bt);
  // Go back from backtest to optimization
  const backToOpt = () => setDrillBt(null);

  // Single overlay — shows either optimization or backtest detail
  const isAnyOpen = !!selectedOpt;
  const showingBt = !!drillBt;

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

  // WF summary metrics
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

      {/* Run WF Modal */}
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

// Walk-forward detail content (headless)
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

      {/* Summary metrics */}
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

      {/* Visual timeline */}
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

      {/* Detail table */}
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

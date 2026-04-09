import { useState, useEffect } from "react";
import { api } from "../api/client.js";
import { I, NAV } from "../constants.jsx";
import { Modal } from "../components/layout.jsx";
import { Logo } from "../components/Logo.jsx";
import { ParamField, MktFields, BtFields } from "../components/form.jsx";
import { StrategiesPage } from "./StrategiesPage.jsx";
import { IndicatorsPage } from "./IndicatorsPage.jsx";
import { BacktestsPage } from "./BacktestsPage.jsx";
import { OptimizationsPage } from "./OptimizationsPage.jsx";
import { WalkForwardPage } from "./WalkForwardPage.jsx";

export default function StudioPage() {
  const [authed, setAuthed] = useState(!!localStorage.getItem("token"));

  useEffect(() => {
    if (!localStorage.getItem("token")) {
      window.location.href = "/";
    }
  }, []);

  const [page, setPage] = useState("indicators");
  const [strategies, setStrategies] = useState([]);
  const [indicators, setIndicators] = useState([]);
  const [backtests, setBacktests] = useState([]);
  const [optimizations, setOptimizations] = useState([]);
  const [walkforwards, setWalkforwards] = useState([]);
  const [brokers, setBrokers] = useState([]);
  const [symbols, setSymbols] = useState([]);
  const [intervals, setIntervals] = useState([]);
  const [loading, setLoading] = useState(false);
  const [modal, setModal] = useState(null);
  const [modalParams, setModalParams] = useState({});
  const [btConf, setBtConf] = useState({ capital: 10000, commissionPtc: 0.1 });
  const [csConf, setCsConf] = useState({ brokerId: "", symbolId: "", intervalId: "", from: "", to: "" });
  const [sidebarOpen, setSidebarOpen] = useState(true);
  const [menuOpen, setMenuOpen] = useState(false);
  const [theme, setTheme] = useState("dark");
  const [favStrategies, setFavStrategies] = useState(new Set());
  const [favIndicators, setFavIndicators] = useState(new Set());
  const [btNotes, setBtNotes] = useState({});

  const toggleFavStrategy = (id) => setFavStrategies(prev => { const n = new Set(prev); n.has(id) ? n.delete(id) : n.add(id); return n; });
  const toggleFavIndicator = (id) => setFavIndicators(prev => { const n = new Set(prev); n.has(id) ? n.delete(id) : n.add(id); return n; });
  const updateBtNote = (id, text) => setBtNotes(prev => ({ ...prev, [id]: text }));

  useEffect(() => {
    setLoading(true);
    Promise.all([
      api("/strategies/list").catch((e) => {
        console.warn("Failed to load strategies from API", e);
        return { strategies: [] };
      }),
      api("/indicators/list").catch((e) => {
        console.warn("Failed to load indicators from API", e);
        return { indicators: [] };
      }),
      api("/brokers/list").catch((e) => {
        console.warn("Failed to load brokers from API", e);
        return { brokers: [] };
      }),
      api("/symbols/list").catch((e) => {
        console.warn("Failed to load symbols from API", e);
        return { symbols: [] };
      }),
      api("/intervals/list").catch((e) => {
        console.warn("Failed to load intervals from API", e);
        return { intervals: [] };
      }),
      api("/backtests/list").catch((e) => {
        console.warn("Failed to load backtests from API", e);
        return { backtests: [] };
      }),
      api("/optimizations/list").catch((e) => {
        console.warn("Failed to load optimizations from API", e);
        return { optimizations: [] };
      }),
      api("/walkforwards").catch((e) => {
        console.warn("Failed to load walkforwards from API", e);
        return { walkforwards: [] };
      }),
    ])
      .then(([s, i, b, sy, iv, bt, op, wf]) => {
        setStrategies(s.strategies || []);
        setIndicators(i.indicators || []);
        setBrokers(b.brokers || []);
        setSymbols(sy.symbols || []);
        setIntervals(iv.intervals || []);
        setBacktests(bt.backtests || []);
        setOptimizations(op.optimizations || []);
        setWalkforwards(wf.walkforwards || []);
      })
      .finally(() => setLoading(false));
  }, []);

  if (!authed) return null;

  return (
    <div className="app" data-theme={theme}>
        <aside className={`sidebar ${sidebarOpen ? "" : "collapsed"}`}>
          <div>
            <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start" }}>
              <a href="https://dejavu.keivanipchihagh.com" target="_blank" rel="noopener noreferrer" className="sidebar-logo" style={{ textDecoration: "none" }}><Logo size={22} /><span>Dejavu Project</span></a>
              <button className="sidebar-toggle" onClick={() => setSidebarOpen(false)} title="Collapse sidebar">{I.panelLeft}</button>
            </div>
            <div className="sidebar-section">
              <div className="sidebar-label">Navigation</div>
              {NAV.map(n => <button key={n.id} className={`sidebar-item ${page === n.id ? "active" : ""}`} onClick={() => setPage(n.id)}>{n.icon}{n.label}</button>)}
            </div>
          </div>
        </aside>

        <div className="main">
          <div className="topbar">
            <div className="topbar-left">
              {!sidebarOpen && <button className="topbar-toggle" onClick={() => setSidebarOpen(true)} title="Open sidebar">{I.panelLeft}</button>}
            </div>
            <div className="topbar-right" style={{ display: "flex", alignItems: "center", gap: 4 }}>
              <button className="theme-toggle" onClick={() => setTheme(t => t === "dark" ? "light" : "dark")} title={theme === "dark" ? "Switch to light mode" : "Switch to dark mode"}>{theme === "dark" ? I.sun : I.moon}</button>
              <button className="topbar-menu-btn" onClick={() => setMenuOpen(!menuOpen)}>{I.menu}</button>
              {menuOpen && (
                <>
                  <div style={{ position: "fixed", inset: 0, zIndex: 99 }} onClick={() => setMenuOpen(false)} />
                  <div className="dropdown">
                    <button className="dropdown-item" onClick={() => { setMenuOpen(false); /* TODO: account page */ }}>
                      {I.user}
                      <span>Account</span>
                    </button>
                    <a href="https://dejavu.keivanipchihagh.com" target="_blank" rel="noopener noreferrer" className="dropdown-item" style={{ textDecoration: "none" }} onClick={() => setMenuOpen(false)}>
                      {I.about}
                      <span>About Us</span>
                      {I.extLink}
                    </a>
                    <button className="dropdown-item" onClick={() => { localStorage.removeItem("token"); localStorage.removeItem("user"); window.location.href = "/"; }}>
                      {I.logout}
                      <span>Log Out</span>
                    </button>
                  </div>
                </>
              )}
            </div>
          </div>
          <div className="content">
            {page === "strategies" && <StrategiesPage strategies={strategies} indicators={indicators} loading={loading} favorites={favStrategies} onToggleFav={toggleFavStrategy} />}
            {page === "indicators" && <IndicatorsPage indicators={indicators} loading={loading} favorites={favIndicators} onToggleFav={toggleFavIndicator} />}
            {page === "backtests" && <BacktestsPage backtests={backtests} strategies={strategies} indicators={indicators} loading={loading} notes={btNotes} onUpdateNote={updateBtNote} onNew={() => setModal({ type: "backtest" })} />}
            {page === "optimizations" && <OptimizationsPage optimizations={optimizations} strategies={strategies} indicators={indicators} loading={loading} notes={btNotes} onUpdateNote={updateBtNote} onNew={() => setModal({ type: "optimize" })} />}
            {page === "walkforward" && <WalkForwardPage walkforwards={walkforwards} strategies={strategies} indicators={indicators} loading={loading} notes={btNotes} onUpdateNote={updateBtNote} brokers={brokers} symbols={symbols} intervals={intervals} />}

            <div className="footer">
              <div className="footer-left">crafted with <span className="footer-heart">&hearts;</span> &amp; coffee by <a href="https://dejavu.keivanipchihagh.com" target="_blank" rel="noopener noreferrer" className="footer-brand" style={{ textDecoration: "none" }}>Dejavu Project</a></div>
              <div className="footer-copy">&copy; {new Date().getFullYear()} dejavu-project. all rights reserved.</div>
            </div>
          </div>
        </div>

        <Modal open={modal?.type === "backtest"} onClose={() => setModal(null)} title="New Backtest"
          footer={<><button className="btn" onClick={() => setModal(null)}>Cancel</button><button className="btn btn-primary" onClick={() => setModal(null)}>{I.play} Run Backtest</button></>}>
          <div className="section-label">Strategy</div>
          <div className="field">
            <select value={modal?.strategy?.id || ""} onChange={e => { const s = strategies.find(x => x.id === e.target.value); if (s) { const d = {}; s.parameters?.forEach(p => { d[p.name] = p.defaultInt ?? p.defaultFloat ?? p.defaultBool ?? p.defaultString ?? ""; }); setModalParams(d); setModal({ ...modal, strategy: s }); } }}>
              <option value="">Select strategy</option>
              {strategies.map(s => <option key={s.id} value={s.id}>{s.name}</option>)}
            </select>
          </div>
          {modal?.strategy?.parameters?.length > 0 && (<>
            <div className="section-label" style={{ marginTop: 16 }}>Strategy Parameters</div>
            {modal.strategy.parameters.map(p => <ParamField key={p.name} param={p} value={modalParams[p.name]} onChange={(n, v) => setModalParams(prev => ({ ...prev, [n]: v }))} />)}
          </>)}
          <div className="separator" />
          <MktFields conf={csConf} onChange={setCsConf} brokers={brokers} symbols={symbols} intervals={intervals} />
          <div className="separator" />
          <BtFields conf={btConf} onChange={setBtConf} />
        </Modal>

        <Modal open={modal?.type === "optimize"} onClose={() => setModal(null)} title="New Optimization"
          footer={<><button className="btn" onClick={() => setModal(null)}>Cancel</button><button className="btn btn-primary" onClick={() => setModal(null)}>{I.play} Run Optimization</button></>}>
          <div className="section-label">Strategy</div>
          <div className="field">
            <select value={modal?.strategy?.id || ""} onChange={e => { const s = strategies.find(x => x.id === e.target.value); if (s) setModal({ ...modal, strategy: s }); }}>
              <option value="">Select strategy</option>
              {strategies.map(s => <option key={s.id} value={s.id}>{s.name}</option>)}
            </select>
          </div>
          {modal?.strategy?.parameters?.length > 0 && (<>
            <div className="section-label" style={{ marginTop: 16 }}>Parameter Ranges</div>
            <p style={{ fontSize: 12, color: "var(--t3)", marginBottom: 12 }}>Set min/max for each parameter. The optimizer tests all combinations.</p>
            {modal.strategy.parameters.map(p => (
              <div key={p.name} className="field"><label className="field-label">{p.name}</label>
                <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr 1fr", gap: 8 }}>
                  <div><input type="number" placeholder="min" min={p.numeric?.min} max={p.numeric?.max} step={p.numeric?.step || 1} defaultValue={p.numeric?.min} /><div className="field-hint">min</div></div>
                  <div><input type="number" placeholder="max" min={p.numeric?.min} max={p.numeric?.max} step={p.numeric?.step || 1} defaultValue={p.numeric?.max} /><div className="field-hint">max</div></div>
                  <div><input type="number" placeholder="step" step={p.numeric?.step || 1} defaultValue={p.numeric?.step || 1} /><div className="field-hint">step</div></div>
                </div>
              </div>
            ))}
          </>)}
          <div className="separator" />
          <MktFields conf={csConf} onChange={setCsConf} brokers={brokers} symbols={symbols} intervals={intervals} />
          <div className="separator" />
          <BtFields conf={btConf} onChange={setBtConf} />
        </Modal>
    </div>
  );
}

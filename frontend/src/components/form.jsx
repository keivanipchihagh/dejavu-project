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

export function StrategyFilterField({ value, onChange, strategies }) {
  return (
    <div className="field" style={{ marginBottom: 0 }}>
      <label className="field-label">Strategy</label>
      <select value={value} onChange={e => onChange(e.target.value)}><option value="">All strategies</option>{strategies.map(s => <option key={s.id} value={s.id}>{s.name}</option>)}</select>
    </div>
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

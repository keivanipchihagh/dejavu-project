import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import Modal from '../../components/Modal/Modal';
import Tooltip from '../../components/Tooltip/Tooltip';
import { useStrategies } from '../../context/StrategiesContext';
import { useStrategiesCatalog } from '../../context/StrategiesCatalogContext';
import { useMarket } from '../../context/MarketContext';
import { useWalkForwards } from '../../context/WalkForwardsContext';
import { cx } from '../../lib/classNames';
import * as api from '../../lib/api';
import { humanizeIdentifier } from '../../lib/format';
import { PulseIcon, BacktestIcon, HelpIcon } from '../../icons';
import styles from './BacktestRunModal.module.css';
import opt from './OptimizationRunModal.module.css';

const DEFAULTS = {
  capital: 10000,
  commissionPct: 0.1,
  slippagePct: 0.05,
  riskPerTrade: 1,
  allowShorts: false,
  reverseOnOpposite: false,
  sampleRate: 1,
  // Sensible starting durations: 14-day in-sample, 7-day out-of-sample,
  // step forward by one OOS window each iteration. Users tweak in the
  // modal — values are stored in seconds at submission time.
  isWindowDays:  14,
  oosWindowDays: 7,
  stepDays:      7,
  mode:          'rolling',
};

const HELP = {
  range: 'Each parameter is expanded with [min, min+step, …, max]. Smaller step → more combos per IS window.',
  sampleRate: 'Fraction of the parameter grid evaluated per IS window. 1.0 is exhaustive. Sampling cuts work proportionally per segment.',
  isWindow:  'Length of the training (in-sample) window. The optimizer fits parameters on this slice only.',
  oosWindow: 'Length of the validation (out-of-sample) window. The IS winner is replayed here; chained OOS results form the walk-forward equity.',
  step:      'How far to advance the window each iteration. Equal to OOS window gives non-overlapping OOS slices.',
  mode:      'Rolling: IS window slides forward, keeping its size constant. Anchored: IS start is fixed; the IS window grows each step.',
  slippage:  'Simulated price slippage applied adversely to every fill. 0.05% is reasonable for liquid markets.',
  riskPerTrade: 'Fraction of available cash deployed on each entry. 1 means all-in.',
  allowShorts: 'When on, the engine can open a short position.',
  reverseOnOpposite: 'Close current position and immediately open opposite (always-in-market). Has no effect when shorts are disabled.',
};

const SECONDS_PER_DAY = 86400;

/**
 * Run-config modal for walk-forward analysis. The strategy + market
 * sections are identical to OptimizationRunModal; the new piece is
 * the WF section (IS / OOS / step / mode). Range is REQUIRED here
 * (unlike backtest/optimization where it's optional) — walk-forward
 * needs a bounded span to schedule against.
 */
export default function WalkForwardRunModal({ open, onClose }) {
  const { applied: appliedStrategies } = useStrategies();
  const { summaries: stratSummaries, ensureSummaries: ensureStratSummaries, getSummary, ensureDetails, getDetails } = useStrategiesCatalog();
  const {
    brokers, markets, timeframes,
    broker: activeBroker, market: activeMarket, timeframe: activeTimeframe,
  } = useMarket();
  const { runWalkForward, runPending } = useWalkForwards();

  useEffect(() => { if (open) ensureStratSummaries().catch(() => {}); }, [open, ensureStratSummaries]);

  const strategyOptions = useMemo(() => {
    const seen = new Set();
    const ordered = [];
    for (const inst of appliedStrategies) {
      if (seen.has(inst.strategyId)) continue;
      seen.add(inst.strategyId);
      const sum = getSummary(inst.strategyId);
      ordered.push({ id: inst.strategyId, label: sum ? `${sum.acronym} — ${sum.name}` : inst.strategyId, applied: true });
    }
    for (const sum of stratSummaries ?? []) {
      if (seen.has(sum.id)) continue;
      ordered.push({ id: sum.id, label: `${sum.acronym} — ${sum.name}`, applied: false });
    }
    return ordered;
  }, [appliedStrategies, stratSummaries, getSummary]);

  const [strategyId, setStrategyId] = useState(strategyOptions[0]?.id ?? null);
  const [brokerId, setBrokerId] = useState(activeBroker?.id ?? null);
  const [marketId, setMarketId] = useState(activeMarket?.id ?? null);
  const [timeframeId, setTimeframeId] = useState(activeTimeframe?.id ?? null);
  const [from, setFrom] = useState('');
  const [to, setTo] = useState('');
  const [capital, setCapital] = useState(DEFAULTS.capital);
  const [commissionPct, setCommissionPct] = useState(DEFAULTS.commissionPct);
  const [slippagePct, setSlippagePct] = useState(DEFAULTS.slippagePct);
  const [riskPerTrade, setRiskPerTrade] = useState(DEFAULTS.riskPerTrade);
  const [allowShorts, setAllowShorts] = useState(DEFAULTS.allowShorts);
  const [reverseOnOpposite, setReverseOnOpposite] = useState(DEFAULTS.reverseOnOpposite);
  const [sampleRate, setSampleRate] = useState(DEFAULTS.sampleRate);
  const [paramGrid, setParamGrid] = useState({});
  const [strategyParamsLoading, setStrategyParamsLoading] = useState(false);
  const [isWindowDays, setIsWindowDays] = useState(DEFAULTS.isWindowDays);
  const [oosWindowDays, setOosWindowDays] = useState(DEFAULTS.oosWindowDays);
  const [stepDays, setStepDays] = useState(DEFAULTS.stepDays);
  const [mode, setMode] = useState(DEFAULTS.mode);

  // Reset the selections when the modal re-opens — like the other
  // run modals, the chart's active view is the natural default.
  useEffect(() => {
    if (!open) return;
    setStrategyId(strategyOptions[0]?.id ?? null);
    setBrokerId(activeBroker?.id ?? null);
    setMarketId(activeMarket?.id ?? null);
    setTimeframeId(activeTimeframe?.id ?? null);
    setFrom('');
    setTo('');
    setSampleRate(DEFAULTS.sampleRate);
    setIsWindowDays(DEFAULTS.isWindowDays);
    setOosWindowDays(DEFAULTS.oosWindowDays);
    setStepDays(DEFAULTS.stepDays);
    setMode(DEFAULTS.mode);
  }, [open, strategyOptions, activeBroker?.id, activeMarket?.id, activeTimeframe?.id]);

  useEffect(() => {
    if (!strategyId) { setParamGrid({}); return; }
    const apply = (def) => {
      if (!def) { setParamGrid({}); return; }
      setParamGrid(seedGrid(def.parameters ?? []));
    };
    const cached = getDetails(strategyId);
    if (cached) { apply(cached); return; }
    setStrategyParamsLoading(true);
    ensureDetails(strategyId)
      .then(apply)
      .catch(() => {})
      .finally(() => setStrategyParamsLoading(false));
  }, [strategyId, getDetails, ensureDetails]);

  const brokerMarkets = useMemo(() => markets.filter((m) => m.brokerId === brokerId), [markets, brokerId]);
  useEffect(() => {
    if (!brokerMarkets.length) return;
    if (!brokerMarkets.some((m) => m.id === marketId)) setMarketId(brokerMarkets[0].id);
  }, [brokerMarkets, marketId]);

  const timeframeGroups = useMemo(() => {
    const map = new Map();
    for (const tf of timeframes) {
      const key = tf.group || 'Other';
      if (!map.has(key)) map.set(key, []);
      map.get(key).push(tf);
    }
    return [...map.entries()];
  }, [timeframes]);

  const broker = useMemo(() => brokers.find((b) => b.id === brokerId) ?? null, [brokers, brokerId]);
  const market = useMemo(() => markets.find((m) => m.id === marketId) ?? null, [markets, marketId]);
  const timeframe = useMemo(() => timeframes.find((t) => t.id === timeframeId) ?? null, [timeframes, timeframeId]);

  const strategyDef = strategyId ? getDetails(strategyId) : null;
  const parameters = strategyDef?.parameters ?? [];

  const expandedGrid = useMemo(() => expandGrid(parameters, paramGrid), [parameters, paramGrid]);
  const totalCombinations = useMemo(() => {
    if (!expandedGrid) return 0;
    return Object.values(expandedGrid).reduce((acc, arr) => acc * arr.length, 1);
  }, [expandedGrid]);
  const sampledCombinations = useMemo(() => {
    if (totalCombinations === 0) return 0;
    const r = Math.min(1, Math.max(0, Number(sampleRate) || 0));
    if (r === 0) return 0;
    return Math.max(1, Math.ceil(totalCombinations * r));
  }, [totalCombinations, sampleRate]);

  // Estimated segment count for the user's date range. Helps them
  // sanity-check the schedule before pressing Run; the backend
  // recomputes exactly via buildSchedule.
  const estimatedSegments = useMemo(() => {
    if (!from || !to) return 0;
    const f = new Date(from).getTime() / 1000;
    const t = new Date(to).getTime() / 1000;
    const isS  = isWindowDays * SECONDS_PER_DAY;
    const oosS = oosWindowDays * SECONDS_PER_DAY;
    const stepS = stepDays * SECONDS_PER_DAY;
    if (!isFinite(f) || !isFinite(t) || isS <= 0 || oosS <= 0 || stepS <= 0 || t <= f) return 0;
    let n = 0;
    let isFrom = f;
    while (isFrom + isS + oosS <= t) {
      n++;
      isFrom += stepS;
    }
    return n;
  }, [from, to, isWindowDays, oosWindowDays, stepDays]);

  const ready = strategyId && broker && market && timeframe
    && expandedGrid != null && sampledCombinations > 0
    && from && to
    && isWindowDays > 0 && oosWindowDays > 0 && stepDays > 0
    && estimatedSegments > 0;

  // Candle count — same UX as the other run modals.
  const [candleCount, setCandleCount] = useState(null);
  const [countLoading, setCountLoading] = useState(false);
  const abortRef = useRef(null);

  const fetchCount = useCallback(() => {
    if (!brokerId || !marketId || !timeframeId || !from || !to) {
      setCandleCount(null); setCountLoading(false); return;
    }
    const fromUnix = Math.floor(new Date(from).getTime() / 1000);
    const toUnix   = Math.floor(new Date(to).getTime()   / 1000);
    if (abortRef.current) abortRef.current.abort();
    const ctrl = new AbortController();
    abortRef.current = ctrl;
    setCountLoading(true);
    api.countCandlesticks({
      broker_id: brokerId, market_id: marketId, timeframe_id: timeframeId,
      from: fromUnix, to: toUnix,
    }, ctrl.signal)
      .then((n) => { setCandleCount(n); setCountLoading(false); })
      .catch((err) => { if (err?.name !== 'AbortError') { setCandleCount(null); setCountLoading(false); } });
  }, [brokerId, marketId, timeframeId, from, to]);

  useEffect(() => {
    const t = setTimeout(fetchCount, 400);
    return () => clearTimeout(t);
  }, [fetchCount]);

  const onRun = async () => {
    if (!ready || runPending) return;
    const sum = getSummary(strategyId);
    const fromUnix = Math.floor(new Date(from).getTime() / 1000);
    const toUnix   = Math.floor(new Date(to).getTime()   / 1000);
    try {
      await runWalkForward({
        strategyId,
        strategyAcronym: sum?.acronym,
        strategyName: sum?.name,
        parameters: expandedGrid,
        capital: Number(capital) || 0,
        commissionPct: Number(commissionPct) || 0,
        slippagePct: Number(slippagePct) || 0,
        riskPerTrade: Number(riskPerTrade) || 0,
        allowShorts,
        reverseOnOpposite,
        sampleRate: Number(sampleRate),
        broker, market, timeframe,
        from: fromUnix,
        to:   toUnix,
        isWindowSeconds:  isWindowDays  * SECONDS_PER_DAY,
        oosWindowSeconds: oosWindowDays * SECONDS_PER_DAY,
        stepSeconds:      stepDays      * SECONDS_PER_DAY,
        mode,
      });
      onClose();
    } catch {
      /* toast surfaced from the context */
    }
  };

  return (
    <Modal
      open={open}
      onClose={onClose}
      title="Run walk-forward"
      icon={<BacktestIcon size={16} />}
      size="sm"
      footer={(
        <>
          <button className={styles.btn} onClick={onClose} disabled={runPending}>Cancel</button>
          <button
            className={cx(styles.btn, styles.btnPrimary)}
            onClick={onRun}
            disabled={!ready || runPending}
          >
            <PulseIcon size={12} />
            {runPending
              ? 'Running…'
              : `Run · ${estimatedSegments} seg · ${sampledCombinations.toLocaleString()} combos/seg`}
          </button>
        </>
      )}
    >
      {/* ── Strategy ── */}
      <section className={styles.section}>
        <header className={styles.sectionHeader}>
          Strategy
          <HelpHint label={HELP.range} />
        </header>
        <select
          className={styles.input}
          value={strategyId ?? ''}
          onChange={(e) => setStrategyId(e.target.value)}
        >
          {strategyOptions.map((o) => (
            <option key={o.id} value={o.id}>{o.applied ? '★ ' : ''}{o.label}</option>
          ))}
        </select>
        {strategyId && (
          <div className={styles.strategyParams}>
            <ParamGridSection
              parameters={parameters}
              grid={paramGrid}
              onChange={setParamGrid}
              loading={strategyParamsLoading}
            />
            <SampleRateField value={sampleRate} onChange={setSampleRate} />
          </div>
        )}
      </section>

      <hr className={styles.divider} />

      {/* ── Market + REQUIRED date range ── */}
      <section className={styles.section}>
        <header className={styles.sectionHeader}>Market</header>
        <div className={styles.marketGrid}>
          <select className={styles.input} value={brokerId ?? ''} onChange={(e) => setBrokerId(Number(e.target.value))}>
            {brokers.map((b) => <option key={b.id} value={b.id}>{b.name}</option>)}
          </select>
          <select className={styles.input} value={marketId ?? ''} onChange={(e) => setMarketId(Number(e.target.value))} disabled={!brokerMarkets.length}>
            {brokerMarkets.map((m) => <option key={m.id} value={m.id}>{m.pair ?? `${m.symbol}/${m.base}`}</option>)}
          </select>
          <select className={styles.input} value={timeframeId ?? ''} onChange={(e) => setTimeframeId(Number(e.target.value))}>
            {timeframeGroups.map(([group, items]) => (
              <optgroup key={group} label={group}>
                {items.map((tf) => <option key={tf.id} value={tf.id}>{tf.acronym.toUpperCase()} — {tf.name}</option>)}
              </optgroup>
            ))}
          </select>
        </div>
        <div className={cx(styles.dateGrid, styles.dateGridSpaced)}>
          <DateField label="From" value={from} onChange={setFrom} />
          <DateField label="To"   value={to}   onChange={setTo} />
        </div>
        <div className={cx(styles.countBadge, countLoading && styles.countBadgeLoading)}>
          {countLoading
            ? '…'
            : (from && to && candleCount != null)
              ? candleCount.toLocaleString() + ' candles'
              : 'no candlesticks'}
        </div>
      </section>

      <hr className={styles.divider} />

      {/* ── Walk-forward schedule ── */}
      <section className={styles.section}>
        <header className={styles.sectionHeader}>Walk-Forward Schedule</header>
        <div className={styles.params}>
          <NumField label="In-sample"  unit="days" value={isWindowDays}  onChange={setIsWindowDays}  step="1" help={HELP.isWindow} />
          <NumField label="Out-of-sample" unit="days" value={oosWindowDays} onChange={setOosWindowDays} step="1" help={HELP.oosWindow} />
          <NumField label="Step"       unit="days" value={stepDays}      onChange={setStepDays}      step="1" help={HELP.step} />
          <label className={styles.field}>
            <span className={styles.fieldLabel}>
              Mode
              <HelpHint label={HELP.mode} placement="bottom" />
            </span>
            <select className={styles.input} value={mode} onChange={(e) => setMode(e.target.value)}>
              <option value="rolling">Rolling</option>
              <option value="anchored">Anchored</option>
            </select>
          </label>
        </div>
      </section>

      <hr className={styles.divider} />

      {/* ── Backtest parameters + behavior ── */}
      <section className={styles.section}>
        <div className={styles.params}>
          <NumField label="Initial capital" unit="USDT"     value={capital}       onChange={setCapital}       step="100" />
          <NumField label="Commission"      unit="%"        value={commissionPct} onChange={setCommissionPct} step="0.01" />
          <NumField label="Slippage"        unit="%"        value={slippagePct}   onChange={setSlippagePct}   step="0.01" help={HELP.slippage} />
          <NumField label="Risk per trade"  unit="× equity" value={riskPerTrade}  onChange={setRiskPerTrade}  step="0.1"  help={HELP.riskPerTrade} />
        </div>
        <div className={styles.togglesSpaced}>
          <ToggleField checked={allowShorts}       onChange={setAllowShorts}       title="Allow shorts"            help={HELP.allowShorts} />
          {allowShorts && (
            <ToggleField checked={reverseOnOpposite} onChange={setReverseOnOpposite} title="Reverse on opposite signal" help={HELP.reverseOnOpposite} />
          )}
        </div>
      </section>
    </Modal>
  );
}

// ─── Parameter grid rendering (copy of OptimizationRunModal's, kept
//     local to avoid a cross-feature import refactor) ───

function ParamGridSection({ parameters, grid, onChange, loading }) {
  if (loading) return <div className={styles.paramsLoading}>Loading parameters…</div>;
  if (!parameters.length) return null;
  const update = (name, patch) => onChange((prev) => ({ ...prev, [name]: { ...prev[name], ...patch } }));
  return (
    <div className={opt.paramList}>
      {parameters.map((p) => (
        <ParamRow key={p.name} param={p} value={grid[p.name]} onChange={(patch) => update(p.name, patch)} />
      ))}
    </div>
  );
}

function ParamRow({ param, value, onChange }) {
  if (param.type === 'PARAMETER_INT' || param.type === 'PARAMETER_FLOAT') {
    const isInt = param.type === 'PARAMETER_INT';
    const v = value ?? {};
    const count = countValues(Number(v.min), Number(v.max), Number(v.step), isInt);
    const invalid = count === 0;
    return (
      <div className={opt.row}>
        <span className={opt.rowLabel}>{humanizeIdentifier(param.name)}</span>
        <div className={opt.rangeGrid}>
          <NumInput aria-label={`${param.name} min`}  value={v.min}  step={v.step ?? (isInt ? 1 : 0.1)} onChange={(n) => onChange({ min: n })} />
          <NumInput aria-label={`${param.name} max`}  value={v.max}  step={v.step ?? (isInt ? 1 : 0.1)} onChange={(n) => onChange({ max: n })} />
          <NumInput aria-label={`${param.name} step`} value={v.step} step={isInt ? 1 : 0.01}           onChange={(n) => onChange({ step: n })} />
        </div>
        <span className={cx(opt.rowCount, invalid && opt.rowCountInvalid)}>
          {invalid ? 'invalid' : `${count} value${count === 1 ? '' : 's'}`}
        </span>
      </div>
    );
  }
  if (param.type === 'PARAMETER_BOOL') {
    const selected = new Set(value?.values ?? [true, false]);
    const toggle = (b) => {
      const next = new Set(selected);
      if (next.has(b)) next.delete(b); else next.add(b);
      onChange({ values: [...next] });
    };
    const invalid = selected.size === 0;
    return (
      <div className={opt.row}>
        <span className={opt.rowLabel}>{humanizeIdentifier(param.name)}</span>
        <div className={opt.chipGroup}>
          <Chip label="true"  active={selected.has(true)}  onClick={() => toggle(true)} />
          <Chip label="false" active={selected.has(false)} onClick={() => toggle(false)} />
        </div>
        <span className={cx(opt.rowCount, invalid && opt.rowCountInvalid)}>
          {invalid ? 'pick one' : `${selected.size} value${selected.size === 1 ? '' : 's'}`}
        </span>
      </div>
    );
  }
  if (param.type === 'PARAMETER_SELECT') {
    const selected = new Set(value?.options ?? param.options ?? []);
    const toggle = (o) => {
      const next = new Set(selected);
      if (next.has(o)) next.delete(o); else next.add(o);
      onChange({ options: [...next] });
    };
    const invalid = selected.size === 0;
    return (
      <div className={opt.row}>
        <span className={opt.rowLabel}>{humanizeIdentifier(param.name)}</span>
        <div className={opt.chipGroup}>
          {(param.options ?? []).map((o) => <Chip key={o} label={o} active={selected.has(o)} onClick={() => toggle(o)} />)}
        </div>
        <span className={cx(opt.rowCount, invalid && opt.rowCountInvalid)}>
          {invalid ? 'pick one' : `${selected.size} option${selected.size === 1 ? '' : 's'}`}
        </span>
      </div>
    );
  }
  return null;
}

function Chip({ label, active, onClick }) {
  return (
    <button type="button" className={cx(opt.chip, active && opt.chipActive)} onClick={onClick}>{label}</button>
  );
}

function SampleRateField({ value, onChange }) {
  const pct = Math.round(value * 100);
  return (
    <div className={opt.sampleRow}>
      <span className={opt.sampleLabel}>
        Sample rate
        <HelpHint label="Fraction of the parameter grid evaluated per IS window." placement="bottom" />
      </span>
      <input type="range" min="0.01" max="1" step="0.01" value={value}
        onChange={(e) => onChange(Number(e.target.value))} className={opt.sampleSlider} />
      <span className={cx(opt.sampleReadout, 'mono')}>{pct}%</span>
    </div>
  );
}

function seedGrid(parameters) {
  const out = {};
  for (const p of parameters) {
    if (p.type === 'PARAMETER_INT' || p.type === 'PARAMETER_FLOAT') {
      const n = p.numeric ?? {};
      const isInt = p.type === 'PARAMETER_INT';
      out[p.name] = {
        min:  n.min ?? (isInt ? 1 : 0),
        max:  n.max ?? (isInt ? 10 : 1),
        step: n.step ?? (isInt ? 1 : 0.1),
      };
    } else if (p.type === 'PARAMETER_BOOL') {
      out[p.name] = { values: [true, false] };
    } else if (p.type === 'PARAMETER_SELECT') {
      out[p.name] = { options: [...(p.options ?? [])] };
    }
  }
  return out;
}

function expandGrid(parameters, paramGrid) {
  const out = {};
  for (const p of parameters) {
    const v = paramGrid[p.name];
    if (!v) return null;
    if (p.type === 'PARAMETER_INT' || p.type === 'PARAMETER_FLOAT') {
      const isInt = p.type === 'PARAMETER_INT';
      const min = Number(v.min), max = Number(v.max), step = Number(v.step);
      if (!isFinite(min) || !isFinite(max) || !isFinite(step) || step <= 0 || min > max) return null;
      const values = [];
      const decimals = decimalsOf(step);
      for (let x = min; x <= max + 1e-9; x = round(x + step, decimals)) {
        values.push(isInt ? Math.round(x) : round(x, decimals));
        if (values.length > 10_000) return null;
      }
      if (!values.length) return null;
      out[p.name] = values;
    } else if (p.type === 'PARAMETER_BOOL') {
      if (!v.values?.length) return null;
      out[p.name] = v.values;
    } else if (p.type === 'PARAMETER_SELECT') {
      if (!v.options?.length) return null;
      out[p.name] = v.options;
    }
  }
  return out;
}

function countValues(min, max, step, isInt) {
  if (!isFinite(min) || !isFinite(max) || !isFinite(step) || step <= 0 || min > max) return 0;
  const n = Math.floor((max - min) / step + 1e-9) + 1;
  if (!Number.isFinite(n) || n < 1) return 0;
  return isInt ? Math.max(0, Math.floor(n)) : n;
}
function decimalsOf(step) { const s = String(step); const i = s.indexOf('.'); return i < 0 ? 0 : (s.length - i - 1); }
function round(n, d) { const p = Math.pow(10, d); return Math.round(n * p) / p; }

// Shared field components — copies of BacktestRunModal's primitives.
function HelpHint({ label, placement = 'right' }) {
  return (
    <Tooltip label={label} placement={placement} wide>
      <span className={styles.helpDot} aria-label={label}><HelpIcon size={12} /></span>
    </Tooltip>
  );
}
function NumField({ label, unit, value, onChange, step, help }) {
  return (
    <label className={styles.field}>
      <span className={styles.fieldLabel}>
        {label}
        {help && <HelpHint label={help} placement="bottom" />}
      </span>
      <span className={styles.inputWrap}>
        <input type="number" className={cx(styles.input, styles.fieldInput)} value={value} step={step}
          onChange={(e) => {
            const raw = e.target.value;
            if (raw === '') return onChange('');
            const n = Number(raw);
            if (Number.isNaN(n)) return;
            onChange(n);
          }} />
        <span className={styles.unit}>{unit}</span>
      </span>
    </label>
  );
}
function NumInput({ value, step, onChange, ...rest }) {
  return (
    <input type="number" className={cx(styles.input, opt.numInput)} value={value ?? ''} step={step}
      onChange={(e) => {
        const raw = e.target.value;
        if (raw === '') return onChange('');
        const n = Number(raw);
        if (Number.isNaN(n)) return;
        onChange(n);
      }} {...rest} />
  );
}
function DateField({ label, value, onChange }) {
  return (
    <label className={styles.field}>
      <span className={styles.fieldLabel}>{label}</span>
      <input type="datetime-local" className={cx(styles.input, styles.fieldInput)} value={value}
        onChange={(e) => onChange(e.target.value)} />
    </label>
  );
}
function ToggleField({ checked, onChange, title, help }) {
  return (
    <label className={styles.toggle}>
      <input type="checkbox" checked={checked} onChange={(e) => onChange(e.target.checked)} />
      <span className={styles.toggleBody}>
        <span className={styles.toggleTitle}>
          {title}
          {help && <HelpHint label={help} placement="bottom" />}
        </span>
      </span>
    </label>
  );
}

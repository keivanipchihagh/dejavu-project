import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import Modal from '../../components/Modal/Modal';
import Tooltip from '../../components/Tooltip/Tooltip';
import { useStrategies } from '../../context/StrategiesContext';
import { useStrategiesCatalog } from '../../context/StrategiesCatalogContext';
import { useMarket } from '../../context/MarketContext';
import { useBacktests } from '../../context/BacktestsContext';
import { cx } from '../../lib/classNames';
import { defaultParams } from '../../lib/indicatorDisplay';
import { humanizeIdentifier } from '../../lib/format';
import * as api from '../../lib/api';
import { PulseIcon, BacktestIcon, HelpIcon } from '../../icons';
import styles from './BacktestRunModal.module.css';

// Conservative defaults: long-only, no auto-reversal. Slippage and
// commission are typical retail-broker values; risk-per-trade is full
// deployment (matches the engine's behavior when out of range).
const DEFAULTS = {
  capital: 10000,
  commissionPct: 0.1,
  slippagePct: 0.05,
  riskPerTrade: 1,
  allowShorts: false,
  reverseOnOpposite: false,
};

// Tooltip copy for parameters that aren't self-explanatory. Kept here so
// it's easy to revise in one place when the engine semantics change.
const HELP = {
  slippage: 'Simulated price slippage applied adversely to every fill: buys fill slightly above the signal price, sells slightly below. 0.05% is a reasonable estimate for liquid markets.',
  riskPerTrade: 'Fraction of available cash deployed on each entry. 1 means all-in (uses every dollar of remaining cash). 0.5 deploys half on each trade. Values outside the range default to all-in.',
  allowShorts: 'When on, the engine can open a short position by selling first and buying back later. Profitable when the price falls. When off, sell signals while flat are ignored — the engine never enters a short.',
  reverseOnOpposite: 'When on, an opposite-direction signal closes the current position AND immediately opens a new one in the opposite direction (always-in-market). When off, the engine closes the current position and waits flat for the next signal. Has no effect when shorts are disabled.',
};

/**
 * Lightweight run-config modal. Strategy picker defaults to the first
 * applied strategy on the chart (one-click in the common case).
 * Broker / market / timeframe default to the active chart selection
 * but can be overridden — the run-config is independent from the
 * chart's view state.
 */
export default function BacktestRunModal({ open, onClose }) {
  const { applied: appliedStrategies } = useStrategies();
  const { summaries: stratSummaries, ensureSummaries: ensureStratSummaries, getSummary, ensureDetails, getDetails } = useStrategiesCatalog();
  const {
    brokers, markets, timeframes,
    broker: activeBroker, market: activeMarket, timeframe: activeTimeframe,
  } = useMarket();
  const { runBacktest, runPending } = useBacktests();

  // Make sure we have the strategies list when the modal opens.
  useEffect(() => {
    if (open) ensureStratSummaries().catch(() => {});
  }, [open, ensureStratSummaries]);

  // Build the strategy options: applied first (so the user usually
  // picks something they already have on the chart), then anything
  // else in the catalog.
  const strategyOptions = useMemo(() => {
    const seen = new Set();
    const ordered = [];
    for (const inst of appliedStrategies) {
      if (seen.has(inst.strategyId)) continue;
      seen.add(inst.strategyId);
      const sum = getSummary(inst.strategyId);
      const label = sum ? `${sum.acronym} — ${sum.name}` : inst.strategyId;
      ordered.push({ id: inst.strategyId, label, applied: true });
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
  const [strategyParams, setStrategyParams] = useState({});
  const [strategyParamsLoading, setStrategyParamsLoading] = useState(false);

  // Each time the modal re-opens, snap selections back to the chart's
  // current view. Users editing the modal can still override.
  useEffect(() => {
    if (!open) return;
    setStrategyId(strategyOptions[0]?.id ?? null);
    setBrokerId(activeBroker?.id ?? null);
    setMarketId(activeMarket?.id ?? null);
    setTimeframeId(activeTimeframe?.id ?? null);
    setFrom('');
    setTo('');
  }, [open, strategyOptions, activeBroker?.id, activeMarket?.id, activeTimeframe?.id]);

  // Fetch full strategy definition when strategyId changes; seed params from defaults.
  useEffect(() => {
    if (!strategyId) { setStrategyParams({}); return; }
    const cached = getDetails(strategyId);
    if (cached) { setStrategyParams(defaultParams(cached)); return; }
    setStrategyParamsLoading(true);
    ensureDetails(strategyId)
      .then((def) => { if (def) setStrategyParams(defaultParams(def)); })
      .catch(() => {})
      .finally(() => setStrategyParamsLoading(false));
  }, [strategyId, getDetails, ensureDetails]);

  // Markets are scoped to a broker; switching broker resets the market.
  const brokerMarkets = useMemo(
    () => markets.filter((m) => m.brokerId === brokerId),
    [markets, brokerId],
  );
  useEffect(() => {
    if (!brokerMarkets.length) return;
    if (!brokerMarkets.some((m) => m.id === marketId)) {
      setMarketId(brokerMarkets[0].id);
    }
  }, [brokerMarkets, marketId]);

  // Group timeframes by their server-supplied bucket.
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

  const ready = strategyId && broker && market && timeframe;

  // Candle count — refetch whenever the selector changes, debounced 400 ms.
  const [candleCount, setCandleCount] = useState(null);
  const [countLoading, setCountLoading] = useState(false);
  const abortRef = useRef(null);

  const fetchCount = useCallback(() => {
    if (!brokerId || !marketId || !timeframeId || !from || !to) {
      setCandleCount(null);
      setCountLoading(false);
      return;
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
    // Convert local datetime strings to Unix seconds; omit if empty.
    const fromUnix = from ? Math.floor(new Date(from).getTime() / 1000) : null;
    const toUnix   = to   ? Math.floor(new Date(to).getTime()   / 1000) : null;
    try {
      await runBacktest({
        strategyId,
        strategyAcronym: sum?.acronym,
        strategyName: sum?.name,
        parameters: strategyParams,
        capital: Number(capital) || 0,
        commissionPct: Number(commissionPct) || 0,
        slippagePct: Number(slippagePct) || 0,
        riskPerTrade: Number(riskPerTrade) || 0,
        allowShorts,
        reverseOnOpposite,
        broker,
        market,
        timeframe,
        from: fromUnix,
        to:   toUnix,
      });
      onClose();
    } catch {
      // Toast is surfaced from the context; keep the modal open so the
      // user can adjust and retry.
    }
  };

  return (
    <Modal
      open={open}
      onClose={onClose}
      title="Run backtest"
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
            {runPending ? 'Running…' : 'Run'}
          </button>
        </>
      )}
    >
      {/* ── Strategy ── */}
      <section className={styles.section}>
        <header className={styles.sectionHeader}>Strategy</header>
        <select
          className={styles.input}
          value={strategyId ?? ''}
          onChange={(e) => setStrategyId(e.target.value)}
        >
          {strategyOptions.map((o) => (
            <option key={o.id} value={o.id}>
              {o.applied ? '★ ' : ''}{o.label}
            </option>
          ))}
        </select>
        {strategyId && (
          <div className={styles.strategyParams}>
            <StrategyParamsSection
              strategyId={strategyId}
              getDetails={getDetails}
              params={strategyParams}
              onChange={setStrategyParams}
              loading={strategyParamsLoading}
            />
          </div>
        )}
      </section>

      <hr className={styles.divider} />

      {/* ── Market + date range ── */}
      <section className={styles.section}>
        <header className={styles.sectionHeader}>Market</header>
        <div className={styles.marketGrid}>
          <select
            className={styles.input}
            value={brokerId ?? ''}
            onChange={(e) => setBrokerId(Number(e.target.value))}
          >
            {brokers.map((b) => (
              <option key={b.id} value={b.id}>{b.name}</option>
            ))}
          </select>
          <select
            className={styles.input}
            value={marketId ?? ''}
            onChange={(e) => setMarketId(Number(e.target.value))}
            disabled={!brokerMarkets.length}
          >
            {brokerMarkets.map((m) => (
              <option key={m.id} value={m.id}>{m.pair ?? `${m.symbol}/${m.base}`}</option>
            ))}
          </select>
          <select
            className={styles.input}
            value={timeframeId ?? ''}
            onChange={(e) => setTimeframeId(Number(e.target.value))}
          >
            {timeframeGroups.map(([group, items]) => (
              <optgroup key={group} label={group}>
                {items.map((tf) => (
                  <option key={tf.id} value={tf.id}>{tf.acronym.toUpperCase()} — {tf.name}</option>
                ))}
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

      {/* ── Backtest parameters + behavior ── */}
      <section className={styles.section}>
        <div className={styles.params}>
          <NumField
            label="Initial capital"
            unit="USDT"
            value={capital}
            onChange={setCapital}
            step="100"
          />
          <NumField
            label="Commission"
            unit="%"
            value={commissionPct}
            onChange={setCommissionPct}
            step="0.01"
          />
          <NumField
            label="Slippage"
            unit="%"
            value={slippagePct}
            onChange={setSlippagePct}
            step="0.01"
            help={HELP.slippage}
          />
          <NumField
            label="Risk per trade"
            unit="× equity"
            value={riskPerTrade}
            onChange={setRiskPerTrade}
            step="0.1"
            help={HELP.riskPerTrade}
          />
        </div>
        <div className={styles.togglesSpaced}>
          <ToggleField
            checked={allowShorts}
            onChange={setAllowShorts}
            title="Allow shorts"
            help={HELP.allowShorts}
          />
          {allowShorts && (
            <ToggleField
              checked={reverseOnOpposite}
              onChange={setReverseOnOpposite}
              title="Reverse on opposite signal"
              help={HELP.reverseOnOpposite}
            />
          )}
        </div>
      </section>
    </Modal>
  );
}

function StrategyParamsSection({ strategyId, getDetails, params, onChange, loading }) {
  const def = getDetails(strategyId);
  const parameters = def?.parameters ?? [];

  if (loading) {
    return <div className={styles.paramsLoading}>Loading parameters…</div>;
  }
  if (!parameters.length) return null;

  return (
    <div className={styles.params}>
      {parameters.map((param) => (
        <ParamField
          key={param.name}
          param={param}
          value={params[param.name]}
          onChange={(v) => onChange((prev) => ({ ...prev, [param.name]: v }))}
        />
      ))}
    </div>
  );
}

function ParamField({ param, value, onChange }) {
  if (param.type === 'PARAMETER_INT' || param.type === 'PARAMETER_FLOAT') {
    const isInt = param.type === 'PARAMETER_INT';
    return (
      <label className={styles.field}>
        <span className={styles.fieldLabel}>{humanizeIdentifier(param.name)}</span>
        <span className={styles.inputWrap}>
          <input
            type="number"
            className={cx(styles.input, styles.fieldInput)}
            value={value ?? ''}
            min={param.numeric?.min}
            max={param.numeric?.max}
            step={param.numeric?.step ?? (isInt ? 1 : 0.1)}
            onChange={(e) => {
              const raw = e.target.value;
              if (raw === '') return onChange('');
              const n = Number(raw);
              if (Number.isNaN(n)) return;
              onChange(isInt ? Math.round(n) : n);
            }}
          />
        </span>
      </label>
    );
  }
  if (param.type === 'PARAMETER_BOOL') {
    return (
      <label className={cx(styles.toggle, styles.paramToggle)}>
        <input
          type="checkbox"
          checked={!!value}
          onChange={(e) => onChange(e.target.checked)}
        />
        <span className={styles.toggleBody}>
          <span className={styles.toggleTitle}>{humanizeIdentifier(param.name)}</span>
        </span>
      </label>
    );
  }
  if (param.type === 'PARAMETER_SELECT') {
    return (
      <label className={styles.field}>
        <span className={styles.fieldLabel}>{humanizeIdentifier(param.name)}</span>
        <select
          className={styles.input}
          value={value ?? param.options?.[0] ?? ''}
          onChange={(e) => onChange(e.target.value)}
        >
          {param.options?.map((opt) => (
            <option key={opt} value={opt}>{opt}</option>
          ))}
        </select>
      </label>
    );
  }
  return null;
}

// Compact "(?)" trigger that opens a wide explanatory tooltip on hover.
// Used inline next to a parameter label.
function HelpHint({ label, placement = 'right' }) {
  return (
    <Tooltip label={label} placement={placement} wide>
      <span className={styles.helpDot} aria-label={label}>
        <HelpIcon size={12} />
      </span>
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
        <input
          type="number"
          className={cx(styles.input, styles.fieldInput)}
          value={value}
          step={step}
          onChange={(e) => {
            const raw = e.target.value;
            if (raw === '') return onChange('');
            const n = Number(raw);
            if (Number.isNaN(n)) return;
            onChange(n);
          }}
        />
        <span className={styles.unit}>{unit}</span>
      </span>
    </label>
  );
}

function DateField({ label, value, onChange }) {
  return (
    <label className={styles.field}>
      <span className={styles.fieldLabel}>{label}</span>
      <input
        type="datetime-local"
        className={cx(styles.input, styles.fieldInput)}
        value={value}
        onChange={(e) => onChange(e.target.value)}
      />
    </label>
  );
}

function ToggleField({ checked, onChange, title, help }) {
  return (
    <label className={styles.toggle}>
      <input
        type="checkbox"
        checked={checked}
        onChange={(e) => onChange(e.target.checked)}
      />
      <span className={styles.toggleBody}>
        <span className={styles.toggleTitle}>
          {title}
          {help && <HelpHint label={help} placement="bottom" />}
        </span>
      </span>
    </label>
  );
}

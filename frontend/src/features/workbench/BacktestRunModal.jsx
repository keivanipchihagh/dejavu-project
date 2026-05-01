import { useEffect, useMemo, useState } from 'react';
import Modal from '../../components/Modal/Modal';
import { useStrategies } from '../../context/StrategiesContext';
import { useStrategiesCatalog } from '../../context/StrategiesCatalogContext';
import { useMarket } from '../../context/MarketContext';
import { useBacktests } from '../../context/BacktestsContext';
import { cx } from '../../lib/classNames';
import { PulseIcon, BacktestIcon } from '../../icons';
import styles from './BacktestRunModal.module.css';

const DEFAULTS = {
  capital: 10000,
  commissionPct: 0.1,
  slippagePct: 0.05,
  riskPerTrade: 1,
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
  const { summaries: stratSummaries, ensureSummaries: ensureStratSummaries, getSummary } = useStrategiesCatalog();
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
  const [capital, setCapital] = useState(DEFAULTS.capital);
  const [commissionPct, setCommissionPct] = useState(DEFAULTS.commissionPct);
  const [slippagePct, setSlippagePct] = useState(DEFAULTS.slippagePct);
  const [riskPerTrade, setRiskPerTrade] = useState(DEFAULTS.riskPerTrade);

  // Each time the modal re-opens, snap selections back to the chart's
  // current view. Users editing the modal can still override.
  useEffect(() => {
    if (!open) return;
    setStrategyId(strategyOptions[0]?.id ?? null);
    setBrokerId(activeBroker?.id ?? null);
    setMarketId(activeMarket?.id ?? null);
    setTimeframeId(activeTimeframe?.id ?? null);
  }, [open, strategyOptions, activeBroker?.id, activeMarket?.id, activeTimeframe?.id]);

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

  const onRun = async () => {
    if (!ready || runPending) return;
    const sum = getSummary(strategyId);
    try {
      await runBacktest({
        strategyId,
        strategyAcronym: sum?.acronym,
        strategyName: sum?.name,
        capital: Number(capital) || 0,
        commissionPct: Number(commissionPct) || 0,
        slippagePct: Number(slippagePct) || 0,
        riskPerTrade: Number(riskPerTrade) || 0,
        broker,
        market,
        timeframe,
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
      </section>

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
      </section>

      <section className={styles.section}>
        <header className={styles.sectionHeader}>Parameters</header>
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
          />
          <NumField
            label="Risk per trade"
            unit="× equity"
            value={riskPerTrade}
            onChange={setRiskPerTrade}
            step="0.1"
          />
        </div>
      </section>
    </Modal>
  );
}

function NumField({ label, unit, value, onChange, step }) {
  return (
    <label className={styles.field}>
      <span className={styles.fieldLabel}>{label}</span>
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

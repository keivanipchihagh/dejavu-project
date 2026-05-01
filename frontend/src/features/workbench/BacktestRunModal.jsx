import { useEffect, useMemo, useState } from 'react';
import Modal from '../../components/Modal/Modal';
import { useStrategies } from '../../context/StrategiesContext';
import { useStrategiesCatalog } from '../../context/StrategiesCatalogContext';
import { useMarket } from '../../context/MarketContext';
import { useBacktests } from '../../context/BacktestsContext';
import { cx } from '../../lib/classNames';
import { PulseIcon } from '../../icons';
import styles from './BacktestRunModal.module.css';

const DEFAULTS = {
  capital: 10000,
  commissionPct: 0.1,
  slippagePct: 0.05,
  riskPerTrade: 1,
};

/**
 * Lightweight run-config modal. Strategy picker defaults to the first
 * applied strategy on the chart (so "Run" is one click in the common
 * case); falls back to the first one in the catalog.
 */
export default function BacktestRunModal({ open, onClose }) {
  const { applied: appliedStrategies } = useStrategies();
  const { summaries: stratSummaries, ensureSummaries: ensureStratSummaries, getSummary } = useStrategiesCatalog();
  const { broker, market, timeframe } = useMarket();
  const { runBacktest } = useBacktests();

  // Make sure we have the strategies list when the modal opens.
  useEffect(() => {
    if (open) ensureStratSummaries().catch(() => {});
  }, [open, ensureStratSummaries]);

  // Build the strategy options: applied first (so the user usually
  // picks something they already have on the chart), then anything
  // else in the catalog.
  const options = useMemo(() => {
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

  const [strategyId, setStrategyId] = useState(options[0]?.id ?? null);
  const [capital, setCapital] = useState(DEFAULTS.capital);
  const [commissionPct, setCommissionPct] = useState(DEFAULTS.commissionPct);
  const [slippagePct, setSlippagePct] = useState(DEFAULTS.slippagePct);
  const [riskPerTrade, setRiskPerTrade] = useState(DEFAULTS.riskPerTrade);

  // When the modal re-opens, snap the strategy back to whatever's first
  // in the option list (= top applied, if any).
  useEffect(() => {
    if (open) setStrategyId(options[0]?.id ?? null);
  }, [open, options]);

  const onRun = () => {
    if (!strategyId) return;
    const sum = getSummary(strategyId);
    runBacktest({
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
  };

  return (
    <Modal
      open={open}
      onClose={onClose}
      title="Run backtest"
      width={520}
      footer={(
        <>
          <button className={styles.btn} onClick={onClose}>Cancel</button>
          <button
            className={cx(styles.btn, styles.btnPrimary)}
            onClick={onRun}
            disabled={!strategyId}
          >
            <PulseIcon size={12} />
            Run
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
          {options.map((o) => (
            <option key={o.id} value={o.id}>
              {o.applied ? '★ ' : ''}{o.label}
            </option>
          ))}
        </select>
      </section>

      <section className={styles.section}>
        <header className={styles.sectionHeader}>Market</header>
        <div className={styles.marketRow}>
          <span className={styles.marketChip}>{broker.name}</span>
          <span className={cx(styles.marketChip, 'mono')}>{market.pair}</span>
          <span className={cx(styles.marketChip, 'mono')}>{timeframe?.acronym?.toUpperCase()}</span>
          <span className={styles.marketHint}>matches the active chart</span>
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

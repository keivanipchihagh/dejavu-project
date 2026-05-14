import { useMemo, useState } from 'react';
import { BacktestIcon, PulseIcon } from '../../icons';
import { useOptimizations } from '../../context/OptimizationsContext';
import { cx } from '../../lib/classNames';
import { formatNumber, formatPercent, humanizeIdentifier } from '../../lib/format';
import OptimizationRunModal from './OptimizationRunModal';
import OptimizationHistoryModal from './OptimizationHistoryModal';
import tab from './BacktestTab.module.css';
import styles from './OptimizationTab.module.css';

const fmtMoney = (n) => {
  const sign = n < 0 ? '-' : '';
  return `${sign}$${formatNumber(Math.abs(n), 2)}`;
};

/**
 * Optimization tab. Toolbar mirrors BacktestTab. Body is a results
 * table when a run is selected: one row per parameter combination
 * sorted by total return, with the top row highlighted. Empty state
 * shows until the user runs or selects a past optimization.
 */
export default function OptimizationTab() {
  const { current } = useOptimizations();
  const [runOpen, setRunOpen] = useState(false);
  const [historyOpen, setHistoryOpen] = useState(false);

  return (
    <div className={tab.tab}>
      <header className={tab.toolbar}>
        <div className={tab.toolbarLeft}>
          {current ? (
            <span className={tab.currentMeta}>
              <span className={tab.currentTag}>OPT</span>
              <span className={tab.currentName}>{current.strategy.acronym}</span>
              <span className={tab.currentSep}>·</span>
              <span className={tab.currentSymbol}>
                {current.config.broker?.name} · {current.config.market?.pair}
              </span>
              <span className={tab.currentSep}>·</span>
              <span className="mono">{current.config.timeframe?.acronym?.toUpperCase()}</span>
              <span className={tab.currentSep}>·</span>
              <span className="mono">{current.totalCombinations} combos</span>
              {current.best && (
                <>
                  <span className={tab.currentSep}>·</span>
                  <span className="mono">best {formatPercent(current.best.metrics.totalReturn, 2)}</span>
                </>
              )}
            </span>
          ) : (
            <span className={tab.empty}>No optimization yet — run one to populate this tab.</span>
          )}
        </div>
        <div className={tab.toolbarRight}>
          <button className={tab.historyBtn} onClick={() => setHistoryOpen(true)}>
            History
          </button>
          <button className={cx(tab.runBtn)} onClick={() => setRunOpen(true)}>
            <PulseIcon size={12} />
            Run optimization
          </button>
        </div>
      </header>

      {current
        ? <ResultsTable optimization={current} />
        : <EmptyState onRun={() => setRunOpen(true)} />}

      <OptimizationRunModal     open={runOpen}     onClose={() => setRunOpen(false)} />
      <OptimizationHistoryModal open={historyOpen} onClose={() => setHistoryOpen(false)} />
    </div>
  );
}

/**
 * One row per child backtest, sorted by total return descending. The
 * parameter column shows the per-combo strategy params so it's obvious
 * which configuration produced which result.
 */
function ResultsTable({ optimization }) {
  const bestId = optimization.best?.id ?? null;

  // Derive the parameter names from the first child backtest. We display
  // them in column form so users can scan a single column for any param.
  const { rows, paramNames } = useMemo(() => {
    const sorted = [...optimization.backtests].sort(
      (a, b) => b.metrics.totalReturn - a.metrics.totalReturn,
    );
    const names = collectParamNames(sorted);
    return { rows: sorted, paramNames: names };
  }, [optimization.backtests]);

  if (!rows.length) {
    return <div className={styles.bodyEmpty}>No child backtests in this optimization.</div>;
  }

  return (
    <div className={styles.body}>
      <div className={styles.tableWrap}>
        <div
          className={cx(styles.row, styles.rowHead)}
          style={{ gridTemplateColumns: gridTemplate(paramNames.length) }}
        >
          <span className={styles.numCell}>#</span>
          {paramNames.map((n) => (
            <span key={n} className={styles.paramHead}>{humanizeIdentifier(n)}</span>
          ))}
          <span aria-hidden="true" />
          <span className={styles.tdNum}>Return</span>
          <span className={styles.tdNum}>PnL</span>
          <span className={styles.tdNum}>Trades</span>
          <span className={styles.tdNum}>Win</span>
          <span className={styles.tdNum}>DD</span>
        </div>
        {rows.map((bt, i) => {
          const isBest = bt.id === bestId;
          const positive = bt.metrics.totalReturn >= 0;
          const params = paramMap(bt);
          return (
            <div
              key={bt.id}
              className={cx(styles.row, styles.rowBody, isBest && styles.rowBest)}
              style={{ gridTemplateColumns: gridTemplate(paramNames.length) }}
            >
              <span className={cx(styles.numCell, styles.muted)}>{i + 1}</span>
              {paramNames.map((n) => (
                <span key={n} className={cx(styles.paramCell, 'mono')}>
                  {formatParam(params[n])}
                </span>
              ))}
              <span aria-hidden="true" />
              <span className={cx(styles.tdNum, 'mono', positive ? styles.up : styles.down)}>
                {formatPercent(bt.metrics.totalReturn, 2)}
              </span>
              <span className={cx(styles.tdNum, 'mono', positive ? styles.up : styles.down)}>
                {fmtMoney(bt.metrics.totalPnl)}
              </span>
              <span className={cx(styles.tdNum, 'mono', styles.muted)}>
                {bt.metrics.totalTrades}
              </span>
              <span className={cx(styles.tdNum, 'mono', styles.muted)}>
                {(bt.metrics.winRate * 100).toFixed(1)}%
              </span>
              <span className={cx(styles.tdNum, 'mono', styles.down)}>
                -{bt.metrics.maxDrawdown.toFixed(2)}%
              </span>
            </div>
          );
        })}
      </div>
    </div>
  );
}

function EmptyState({ onRun }) {
  return (
    <div className={tab.emptyState}>
      <BacktestIcon size={28} />
      <p className={tab.emptyTitle}>No optimization results yet</p>
      <p className={tab.emptyHint}>
        Tune a strategy against a market to find its strongest configuration.
      </p>
      <button className={tab.runBtn} onClick={onRun}>
        <PulseIcon size={12} />
        Run optimization
      </button>
    </div>
  );
}

// ─── helpers ───────────────────────────────────────────────────────────

function paramMap(bt) {
  // backtest.config carries the trading params (capital etc.), but the
  // per-strategy parameters that varied across combos sit on the raw
  // strategy.parameters list inside backtestParameters. They survived
  // normalizeBacktest because normalizeStrategy preserves them.
  const list = bt?.config?.strategyParameters ?? bt?.strategyParameters ?? null;
  if (Array.isArray(list)) {
    const out = {};
    for (const p of list) out[p.name] = p.default;
    return out;
  }
  // Fall back: rummage in raw backtest if nothing was forwarded.
  return {};
}

function collectParamNames(backtests) {
  const seen = new Set();
  const order = [];
  for (const bt of backtests) {
    const m = paramMap(bt);
    for (const k of Object.keys(m)) {
      if (!seen.has(k)) { seen.add(k); order.push(k); }
    }
  }
  return order;
}

function formatParam(v) {
  if (v == null) return '—';
  if (typeof v === 'number') {
    return Number.isInteger(v) ? String(v) : v.toFixed(2);
  }
  if (typeof v === 'boolean') return v ? 'true' : 'false';
  return String(v);
}

function gridTemplate(paramCount) {
  // Each param column is a hard 64px so the parameter section never grows
  // unbounded. The leftover space sits between the params and the metrics
  // (1fr spacer at column index `paramCount + 1`).
  const params = Array.from({ length: paramCount }, () => '64px').join(' ');
  // # · params · spacer · Return · PnL · Trades · Win · DD
  return `24px ${params} 1fr 64px 80px 44px 48px 60px`;
}

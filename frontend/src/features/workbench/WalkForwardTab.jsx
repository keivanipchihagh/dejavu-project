import { useMemo, useState } from 'react';
import { BacktestIcon, PulseIcon } from '../../icons';
import { useWalkForwards } from '../../context/WalkForwardsContext';
import { cx } from '../../lib/classNames';
import { formatNumber, formatPercent } from '../../lib/format';
import WalkForwardRunModal from './WalkForwardRunModal';
import WalkForwardHistoryModal from './WalkForwardHistoryModal';
import tab from './BacktestTab.module.css';
import styles from './OptimizationTab.module.css';

const fmtMoney = (n) => {
  const sign = n < 0 ? '-' : '';
  return `${sign}$${formatNumber(Math.abs(n), 2)}`;
};

/**
 * Walk-forward tab. Toolbar mirrors BacktestTab. Body shows a
 * per-segment results table when a run is selected: each row is one
 * segment with the IS winner params + OOS metrics. Footer row sums
 * the chained OOS performance.
 */
export default function WalkForwardTab() {
  const { current } = useWalkForwards();
  const [runOpen, setRunOpen] = useState(false);
  const [historyOpen, setHistoryOpen] = useState(false);

  return (
    <div className={tab.tab}>
      <header className={tab.toolbar}>
        <div className={tab.toolbarLeft}>
          {current ? (
            <span className={tab.currentMeta}>
              <span className={tab.currentTag}>WF</span>
              <span className={tab.currentName}>{current.strategy.acronym}</span>
              <span className={tab.currentSep}>·</span>
              <span className={tab.currentSymbol}>
                {current.config.broker?.name} · {current.config.market?.pair}
              </span>
              <span className={tab.currentSep}>·</span>
              <span className="mono">{current.config.timeframe?.acronym?.toUpperCase()}</span>
              <span className={tab.currentSep}>·</span>
              <span className="mono">{current.wfConfig.mode}</span>
              <span className={tab.currentSep}>·</span>
              <span className="mono">{current.segments.length} segments</span>
            </span>
          ) : (
            <span className={tab.empty}>No walk-forward yet — run one to populate this tab.</span>
          )}
        </div>
        <div className={tab.toolbarRight}>
          <button className={tab.historyBtn} onClick={() => setHistoryOpen(true)}>History</button>
          <button className={cx(tab.runBtn)} onClick={() => setRunOpen(true)}>
            <PulseIcon size={12} />
            Run walk-forward
          </button>
        </div>
      </header>

      {current
        ? <SegmentsTable wf={current} />
        : <EmptyState onRun={() => setRunOpen(true)} />}

      <WalkForwardRunModal     open={runOpen}     onClose={() => setRunOpen(false)} />
      <WalkForwardHistoryModal open={historyOpen} onClose={() => setHistoryOpen(false)} />
    </div>
  );
}

function SegmentsTable({ wf }) {
  const segments = wf.segments;

  // Stable column order: take param names from the first segment's
  // OOS backtest, since the same strategy parameters apply to every
  // segment.
  const paramNames = useMemo(() => {
    const seg0 = segments[0];
    if (!seg0) return [];
    const list = seg0.outOfSampleBacktest?.config?.strategyParameters ?? [];
    return list.map((p) => p.name);
  }, [segments]);

  if (!segments.length) {
    return <div className={styles.bodyEmpty}>This walk-forward has no segments.</div>;
  }

  const cumulativePnl = segments.reduce((acc, s) => acc + (s.outOfSampleBacktest?.metrics.totalPnl ?? 0), 0);
  const startCapital = segments[0]?.outOfSampleBacktest?.config?.capital ?? 0;
  const cumulativeReturn = startCapital > 0 ? cumulativePnl / startCapital : 0;
  const totalTrades = segments.reduce((acc, s) => acc + (s.outOfSampleBacktest?.metrics.totalTrades ?? 0), 0);

  return (
    <div className={styles.body}>
      <div className={styles.tableWrap}>
        <div className={cx(styles.row, styles.rowHead)} style={{ gridTemplateColumns: gridTemplate(paramNames.length) }}>
          <span className={styles.numCell}>#</span>
          <span>OOS window</span>
          {paramNames.map((n) => <span key={n} className={styles.paramHead}>{n}</span>)}
          <span aria-hidden="true" />
          <span className={styles.tdNum}>Return</span>
          <span className={styles.tdNum}>PnL</span>
          <span className={styles.tdNum}>Trades</span>
        </div>
        {segments.map((s, i) => {
          const oos = s.outOfSampleBacktest;
          const m = oos?.metrics ?? {};
          const positive = (m.totalReturn ?? 0) >= 0;
          const paramMap = paramsFromBt(oos);
          return (
            <div key={i} className={cx(styles.row, styles.rowBody)} style={{ gridTemplateColumns: gridTemplate(paramNames.length) }}>
              <span className={cx(styles.numCell, styles.muted)}>{i + 1}</span>
              <span className={cx(styles.paramCell, styles.muted)}>
                {formatTinyDate(s.oosFrom)} → {formatTinyDate(s.oosTo)}
              </span>
              {paramNames.map((n) => (
                <span key={n} className={cx(styles.paramCell, 'mono')}>{formatParam(paramMap[n])}</span>
              ))}
              <span aria-hidden="true" />
              <span className={cx(styles.tdNum, 'mono', positive ? styles.up : styles.down)}>
                {formatPercent(m.totalReturn ?? 0, 2)}
              </span>
              <span className={cx(styles.tdNum, 'mono', positive ? styles.up : styles.down)}>
                {fmtMoney(m.totalPnl ?? 0)}
              </span>
              <span className={cx(styles.tdNum, 'mono', styles.muted)}>{m.totalTrades ?? 0}</span>
            </div>
          );
        })}
        <div className={cx(styles.row, styles.rowBest)} style={{ gridTemplateColumns: gridTemplate(paramNames.length) }}>
          <span className={cx(styles.numCell)}>Σ</span>
          <span className={styles.paramCell}>Chained OOS</span>
          {paramNames.map((n) => <span key={n} />)}
          <span aria-hidden="true" />
          <span className={cx(styles.tdNum, 'mono', cumulativeReturn >= 0 ? styles.up : styles.down)}>
            {formatPercent(cumulativeReturn, 2)}
          </span>
          <span className={cx(styles.tdNum, 'mono', cumulativePnl >= 0 ? styles.up : styles.down)}>
            {fmtMoney(cumulativePnl)}
          </span>
          <span className={cx(styles.tdNum, 'mono')}>{totalTrades}</span>
        </div>
      </div>
    </div>
  );
}

function EmptyState({ onRun }) {
  return (
    <div className={tab.emptyState}>
      <BacktestIcon size={28} />
      <p className={tab.emptyTitle}>No walk-forward results yet</p>
      <p className={tab.emptyHint}>
        Validate a strategy by training and testing it on rolling windows of history.
      </p>
      <button className={tab.runBtn} onClick={onRun}>
        <PulseIcon size={12} />
        Run walk-forward
      </button>
    </div>
  );
}

function gridTemplate(paramCount) {
  const params = Array.from({ length: paramCount }, () => '64px').join(' ');
  // # · OOS window · params · spacer · Return · PnL · Trades
  return `24px 160px ${params} 1fr 80px 96px 56px`;
}

function paramsFromBt(bt) {
  const list = bt?.config?.strategyParameters ?? [];
  const out = {};
  for (const p of list) out[p.name] = p.default;
  return out;
}

function formatParam(v) {
  if (v == null) return '—';
  if (typeof v === 'number') return Number.isInteger(v) ? String(v) : v.toFixed(2);
  if (typeof v === 'boolean') return v ? 'true' : 'false';
  return String(v);
}

function formatTinyDate(ms) {
  const d = new Date(ms);
  return `${String(d.getMonth() + 1).padStart(2, '0')}/${String(d.getDate()).padStart(2, '0')}`;
}

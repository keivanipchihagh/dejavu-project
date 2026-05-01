import { useState } from 'react';
import { BacktestIcon, PulseIcon } from '../../icons';
import { useBacktests } from '../../context/BacktestsContext';
import { cx } from '../../lib/classNames';
import BacktestRunModal from './BacktestRunModal';
import BacktestHistoryModal from './BacktestHistoryModal';
import EquityCurve from './EquityCurve';
import TradesTable from './TradesTable';
import { formatNumber, formatPercent } from '../../lib/format';
import styles from './BacktestTab.module.css';

const fmtMoney = (n) => {
  const sign = n < 0 ? '-' : '';
  return `${sign}$${formatNumber(Math.abs(n), 2)}`;
};

export default function BacktestTab() {
  const { current } = useBacktests();
  const [runOpen, setRunOpen] = useState(false);
  const [historyOpen, setHistoryOpen] = useState(false);

  return (
    <div className={styles.tab}>
      {/* toolbar */}
      <header className={styles.toolbar}>
        <div className={styles.toolbarLeft}>
          {current ? (
            <span className={styles.currentMeta}>
              <span className={styles.currentTag}>RUN</span>
              <span className={styles.currentName}>{current.config.strategyAcronym}</span>
              <span className={styles.currentSep}>·</span>
              <span className={styles.currentSymbol}>
                {current.config.broker?.name} · {current.config.market?.pair}
              </span>
              <span className={styles.currentSep}>·</span>
              <span className="mono">{current.config.timeframe?.acronym?.toUpperCase()}</span>
              <span className={styles.currentSep}>·</span>
              <span className="mono">{fmtMoney(current.config.capital)} init</span>
            </span>
          ) : (
            <span className={styles.empty}>No backtest yet — run one to populate this tab.</span>
          )}
        </div>
        <div className={styles.toolbarRight}>
          <button className={styles.historyBtn} onClick={() => setHistoryOpen(true)}>
            History
          </button>
          <button className={cx(styles.runBtn)} onClick={() => setRunOpen(true)}>
            <PulseIcon size={12} />
            Run backtest
          </button>
        </div>
      </header>

      {/* body */}
      {current ? (
        <BacktestBody result={current} />
      ) : (
        <EmptyState onRun={() => setRunOpen(true)} />
      )}

      <BacktestRunModal open={runOpen} onClose={() => setRunOpen(false)} />
      <BacktestHistoryModal open={historyOpen} onClose={() => setHistoryOpen(false)} />
    </div>
  );
}

function BacktestBody({ result }) {
  const m = result.metrics;
  const profitOk = m.totalPnl >= 0;
  return (
    <div className={styles.body}>
      <section className={styles.metrics}>
        <Metric label="Total return" value={formatPercent(m.totalReturn, 2)} tone={profitOk ? 'up' : 'down'} primary />
        <Metric label="Total PnL"    value={fmtMoney(m.totalPnl)} tone={profitOk ? 'up' : 'down'} />
        <Metric label="Trades"       value={m.totalTrades} />
        <Metric label="Win rate"     value={`${(m.winRate * 100).toFixed(1)}%`} />
        <Metric label="Profit factor" value={Number.isFinite(m.profitFactor) ? m.profitFactor.toFixed(2) : '∞'} />
        <Metric label="Max drawdown" value={`-${m.maxDrawdown.toFixed(2)}%`} tone="down" />
        <Metric label="Avg trade"    value={fmtMoney(m.avgTradePnl)} tone={m.avgTradePnl >= 0 ? 'up' : 'down'} />
        <Metric label="Largest win"  value={fmtMoney(m.largestWin)} tone="up" />
        <Metric label="Largest loss" value={fmtMoney(m.largestLoss)} tone="down" />
      </section>

      <div className={styles.split}>
        <section className={styles.equityWrap}>
          <header className={styles.subHeader}>Equity curve</header>
          <EquityCurve equity={result.equity} />
        </section>

        <section className={styles.tableWrap}>
          <header className={styles.subHeader}>
            Trades <span className={styles.tradeCount}>{result.trades.length}</span>
          </header>
          <TradesTable trades={result.trades} symbolPrecision={2} />
        </section>
      </div>
    </div>
  );
}

function Metric({ label, value, tone, primary }) {
  return (
    <div className={cx(styles.metric, primary && styles.metricPrimary)}>
      <span className={styles.metricLabel}>{label}</span>
      <span className={cx(styles.metricValue, tone === 'up' && styles.up, tone === 'down' && styles.down)}>
        {value}
      </span>
    </div>
  );
}

function EmptyState({ onRun }) {
  return (
    <div className={styles.emptyState}>
      <BacktestIcon size={28} />
      <p className={styles.emptyTitle}>No backtest results yet</p>
      <p className={styles.emptyHint}>
        Apply a strategy to the chart, then run a backtest to see metrics, equity curve and trade-by-trade breakdown here.
      </p>
      <button className={styles.runBtn} onClick={onRun}>
        <PulseIcon size={12} />
        Run backtest
      </button>
    </div>
  );
}

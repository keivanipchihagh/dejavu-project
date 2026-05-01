import { useEffect, useMemo } from 'react';
import Modal from '../../components/Modal/Modal';
import { useBacktests } from '../../context/BacktestsContext';
import { useMarket } from '../../context/MarketContext';
import { CloseIcon } from '../../icons';
import { cx } from '../../lib/classNames';
import { formatNumber, formatPercent, formatRelativeTime } from '../../lib/format';
import styles from './BacktestHistoryModal.module.css';

const fmtMoney = (n) => {
  const sign = n < 0 ? '-' : '';
  return `${sign}$${formatNumber(Math.abs(n), 2)}`;
};

/**
 * Past backtest runs. Opening the modal triggers a refresh of the
 * server-persisted history (artemis /backtests/list); session-local
 * mock runs sit on top so they don't get lost during this session.
 *
 * Clicking a row loads that run into the workbench and closes the
 * modal. The trash icon either removes a session run from memory
 * (local) or sends a DELETE to the backend (remote). Failures surface
 * as a toast.
 *
 * The proto's BacktestParameters doesn't carry broker/market/timeframe,
 * so the modal merges the active chart's selection in here as a
 * display-only fallback. (See docs/loose-ends.md item #5.)
 */
export default function BacktestHistoryModal({ open, onClose }) {
  const {
    localRuns,
    remoteRuns,
    currentId,
    selectRun,
    removeLocalRun,
    deleteRemoteRun,
    refreshRemoteHistory,
    remoteLoading,
  } = useBacktests();
  const { broker, market, timeframe } = useMarket();

  useEffect(() => {
    if (open) refreshRemoteHistory();
  }, [open, refreshRemoteHistory]);

  // Merge the active chart's broker/market/timeframe into remote rows
  // for display. Locally-run rows already carry their own snapshot.
  const rows = useMemo(() => {
    const fallback = {
      broker: broker ? { id: broker.id, name: broker.name } : null,
      market: market
        ? { id: market.id, symbol: market.symbol, base: market.base, pair: market.pair }
        : null,
      timeframe: timeframe
        ? { id: timeframe.id, acronym: timeframe.acronym, name: timeframe.name }
        : null,
    };
    const filledRemote = remoteRuns.map((r) => ({
      ...r,
      config: {
        ...r.config,
        broker: r.config.broker ?? fallback.broker,
        market: r.config.market ?? fallback.market,
        timeframe: r.config.timeframe ?? fallback.timeframe,
      },
    }));
    return [...localRuns, ...filledRemote];
  }, [localRuns, remoteRuns, broker, market, timeframe]);

  return (
    <Modal open={open} onClose={onClose} title="Backtest history" width={880}>
      {rows.length === 0 ? (
        <div className={styles.empty}>
          {remoteLoading
            ? 'Loading past runs…'
            : 'No past runs yet. Run a backtest to populate this list.'}
        </div>
      ) : (
        <div className={styles.tableWrap}>
          <div className={cx(styles.row, styles.rowHead)}>
            <span className={styles.numCell}>#</span>
            <span>Strategy</span>
            <span>Market</span>
            <span className={styles.tdNum}>Capital</span>
            <span className={styles.tdNum}>Return</span>
            <span className={styles.tdNum}>Trades</span>
            <span className={styles.tdNum}>Win&nbsp;rate</span>
            <span>When</span>
            <span aria-hidden="true" />
          </div>
          {rows.map((r, i) => {
            const isCurrent = r.id === currentId;
            const positive = r.metrics.totalReturn >= 0;
            const isLocal = r.source !== 'remote';
            return (
              <div
                key={r.id}
                role="button"
                tabIndex={0}
                className={cx(styles.row, styles.rowBody, isCurrent && styles.rowActive)}
                onClick={() => { selectRun(r.id); onClose(); }}
                onKeyDown={(e) => {
                  if (e.key === 'Enter' || e.key === ' ') {
                    e.preventDefault();
                    selectRun(r.id);
                    onClose();
                  }
                }}
              >
                <span className={cx(styles.numCell, styles.muted)}>{i + 1}</span>
                <span className={styles.strategyCell}>
                  <span className={styles.strategyAcronym}>
                    {r.config.strategyAcronym}
                    {isLocal && <span className={styles.localTag}>session</span>}
                  </span>
                  <span className={styles.strategyName}>{r.config.strategyName}</span>
                </span>
                <span className={styles.market}>
                  <span className={styles.marketBroker}>
                    {r.config.broker?.name ?? '—'}
                  </span>
                  <span className={cx(styles.marketSymbol, 'mono')}>
                    {r.config.market?.pair ?? '—'}
                  </span>
                  <span className={styles.marketInterval}>
                    {r.config.timeframe?.acronym?.toUpperCase() ?? '—'}
                  </span>
                </span>
                <span className={cx(styles.tdNum, 'mono', styles.muted)}>
                  {fmtMoney(r.config.capital)}
                </span>
                <span className={cx(styles.tdNum, 'mono', positive ? styles.up : styles.down)}>
                  {formatPercent(r.metrics.totalReturn, 2)}
                </span>
                <span className={cx(styles.tdNum, 'mono', styles.muted)}>
                  {r.metrics.totalTrades}
                </span>
                <span className={cx(styles.tdNum, 'mono', styles.muted)}>
                  {(r.metrics.winRate * 100).toFixed(1)}%
                </span>
                <span className={styles.muted}>{formatRelativeTime(r.createdAt)}</span>
                <button
                  className={styles.removeBtn}
                  onClick={(e) => {
                    e.stopPropagation();
                    if (isLocal) removeLocalRun(r.id);
                    else deleteRemoteRun(r.id).catch(() => { /* toast in context */ });
                  }}
                  aria-label={isLocal ? 'Remove session run' : 'Delete backtest'}
                  title={isLocal ? 'Remove from session' : 'Delete from server'}
                >
                  <CloseIcon size={11} />
                </button>
              </div>
            );
          })}
        </div>
      )}
    </Modal>
  );
}

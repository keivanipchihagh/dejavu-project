import { useEffect, useMemo } from 'react';
import Modal from '../../components/Modal/Modal';
import { useOptimizations } from '../../context/OptimizationsContext';
import { TrashIcon, BacktestIcon } from '../../icons';
import { cx } from '../../lib/classNames';
import { formatPercent, formatRelativeTime } from '../../lib/format';
import shared from './BacktestHistoryModal.module.css';
import styles from './OptimizationHistoryModal.module.css';

/**
 * Past optimization runs. Each row summarizes a grid-search: strategy,
 * market, total combinations tested, and the best total-return seen
 * across all child backtests. Clicking selects the run; trash deletes.
 */
export default function OptimizationHistoryModal({ open, onClose }) {
  const {
    pendingRuns,
    remoteRuns,
    currentId,
    selectRun,
    deleteRemoteRun,
    refreshRemoteHistory,
    remoteLoading,
  } = useOptimizations();

  useEffect(() => {
    if (open) refreshRemoteHistory();
  }, [open, refreshRemoteHistory]);

  const rows = useMemo(
    () => [...pendingRuns, ...remoteRuns],
    [pendingRuns, remoteRuns],
  );

  return (
    <Modal open={open} onClose={onClose} title="Optimization history" icon={<BacktestIcon size={16} />} size="lg">
      {rows.length === 0 ? (
        <div className={shared.empty}>
          {remoteLoading
            ? 'Loading past runs…'
            : 'No past optimizations yet. Run one to populate this list.'}
        </div>
      ) : (
        <div className={shared.tableWrap}>
          <div className={cx(styles.row, shared.rowHead)}>
            <span className={shared.numCell}>#</span>
            <span>Strategy</span>
            <span>Market</span>
            <span className={shared.tdNum}>Combos</span>
            <span className={shared.tdNum}>Best&nbsp;return</span>
            <span>When</span>
            <span aria-hidden="true" />
          </div>
          {rows.map((r, i) => {
            const isCurrent = r.id === currentId;
            const bestReturn = r.best?.metrics.totalReturn ?? 0;
            const positive = bestReturn >= 0;
            return (
              <div
                key={r.id}
                role="button"
                tabIndex={0}
                className={cx(styles.row, shared.rowBody, isCurrent && shared.rowActive)}
                onClick={() => { selectRun(r.id); onClose(); }}
                onKeyDown={(e) => {
                  if (e.key === 'Enter' || e.key === ' ') {
                    e.preventDefault();
                    selectRun(r.id);
                    onClose();
                  }
                }}
              >
                <span className={cx(shared.numCell, shared.muted)}>{i + 1}</span>
                <span className={shared.strategyCell}>
                  <span className={shared.strategyAcronym}>{r.strategy.acronym}</span>
                  <span className={shared.strategyName}>{r.strategy.name}</span>
                </span>
                <span className={shared.market}>
                  <span className={shared.marketBroker}>
                    {r.config.broker?.name ?? '—'}
                  </span>
                  <span className={cx(shared.marketSymbol, 'mono')}>
                    {r.config.market?.pair ?? '—'}
                  </span>
                  <span className={shared.marketInterval}>
                    {r.config.timeframe?.acronym?.toUpperCase() ?? '—'}
                  </span>
                </span>
                <span className={cx(shared.tdNum, 'mono', shared.muted)}>
                  {r.totalCombinations}
                </span>
                <span className={cx(shared.tdNum, 'mono', positive ? shared.up : shared.down)}>
                  {r.best ? formatPercent(bestReturn, 2) : '—'}
                </span>
                <span className={shared.muted}>{formatRelativeTime(r.createdAt)}</span>
                <button
                  className={shared.removeBtn}
                  onClick={(e) => {
                    e.stopPropagation();
                    deleteRemoteRun(r.id).catch(() => {});
                  }}
                  aria-label="Delete optimization"
                  title="Delete optimization"
                >
                  <TrashIcon size={13} />
                </button>
              </div>
            );
          })}
        </div>
      )}
    </Modal>
  );
}

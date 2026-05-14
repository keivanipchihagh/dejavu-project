import { useEffect, useMemo } from 'react';
import Modal from '../../components/Modal/Modal';
import { useWalkForwards } from '../../context/WalkForwardsContext';
import { TrashIcon, BacktestIcon } from '../../icons';
import { cx } from '../../lib/classNames';
import { formatRelativeTime } from '../../lib/format';
import shared from './BacktestHistoryModal.module.css';
import styles from './OptimizationHistoryModal.module.css';

// Each walk-forward row collapses the run to: strategy · market ·
// mode · segment count · when. Per-segment drill-down lives in the
// tab's results table — the history modal is just a chooser.
export default function WalkForwardHistoryModal({ open, onClose }) {
  const {
    pendingRuns,
    remoteRuns,
    currentId,
    selectRun,
    deleteRemoteRun,
    ensureRemoteHistory,
    remoteLoading,
  } = useWalkForwards();

  useEffect(() => { if (open) ensureRemoteHistory(); }, [open, ensureRemoteHistory]);

  const rows = useMemo(() => [...pendingRuns, ...remoteRuns], [pendingRuns, remoteRuns]);

  return (
    <Modal open={open} onClose={onClose} title="Walk-forward history" icon={<BacktestIcon size={16} />} size="lg">
      {rows.length === 0 ? (
        <div className={shared.empty}>
          {remoteLoading ? 'Loading past runs…' : 'No walk-forward runs yet. Run one to populate this list.'}
        </div>
      ) : (
        <div className={shared.tableWrap}>
          <div className={cx(styles.row, shared.rowHead)}>
            <span className={shared.numCell}>#</span>
            <span>Strategy</span>
            <span>Market</span>
            <span className={shared.tdNum}>Mode</span>
            <span className={shared.tdNum}>Segments</span>
            <span>When</span>
            <span aria-hidden="true" />
          </div>
          {rows.map((r, i) => {
            const isCurrent = r.id === currentId;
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
                  <span className={shared.marketBroker}>{r.config.broker?.name ?? '—'}</span>
                  <span className={cx(shared.marketSymbol, 'mono')}>{r.config.market?.pair ?? '—'}</span>
                  <span className={shared.marketInterval}>{r.config.timeframe?.acronym?.toUpperCase() ?? '—'}</span>
                </span>
                <span className={cx(shared.tdNum, shared.muted)}>{r.wfConfig.mode}</span>
                <span className={cx(shared.tdNum, 'mono', shared.muted)}>{r.segments.length}</span>
                <span className={shared.muted}>{formatRelativeTime(r.createdAt)}</span>
                <button
                  className={shared.removeBtn}
                  onClick={(e) => {
                    e.stopPropagation();
                    deleteRemoteRun(r.id).catch(() => {});
                  }}
                  aria-label="Delete walk-forward"
                  title="Delete walk-forward"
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

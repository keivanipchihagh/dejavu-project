import { useMemo } from 'react';
import Dropdown from '../../components/Dropdown/Dropdown';
import { ChevronDownIcon, CheckIcon } from '../../icons';
import { useMarket } from '../../context/MarketContext';
import { cx } from '../../lib/classNames';
import styles from './TimeframeSwitcher.module.css';

export default function TimeframeSwitcher() {
  const { timeframes, timeframeId, timeframe, setTimeframeId, mode } = useMarket();
  const locked = mode === 'replay';

  const grouped = useMemo(() => {
    const map = new Map();
    for (const t of timeframes) {
      const group = t.group || 'Other';
      if (!map.has(group)) map.set(group, []);
      map.get(group).push(t);
    }
    return [...map.entries()];
  }, [timeframes]);

  return (
    <Dropdown
      width={200}
      renderTrigger={({ open, toggle, ref }) => (
        <button
          ref={ref}
          onClick={toggle}
          disabled={locked}
          className={cx(styles.trigger, open && styles.triggerOpen, locked && styles.triggerLocked)}
          aria-haspopup="menu"
          aria-expanded={open}
          title={locked ? 'Locked while viewing a backtest. Resume live to change the timeframe.' : undefined}
        >
          <span className={styles.tfLabel}>{timeframe?.acronym?.toUpperCase() ?? '—'}</span>
          <ChevronDownIcon size={12} className={styles.chevron} />
        </button>
      )}
    >
      {(close) => (
        <div className={styles.menu}>
          {grouped.map(([group, items]) => (
            <div key={group} className={styles.group}>
              <div className={styles.groupHeader}>{group}</div>
              <ul className={styles.list}>
                {items.map((t) => {
                  const active = t.id === timeframeId;
                  return (
                    <li key={t.id}>
                      <button
                        className={cx(styles.row, active && styles.rowActive)}
                        onClick={() => { setTimeframeId(t.id); close(); }}
                      >
                        <span className={styles.rowId}>{t.acronym.toUpperCase()}</span>
                        <span className={styles.rowName}>{t.name}</span>
                        {active && <CheckIcon size={12} className={styles.check} />}
                      </button>
                    </li>
                  );
                })}
              </ul>
            </div>
          ))}
        </div>
      )}
    </Dropdown>
  );
}

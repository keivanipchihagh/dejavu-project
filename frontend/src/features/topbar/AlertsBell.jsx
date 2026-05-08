import { Link } from 'react-router-dom';
import Dropdown from '../../components/Dropdown/Dropdown';
import Tooltip from '../../components/Tooltip/Tooltip';
import { BellIcon } from '../../icons';
import { useAlerts, BELL_RECENT_LIMIT } from '../../context/AlertsContext';
import { formatRelativeTime, formatPrice, pickPrecision } from '../../lib/format';
import { cx } from '../../lib/classNames';
import styles from './AlertsBell.module.css';

export default function AlertsBell() {
  const { history, unreadCount, markAllRead, openAlert } = useAlerts();

  return (
    <Dropdown
      align="right"
      width={340}
      renderTrigger={({ open, toggle, ref }) => (
        <Tooltip label="Alerts" placement="bottom">
          <button
            ref={ref}
            onClick={() => { toggle(); if (!open) markAllRead(); }}
            className={cx(styles.btn, unreadCount > 0 && styles.hasUnread)}
            aria-label="Alerts"
          >
            <BellIcon size={16} />
            {unreadCount > 0 && <span className={styles.dot} aria-hidden="true" />}
          </button>
        </Tooltip>
      )}
    >
      {(close) => (
        <>
          <div className={styles.menuHeader}>
            <span className={styles.menuTitle}>Recent alerts</span>
            <span className={styles.menuCount}>{Math.min(history.length, BELL_RECENT_LIMIT)}</span>
          </div>
          {history.length === 0 ? (
            <div className={styles.empty}>No alerts yet. They will appear here in real-time.</div>
          ) : (
            <ul className={styles.list}>
              {history.slice(0, BELL_RECENT_LIMIT).map((a) => (
                <li key={a.id}>
                  <button
                    type="button"
                    className={styles.item}
                    onClick={() => { openAlert(a); close(); }}
                  >
                    <span className={cx(styles.sideTag, a.side === 'BUY' ? styles.buy : styles.sell)}>
                      {a.side}
                    </span>
                    <div className={styles.itemMain}>
                      <div className={styles.itemTop}>
                        <span className={styles.strategyName}>{a.strategy.acronym}</span>
                        <span className={styles.symbolName}>{a.market.pair}</span>
                        <span className={styles.brokerTag}>{a.broker.name}</span>
                      </div>
                      <div className={styles.itemBottom}>
                        <span className="mono">{formatPrice(a.price, { precision: pickPrecision(a.price) })} USDT</span>
                        <span className={styles.time}>{formatRelativeTime(a.timestamp)}</span>
                      </div>
                    </div>
                  </button>
                </li>
              ))}
            </ul>
          )}
          <div className={styles.menuFooter}>
            <Link to="/alerts" className={styles.viewAll} onClick={close}>
              View all
            </Link>
          </div>
        </>
      )}
    </Dropdown>
  );
}

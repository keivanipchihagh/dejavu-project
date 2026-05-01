import { useEffect, useRef, useState } from 'react';
import { CloseIcon } from '../../icons';
import { formatPrice, pickPrecision } from '../../lib/format';
import { cx } from '../../lib/classNames';
import styles from './AlertCard.module.css';

/**
 * Compact alert toast.
 *  - Auto-dismisses after `ttlMs`. Timer bar drains across the bottom.
 *  - Hover pauses the timer.
 *  - Click opens the full detail modal via `onOpen`.
 *  - The "×" button dismisses without opening.
 *
 * Body is intentionally one row: SIDE • strategy • symbol • price.
 * The full reason / candle / indicator state lives in the detail modal.
 */
export default function AlertCard({ alert, ttlMs, onDismiss, onOpen }) {
  const [paused, setPaused] = useState(false);
  const startedAtRef = useRef(Date.now());
  const elapsedRef = useRef(0);

  // Read onDismiss through a ref so the timer effect doesn't depend on
  // its identity. Parent (AlertsStack) creates a new arrow function for
  // onDismiss on every render — without this ref, every parent re-render
  // (e.g. when another alert arrives or is dismissed) would restart this
  // card's timer from scratch, so cards never auto-dismissed in a stack.
  const onDismissRef = useRef(onDismiss);
  onDismissRef.current = onDismiss;

  useEffect(() => {
    if (paused) {
      elapsedRef.current += Date.now() - startedAtRef.current;
      return undefined;
    }
    startedAtRef.current = Date.now();
    const remaining = Math.max(ttlMs - elapsedRef.current, 0);
    const id = setTimeout(() => onDismissRef.current(), remaining);
    return () => clearTimeout(id);
  }, [paused, ttlMs]);

  const isBuy = alert.side === 'BUY';
  const precision = pickPrecision(alert.price);

  return (
    <div
      className={cx(styles.card, isBuy ? styles.buy : styles.sell)}
      onMouseEnter={() => setPaused(true)}
      onMouseLeave={() => setPaused(false)}
      onClick={onOpen}
      role="button"
      tabIndex={0}
      onKeyDown={(e) => { if (e.key === 'Enter') onOpen(); }}
    >
      <span className={styles.sideTag}>{alert.side}</span>
      <span className={styles.strategy} title={alert.strategy.name}>
        {alert.strategy.acronym}
      </span>
      <span className={cx(styles.symbol, 'mono')}>{alert.market.pair}</span>
      <span className={cx(styles.price, 'mono')}>
        {formatPrice(alert.price, { precision })}
      </span>
      <button
        className={styles.closeBtn}
        onClick={(e) => { e.stopPropagation(); onDismiss(); }}
        aria-label="Dismiss"
      >
        <CloseIcon size={11} />
      </button>

      <span
        className={styles.timer}
        style={{
          animationDuration: `${ttlMs}ms`,
          animationPlayState: paused ? 'paused' : 'running',
        }}
        aria-hidden="true"
      />
    </div>
  );
}

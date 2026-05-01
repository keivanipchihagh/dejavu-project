import { useEffect, useRef, useState } from 'react';
import { useMarket } from '../../context/MarketContext';
import { formatPrice, formatPercent, pickPrecision } from '../../lib/format';
import { cx } from '../../lib/classNames';
import { TrendUpIcon, TrendDownIcon } from '../../icons';
import styles from './PriceDisplay.module.css';

/**
 * Live-ish price + percent change vs `prevPrice`. The price flashes
 * green/red briefly when it ticks, to mirror what trading desks expect.
 */
export default function PriceDisplay() {
  const { price, prevPrice, market } = useMarket();
  // We still gate on market presence so we don't render zeros while
  // the broker/market list is loading.
  const lastShown = useRef(price);
  const [flash, setFlash] = useState(null); // 'up' | 'down' | null

  useEffect(() => {
    const last = lastShown.current;
    if (price > last) setFlash('up');
    else if (price < last) setFlash('down');
    lastShown.current = price;

    if (flash !== null) {
      const t = setTimeout(() => setFlash(null), 320);
      return () => clearTimeout(t);
    }
    return undefined;
  }, [price]); // eslint-disable-line react-hooks/exhaustive-deps

  // Until brokers/markets finish loading, market is null.
  if (!market) return null;

  const change = prevPrice ? ((price - prevPrice) / prevPrice) * 100 : 0;
  const isUp = change >= 0;
  const precision = pickPrecision(price || prevPrice || 1);

  return (
    <div className={styles.wrap}>
      <span
        className={cx(
          styles.price,
          'mono',
          flash === 'up' && styles.flashUp,
          flash === 'down' && styles.flashDown,
        )}
      >
        {formatPrice(price, { precision })} USDT
      </span>
      <span
        className={cx(
          styles.change,
          'mono',
          isUp ? styles.changeUp : styles.changeDown,
        )}
      >
        {isUp
          ? <TrendUpIcon size={11} />
          : <TrendDownIcon size={11} />}
        {formatPercent(change, 2)}
      </span>
    </div>
  );
}

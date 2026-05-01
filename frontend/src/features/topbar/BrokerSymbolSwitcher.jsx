import { useMemo } from 'react';
import Dropdown from '../../components/Dropdown/Dropdown';
import { ChevronDownIcon, CheckIcon } from '../../icons';
import { useMarket } from '../../context/MarketContext';
import { formatPrice, pickPrecision } from '../../lib/format';
import { mockStartingPrice } from '../../mocks/syntheticPrice';
import { cx } from '../../lib/classNames';
import styles from './BrokerSymbolSwitcher.module.css';

/**
 * Single dropdown grouping all (broker, market) pairs. Each row shows the
 * market pair (e.g. "BTC/USDT") and a small price preview, grouped by broker.
 *
 * Brokers and markets come from the API via MarketContext. Markets carry
 * `brokerId`; we group by joining against `brokerById` for the heading.
 */
export default function BrokerSymbolSwitcher() {
  const {
    brokers,
    brokerById,
    markets,
    broker,
    market,
    brokerId,
    marketId,
    selectBrokerMarket,
    mode,
  } = useMarket();
  const locked = mode === 'replay';

  // Group markets by broker, preserving the broker order from the API.
  const groups = useMemo(() => {
    const byBroker = new Map();
    for (const b of brokers) byBroker.set(b.id, []);
    for (const m of markets) {
      if (!byBroker.has(m.brokerId)) byBroker.set(m.brokerId, []);
      byBroker.get(m.brokerId).push(m);
    }
    return [...byBroker.entries()].map(([id, items]) => ({
      broker: brokerById.get(id) || { id, name: `Broker #${id}` },
      markets: items,
    }));
  }, [brokers, markets, brokerById]);

  const triggerLabel = market?.pair ?? '—';
  const triggerTitle = locked
    ? 'Locked while viewing a backtest. Resume live to change the market.'
    : (broker && market ? `${broker.name} · ${market.pair}` : 'Loading markets…');

  return (
    <Dropdown
      width={260}
      renderTrigger={({ open, toggle, ref }) => (
        <button
          ref={ref}
          onClick={toggle}
          disabled={locked}
          className={cx(styles.trigger, open && styles.triggerOpen, locked && styles.triggerLocked)}
          aria-haspopup="menu"
          aria-expanded={open}
          title={triggerTitle}
        >
          <span className={styles.symbolName}>{triggerLabel}</span>
          <ChevronDownIcon size={11} className={styles.chevron} />
        </button>
      )}
    >
      {(close) => (
        <div className={styles.menu}>
          {groups.length === 0 && (
            <div className={styles.empty}>No markets available.</div>
          )}
          {groups.map(({ broker: b, markets: items }) => (
            <div key={b.id} className={styles.group}>
              <div className={styles.groupHeader}>{b.name}</div>
              <ul className={styles.list}>
                {items.map((m) => {
                  const isActive = b.id === brokerId && m.id === marketId;
                  const previewPrice = mockStartingPrice(m.symbol);
                  return (
                    <li key={m.id}>
                      <button
                        className={cx(styles.row, isActive && styles.rowActive)}
                        onClick={() => {
                          selectBrokerMarket(b.id, m.id);
                          close();
                        }}
                      >
                        <span className={styles.rowSymbol}>{m.pair}</span>
                        <span className={cx(styles.rowPrice, 'mono')}>
                          {formatPrice(previewPrice, { precision: pickPrecision(previewPrice) })}
                        </span>
                        {isActive && <CheckIcon size={12} className={styles.check} />}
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

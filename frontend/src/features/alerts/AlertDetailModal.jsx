import Modal from '../../components/Modal/Modal';
import { AlertsNavIcon } from '../../icons';
import { formatPrice, pickPrecision, formatNumber, formatTime } from '../../lib/format';
import { cx } from '../../lib/classNames';
import styles from './AlertDetailModal.module.css';

/**
 * Detail view for a single alert. Shows everything the alert carried —
 * strategy, market, trigger reason, candle snapshot, indicator values.
 */
export default function AlertDetailModal({ alert, open, onClose }) {
  if (!alert) return <Modal open={false} onClose={onClose} title="" />;

  const isBuy = alert.side === 'BUY';
  const precision = pickPrecision(alert.price);

  return (
    <Modal
      open={open}
      onClose={onClose}
      title="Alert details"
      icon={<AlertsNavIcon size={16} />}
      size="sm"
    >
      <div className={styles.summary}>
        <span className={cx(styles.sideTag, isBuy ? styles.buy : styles.sell)}>
          {alert.side}
        </span>
        <div className={styles.summaryMeta}>
          <h4 className={styles.strategyName}>{alert.strategy.name}</h4>
          <div className={styles.summarySub}>
            <span className={styles.brokerTag}>{alert.broker.name}</span>
            <span className={styles.symbol}>{alert.market.pair}</span>
            <span className={styles.intervalTag}>{alert.timeframe.acronym.toUpperCase()}</span>
          </div>
        </div>
        <span className={cx(styles.price, 'mono')}>
          {formatPrice(alert.price, { precision })} USDT
        </span>
      </div>

      <p className={styles.reason}>{alert.payload.reason}</p>

      <div className={styles.grid}>
        <Section title="Candle snapshot">
          <Stat label="Open"   value={formatNumber(alert.payload.candle.open, precision)} />
          <Stat label="High"   value={formatNumber(alert.payload.candle.high, precision)} className="txt-up" />
          <Stat label="Low"    value={formatNumber(alert.payload.candle.low, precision)} className="txt-down" />
          <Stat label="Close"  value={formatNumber(alert.payload.candle.close, precision)} />
          <Stat label="Volume" value={formatNumber(alert.payload.candle.volume, 0)} />
        </Section>
        <Section title="Indicator state">
          <Stat label="RSI"    value={alert.payload.indicatorSnapshot.rsi} />
          <Stat label="MACD"   value={alert.payload.indicatorSnapshot.macd} />
          <Stat label="Signal" value={alert.payload.indicatorSnapshot.signal} />
        </Section>
      </div>

      <div className={styles.foot}>
        <span className={styles.footKey}>Triggered</span>
        <span className={cx(styles.footVal, 'mono')}>{formatTime(alert.timestamp)}</span>
        <span className={styles.footKey}>Alert ID</span>
        <span className={cx(styles.footVal, 'mono')}>{alert.id}</span>
      </div>
    </Modal>
  );
}

function Section({ title, children }) {
  return (
    <section className={styles.section}>
      <header className={styles.sectionHeader}>{title}</header>
      <dl className={styles.statList}>{children}</dl>
    </section>
  );
}

function Stat({ label, value, className }) {
  return (
    <div className={styles.stat}>
      <dt className={styles.statLabel}>{label}</dt>
      <dd className={cx(styles.statValue, 'mono', className)}>{value}</dd>
    </div>
  );
}

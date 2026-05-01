import { cx } from '../../lib/classNames';
import { formatNumber, formatPercent } from '../../lib/format';
import styles from './TradesTable.module.css';

const fmtMoney = (n) => {
  const sign = n < 0 ? '-' : '';
  return `${sign}$${formatNumber(Math.abs(n), 2)}`;
};

const fmtTime = (ms) => {
  const d = new Date(ms);
  return `${pad(d.getMonth() + 1)}/${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
};
const pad = (n) => (n < 10 ? `0${n}` : `${n}`);

/**
 * Dense trades table. Header sticks while body scrolls. Each row's PnL
 * is colored green or red so the strip-of-results reads at a glance.
 */
export default function TradesTable({ trades }) {
  return (
    <div className={styles.wrap}>
      <table className={styles.table}>
        <thead>
          <tr>
            <th className={styles.thNum}>#</th>
            <th>Side</th>
            <th>Entry</th>
            <th className={styles.thNum}>Entry price</th>
            <th>Exit</th>
            <th className={styles.thNum}>Exit price</th>
            <th className={styles.thNum}>Qty</th>
            <th className={styles.thNum}>P&amp;L</th>
            <th className={styles.thNum}>%</th>
          </tr>
        </thead>
        <tbody>
          {trades.map((t, i) => {
            const isWin = t.pnl >= 0;
            return (
              <tr key={t.id}>
                <td className={cx(styles.tdNum, styles.muted)}>{i + 1}</td>
                <td>
                  <span className={cx(styles.sideTag, t.side === 'BUY' ? styles.buy : styles.sell)}>
                    {t.side}
                  </span>
                </td>
                <td className={styles.muted}>{fmtTime(t.entryAt)}</td>
                <td className={cx(styles.tdNum, 'mono')}>{formatNumber(t.entryPrice, 2)}</td>
                <td className={styles.muted}>{fmtTime(t.exitAt)}</td>
                <td className={cx(styles.tdNum, 'mono')}>{formatNumber(t.exitPrice, 2)}</td>
                <td className={cx(styles.tdNum, 'mono', styles.muted)}>{formatNumber(t.qty, 4)}</td>
                <td className={cx(styles.tdNum, 'mono', isWin ? styles.up : styles.down)}>
                  {fmtMoney(t.pnl)}
                </td>
                <td className={cx(styles.tdNum, 'mono', isWin ? styles.up : styles.down)}>
                  {formatPercent(t.pnlPct, 2)}
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}

import { cx } from '../../lib/classNames';
import styles from './Tooltip.module.css';

/**
 * CSS-only tooltip. Wraps a single child and shows the `label` on hover.
 *   <Tooltip label="Alerts" placement="right"><button>...</button></Tooltip>
 */
export default function Tooltip({ label, placement = 'right', children, className }) {
  if (!label) return children;
  return (
    <span className={cx(styles.wrap, className)} data-placement={placement}>
      {children}
      <span className={styles.bubble} role="tooltip">{label}</span>
    </span>
  );
}

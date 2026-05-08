import { cx } from '../../lib/classNames';
import styles from './Tooltip.module.css';

/**
 * CSS-only tooltip. Wraps a single child and shows the `label` on hover.
 *   <Tooltip label="Alerts" placement="right"><button>...</button></Tooltip>
 *
 * Pass `wide` for explanatory tooltips (multi-line, capped at ~280px).
 * Default sizing assumes a short single-line label.
 */
export default function Tooltip({ label, placement = 'right', wide = false, children, className }) {
  if (!label) return children;
  return (
    <span className={cx(styles.wrap, className)} data-placement={placement}>
      {children}
      <span className={cx(styles.bubble, wide && styles.bubbleWide)} role="tooltip">{label}</span>
    </span>
  );
}

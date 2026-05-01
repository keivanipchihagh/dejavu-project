import { useEffect } from 'react';
import { createPortal } from 'react-dom';
import useEscape from '../../hooks/useEscape';
import { cx } from '../../lib/classNames';
import { CloseIcon } from '../../icons';
import styles from './Modal.module.css';

/**
 * Modal primitive.
 *
 *   size={'sm' | 'md' | 'lg'}   — width preset; resolved via CSS vars
 *   width={number}              — explicit override (escape hatch); use only
 *                                 when no preset fits
 *   stacked={true}              — render above another modal. Skips body-scroll
 *                                 lock and uses a softer backdrop so the
 *                                 underlying modal stays visible.
 *   icon={<Icon />}             — optional. Renders muted to the right of the
 *                                 title text so each modal type has a glanceable
 *                                 domain mark (indicator/strategy/backtest/alert).
 */
const SIZE_VARS = {
  sm: 'var(--modal-w-sm)',
  md: 'var(--modal-w-md)',
  lg: 'var(--modal-w-lg)',
};

export default function Modal({
  open,
  onClose,
  title,
  icon,
  children,
  footer,
  size = 'md',
  width,
  stacked = false,
}) {
  useEscape(onClose, open);

  useEffect(() => {
    if (!open || stacked) return undefined;
    const prev = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    return () => { document.body.style.overflow = prev; };
  }, [open, stacked]);

  if (!open) return null;

  // Numeric width wins when explicitly provided; otherwise use the
  // size preset's CSS var.
  const widthStyle = width != null
    ? { width }
    : { width: SIZE_VARS[size] ?? SIZE_VARS.md };

  return createPortal(
    <div
      className={cx(styles.backdrop, stacked && styles.backdropStacked)}
      onMouseDown={onClose}
    >
      <div
        className={styles.panel}
        style={widthStyle}
        onMouseDown={(e) => e.stopPropagation()}
        role="dialog"
        aria-modal="true"
      >
        <header className={styles.header}>
          <h3 className={styles.title}>{title}</h3>
          {icon && (
            <span className={styles.headerIcon} aria-hidden="true">
              {icon}
            </span>
          )}
          <button className={styles.closeBtn} onClick={onClose} aria-label="Close">
            <CloseIcon size={16} />
          </button>
        </header>
        <div className={styles.body}>{children}</div>
        {footer && <footer className={styles.footer}>{footer}</footer>}
      </div>
    </div>,
    document.body,
  );
}

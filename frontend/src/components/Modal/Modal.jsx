import { useEffect } from 'react';
import { createPortal } from 'react-dom';
import useEscape from '../../hooks/useEscape';
import { cx } from '../../lib/classNames';
import { CloseIcon } from '../../icons';
import styles from './Modal.module.css';

/**
 * Modal primitive.
 *
 *   stacked={true}  — render above another modal. Skips body-scroll lock
 *                     (the underlying modal already owns it) and dims the
 *                     backdrop slightly less so the catalog underneath
 *                     stays visible.
 */
export default function Modal({
  open,
  onClose,
  title,
  children,
  footer,
  width = 560,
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

  return createPortal(
    <div
      className={cx(styles.backdrop, stacked && styles.backdropStacked)}
      onMouseDown={onClose}
    >
      <div
        className={styles.panel}
        style={{ width }}
        onMouseDown={(e) => e.stopPropagation()}
        role="dialog"
        aria-modal="true"
      >
        <header className={styles.header}>
          <h3 className={styles.title}>{title}</h3>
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

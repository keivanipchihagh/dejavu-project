import { CloseIcon } from '../../icons';
import { useToasts } from '../../context/ToastsContext';
import { cx } from '../../lib/classNames';
import styles from './ToastsStack.module.css';

/**
 * Bottom-left toast stack. Mirrors AlertsStack visually but lives in a
 * different corner so the two don't overlap. Newest at the top of the
 * stack. Click ✕ to dismiss; otherwise auto-expire.
 */
export default function ToastsStack() {
  const { toasts, dismiss } = useToasts();
  if (toasts.length === 0) return null;
  return (
    <div className={styles.stack} role="region" aria-label="Notifications">
      {toasts.slice().reverse().map((t) => (
        <div
          key={t.id}
          className={cx(styles.toast, styles[`toast_${t.kind}`])}
          role="status"
        >
          <div className={styles.body}>
            {t.title && <p className={styles.title}>{t.title}</p>}
            {t.message && <p className={styles.message}>{t.message}</p>}
          </div>
          <button
            className={styles.closeBtn}
            onClick={() => dismiss(t.id)}
            aria-label="Dismiss"
          >
            <CloseIcon size={11} />
          </button>
        </div>
      ))}
    </div>
  );
}

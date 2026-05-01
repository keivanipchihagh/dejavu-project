import { useAlerts } from '../../context/AlertsContext';
import AlertCard from './AlertCard';
import AlertDetailModal from './AlertDetailModal';
import styles from './AlertsStack.module.css';

/**
 * Bottom-right stack of live alerts. Newest at the top of the stack.
 * Clicking a card calls openAlert() on the shared AlertsContext, which
 * also powers the modal that opens from the bell-dropdown.
 */
export default function AlertsStack() {
  const { visible, dismiss, ttlMs, selected, openAlert, closeAlert } = useAlerts();

  return (
    <>
      <div className={styles.stack} role="region" aria-label="Live alerts">
        {visible.map((alert) => (
          <AlertCard
            key={alert.id}
            alert={alert}
            ttlMs={ttlMs}
            onDismiss={() => dismiss(alert.id)}
            onOpen={() => openAlert(alert)}
          />
        ))}
      </div>
      <AlertDetailModal alert={selected} open={!!selected} onClose={closeAlert} />
    </>
  );
}

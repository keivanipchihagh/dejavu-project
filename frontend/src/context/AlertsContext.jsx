import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react';
import { subscribeAlertStream } from '../mocks/alertStream';

const AlertsContext = createContext(null);

const TOAST_TTL_MS = 6000;       // each alert card auto-dismisses after this
const MAX_VISIBLE = 4;           // cap stack height
const HISTORY_CAP = 100;

/**
 * Owns:
 *  - `visible`: alerts currently in the bottom-right stack (up to MAX_VISIBLE)
 *  - `history`: last N alerts (powers the bell + future alerts page)
 *  - `unreadCount`: cleared when the bell is opened
 */
export function AlertsProvider({ children }) {
  const [visible, setVisible] = useState([]);
  const [history, setHistory] = useState([]);
  const [unreadCount, setUnreadCount] = useState(0);
  const [selected, setSelected] = useState(null);

  const dismiss = useCallback((id) => {
    setVisible((arr) => arr.filter((a) => a.id !== id));
  }, []);

  const openAlert = useCallback((alert) => setSelected(alert), []);
  const closeAlert = useCallback(() => setSelected(null), []);

  const ingest = useCallback((alert) => {
    setHistory((h) => [alert, ...h].slice(0, HISTORY_CAP));
    setUnreadCount((c) => c + 1);
    setVisible((arr) => {
      const next = [alert, ...arr];
      if (next.length > MAX_VISIBLE) {
        // drop the oldest visible if we overflow
        return next.slice(0, MAX_VISIBLE);
      }
      return next;
    });
  }, []);

  // wire the mock stream
  useEffect(() => {
    const unsub = subscribeAlertStream(ingest);
    return unsub;
  }, [ingest]);

  const markAllRead = useCallback(() => setUnreadCount(0), []);

  const value = useMemo(
    () => ({
      visible,
      history,
      unreadCount,
      ttlMs: TOAST_TTL_MS,
      selected,
      dismiss,
      markAllRead,
      openAlert,
      closeAlert,
    }),
    [visible, history, unreadCount, selected, dismiss, markAllRead, openAlert, closeAlert],
  );

  return <AlertsContext.Provider value={value}>{children}</AlertsContext.Provider>;
}

export function useAlerts() {
  const ctx = useContext(AlertsContext);
  if (!ctx) throw new Error('useAlerts must be used inside AlertsProvider');
  return ctx;
}

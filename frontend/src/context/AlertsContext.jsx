import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react';
import { subscribeAlertStream } from '../mocks/alertStream';
import { playAlertChime } from '../lib/alertSound';
import { useMarket } from './MarketContext';
import { useStrategiesCatalog } from './StrategiesCatalogContext';

const AlertsContext = createContext(null);

const TOAST_TTL_MS = 6000;       // each alert card auto-dismisses after this
const MAX_VISIBLE = 4;           // cap stack height
const HISTORY_CAP = 100;
export const BELL_RECENT_LIMIT = 30;  // max alerts shown in the topbar bell dropdown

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
    // Two-tone chime: ascending for BUY, descending for SELL. Audio is
    // synthesized in the browser; no asset to ship. Browsers gate
    // AudioContext on a user gesture so very early alerts may be silent.
    playAlertChime(alert.side);
  }, []);

  // Source lists for the mock stream — the canonical lists live here,
  // not in mocks/. The stream stays idle until they all load. Runs in
  // every build for now; the whole mock goes away when the real alert
  // stream ships (see docs/streaming.md's alert section).
  const { brokers, markets, timeframes } = useMarket();
  const { summaries: strategySummaries } = useStrategiesCatalog();

  useEffect(() => {
    const strategies = strategySummaries ?? [];
    const unsub = subscribeAlertStream(ingest, {
      sources: { brokers, markets, timeframes, strategies },
    });
    return unsub;
  }, [ingest, brokers, markets, timeframes, strategySummaries]);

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

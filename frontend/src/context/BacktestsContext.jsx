import { createContext, useCallback, useContext, useMemo, useRef, useState } from 'react';
import { runMockBacktest } from '../mocks/backtest';
import * as api from '../lib/api';
import { normalizeBacktest } from '../lib/normalize';
import { toastFromError, useToasts } from './ToastsContext';

const BacktestsContext = createContext(null);

const LOCAL_CAP = 30;

/**
 * Backtest workspace state.
 *
 * Two distinct sources feed the history modal:
 *   - `localRuns`  — synthetic mock runs from the current session,
 *                    created via runBacktest(). Lost on page reload.
 *   - `remoteRuns` — past runs persisted by artemis. Fetched on demand
 *                    via fetchRemoteHistory() — typically called when
 *                    the user opens the History modal.
 *
 * The combined `history` array is what the history modal renders;
 * `current` is the run displayed in the workbench tab body.
 */
export function BacktestsProvider({ children }) {
  const { pushToast } = useToasts();
  const [localRuns, setLocalRuns] = useState([]);
  const [remoteRuns, setRemoteRuns] = useState([]);
  const [currentId, setCurrentId] = useState(null);
  const [remoteLoading, setRemoteLoading] = useState(false);
  const [remoteError, setRemoteError] = useState(null);
  const remotePromise = useRef(null);

  const runBacktest = useCallback((config) => {
    const result = { ...runMockBacktest(config), source: 'local' };
    setLocalRuns((arr) => [result, ...arr].slice(0, LOCAL_CAP));
    setCurrentId(result.id);
    return result;
  }, []);

  const fetchRemoteHistory = useCallback((fallback = {}) => {
    if (remotePromise.current) return remotePromise.current;
    setRemoteLoading(true);
    setRemoteError(null);
    const p = api.listBacktests()
      .then((list) => {
        const norm = list.map((b) => normalizeBacktest(b, fallback));
        norm.sort((a, b) => b.createdAt - a.createdAt);
        setRemoteRuns(norm);
        return norm;
      })
      .catch((err) => {
        setRemoteError(err);
        pushToast(toastFromError(err, 'Failed to load backtest history'));
        throw err;
      })
      .finally(() => {
        setRemoteLoading(false);
        remotePromise.current = null;
      });
    remotePromise.current = p;
    return p;
  }, [pushToast]);

  const selectRun = useCallback((id) => setCurrentId(id), []);

  /**
   * Remove a local-session run from the in-memory list. Server-persisted
   * runs go through `deleteRemoteRun` instead.
   */
  const removeLocalRun = useCallback((id) => {
    setLocalRuns((arr) => arr.filter((r) => r.id !== id));
    setCurrentId((cur) => (cur === id ? null : cur));
  }, []);

  /**
   * Delete a server-persisted run. On success removes it from remoteRuns
   * (and clears `currentId` if it was selected). On failure pushes a toast.
   */
  const deleteRemoteRun = useCallback((id) =>
    api.deleteBacktest(id)
      .then(() => {
        setRemoteRuns((arr) => arr.filter((r) => r.id !== id));
        setCurrentId((cur) => (cur === id ? null : cur));
        pushToast({ kind: 'success', title: 'Backtest deleted' });
      })
      .catch((err) => {
        pushToast(toastFromError(err, 'Failed to delete backtest'));
        throw err;
      }),
    [pushToast],
  );

  // Combined view, locals first (they're newer than remote in the common
  // case where the user just ran something).
  const history = useMemo(
    () => [...localRuns, ...remoteRuns],
    [localRuns, remoteRuns],
  );

  const current = useMemo(
    () => history.find((r) => r.id === currentId) || null,
    [history, currentId],
  );

  const value = useMemo(
    () => ({
      history,
      localRuns,
      remoteRuns,
      current,
      currentId,
      remoteLoading,
      remoteError,
      runBacktest,
      fetchRemoteHistory,
      selectRun,
      removeLocalRun,
      deleteRemoteRun,
    }),
    [history, localRuns, remoteRuns, current, currentId, remoteLoading, remoteError,
     runBacktest, fetchRemoteHistory, selectRun, removeLocalRun, deleteRemoteRun],
  );

  return <BacktestsContext.Provider value={value}>{children}</BacktestsContext.Provider>;
}

export function useBacktests() {
  const ctx = useContext(BacktestsContext);
  if (!ctx) throw new Error('useBacktests must be used inside BacktestsProvider');
  return ctx;
}

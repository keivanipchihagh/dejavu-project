import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { runMockBacktest } from '../mocks/backtest';
import * as api from '../lib/api';
import { qk } from '../lib/queryClient';
import { normalizeBacktest } from '../lib/normalize';
import { toastFromError, useToasts } from './ToastsContext';

const BacktestsContext = createContext(null);

const LOCAL_CAP = 30;

/**
 * Backtest workspace state.
 *
 * Server slice (via TanStack Query):
 *   - GET /backtests/list under qk.backtests()
 *   - DELETE /backtests/{id} as a mutation that invalidates the list
 *
 * Client slice (plain React state):
 *   - localRuns: synthetic mock-runner output from this session
 *   - currentId: which run is displayed in the workbench tab body
 *
 * Public surface kept stable for callers:
 *   history, localRuns, remoteRuns (raw, un-fallbacked), current,
 *   currentId, remoteLoading, remoteError, runBacktest,
 *   refreshRemoteHistory, selectRun, removeLocalRun, deleteRemoteRun.
 *
 * Note: `remoteRuns` are returned **without** the broker/market/timeframe
 * fallback merged in — callers (BacktestHistoryModal) are responsible
 * for joining their own fallback fields. This keeps the context
 * stateless w.r.t. the user's current chart selection.
 */
export function BacktestsProvider({ children }) {
  const { pushToast } = useToasts();
  const queryClient = useQueryClient();

  const [localRuns, setLocalRuns] = useState([]);
  const [currentId, setCurrentId] = useState(null);

  // ---- server slice ------------------------------------------------

  const remoteQuery = useQuery({
    queryKey: qk.backtests(),
    queryFn: () => api.listBacktests(),
    // The user expects the History modal to show fresh data every open.
    refetchOnMount: true,
    staleTime: 0,
  });

  useEffect(() => {
    if (remoteQuery.error) {
      pushToast(toastFromError(remoteQuery.error, 'Failed to load backtest history'));
    }
  }, [remoteQuery.error, pushToast]);

  // Normalize raw payloads with no fallback. Callers can re-normalize
  // with their own fallback if they want broker/market/timeframe filled in.
  const remoteRuns = useMemo(() => {
    const list = remoteQuery.data ?? [];
    const norm = list.map((b) => normalizeBacktest(b));
    norm.sort((a, b) => b.createdAt - a.createdAt);
    return norm;
  }, [remoteQuery.data]);

  const refreshRemoteHistory = useCallback(
    () => queryClient.invalidateQueries({ queryKey: qk.backtests() }),
    [queryClient],
  );

  const deleteMutation = useMutation({
    mutationFn: (id) => api.deleteBacktest(id),
    onSuccess: (_data, id) => {
      // Optimistically drop the row from the cached list, then invalidate
      // so the next read re-fetches.
      queryClient.setQueryData(qk.backtests(), (prev) =>
        Array.isArray(prev) ? prev.filter((b) => b.id !== id) : prev,
      );
      queryClient.invalidateQueries({ queryKey: qk.backtests() });
      setCurrentId((cur) => (cur === id ? null : cur));
      pushToast({ kind: 'success', title: 'Backtest deleted' });
    },
    onError: (err) => {
      pushToast(toastFromError(err, 'Failed to delete backtest'));
    },
  });

  const deleteRemoteRun = useCallback(
    (id) => deleteMutation.mutateAsync(id),
    [deleteMutation],
  );

  // ---- client slice ------------------------------------------------

  const runBacktest = useCallback((config) => {
    const result = { ...runMockBacktest(config), source: 'local' };
    setLocalRuns((arr) => [result, ...arr].slice(0, LOCAL_CAP));
    setCurrentId(result.id);
    return result;
  }, []);

  const selectRun = useCallback((id) => setCurrentId(id), []);

  const removeLocalRun = useCallback((id) => {
    setLocalRuns((arr) => arr.filter((r) => r.id !== id));
    setCurrentId((cur) => (cur === id ? null : cur));
  }, []);

  // ---- combined views ----------------------------------------------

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
      remoteLoading: remoteQuery.isLoading,
      remoteError:   remoteQuery.error ?? null,
      runBacktest,
      refreshRemoteHistory,
      selectRun,
      removeLocalRun,
      deleteRemoteRun,
    }),
    [history, localRuns, remoteRuns, current, currentId,
     remoteQuery.isLoading, remoteQuery.error,
     runBacktest, refreshRemoteHistory, selectRun, removeLocalRun, deleteRemoteRun],
  );

  return <BacktestsContext.Provider value={value}>{children}</BacktestsContext.Provider>;
}

export function useBacktests() {
  const ctx = useContext(BacktestsContext);
  if (!ctx) throw new Error('useBacktests must be used inside BacktestsProvider');
  return ctx;
}

import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import * as api from '../lib/api';
import { qk } from '../lib/queryClient';
import { normalizeOptimization } from '../lib/normalize';
import { useMarket } from './MarketContext';
import { toastFromError, useToasts } from './ToastsContext';

const OptimizationsContext = createContext(null);

/**
 * Optimization workspace state. Mirrors BacktestsContext one-for-one:
 *
 * Server slice (TanStack Query):
 *   - GET    /optimizations/list  under qk.optimizations()
 *   - POST   /optimizations/run   as a mutation; on success invalidate list.
 *   - DELETE /optimizations/{id}  as a mutation; invalidate + drop locally.
 *
 * Client slice (plain React state):
 *   - pendingRuns: a freshly-finished run sits here between the run
 *     mutation resolving and the list refetch arriving.
 *   - currentId: which optimization is displayed in the workbench tab body.
 *
 * Public surface:
 *   history, pendingRuns, remoteRuns, current, currentId,
 *   remoteLoading, remoteError, runPending,
 *   runOptimization, ensureRemoteHistory, selectRun, deleteRemoteRun.
 */
export function OptimizationsProvider({ children }) {
  const { pushToast } = useToasts();
  const queryClient = useQueryClient();
  const { brokers, markets, timeframes } = useMarket();
  const catalogs = useMemo(
    () => ({ brokers, markets, timeframes }),
    [brokers, markets, timeframes],
  );

  const [pendingRuns, setPendingRuns] = useState([]);
  const [currentId, setCurrentId] = useState(null);

  // Lazy: each optimization row carries all its child backtests with
  // signals/positions, so the response is heavy. Only fetch when the
  // user opens the history modal (ensureRemoteHistory) or after a run
  // mutation invalidates the key.
  const remoteQuery = useQuery({
    queryKey: qk.optimizations(),
    queryFn: () => api.listOptimizations(),
    enabled: false,
  });

  useEffect(() => {
    if (remoteQuery.error) {
      pushToast(toastFromError(remoteQuery.error, 'Failed to load optimization history'));
    }
  }, [remoteQuery.error, pushToast]);

  const remoteRuns = useMemo(() => {
    const list = remoteQuery.data ?? [];
    const norm = list.map((o) => normalizeOptimization(o, catalogs));
    norm.sort((a, b) => b.createdAt - a.createdAt);
    return norm;
  }, [remoteQuery.data, catalogs]);

  // Drop pending entries that have arrived in the remote list.
  useEffect(() => {
    if (!pendingRuns.length || !remoteRuns.length) return;
    const remoteIds = new Set(remoteRuns.map((r) => r.id));
    setPendingRuns((arr) => arr.filter((r) => !remoteIds.has(r.id)));
  }, [pendingRuns.length, remoteRuns]);

  const ensureRemoteHistory = useCallback(
    () => queryClient.fetchQuery({ queryKey: qk.optimizations(), queryFn: () => api.listOptimizations() }),
    [queryClient],
  );

  const runMutation = useMutation({
    mutationFn: async ({ strategyId, parameters, backtestParameters, candlestickSelector, sampleRate, signal }) => {
      return api.runOptimization({
        strategyId,
        parameters,
        backtestParameters,
        candlestickSelector,
        sampleRate,
      }, signal);
    },
    onSuccess: (raw) => {
      const normalized = normalizeOptimization(raw, catalogs);
      setPendingRuns((arr) => [normalized, ...arr]);
      setCurrentId(normalized.id);
      queryClient.invalidateQueries({ queryKey: qk.optimizations() });
    },
    onError: (err) => {
      pushToast(toastFromError(err, 'Failed to run optimization'));
    },
  });

  /**
   * Run an optimization end-to-end. `config` shape (from OptimizationRunModal):
   *   strategyId, strategyAcronym, strategyName,
   *   parameters: { [paramName]: any[] }  — value-list per param (the grid)
   *   capital, commissionPct, slippagePct, riskPerTrade,
   *   allowShorts, reverseOnOpposite,
   *   broker, market, timeframe, from?, to?
   */
  const runOptimization = useCallback((config) => {
    if (!config?.broker?.id || !config?.market?.id || !config?.timeframe?.id) {
      pushToast({ kind: 'error', title: 'Pick a broker, market and timeframe before running.' });
      return Promise.reject(new Error('missing market context'));
    }
    return runMutation.mutateAsync({
      strategyId: config.strategyId,
      parameters: config.parameters ?? {},
      sampleRate: config.sampleRate,
      backtestParameters: {
        capital:             Number(config.capital) || 0,
        commissionPtc:       (Number(config.commissionPct) || 0) / 100,
        slippage:            (Number(config.slippagePct) || 0) / 100,
        riskPerTrade:        Number(config.riskPerTrade) || 0,
        allow_shorts:        Boolean(config.allowShorts),
        reverse_on_opposite: Boolean(config.allowShorts && config.reverseOnOpposite),
      },
      candlestickSelector: {
        broker_id:    config.broker.id,
        market_id:    config.market.id,
        timeframe_id: config.timeframe.id,
        ...(config.from != null && { from: config.from }),
        ...(config.to   != null && { to:   config.to   }),
      },
    });
  }, [runMutation, pushToast]);

  const deleteMutation = useMutation({
    mutationFn: (id) => api.deleteOptimization(id),
    onSuccess: (_data, id) => {
      queryClient.setQueryData(qk.optimizations(), (prev) =>
        Array.isArray(prev) ? prev.filter((o) => o.id !== id) : prev,
      );
      queryClient.invalidateQueries({ queryKey: qk.optimizations() });
      setPendingRuns((arr) => arr.filter((r) => r.id !== id));
      setCurrentId((cur) => (cur === id ? null : cur));
    },
    onError: (err) => {
      pushToast(toastFromError(err, 'Failed to delete optimization'));
    },
  });

  const deleteRemoteRun = useCallback(
    (id) => deleteMutation.mutateAsync(id),
    [deleteMutation],
  );

  const history = useMemo(
    () => [...pendingRuns, ...remoteRuns],
    [pendingRuns, remoteRuns],
  );

  const current = useMemo(
    () => history.find((r) => r.id === currentId) || null,
    [history, currentId],
  );

  const selectRun = useCallback((id) => {
    if (history.some((r) => r.id === id)) setCurrentId(id);
  }, [history]);

  const value = useMemo(
    () => ({
      history,
      pendingRuns,
      remoteRuns,
      current,
      currentId,
      remoteLoading: remoteQuery.isLoading,
      remoteError:   remoteQuery.error ?? null,
      runPending:    runMutation.isPending,
      runOptimization,
      ensureRemoteHistory,
      selectRun,
      deleteRemoteRun,
    }),
    [history, pendingRuns, remoteRuns, current, currentId,
     remoteQuery.isLoading, remoteQuery.error, runMutation.isPending,
     runOptimization, ensureRemoteHistory, selectRun, deleteRemoteRun],
  );

  return <OptimizationsContext.Provider value={value}>{children}</OptimizationsContext.Provider>;
}

export function useOptimizations() {
  const ctx = useContext(OptimizationsContext);
  if (!ctx) throw new Error('useOptimizations must be used inside OptimizationsProvider');
  return ctx;
}

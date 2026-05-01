import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import * as api from '../lib/api';
import { qk } from '../lib/queryClient';
import { normalizeBacktest } from '../lib/normalize';
import { useMarket } from './MarketContext';
import { toastFromError, useToasts } from './ToastsContext';

const BacktestsContext = createContext(null);

/**
 * Backtest workspace state.
 *
 * Server slice (via TanStack Query):
 *   - GET  /backtests/list  under qk.backtests()
 *   - POST /backtests/run   as a mutation; the response is the persisted
 *     run, so a successful Run invalidates the list and re-fetches.
 *   - DELETE /backtests/{id} as a mutation that invalidates the list.
 *
 * Client slice (plain React state):
 *   - pendingRuns: a freshly-finished run sits here for the brief window
 *     between the RunBacktest mutation resolving and the /backtests/list
 *     refetch arriving. Once the remote list contains the matching id,
 *     we drop it from pendingRuns.
 *   - currentId: which run is displayed in the workbench tab body.
 *
 * Public surface:
 *   history, pendingRuns, remoteRuns (raw, un-fallbacked), current,
 *   currentId, remoteLoading, remoteError, runPending,
 *   runBacktest, refreshRemoteHistory, selectRun, deleteRemoteRun.
 */
export function BacktestsProvider({ children }) {
  const { pushToast } = useToasts();
  const queryClient = useQueryClient();
  const { brokers, markets, timeframes } = useMarket();
  const catalogs = useMemo(
    () => ({ brokers, markets, timeframes }),
    [brokers, markets, timeframes],
  );

  const [pendingRuns, setPendingRuns] = useState([]);
  const [currentId, setCurrentId] = useState(null);

  // ---- server slice ------------------------------------------------

  const remoteQuery = useQuery({
    queryKey: qk.backtests(),
    queryFn: () => api.listBacktests(),
    refetchOnMount: true,
    staleTime: 0,
  });

  useEffect(() => {
    if (remoteQuery.error) {
      pushToast(toastFromError(remoteQuery.error, 'Failed to load backtest history'));
    }
  }, [remoteQuery.error, pushToast]);

  const remoteRuns = useMemo(() => {
    const list = remoteQuery.data ?? [];
    const norm = list.map((b) => normalizeBacktest(b, catalogs));
    norm.sort((a, b) => b.createdAt - a.createdAt);
    return norm;
  }, [remoteQuery.data, catalogs]);

  // Drop pending entries that have arrived in the remote list.
  useEffect(() => {
    if (!pendingRuns.length || !remoteRuns.length) return;
    const remoteIds = new Set(remoteRuns.map((r) => r.id));
    setPendingRuns((arr) => arr.filter((r) => !remoteIds.has(r.id)));
  }, [pendingRuns.length, remoteRuns]);

  const refreshRemoteHistory = useCallback(
    () => queryClient.invalidateQueries({ queryKey: qk.backtests() }),
    [queryClient],
  );

  // ---- run mutation -----------------------------------------------

  const runMutation = useMutation({
    mutationFn: async ({ strategyId, parameters, backtestParameters, selector, signal }) => {
      const candlesticks = await api.listCandlesticks(selector, signal);
      if (!candlesticks.length) {
        throw new Error('No candles available for this market and timeframe.');
      }
      const raw = await api.runBacktest({
        strategyId,
        parameters,
        backtestParameters,
        candlesticks,
      }, signal);
      return raw;
    },
    onSuccess: (raw) => {
      const normalized = normalizeBacktest(raw, catalogs);
      setPendingRuns((arr) => [normalized, ...arr]);
      setCurrentId(normalized.id);
      queryClient.invalidateQueries({ queryKey: qk.backtests() });
      pushToast({ kind: 'success', title: 'Backtest complete' });
    },
    onError: (err) => {
      pushToast(toastFromError(err, 'Failed to run backtest'));
    },
  });

  /**
   * Run a backtest end-to-end: fetch candles → POST /backtests/run →
   * normalize → put on `pendingRuns` and select it.
   *
   * `config` shape (from BacktestRunModal):
   *   strategyId, strategyAcronym, strategyName, capital, commissionPct,
   *   slippagePct, riskPerTrade, broker, market, timeframe, parameters
   *
   * Returns the mutation promise so the caller can await before closing
   * the modal.
   */
  const runBacktest = useCallback((config) => {
    if (!config?.broker?.id || !config?.market?.id || !config?.timeframe?.id) {
      pushToast({ kind: 'error', title: 'Pick a broker, market and timeframe before running.' });
      return Promise.reject(new Error('missing market context'));
    }
    return runMutation.mutateAsync({
      strategyId: config.strategyId,
      parameters: config.parameters ?? {},
      backtestParameters: {
        // Backend wants commission as a fraction (commissionPtc), not a percent.
        capital:       Number(config.capital) || 0,
        commissionPtc: (Number(config.commissionPct) || 0) / 100,
        slippage:      (Number(config.slippagePct) || 0) / 100,
        riskPerTrade:  Number(config.riskPerTrade) || 0,
        broker_id:     config.broker.id,
        market_id:     config.market.id,
        timeframe_id:  config.timeframe.id,
      },
      selector: {
        broker_id:    config.broker.id,
        market_id:    config.market.id,
        timeframe_id: config.timeframe.id,
      },
    });
  }, [runMutation, pushToast]);

  // ---- delete mutation --------------------------------------------

  const deleteMutation = useMutation({
    mutationFn: (id) => api.deleteBacktest(id),
    onSuccess: (_data, id) => {
      queryClient.setQueryData(qk.backtests(), (prev) =>
        Array.isArray(prev) ? prev.filter((b) => b.id !== id) : prev,
      );
      queryClient.invalidateQueries({ queryKey: qk.backtests() });
      setPendingRuns((arr) => arr.filter((r) => r.id !== id));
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

  // ---- combined views ----------------------------------------------

  const selectRun = useCallback((id) => setCurrentId(id), []);

  const history = useMemo(
    () => [...pendingRuns, ...remoteRuns],
    [pendingRuns, remoteRuns],
  );

  const current = useMemo(
    () => history.find((r) => r.id === currentId) || null,
    [history, currentId],
  );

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
      runBacktest,
      refreshRemoteHistory,
      selectRun,
      deleteRemoteRun,
    }),
    [history, pendingRuns, remoteRuns, current, currentId,
     remoteQuery.isLoading, remoteQuery.error, runMutation.isPending,
     runBacktest, refreshRemoteHistory, selectRun, deleteRemoteRun],
  );

  return <BacktestsContext.Provider value={value}>{children}</BacktestsContext.Provider>;
}

export function useBacktests() {
  const ctx = useContext(BacktestsContext);
  if (!ctx) throw new Error('useBacktests must be used inside BacktestsProvider');
  return ctx;
}

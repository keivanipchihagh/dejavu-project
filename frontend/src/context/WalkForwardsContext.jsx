import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import * as api from '../lib/api';
import { qk } from '../lib/queryClient';
import { normalizeWalkForward } from '../lib/normalize';
import { useMarket } from './MarketContext';
import { toastFromError, useToasts } from './ToastsContext';

const WalkForwardsContext = createContext(null);

/**
 * Walk-forward workspace state. Mirrors OptimizationsContext one-for-one;
 * walk-forward runs are heavier (N optimizations + N backtests per run)
 * but consume the same query/cache patterns.
 */
export function WalkForwardsProvider({ children }) {
  const { pushToast } = useToasts();
  const queryClient = useQueryClient();
  const { brokers, markets, timeframes } = useMarket();
  const catalogs = useMemo(
    () => ({ brokers, markets, timeframes }),
    [brokers, markets, timeframes],
  );

  const [pendingRuns, setPendingRuns] = useState([]);
  const [currentId, setCurrentId] = useState(null);

  // Lazy: walk-forward rows are the heaviest of all (each carries N
  // segments, each segment carries an IS optimization + an OOS
  // backtest with candles). Only fetch when the history modal opens
  // or after a run mutation invalidates the key.
  const remoteQuery = useQuery({
    queryKey: qk.walkforwards(),
    queryFn: () => api.listWalkForwards(),
    enabled: false,
  });

  useEffect(() => {
    if (remoteQuery.error) {
      pushToast(toastFromError(remoteQuery.error, 'Failed to load walk-forward history'));
    }
  }, [remoteQuery.error, pushToast]);

  const remoteRuns = useMemo(() => {
    const list = remoteQuery.data ?? [];
    const norm = list.map((wf) => normalizeWalkForward(wf, catalogs));
    norm.sort((a, b) => b.createdAt - a.createdAt);
    return norm;
  }, [remoteQuery.data, catalogs]);

  useEffect(() => {
    if (!pendingRuns.length || !remoteRuns.length) return;
    const remoteIds = new Set(remoteRuns.map((r) => r.id));
    setPendingRuns((arr) => arr.filter((r) => !remoteIds.has(r.id)));
  }, [pendingRuns.length, remoteRuns]);

  const ensureRemoteHistory = useCallback(
    () => queryClient.fetchQuery({ queryKey: qk.walkforwards(), queryFn: () => api.listWalkForwards() }),
    [queryClient],
  );

  const runMutation = useMutation({
    mutationFn: async ({ strategyId, parameters, backtestParameters, candlestickSelector, sampleRate, config, signal }) => {
      return api.runWalkForward({
        strategyId, parameters, backtestParameters, candlestickSelector, sampleRate, config,
      }, signal);
    },
    onSuccess: (raw) => {
      const normalized = normalizeWalkForward(raw, catalogs);
      setPendingRuns((arr) => [normalized, ...arr]);
      setCurrentId(normalized.id);
      queryClient.invalidateQueries({ queryKey: qk.walkforwards() });
    },
    onError: (err) => {
      pushToast(toastFromError(err, 'Failed to run walk-forward'));
    },
  });

  // config shape (from WalkForwardRunModal):
  //   strategyId, parameters (grid), capital/commission/slippage/risk/...,
  //   broker, market, timeframe, from, to,
  //   sampleRate, isWindowSeconds, oosWindowSeconds, stepSeconds, mode.
  const runWalkForward = useCallback((config) => {
    if (!config?.broker?.id || !config?.market?.id || !config?.timeframe?.id) {
      pushToast({ kind: 'error', title: 'Pick a broker, market and timeframe before running.' });
      return Promise.reject(new Error('missing market context'));
    }
    if (config.from == null || config.to == null) {
      pushToast({ kind: 'error', title: 'Walk-forward requires both From and To dates.' });
      return Promise.reject(new Error('missing range'));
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
        from:         config.from,
        to:           config.to,
      },
      config: {
        is_window_seconds:  Number(config.isWindowSeconds)  || 0,
        oos_window_seconds: Number(config.oosWindowSeconds) || 0,
        step_seconds:       Number(config.stepSeconds)      || 0,
        mode:               config.mode === 'anchored'
          ? 'WALK_FORWARD_MODE_ANCHORED'
          : 'WALK_FORWARD_MODE_ROLLING',
      },
    });
  }, [runMutation, pushToast]);

  const deleteMutation = useMutation({
    mutationFn: (id) => api.deleteWalkForward(id),
    onSuccess: (_data, id) => {
      queryClient.setQueryData(qk.walkforwards(), (prev) =>
        Array.isArray(prev) ? prev.filter((w) => w.id !== id) : prev,
      );
      queryClient.invalidateQueries({ queryKey: qk.walkforwards() });
      setPendingRuns((arr) => arr.filter((r) => r.id !== id));
      setCurrentId((cur) => (cur === id ? null : cur));
    },
    onError: (err) => {
      pushToast(toastFromError(err, 'Failed to delete walk-forward'));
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
      history, pendingRuns, remoteRuns, current, currentId,
      remoteLoading: remoteQuery.isLoading,
      remoteError:   remoteQuery.error ?? null,
      runPending:    runMutation.isPending,
      runWalkForward, ensureRemoteHistory, selectRun, deleteRemoteRun,
    }),
    [history, pendingRuns, remoteRuns, current, currentId,
     remoteQuery.isLoading, remoteQuery.error, runMutation.isPending,
     runWalkForward, ensureRemoteHistory, selectRun, deleteRemoteRun],
  );

  return <WalkForwardsContext.Provider value={value}>{children}</WalkForwardsContext.Provider>;
}

export function useWalkForwards() {
  const ctx = useContext(WalkForwardsContext);
  if (!ctx) throw new Error('useWalkForwards must be used inside WalkForwardsProvider');
  return ctx;
}

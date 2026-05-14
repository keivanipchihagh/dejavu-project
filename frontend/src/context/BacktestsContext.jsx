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
 *   history, pendingRuns, remoteRuns, current, currentId,
 *   remoteLoading, remoteError, runPending,
 *   runBacktest, ensureRemoteHistory, selectRun, resumeLive,
 *   deleteRemoteRun.
 *
 * selectRun / resumeLive coordinate with MarketContext: selecting a
 * run enters replay mode (chart freezes on the run's data); resumeLive
 * exits replay AND clears currentId (full reset). See docs/replay.md.
 */
export function BacktestsProvider({ children }) {
  const { pushToast } = useToasts();
  const queryClient = useQueryClient();
  const {
    brokers, markets, timeframes,
    enterReplay, resumeLive: resumeLiveMarket,
  } = useMarket();
  const catalogs = useMemo(
    () => ({ brokers, markets, timeframes }),
    [brokers, markets, timeframes],
  );

  const [pendingRuns, setPendingRuns] = useState([]);
  const [currentId, setCurrentId] = useState(null);

  // ---- server slice ------------------------------------------------
  //
  // Lazy: the list of remote backtests is fetched only when the user
  // explicitly opens the history modal (via ensureRemoteHistory) or
  // after a successful run mutation invalidates the key. We don't
  // background-fetch on every login because the response carries
  // candles/signals/positions for every backtest and can be heavy.
  // `enabled: false` keeps useQuery passive — it observes the cache
  // but never triggers its own network call.

  const remoteQuery = useQuery({
    queryKey: qk.backtests(),
    queryFn: () => api.listBacktests(),
    enabled: false,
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

  // ensureRemoteHistory is what the history modal calls on open. Uses
  // fetchQuery (not invalidate) so the call is direct and we don't
  // depend on any active observer. The promise resolves with the
  // fresh data — callers can ignore it; the cache update flips the
  // remoteQuery subscriber automatically.
  const ensureRemoteHistory = useCallback(
    () => queryClient.fetchQuery({ queryKey: qk.backtests(), queryFn: () => api.listBacktests() }),
    [queryClient],
  );

  // ---- run mutation -----------------------------------------------

  const runMutation = useMutation({
    mutationFn: async ({ strategyId, parameters, backtestParameters, candlestickSelector, signal }) => {
      const raw = await api.runBacktest({
        strategyId,
        parameters,
        backtestParameters,
        candlestickSelector,
      }, signal);
      return raw;
    },
    onSuccess: (raw) => {
      const normalized = normalizeBacktest(raw, catalogs);
      setPendingRuns((arr) => [normalized, ...arr]);
      setCurrentId(normalized.id);
      // A successful run also enters replay so the chart immediately
      // shows the candles + signals from the run.
      enterReplay({
        backtestId:  normalized.id,
        brokerId:    normalized.config.broker?.id    ?? null,
        marketId:    normalized.config.market?.id    ?? null,
        timeframeId: normalized.config.timeframe?.id ?? null,
      });
      queryClient.invalidateQueries({ queryKey: qk.backtests() });
    },
    onError: (err) => {
      pushToast(toastFromError(err, 'Failed to run backtest'));
    },
  });

  /**
   * Run a backtest end-to-end: POST /backtests/run (backend fetches candles) →
   * normalize → put on `pendingRuns` and select it.
   *
   * `config` shape (from BacktestRunModal):
   *   strategyId, strategyAcronym, strategyName, capital, commissionPct,
   *   slippagePct, riskPerTrade, broker, market, timeframe, parameters,
   *   from (unix seconds, optional), to (unix seconds, optional)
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

  // ---- delete mutation --------------------------------------------

  const deleteMutation = useMutation({
    mutationFn: (id) => api.deleteBacktest(id),
    onSuccess: (_data, id) => {
      queryClient.setQueryData(qk.backtests(), (prev) =>
        Array.isArray(prev) ? prev.filter((b) => b.id !== id) : prev,
      );
      queryClient.invalidateQueries({ queryKey: qk.backtests() });
      setPendingRuns((arr) => arr.filter((r) => r.id !== id));
      setCurrentId((cur) => {
        if (cur === id) {
          // Deleting the currently-selected run drops the chart back
          // to live so the user isn't staring at a frozen chart whose
          // backing data just disappeared.
          resumeLiveMarket();
          return null;
        }
        return cur;
      });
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

  const history = useMemo(
    () => [...pendingRuns, ...remoteRuns],
    [pendingRuns, remoteRuns],
  );

  const current = useMemo(
    () => history.find((r) => r.id === currentId) || null,
    [history, currentId],
  );

  /**
   * Select a past run + enter replay mode. This is the single
   * coordinator: setting currentId without entering replay would
   * leave the chart on live data while the workbench tab shows the
   * run's metrics — confusing. Always do both together.
   */
  const selectRun = useCallback((id) => {
    const run = history.find((r) => r.id === id);
    if (!run) return;
    setCurrentId(id);
    enterReplay({
      backtestId:  id,
      brokerId:    run.config.broker?.id    ?? null,
      marketId:    run.config.market?.id    ?? null,
      timeframeId: run.config.timeframe?.id ?? null,
    });
  }, [history, enterReplay]);

  /**
   * Full reset: drop the workbench's selected run AND exit replay so
   * the chart goes back to live. Per docs/replay.md, "Resume live"
   * is a full reset, not just a chart unbind.
   */
  const resumeLive = useCallback(() => {
    setCurrentId(null);
    resumeLiveMarket();
  }, [resumeLiveMarket]);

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
      ensureRemoteHistory,
      selectRun,
      resumeLive,
      deleteRemoteRun,
    }),
    [history, pendingRuns, remoteRuns, current, currentId,
     remoteQuery.isLoading, remoteQuery.error, runMutation.isPending,
     runBacktest, ensureRemoteHistory, selectRun, resumeLive, deleteRemoteRun],
  );

  return <BacktestsContext.Provider value={value}>{children}</BacktestsContext.Provider>;
}

export function useBacktests() {
  const ctx = useContext(BacktestsContext);
  if (!ctx) throw new Error('useBacktests must be used inside BacktestsProvider');
  return ctx;
}

import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import * as api from '../lib/api';
import { qk } from '../lib/queryClient';
import { mockStartingPrice } from '../mocks/syntheticPrice';
import { useToasts, toastFromError } from './ToastsContext';

const MarketContext = createContext(null);

/**
 * Holds the user's current selection (broker, market, timeframe) and a
 * mock live price that drifts every second.
 *
 * Catalog data — brokers, markets, timeframes — comes from artemis via
 * TanStack Query. Markets are scoped to a broker via `brokerId`; since
 * the proto only carries the id, we join client-side against the
 * brokers list and expose `brokerById` for callers (the broker dropdown
 * groups markets by broker name).
 *
 * Markets are enriched with a derived `pair` ("BTC/USDT") for display.
 * The mock live ticker seeds itself from mocks/syntheticPrice.js — the
 * proto doesn't carry a price field; that lookup vanishes when a real
 * ticker feed lands.
 *
 * Replay mode (see docs/replay.md):
 *   mode === 'replay' overrides the active broker/market/timeframe with
 *   IDs from `replay.*Id`. The user's underlying preferred selection
 *   (brokerId/marketId/timeframeId state) is preserved so resumeLive()
 *   snaps back to whatever they had picked. selectBrokerMarket and
 *   setTimeframeId no-op while replaying — the topbar dropdowns are
 *   disabled at the UI layer, but the no-op is a defensive guard so a
 *   stray call from anywhere can't drift the chart out of replay.
 */
export function MarketProvider({ children }) {
  const { pushToast } = useToasts();

  const brokersQuery = useQuery({
    queryKey: qk.brokers(),
    queryFn: () => api.listBrokers(),
  });

  const marketsQuery = useQuery({
    queryKey: qk.markets(),
    queryFn: () => api.listMarkets().then((list) => list.map(enrichMarket)),
  });

  const timeframesQuery = useQuery({
    queryKey: qk.timeframes(),
    queryFn: () => api.listTimeframes(),
  });

  // Toasts on failure.
  useEffect(() => {
    if (brokersQuery.error) {
      pushToast(toastFromError(brokersQuery.error, 'Failed to load brokers'));
    }
  }, [brokersQuery.error, pushToast]);
  useEffect(() => {
    if (marketsQuery.error) {
      pushToast(toastFromError(marketsQuery.error, 'Failed to load markets'));
    }
  }, [marketsQuery.error, pushToast]);
  useEffect(() => {
    if (timeframesQuery.error) {
      pushToast(toastFromError(timeframesQuery.error, 'Failed to load timeframes'));
    }
  }, [timeframesQuery.error, pushToast]);

  // useMemo so the `?? []` fallback returns a stable reference on
  // renders where the query data is still undefined — otherwise every
  // dep array downstream churns on every render.
  const brokers    = useMemo(() => brokersQuery.data    ?? [], [brokersQuery.data]);
  const markets    = useMemo(() => marketsQuery.data    ?? [], [marketsQuery.data]);
  const timeframes = useMemo(() => timeframesQuery.data ?? [], [timeframesQuery.data]);

  // User's preferred live selection. Replay overrides what the chart
  // sees but does not touch this state.
  const [brokerId, setBrokerId] = useState(null);
  const [marketId, setMarketId] = useState(null);
  const [timeframeId, setTimeframeId] = useState(null);

  // Replay state. null = live mode.
  const [replay, setReplay] = useState(null);
  const mode = replay ? 'replay' : 'live';

  // Once brokers + markets are loaded, default the selection to the
  // first broker that has at least one market.
  useEffect(() => {
    if (brokerId != null || marketId != null) return;
    if (!brokers.length || !markets.length) return;
    for (const b of brokers) {
      const first = markets.find((m) => m.brokerId === b.id);
      if (first) {
        setBrokerId(b.id);
        setMarketId(first.id);
        break;
      }
    }
  }, [brokers, markets, brokerId, marketId]);

  // Default timeframe: prefer "15m", otherwise first.
  useEffect(() => {
    if (timeframeId != null || !timeframes.length) return;
    const def = timeframes.find((tf) => tf.acronym === '15m') ?? timeframes[0];
    setTimeframeId(def.id);
  }, [timeframes, timeframeId]);

  // ---- Derived selections ------------------------------------------

  const brokerById = useMemo(() => {
    const m = new Map();
    for (const b of brokers) m.set(b.id, b);
    return m;
  }, [brokers]);

  // Effective IDs flow through these. In replay we read from `replay`;
  // in live we read from user state. Falls back to a bare {id} object
  // if the catalog doesn't have the row (e.g. the broker was deleted
  // since the backtest was run) so the chart legend stays renderable.
  const effectiveBrokerId    = replay ? replay.brokerId    : brokerId;
  const effectiveMarketId    = replay ? replay.marketId    : marketId;
  const effectiveTimeframeId = replay ? replay.timeframeId : timeframeId;

  const broker = useMemo(() => {
    if (effectiveBrokerId == null) return null;
    return brokerById.get(effectiveBrokerId) || { id: effectiveBrokerId, name: '' };
  }, [brokerById, effectiveBrokerId]);

  const market = useMemo(() => {
    if (effectiveMarketId == null) return null;
    return markets.find((m) => m.id === effectiveMarketId) || { id: effectiveMarketId, symbol: '', base: '', pair: '' };
  }, [markets, effectiveMarketId]);

  const timeframe = useMemo(() => {
    if (effectiveTimeframeId == null) return null;
    return timeframes.find((t) => t.id === effectiveTimeframeId) || { id: effectiveTimeframeId, acronym: '', name: '' };
  }, [timeframes, effectiveTimeframeId]);

  // ---- Mock live price ---------------------------------------------

  const [price, setPrice] = useState(0);
  const [prevPrice, setPrevPrice] = useState(0);

  useEffect(() => {
    if (!market || mode === 'replay') return;
    const seed = mockStartingPrice(market.symbol);
    setPrice(seed);
    setPrevPrice(seed);
  }, [market, mode]);

  useEffect(() => {
    if (mode === 'replay') return undefined;
    const id = setInterval(() => {
      setPrice((p) => {
        if (!p) return p;
        const drift = (Math.random() - 0.5) * 0.0025;
        return Math.max(0, p * (1 + drift));
      });
    }, 1000);
    return () => clearInterval(id);
  }, [mode]);

  useEffect(() => {
    if (mode === 'replay') return undefined;
    const id = setInterval(() => setPrevPrice(price), 8000);
    return () => clearInterval(id);
  }, [price, mode]);

  const selectBrokerMarket = useCallback((nextBrokerId, nextMarketId) => {
    if (replay) return; // locked while replaying
    setBrokerId(nextBrokerId);
    setMarketId(nextMarketId);
  }, [replay]);

  const setTimeframeIdGated = useCallback((nextTimeframeId) => {
    if (replay) return; // locked while replaying
    setTimeframeId(nextTimeframeId);
  }, [replay]);

  const enterReplay = useCallback((ctx) => {
    if (!ctx?.backtestId) return;
    setReplay({
      backtestId:  ctx.backtestId,
      brokerId:    ctx.brokerId    ?? null,
      marketId:    ctx.marketId    ?? null,
      timeframeId: ctx.timeframeId ?? null,
    });
  }, []);

  const resumeLive = useCallback(() => setReplay(null), []);

  const value = useMemo(
    () => ({
      brokers,
      brokerById,
      markets,
      timeframes,
      brokerId,
      marketId,
      timeframeId,
      broker,
      market,
      timeframe,
      price,
      prevPrice,
      selectBrokerMarket,
      setTimeframeId: setTimeframeIdGated,
      mode,
      replay,
      enterReplay,
      resumeLive,
    }),
    [brokers, brokerById, markets, timeframes, brokerId, marketId, timeframeId,
     broker, market, timeframe, price, prevPrice, selectBrokerMarket,
     setTimeframeIdGated, mode, replay, enterReplay, resumeLive],
  );

  return <MarketContext.Provider value={value}>{children}</MarketContext.Provider>;
}

export function useMarket() {
  const ctx = useContext(MarketContext);
  if (!ctx) throw new Error('useMarket must be used inside MarketProvider');
  return ctx;
}

/**
 * Attach display-only fields to a raw Market: a "BTC/USDT" pair string
 * for label use. The starting price for the demo ticker is computed
 * elsewhere via mockStartingPrice(market.symbol) — see mocks/syntheticPrice.js.
 */
function enrichMarket(m) {
  return { ...m, pair: `${m.symbol}/${m.base}` };
}

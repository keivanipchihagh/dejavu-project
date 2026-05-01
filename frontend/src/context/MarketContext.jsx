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
    queryFn: () => api.listTimeframes().then((list) =>
      list.map((tf) => ({ ...tf, group: groupForSeconds(tf.seconds) })),
    ),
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

  const brokers    = brokersQuery.data    ?? [];
  const markets    = marketsQuery.data    ?? [];
  const timeframes = timeframesQuery.data ?? [];

  const [brokerId, setBrokerId] = useState(null);
  const [marketId, setMarketId] = useState(null);
  const [timeframeId, setTimeframeId] = useState(null);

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

  const broker    = useMemo(() => brokerById.get(brokerId) || null, [brokerById, brokerId]);
  const market    = useMemo(() => markets.find((m) => m.id === marketId) || null, [markets, marketId]);
  const timeframe = useMemo(() => timeframes.find((t) => t.id === timeframeId) || null, [timeframes, timeframeId]);

  // ---- Mock live price ---------------------------------------------

  const [price, setPrice] = useState(0);
  const [prevPrice, setPrevPrice] = useState(0);

  useEffect(() => {
    if (!market) return;
    const seed = mockStartingPrice(market.symbol);
    setPrice(seed);
    setPrevPrice(seed);
  }, [market]);

  useEffect(() => {
    const id = setInterval(() => {
      setPrice((p) => {
        if (!p) return p;
        const drift = (Math.random() - 0.5) * 0.0025;
        return Math.max(0, p * (1 + drift));
      });
    }, 1000);
    return () => clearInterval(id);
  }, []);

  useEffect(() => {
    const id = setInterval(() => setPrevPrice(price), 8000);
    return () => clearInterval(id);
  }, [price]);

  const selectBrokerMarket = useCallback((nextBrokerId, nextMarketId) => {
    setBrokerId(nextBrokerId);
    setMarketId(nextMarketId);
  }, []);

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
      setTimeframeId,
    }),
    [brokers, brokerById, markets, timeframes, brokerId, marketId, timeframeId,
     broker, market, timeframe, price, prevPrice, selectBrokerMarket],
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

function groupForSeconds(seconds) {
  if (seconds < 3600) return 'Minutes';
  if (seconds < 86400) return 'Hours';
  return 'Days';
}

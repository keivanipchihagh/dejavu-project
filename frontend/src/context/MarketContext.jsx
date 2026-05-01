import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react';
import * as api from '../lib/api';
import { useToasts, toastFromError } from './ToastsContext';

const MarketContext = createContext(null);

/**
 * Holds the user's current selection (broker, market, timeframe) and a
 * mock live price that drifts every second. The catalog data — brokers,
 * markets, timeframes — is fetched from artemis on page-load.
 *
 * Markets are scoped to a broker via `brokerId`. Since the proto only
 * carries `Market.brokerId` (not the broker name), we join client-side
 * against `/brokers/list` and expose a `brokerById` map for callers.
 *
 * The chart's mock price ticker still needs a starting price per market
 * — the proto doesn't carry one, so we synthesize a stable basePrice
 * from the market id. Replace once a real ticker feed lands.
 */
export function MarketProvider({ children }) {
  const { pushToast } = useToasts();

  const [brokers, setBrokers] = useState([]);
  const [markets, setMarkets] = useState([]);
  const [timeframes, setTimeframes] = useState([]);

  const [brokerId, setBrokerId] = useState(null);
  const [marketId, setMarketId] = useState(null);
  const [timeframeId, setTimeframeId] = useState(null);

  // ---- Initial load -------------------------------------------------

  useEffect(() => {
    let cancelled = false;

    Promise.all([api.listBrokers(), api.listMarkets()])
      .then(([rawBrokers, rawMarkets]) => {
        if (cancelled) return;
        const enrichedMarkets = rawMarkets.map(enrichMarket);
        setBrokers(rawBrokers);
        setMarkets(enrichedMarkets);
        // Default the selection to the first broker that has at least
        // one market. Skip if the user already picked something.
        if (brokerId == null && marketId == null) {
          for (const b of rawBrokers) {
            const first = enrichedMarkets.find((m) => m.brokerId === b.id);
            if (first) {
              setBrokerId(b.id);
              setMarketId(first.id);
              break;
            }
          }
        }
      })
      .catch((err) => {
        if (cancelled) return;
        pushToast(toastFromError(err, 'Failed to load brokers / markets'));
      });

    return () => { cancelled = true; };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    let cancelled = false;
    api.listTimeframes()
      .then((list) => {
        if (cancelled) return;
        const grouped = list.map((tf) => ({ ...tf, group: groupForSeconds(tf.seconds) }));
        setTimeframes(grouped);
        if (timeframeId == null && grouped.length > 0) {
          // Pick "15m" if available, otherwise the first.
          const def = grouped.find((tf) => tf.acronym === '15m') ?? grouped[0];
          setTimeframeId(def.id);
        }
      })
      .catch((err) => {
        if (cancelled) return;
        pushToast(toastFromError(err, 'Failed to load timeframes'));
      });
    return () => { cancelled = true; };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // ---- Derived selections ------------------------------------------

  const brokerById = useMemo(() => {
    const m = new Map();
    for (const b of brokers) m.set(b.id, b);
    return m;
  }, [brokers]);

  const broker = useMemo(
    () => brokerById.get(brokerId) || null,
    [brokerById, brokerId],
  );
  const market = useMemo(
    () => markets.find((m) => m.id === marketId) || null,
    [markets, marketId],
  );
  const timeframe = useMemo(
    () => timeframes.find((t) => t.id === timeframeId) || null,
    [timeframes, timeframeId],
  );

  // ---- Mock live price ---------------------------------------------

  const [price, setPrice] = useState(0);
  const [prevPrice, setPrevPrice] = useState(0);

  useEffect(() => {
    if (!market) return;
    setPrice(market.basePrice);
    setPrevPrice(market.basePrice);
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
 * Tag a Market record with display niceties: a "BTC/USDT" pair string
 * and a deterministic `basePrice` for the demo ticker. Once the backend
 * ships real prices these can be replaced.
 */
function enrichMarket(m) {
  return {
    ...m,
    pair: `${m.symbol}/${m.base}`,
    basePrice: synthBasePrice(m.symbol),
  };
}

// Stable per-symbol starting price so different markets don't all start
// at the same number. Pulled from a small lookup; falls back to a
// hash-derived value for unknown symbols.
const SYNTH_PRICES = {
  BTC: 67_452.31,
  ETH: 3_478.12,
  SOL: 184.55,
  BNB: 612.40,
  XRP: 0.612,
  KCS: 9.48,
  AVAX: 36.21,
  DOGE: 0.142,
  ADA: 0.452,
  LTC: 84.7,
  DOT: 7.21,
};

function synthBasePrice(symbol) {
  if (SYNTH_PRICES[symbol]) return SYNTH_PRICES[symbol];
  let h = 0;
  for (let i = 0; i < symbol.length; i += 1) h = (h * 31 + symbol.charCodeAt(i)) | 0;
  // Map hash to a price between 0.5 and 5000.
  const norm = ((Math.abs(h) % 100000) / 100000);
  return 0.5 + norm * 4999.5;
}

function groupForSeconds(seconds) {
  if (seconds < 3600) return 'Minutes';
  if (seconds < 86400) return 'Hours';
  return 'Days';
}

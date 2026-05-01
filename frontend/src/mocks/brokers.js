/**
 * Fixtures used ONLY by the alert-stream mock (mocks/alertStream.js)
 * to fabricate random broker / market combinations for incoming alerts.
 *
 * The canonical broker + market list now comes from the artemis API
 * (see MarketContext). When the alert stream is replaced by a real
 * WebSocket feed, this file goes away with it.
 */

const market = (id, symbol, basePrice) => ({
  id,
  symbol,
  base: 'USDT',
  pair: `${symbol}/USDT`,
  enabled: true,
  basePrice,
});

export const BROKERS = [
  {
    id: 1,
    name: 'Binance',
    markets: [
      market(101, 'BTC',  67452.31),
      market(102, 'ETH',  3478.12),
      market(103, 'SOL',  184.55),
      market(104, 'BNB',  612.40),
      market(105, 'XRP',  0.612),
    ],
  },
  {
    id: 2,
    name: 'KuCoin',
    markets: [
      market(201, 'BTC',  67448.10),
      market(202, 'ETH',  3477.55),
      market(203, 'KCS',  9.48),
      market(204, 'AVAX', 36.21),
    ],
  },
  {
    id: 3,
    name: 'Nobitex',
    markets: [
      market(301, 'BTC',  67460.00),
      market(302, 'ETH',  3479.00),
      market(303, 'DOGE', 0.142),
    ],
  },
];

export const DEFAULT_BROKER_ID = 1;
export const DEFAULT_MARKET_ID = 101;

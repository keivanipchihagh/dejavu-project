/**
 * Mock strategies. Real schema lives in artemis Strategy proto.
 * Used by alert mock to build human-readable alert payloads.
 */

export const STRATEGIES = [
  { id: 'macd-cross', name: 'MACD Crossover',     acronym: 'MACD-X',   indicator: 'MACD' },
  { id: 'rsi-bounds', name: 'RSI Bounds',         acronym: 'RSI-B',    indicator: 'RSI' },
  { id: 'bb-squeeze', name: 'Bollinger Squeeze',  acronym: 'BB-SQ',    indicator: 'BB' },
  { id: 'ema-stack',  name: 'EMA Trend Stack',    acronym: 'EMA-3',    indicator: 'EMA' },
  { id: 'stoch-flip', name: 'Stochastic Flip',    acronym: 'STO-F',    indicator: 'Stoch' },
];

export const USER = {
  id: 1,
  firstName: 'Keivan',
  lastName: 'Hagh',
  email: 'k.hagh@dejavu.io',
  avatar: null,
};

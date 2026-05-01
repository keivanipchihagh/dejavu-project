/**
 * Fixtures used ONLY by the alert-stream mock to pick a random timeframe
 * for fabricated alerts.
 *
 * The canonical timeframe list now comes from /api/v1/timeframes/list at
 * page-load (see MarketContext). When the alert stream is replaced by
 * a real WebSocket feed, this file goes away with it.
 */

export const TIMEFRAMES = [
  { id: 1, acronym: '1m',  name: '1 Minute',   seconds: 60,     enabled: true, group: 'Minutes' },
  { id: 2, acronym: '5m',  name: '5 Minutes',  seconds: 300,    enabled: true, group: 'Minutes' },
  { id: 3, acronym: '15m', name: '15 Minutes', seconds: 900,    enabled: true, group: 'Minutes' },
  { id: 4, acronym: '30m', name: '30 Minutes', seconds: 1800,   enabled: true, group: 'Minutes' },
  { id: 5, acronym: '1h',  name: '1 Hour',     seconds: 3600,   enabled: true, group: 'Hours' },
  { id: 6, acronym: '4h',  name: '4 Hours',    seconds: 14400,  enabled: true, group: 'Hours' },
  { id: 7, acronym: '12h', name: '12 Hours',   seconds: 43200,  enabled: true, group: 'Hours' },
  { id: 8, acronym: '1d',  name: '1 Day',      seconds: 86400,  enabled: true, group: 'Days' },
  { id: 9, acronym: '1w',  name: '1 Week',     seconds: 604800, enabled: true, group: 'Days' },
];

export const DEFAULT_TIMEFRAME_ID = 3; // 15m

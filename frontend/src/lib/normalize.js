/**
 * Normalizers that convert artemis proto-shaped JSON into the flat
 * shape the frontend already uses everywhere.
 *
 * Why both layers? The proto's `Parameter` uses a oneof for the default
 * (default_int / default_float / default_bool / default_string), which
 * comes through as separate camelCase keys on the wire. The UI just
 * wants `param.default` regardless of type.
 */

/** Map proto ParameterType enum values to the frontend's existing strings. */
const PARAM_TYPES = {
  PARAMETER_TYPE_UNSPECIFIED: 'PARAMETER_INT',
  PARAMETER_INT:    'PARAMETER_INT',
  PARAMETER_FLOAT:  'PARAMETER_FLOAT',
  PARAMETER_BOOL:   'PARAMETER_BOOL',
  PARAMETER_SELECT: 'PARAMETER_SELECT',
};

function pickDefault(p) {
  if (p.defaultInt    !== undefined) return p.defaultInt;
  if (p.defaultFloat  !== undefined) return p.defaultFloat;
  if (p.defaultBool   !== undefined) return p.defaultBool;
  if (p.defaultString !== undefined) return p.defaultString;
  return null;
}

export function normalizeParameter(p) {
  return {
    name: p.name,
    type: PARAM_TYPES[p.type] || 'PARAMETER_INT',
    options: p.options || [],
    numeric: p.numeric
      ? { min: p.numeric.min ?? 0, max: p.numeric.max ?? 0, step: p.numeric.step ?? 1 }
      : null,
    default: pickDefault(p),
  };
}

export function normalizeIndicator(i) {
  if (!i) return null;
  return {
    id: i.id,
    name: i.name,
    acronym: i.acronym,
    description: i.description ?? '',
    category: i.category ?? '',
    tags: i.tags ?? [],
    parameters: (i.parameters ?? []).map(normalizeParameter),
  };
}

/**
 * Convert a proto-shaped Backtest (as returned by /backtests/list and
 * /backtests/get/:id) into the flat shape the workbench renders.
 *
 *   - timestamps: proto sends seconds, frontend uses ms
 *   - positions[] → trades[] (one trade per round-trip)
 *   - synthesizes an equity curve from the trade pnl sequence (backend
 *     does not ship one yet)
 *   - resolves broker/market/timeframe IDs against the supplied
 *     catalogs so consumers see full objects instead of bare ids.
 *     The proto carries the IDs but not the names; passing in the
 *     catalogs from MarketContext lets us show "Binance · BTC/USDT · 1H"
 *     without a separate lookup at every render site.
 *
 *   catalogs = { brokers: [], markets: [], timeframes: [] }   (any may be empty)
 */
export function normalizeBacktest(raw, catalogs = {}) {
  if (!raw) return null;
  const params = raw.backtestParameters ?? {};
  const strategy = params.strategy ?? {};
  const capital = Number(params.capital ?? 0);

  const trades = (raw.positions ?? [])
    .map((p, i) => positionToTrade(p, i))
    .filter(Boolean);

  // Backend doesn't ship an equity curve yet — synthesize it from the
  // trade pnl sequence so the workbench has something to draw.
  // (See docs/loose-ends.md: drop this once /backtests/* returns equity.)
  const equity = synthEquityCurve(capital, trades);

  const sel = raw.candlestickSelector ?? {};
  const brokerId    = Number(sel.brokerId    ?? 0) || null;
  const marketId    = Number(sel.marketId    ?? 0) || null;
  const timeframeId = Number(sel.timeframeId ?? 0) || null;
  const broker = brokerId
    ? (catalogs.brokers ?? []).find((b) => b.id === brokerId) ?? { id: brokerId, name: '' }
    : null;
  const market = marketId
    ? (catalogs.markets ?? []).find((m) => m.id === marketId) ?? { id: marketId, symbol: '', base: '', pair: '' }
    : null;
  const timeframe = timeframeId
    ? (catalogs.timeframes ?? []).find((t) => t.id === timeframeId) ?? { id: timeframeId, acronym: '', name: '' }
    : null;

  // Candles + signals power the chart in replay mode (see docs/replay.md).
  // Both come from the proto in proto-seconds; convert to ms so they
  // line up with the rest of the frontend's time domain.
  const candlesticks = (raw.candlesticks ?? []).map((c) => ({
    timestamp: secondsToMs(c.timestamp),
    open:   Number(c.open   ?? 0),
    high:   Number(c.high   ?? 0),
    low:    Number(c.low    ?? 0),
    close:  Number(c.close  ?? 0),
    volume: Number(c.volume ?? 0),
  }));
  const signals = (raw.signals ?? []).map((s, i) => ({
    id:        s.id || `sig-${i + 1}`,
    side:      s.side === 'SIGNAL_SIDE_SELL' ? 'SELL' : 'BUY',
    timestamp: secondsToMs(s.timestamp),
  }));

  const m = raw.metrics ?? {};
  return {
    id: raw.id,
    createdAt: secondsToMs(raw.createdAt),
    source: 'remote',
    config: {
      strategyId: strategy.id || '',
      strategyAcronym: strategy.acronym || '—',
      strategyName: strategy.name || strategy.id || 'Strategy',
      capital,
      commissionPct: Number(params.commissionPtc ?? 0) * 100,
      slippagePct: Number(params.slippage ?? 0) * 100,
      riskPerTrade: Number(params.riskPerTrade ?? 0),
      broker,
      market,
      timeframe,
      // Per-run strategy parameters with their resolved default values.
      // Optimization results read this to show which parameter combo
      // produced each row.
      strategyParameters: (strategy.parameters ?? []).map(normalizeParameter),
    },
    candlesticks,
    signals,
    trades,
    metrics: {
      totalTrades:    Number(m.totalTrades ?? trades.length),
      winningTrades:  Number(m.winningTrades ?? 0),
      losingTrades:   Number(m.losingTrades ?? 0),
      winRate:        normalizeRate(m.winRate),
      totalPnl:       Number(m.totalPnl ?? 0),
      totalReturn:    Number(m.totalReturn ?? 0),
      avgTradePnl:    Number(m.avgTradePnl ?? 0),
      profitFactor:   Number(m.profitFactor ?? 0),
      largestWin:     Number(m.largestWin ?? 0),
      largestLoss:    Number(m.largestLoss ?? 0),
      maxDrawdown:    Number(m.maxDrawdown ?? 0),
    },
    equity,
  };
}

function secondsToMs(v) {
  // proto int64 may arrive as a string in JSON; coerce.
  const n = typeof v === 'string' ? Number(v) : v;
  if (!Number.isFinite(n) || n <= 0) return Date.now();
  // Heuristic: treat values clearly below year-3000-in-ms as seconds.
  return n < 1e12 ? n * 1000 : n;
}

/** Some backends return win rate as 0–1, others as 0–100. Normalize to 0–1. */
function normalizeRate(v) {
  const n = Number(v);
  if (!Number.isFinite(n)) return 0;
  return n > 1 ? n / 100 : n;
}

/**
 * Cumulative-pnl equity curve, starting at `capital` and adding each
 * trade's pnl. Length = trades + 1. Pure helper — extracted from the
 * normalizer so the latter stays a shape-conversion function.
 */
function synthEquityCurve(capital, trades) {
  const out = [capital];
  let running = capital;
  for (const t of trades) {
    running += t.pnl;
    out.push(running);
  }
  return out;
}

function positionToTrade(p, i) {
  if (!p) return null;
  const entry = p.entryOrder ?? {};
  const exit = p.exitOrder ?? {};
  const side = entry.side === 'ORDER_SIDE_SELL' ? 'SELL' : 'BUY';
  // Backend ids are now per-backtest int32 (1, 2, ...). Old persisted rows
  // carry uuid strings. We render index-derived keys regardless so React
  // keys are stable across both shapes; preserve the raw backend id under
  // `backendId` if a downstream consumer ever needs it.
  return {
    id:         `t-${i + 1}`,
    backendId:  p.id ?? null,
    side,
    entryAt:    secondsToMs(p.openedAt ?? entry.filledAt ?? entry.createdAt),
    entryPrice: Number(entry.price ?? 0),
    exitAt:     secondsToMs(p.closedAt ?? exit.filledAt ?? exit.createdAt),
    exitPrice:  Number(exit.price ?? 0),
    qty:        Math.abs(Number(entry.quantity ?? 0)),
    pnl:        Number(p.pnl ?? 0),
    pnlPct:     Number(p.pnlPct ?? 0),
    commission: 0,
  };
}

/**
 * Convert a proto-shaped Optimization into the flat shape the workbench
 * renders. Each optimization is a grid-search run with N child backtests
 * (one per parameter combination). We normalize each child via
 * normalizeBacktest, then pick the "best" by totalReturn so summary
 * rows can highlight it.
 *
 *   catalogs = { brokers, markets, timeframes }
 */
export function normalizeOptimization(raw, catalogs = {}) {
  if (!raw) return null;
  const strategy = raw.strategy ?? {};
  const sel = raw.candlestickSelector ?? {};
  const brokerId    = Number(sel.brokerId    ?? 0) || null;
  const marketId    = Number(sel.marketId    ?? 0) || null;
  const timeframeId = Number(sel.timeframeId ?? 0) || null;
  const broker = brokerId
    ? (catalogs.brokers ?? []).find((b) => b.id === brokerId) ?? { id: brokerId, name: '' }
    : null;
  const market = marketId
    ? (catalogs.markets ?? []).find((m) => m.id === marketId) ?? { id: marketId, symbol: '', base: '', pair: '' }
    : null;
  const timeframe = timeframeId
    ? (catalogs.timeframes ?? []).find((t) => t.id === timeframeId) ?? { id: timeframeId, acronym: '', name: '' }
    : null;

  const backtests = (raw.backtests ?? []).map((b) => normalizeBacktest(b, catalogs));
  const best = backtests.reduce(
    (acc, b) => (acc == null || b.metrics.totalReturn > acc.metrics.totalReturn ? b : acc),
    null,
  );

  return {
    id: raw.id,
    createdAt: secondsToMs(raw.createdAt),
    source: 'remote',
    strategy: {
      id: strategy.id || '',
      acronym: strategy.acronym || '—',
      name: strategy.name || strategy.id || 'Strategy',
    },
    config: { broker, market, timeframe },
    backtests,
    best,
    totalCombinations: backtests.length,
  };
}

/**
 * Convert a proto-shaped WalkForward into the flat shape the workbench
 * renders. Each walk-forward run carries a Strategy, a
 * CandlestickSelector, a Config (IS/OOS/step + mode), and N Segments.
 * Each segment is an in-sample Optimization + an out-of-sample
 * Backtest, both of which we normalize via the existing helpers.
 *
 * We also synthesize the chained OOS equity curve here so the results
 * view can render a single end-to-end line without duplicating logic
 * in the React component.
 */
export function normalizeWalkForward(raw, catalogs = {}) {
  if (!raw) return null;

  const strategy = raw.strategy ?? {};
  const sel = raw.candlestickSelector ?? {};
  const cfg = raw.config ?? {};
  const brokerId    = Number(sel.brokerId    ?? 0) || null;
  const marketId    = Number(sel.marketId    ?? 0) || null;
  const timeframeId = Number(sel.timeframeId ?? 0) || null;
  const broker = brokerId
    ? (catalogs.brokers ?? []).find((b) => b.id === brokerId) ?? { id: brokerId, name: '' }
    : null;
  const market = marketId
    ? (catalogs.markets ?? []).find((m) => m.id === marketId) ?? { id: marketId, symbol: '', base: '', pair: '' }
    : null;
  const timeframe = timeframeId
    ? (catalogs.timeframes ?? []).find((t) => t.id === timeframeId) ?? { id: timeframeId, acronym: '', name: '' }
    : null;

  const segments = (raw.segments ?? []).map((s) => ({
    isFrom:  secondsToMs(s.isFrom),
    isTo:    secondsToMs(s.isTo),
    oosFrom: secondsToMs(s.oosFrom),
    oosTo:   secondsToMs(s.oosTo),
    inSampleOptimization: normalizeOptimization(s.inSampleOptimization, catalogs),
    outOfSampleBacktest:  normalizeBacktest(s.outOfSampleBacktest, catalogs),
  }));

  // Chained OOS equity: append each segment's OOS curve, offset so the
  // starting equity of segment N+1 sits on segment N's last value. Lets
  // the UI draw one continuous line.
  let runningCap = null;
  const chainedEquity = [];
  for (const s of segments) {
    const eq = s.outOfSampleBacktest?.equity ?? [];
    if (!eq.length) continue;
    if (runningCap == null) {
      chainedEquity.push(...eq);
      runningCap = eq[eq.length - 1];
    } else {
      const delta = runningCap - eq[0];
      for (let i = 0; i < eq.length; i++) chainedEquity.push(eq[i] + delta);
      runningCap = chainedEquity[chainedEquity.length - 1];
    }
  }

  return {
    id: raw.id,
    createdAt: secondsToMs(raw.createdAt),
    source: 'remote',
    strategy: {
      id: strategy.id || '',
      acronym: strategy.acronym || '—',
      name: strategy.name || strategy.id || 'Strategy',
    },
    config: { broker, market, timeframe },
    sampleRate: Number(raw.sampleRate ?? 1),
    wfConfig: {
      isWindowSeconds:  Number(cfg.isWindowSeconds  ?? 0),
      oosWindowSeconds: Number(cfg.oosWindowSeconds ?? 0),
      stepSeconds:      Number(cfg.stepSeconds      ?? 0),
      mode:             cfg.mode === 'WALK_FORWARD_MODE_ANCHORED' ? 'anchored' : 'rolling',
    },
    segments,
    chainedEquity,
  };
}

export function normalizeStrategy(s) {
  if (!s) return null;
  return {
    id: s.id,
    name: s.name,
    acronym: s.acronym,
    description: s.description ?? '',
    category: s.category ?? '',
    tags: s.tags ?? [],
    parameters: (s.parameters ?? []).map(normalizeParameter),
    // Strategy proto carries an embedded Indicator. We only need a few
    // fields for display in the chart legend / detail modal.
    indicator: s.indicator
      ? { id: s.indicator.id, name: s.indicator.name, acronym: s.indicator.acronym }
      : null,
    indicatorAcronym: s.indicator?.acronym ?? '—',
  };
}

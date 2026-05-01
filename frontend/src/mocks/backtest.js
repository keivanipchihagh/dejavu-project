/**
 * Mock backtest runner. Real backend will replace this with the
 * artemis RunBacktest RPC — same shape so the consumer doesn't change.
 *
 * Output shape mirrors the artemis Backtest + BacktestMetrics protos:
 *   {
 *     id, createdAt, config: { strategyId, strategyAcronym, capital,
 *       commissionPct, slippagePct, riskPerTrade, broker, symbol, timeframe },
 *     trades: [{ id, side, entryAt, entryPrice, exitAt, exitPrice, qty,
 *       pnl, pnlPct, commission }],
 *     metrics: { totalTrades, winningTrades, losingTrades, winRate,
 *       totalPnl, totalReturn, avgTradePnl, profitFactor, largestWin,
 *       largestLoss, maxDrawdown },
 *     equity: number[]   // capital over time, length = trades + 1
 *   }
 */

import { mockStartingPrice } from './syntheticPrice';

let nextId = 1;

function hashCode(s) {
  let h = 0;
  for (let i = 0; i < s.length; i += 1) h = (h * 31 + s.charCodeAt(i)) | 0;
  return Math.abs(h) || 1;
}

function seededRand(seed) {
  let s = seed * 9301 + 49297;
  return () => {
    s = (s * 9301 + 49297) % 233280;
    return s / 233280;
  };
}

export function runMockBacktest(config) {
  const {
    strategyId,
    strategyAcronym,
    strategyName,
    capital = 10_000,
    commissionPct = 0.1,
    slippagePct = 0.05,
    riskPerTrade = 1,
    broker,
    market,
    timeframe,
  } = config;

  const seed = hashCode(`${strategyId}|${market?.id ?? 0}|${timeframe?.id ?? ''}|${capital}|${Date.now()}`);
  const rand = seededRand(seed);

  // --- Generate ~30 trades ---
  const tradeCount = 22 + Math.floor(rand() * 18);
  const trades = [];
  let cash = capital;
  let basePrice = market?.symbol ? mockStartingPrice(market.symbol) : 1000;
  let priceCursor = basePrice;
  const timeframeMs = (timeframe?.seconds ?? 3600) * 1000;
  const now = Date.now();
  const startedAt = now - tradeCount * timeframeMs * 24;
  let cursor = startedAt;

  // Equity curve includes the starting capital.
  const equity = [capital];
  let peak = capital;
  let maxDrawdown = 0;
  let grossProfit = 0;
  let grossLoss = 0;
  let largestWin = 0;
  let largestLoss = 0;

  for (let i = 0; i < tradeCount; i += 1) {
    const side = rand() < 0.55 ? 'BUY' : 'SELL';
    const entryAt = cursor + Math.floor(rand() * timeframeMs * 6);
    const holdBars = 4 + Math.floor(rand() * 30);
    const exitAt = entryAt + holdBars * timeframeMs;
    cursor = exitAt + Math.floor(rand() * timeframeMs * 4);

    // Slight drift in entry price so prices look real.
    const entryPrice = priceCursor * (1 + (rand() - 0.5) * 0.02);
    // Outcome bias: ~55% wins, with magnitude scaled by riskPerTrade.
    const isWin = rand() < 0.55;
    const moveMag = (0.005 + rand() * 0.045) * (riskPerTrade || 1);
    const dir = isWin ? 1 : -1;
    const isLong = side === 'BUY';
    const exitPrice = entryPrice * (1 + (isLong ? dir : -dir) * moveMag);
    priceCursor = exitPrice;

    // Position sizing: risk 1% of equity at the start of the trade.
    const riskAmount = cash * 0.01 * (riskPerTrade || 1);
    const qty = Math.max(1e-6, riskAmount / (entryPrice * (moveMag || 0.01)));

    const grossPnl = isLong
      ? (exitPrice - entryPrice) * qty
      : (entryPrice - exitPrice) * qty;
    const commission = (entryPrice + exitPrice) * qty * (commissionPct / 100);
    const slippageCost = (entryPrice + exitPrice) * qty * (slippagePct / 100);
    const pnl = grossPnl - commission - slippageCost;
    const pnlPct = (pnl / cash) * 100;

    cash += pnl;
    equity.push(cash);
    if (cash > peak) peak = cash;
    const dd = (peak - cash) / peak;
    if (dd > maxDrawdown) maxDrawdown = dd;

    if (pnl >= 0) {
      grossProfit += pnl;
      if (pnl > largestWin) largestWin = pnl;
    } else {
      grossLoss += -pnl;
      if (pnl < largestLoss) largestLoss = pnl;
    }

    trades.push({
      id: `t-${i + 1}`,
      side,
      entryAt,
      entryPrice,
      exitAt,
      exitPrice,
      qty,
      pnl,
      pnlPct,
      commission: commission + slippageCost,
    });
  }

  const winningTrades = trades.filter((t) => t.pnl >= 0).length;
  const losingTrades = trades.length - winningTrades;
  const totalPnl = cash - capital;
  const totalReturn = (totalPnl / capital) * 100;
  const winRate = trades.length ? winningTrades / trades.length : 0;
  const profitFactor = grossLoss > 0 ? grossProfit / grossLoss : grossProfit > 0 ? Infinity : 0;
  const avgTradePnl = trades.length ? totalPnl / trades.length : 0;

  return {
    id: `bt-${nextId++}`,
    createdAt: now,
    config: {
      strategyId,
      strategyAcronym: strategyAcronym ?? '—',
      strategyName: strategyName ?? strategyId ?? 'Unknown strategy',
      capital,
      commissionPct,
      slippagePct,
      riskPerTrade,
      broker: broker ? { id: broker.id, name: broker.name } : null,
      market: market
        ? { id: market.id, symbol: market.symbol, base: market.base, pair: market.pair }
        : null,
      timeframe: timeframe
        ? { id: timeframe.id, acronym: timeframe.acronym, name: timeframe.name }
        : null,
    },
    trades,
    metrics: {
      totalTrades: trades.length,
      winningTrades,
      losingTrades,
      winRate,
      totalPnl,
      totalReturn,
      avgTradePnl,
      profitFactor,
      largestWin,
      largestLoss,
      maxDrawdown: maxDrawdown * 100,
    },
    equity,
  };
}

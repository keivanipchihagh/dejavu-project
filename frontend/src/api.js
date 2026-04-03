export const API_BASE = import.meta.env.VITE_API_BASE ?? "/api/v1";

// --- Mock data ---
// Generate realistic mock trades from signals
function generateMockTrades(signals, capital) {
  const trades = [];
  let price = 42000 + Math.random() * 5000;
  for (let i = 0; i < signals.length; i++) {
    const s = signals[i];
    const slippage = (Math.random() - 0.5) * 100;
    price += (Math.random() - 0.48) * 800 + slippage;
    if (price < 1000) price = 1000 + Math.random() * 500;
    const qty = (capital * 0.1) / price;
    trades.push({
      id: `t-${i}`,
      side: s.side,
      quantity: Math.round(qty * 10000) / 10000,
      price: Math.round(price * 100) / 100,
      commission: Math.round(price * qty * 0.001 * 100) / 100,
      createdAt: s.timestamp,
    });
  }
  return trades;
}

function generateMockCandlesticks(numCandles, startTs) {
  const candles = [];
  let price = 42000 + Math.random() * 3000;
  for (let i = 0; i < numCandles; i++) {
    const open = price;
    const change = (Math.random() - 0.48) * 600;
    const close = open + change;
    const high = Math.max(open, close) + Math.random() * 300;
    const low = Math.min(open, close) - Math.random() * 300;
    const volume = 50 + Math.random() * 200;
    candles.push({ timestamp: startTs + i * 86400, open: Math.round(open * 100) / 100, high: Math.round(high * 100) / 100, low: Math.round(low * 100) / 100, close: Math.round(close * 100) / 100, volume: Math.round(volume * 100) / 100 });
    price = close + (Math.random() - 0.5) * 200;
    if (price < 1000) price = 1000 + Math.random() * 500;
  }
  return candles;
}

function generateBacktestWithTrades(id, numSignals, capital, commPtc, createdAt) {
  const startTs = 1700000000;
  const signals = Array.from({ length: numSignals }, (_, i) => ({
    id: `s${i}`,
    side: i % 2 === 0 ? 1 : 2,
    timestamp: startTs + i * 86400 + Math.floor(Math.random() * 3600),
  }));
  const candlesticks = generateMockCandlesticks(Math.max(numSignals + 10, 40), startTs);
  return {
    id,
    signals,
    trades: generateMockTrades(signals, capital),
    candlesticks,
    backtestParameters: { capital, commissionPtc: commPtc },
    createdAt,
  };
}

const MOCK = {
  strategies: [
    { id: "1", name: "RSI Overbought/Oversold", acronym: "RSI-OB", description: "Classic RSI threshold strategy", category: "Oscillator", tags: ["momentum"], parameters: [{ name: "period", type: 1, numeric: { min: 2, max: 100, step: 1 }, defaultInt: 14 }, { name: "overbought", type: 1, numeric: { min: 50, max: 100, step: 1 }, defaultInt: 70 }, { name: "oversold", type: 1, numeric: { min: 0, max: 50, step: 1 }, defaultInt: 30 }], indicator: { id: "1", name: "RSI", acronym: "RSI" } },
    { id: "2", name: "MACD Crossover", acronym: "MACD-X", description: "MACD line crosses signal line", category: "Trend", tags: ["trend"], parameters: [{ name: "fast_period", type: 1, numeric: { min: 2, max: 50, step: 1 }, defaultInt: 12 }, { name: "slow_period", type: 1, numeric: { min: 2, max: 100, step: 1 }, defaultInt: 26 }, { name: "signal_period", type: 1, numeric: { min: 2, max: 50, step: 1 }, defaultInt: 9 }], indicator: { id: "2", name: "MACD", acronym: "MACD" } },
    { id: "3", name: "Stochastic Crossover", acronym: "STOCH-X", description: "Stochastic %K crosses %D", category: "Oscillator", tags: ["momentum"], parameters: [{ name: "k_period", type: 1, numeric: { min: 2, max: 50, step: 1 }, defaultInt: 14 }, { name: "d_period", type: 1, numeric: { min: 2, max: 50, step: 1 }, defaultInt: 3 }], indicator: { id: "3", name: "Stochastic", acronym: "STOCH" } },
    { id: "4", name: "Bollinger Band Bounce", acronym: "BB-B", description: "Price bounces off Bollinger Bands", category: "Volatility", tags: ["mean-reversion"], parameters: [{ name: "period", type: 1, numeric: { min: 2, max: 100, step: 1 }, defaultInt: 20 }, { name: "std_dev", type: 2, numeric: { min: 0.5, max: 4, step: 0.5 }, defaultFloat: 2.0 }], indicator: { id: "4", name: "Bollinger Bands", acronym: "BB" } },
    { id: "5", name: "EMA Crossover", acronym: "EMA-X", description: "Fast EMA crosses slow EMA", category: "Trend", tags: ["trend"], parameters: [{ name: "fast_period", type: 1, numeric: { min: 2, max: 50, step: 1 }, defaultInt: 9 }, { name: "slow_period", type: 1, numeric: { min: 2, max: 200, step: 1 }, defaultInt: 21 }], indicator: { id: "5", name: "EMA", acronym: "EMA" } },
  ],
  indicators: [
    { id: "1", name: "Relative Strength Index", acronym: "RSI", description: "The Relative Strength Index (RSI) is a momentum oscillator that measures the speed and magnitude of recent price changes to evaluate overbought or oversold conditions. It oscillates between 0 and 100, with readings above 70 typically indicating overbought conditions and below 30 indicating oversold. RSI is calculated using average gains and losses over a specified period, making it useful for identifying potential reversal points and confirming trend strength.", category: "Oscillator", tags: ["momentum"], parameters: [{ name: "period", type: 1, numeric: { min: 2, max: 100, step: 1 }, defaultInt: 14 }] },
    { id: "2", name: "MACD", acronym: "MACD", description: "Moving Average Convergence Divergence (MACD) is a trend-following momentum indicator that shows the relationship between two exponential moving averages of a security's price. It consists of the MACD line (difference between fast and slow EMAs), a signal line (EMA of the MACD line), and a histogram showing their divergence.", category: "Trend", tags: ["trend", "momentum"], parameters: [{ name: "fast_period", type: 1, numeric: { min: 2, max: 50, step: 1 }, defaultInt: 12 }, { name: "slow_period", type: 1, numeric: { min: 2, max: 100, step: 1 }, defaultInt: 26 }, { name: "signal_period", type: 1, numeric: { min: 2, max: 50, step: 1 }, defaultInt: 9 }] },
    { id: "3", name: "Stochastic Oscillator", acronym: "STOCH", description: "The Stochastic Oscillator is a momentum indicator comparing a security's closing price to its price range over a given period. It produces two lines: %K and %D. Values range 0-100, with above 80 overbought and below 20 oversold.", category: "Oscillator", tags: ["momentum"], parameters: [{ name: "k_period", type: 1, numeric: { min: 2, max: 50, step: 1 }, defaultInt: 14 }, { name: "d_period", type: 1, numeric: { min: 2, max: 50, step: 1 }, defaultInt: 3 }] },
    { id: "4", name: "Bollinger Bands", acronym: "BB", description: "Bollinger Bands consist of a middle band (SMA) and two outer bands at specified standard deviations. They adapt to volatility — widening in volatile periods, contracting in calm ones.", category: "Volatility", tags: ["volatility"], parameters: [{ name: "period", type: 1, numeric: { min: 2, max: 100, step: 1 }, defaultInt: 20 }, { name: "std_dev", type: 2, numeric: { min: 0.5, max: 4, step: 0.5 }, defaultFloat: 2.0 }] },
    { id: "5", name: "Exponential Moving Average", acronym: "EMA", description: "EMA places greater weight on recent data, making it more responsive than SMA. Widely used for trend direction and as a building block for MACD and other indicators.", category: "Trend", tags: ["trend"], parameters: [{ name: "period", type: 1, numeric: { min: 2, max: 200, step: 1 }, defaultInt: 20 }] },
  ],
  brokers: [{ id: 1, name: "Binance" }, { id: 2, name: "Bybit" }],
  symbols: [{ id: 1, name: "BTC/USDT" }, { id: 2, name: "ETH/USDT" }, { id: 3, name: "SOL/USDT" }],
  intervals: [{ id: "1m", name: "1 Minute" }, { id: "5m", name: "5 Minutes" }, { id: "15m", name: "15 Minutes" }, { id: "1h", name: "1 Hour" }, { id: "4h", name: "4 Hours" }, { id: "1d", name: "1 Day" }],
  backtests: [
    { ...generateBacktestWithTrades("bt-001", 24, 10000, 0.1, 1711900000), backtestParameters: { capital: 10000, commissionPtc: 0.1, strategy: { id: "1", name: "RSI Overbought/Oversold", acronym: "RSI-OB" } } },
    { ...generateBacktestWithTrades("bt-002", 18, 5000, 0.05, 1711800000), backtestParameters: { capital: 5000, commissionPtc: 0.05, strategy: { id: "2", name: "MACD Crossover", acronym: "MACD-X" } } },
    { ...generateBacktestWithTrades("bt-003", 32, 20000, 0.1, 1711700000), backtestParameters: { capital: 20000, commissionPtc: 0.1, strategy: { id: "5", name: "EMA Crossover", acronym: "EMA-X" } } },
  ],
  optimizations: [
    {
      id: "opt-001",
      strategy: { id: "1", name: "RSI Overbought/Oversold", acronym: "RSI-OB", parameters: [{ name: "period" }, { name: "overbought" }, { name: "oversold" }] },
      backtests: Array.from({ length: 12 }, (_, i) => {
        const bt = generateBacktestWithTrades(`opt1-bt-${i}`, Math.floor(Math.random() * 20) + 8, 10000, 0.1, 1711900000);
        bt.strategyParams = { period: 10 + i * 2, overbought: 65 + Math.floor(i / 3) * 5, oversold: 25 + (i % 4) * 5 };
        return bt;
      }),
      createdAt: 1711900000,
    },
  ],
  walkforwards: [
    {
      id: "wf-001",
      strategy: { id: "1", name: "RSI Overbought/Oversold", acronym: "RSI-OB" },
      strategyParams: { period: 14, overbought: 70, oversold: 30 },
      config: { trainPeriod: 3, testPeriod: 1, stepPeriod: 1, timeUnit: "months", numWindows: 8, capital: 10000, commissionPtc: 0.1 },
      windows: Array.from({ length: 8 }, (_, i) => {
        const bt = generateBacktestWithTrades(`wf1-bt-${i}`, Math.floor(Math.random() * 16) + 8, 10000, 0.1, 1700000000 + i * 30 * 86400);
        const roi = (Math.random() - 0.35) * 20;
        const winRate = 0.3 + Math.random() * 0.4;
        const sharpe = (Math.random() - 0.3) * 3;
        return { window: i + 1, backtest: bt, roi, winRate, sharpe, maxDD: Math.random() * 0.25, trades: bt.trades?.length || 0, pass: roi > 0 && winRate > 0.4 && sharpe > 0.5, trainPeriod: `2024-${String(i + 1).padStart(2, "0")} → 2024-${String(i + 4).padStart(2, "0")}`, testPeriod: `2024-${String(i + 4).padStart(2, "0")} → 2024-${String(i + 5).padStart(2, "0")}` };
      }),
      createdAt: 1711850000,
    },
    {
      id: "wf-002",
      strategy: { id: "2", name: "MACD Crossover", acronym: "MACD-X" },
      strategyParams: { fast_period: 12, slow_period: 26, signal_period: 9 },
      config: { trainPeriod: 2, testPeriod: 1, stepPeriod: 1, timeUnit: "weeks", numWindows: 6, capital: 5000, commissionPtc: 0.05 },
      windows: Array.from({ length: 6 }, (_, i) => {
        const bt = generateBacktestWithTrades(`wf2-bt-${i}`, Math.floor(Math.random() * 12) + 6, 5000, 0.05, 1700000000 + i * 30 * 86400);
        const roi = (Math.random() - 0.4) * 15;
        const winRate = 0.35 + Math.random() * 0.35;
        const sharpe = (Math.random() - 0.35) * 2.5;
        return { window: i + 1, backtest: bt, roi, winRate, sharpe, maxDD: Math.random() * 0.2, trades: bt.trades?.length || 0, pass: roi > 0 && winRate > 0.4 && sharpe > 0.5, trainPeriod: `2024-${String(i + 1).padStart(2, "0")} → 2024-${String(i + 3).padStart(2, "0")}`, testPeriod: `2024-${String(i + 3).padStart(2, "0")} → 2024-${String(i + 4).padStart(2, "0")}` };
      }),
      createdAt: 1711750000,
    },
  ],
};

/** When true (default), use in-memory mock for all paths except `/indicators`. Set `VITE_USE_MOCK=false` to call the backend for every resource. */
export const USE_MOCK = import.meta.env.VITE_USE_MOCK !== "false";

async function fetchJson(path) {
  const res = await fetch(`${API_BASE}${path}`, { headers: { "Content-Type": "application/json" } });
  if (!res.ok) throw new Error(`API ${res.status}`);
  return res.json();
}

/** Indicators, strategies, and backtests always load from the backend. Other paths use mock when USE_MOCK is true. */
export async function api(path) {
  if (path === "/indicators" || path === "/strategies" || path === "/backtests") return fetchJson(path);
  if (USE_MOCK) return mockApi(path);
  return fetchJson(path);
}

function mockApi(path) {
  return new Promise((resolve) => {
    setTimeout(() => {
      if (path === "/strategies") resolve({ strategies: MOCK.strategies });
      else if (path === "/indicators") resolve({ indicators: MOCK.indicators });
      else if (path === "/brokers") resolve({ brokers: MOCK.brokers });
      else if (path === "/symbols") resolve({ symbols: MOCK.symbols });
      else if (path === "/intervals") resolve({ intervals: MOCK.intervals });
      else if (path === "/backtests") resolve({ backtests: MOCK.backtests });
      else if (path === "/optimizations") resolve({ optimizations: MOCK.optimizations });
      else if (path === "/walkforwards") resolve({ walkforwards: MOCK.walkforwards });
      else resolve({});
    }, 200);
  });
}

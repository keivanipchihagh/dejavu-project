export function calcMetrics(bt) {
  const trades = bt.trades || [];
  const capital = bt.backtestParameters?.capital || 10000;
  if (!trades.length) return null;

  let balance = capital;
  let peak = capital;
  let maxDD = 0;
  let wins = 0;
  let losses = 0;
  let totalProfit = 0;
  let totalLoss = 0;
  const balanceHistory = [capital];

  for (let i = 0; i < trades.length - 1; i += 2) {
    const entry = trades[i];
    const exit = trades[i + 1];
    if (!exit) break;
    const pnl = entry.side === 1
      ? (exit.price - entry.price) * entry.quantity
      : (entry.price - exit.price) * entry.quantity;
    const cost = entry.commission + exit.commission;
    const net = pnl - cost;
    balance += net;
    if (net > 0) { wins++; totalProfit += net; }
    else { losses++; totalLoss += Math.abs(net); }
    if (balance > peak) peak = balance;
    const dd = (peak - balance) / peak;
    if (dd > maxDD) maxDD = dd;
    balanceHistory.push(balance);
  }

  const totalTrades = wins + losses;
  const winRate = totalTrades > 0 ? wins / totalTrades : 0;
  const profitFactor = totalLoss > 0 ? totalProfit / totalLoss : totalProfit > 0 ? Infinity : 0;
  const netPnL = balance - capital;
  const roi = (netPnL / capital) * 100;
  const avgWin = wins > 0 ? totalProfit / wins : 0;
  const avgLoss = losses > 0 ? totalLoss / losses : 0;

  return { totalTrades, wins, losses, winRate, maxDD, profitFactor, netPnL, roi, avgWin, avgLoss, balance, balanceHistory };
}
export function getUniqueCats(items) { return [...new Set(items.map(i => i.category).filter(Boolean))].sort(); }
export function getUniqueTags(items) { const s = new Set(); items.forEach(i => i.tags?.forEach(t => s.add(t))); return [...s].sort(); }
export function filterItems(items, q, cat, tag) {
  return items.filter(i => {
    if (q && !i.name.toLowerCase().includes(q.toLowerCase())) return false;
    if (cat && i.category !== cat) return false;
    if (tag && !i.tags?.includes(tag)) return false;
    return true;
  });
}
export function fmtDate(ts) { return new Date(ts * 1000).toLocaleDateString("en-US", { month: "short", day: "numeric", year: "numeric" }); }
export function fmtTime(ts) { return new Date(ts * 1000).toLocaleTimeString("en-US", { hour: "2-digit", minute: "2-digit" }); }
export function fmtNum(n, d = 2) { return n?.toFixed(d) ?? "—"; }
export function fmtPct(n) { return n != null ? (n * 100).toFixed(1) + "%" : "—"; }
export function fmtUSD(n) { return n != null ? "$" + n.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 }) : "—"; }
export function buildMetrics(m, bt) {
  if (!m) return [];
  return [
    { label: "Net P&L", value: fmtUSD(m.netPnL), cls: m.netPnL >= 0 ? "pos" : "neg" },
    { label: "ROI", value: fmtNum(m.roi, 1) + "%", cls: m.roi >= 0 ? "pos" : "neg" },
    { label: "Win Rate", value: fmtPct(m.winRate), cls: m.winRate >= 0.5 ? "pos" : "neg" },
    { label: "Profit Factor", value: m.profitFactor === Infinity ? "∞" : fmtNum(m.profitFactor), cls: m.profitFactor >= 1 ? "pos" : "neg" },
    { label: "Max Drawdown", value: fmtPct(m.maxDD), cls: "neg" },
    { label: "Total Trades", value: m.totalTrades, cls: "" },
    { label: "Wins", value: m.wins, cls: "pos" },
    { label: "Losses", value: m.losses, cls: "neg" },
    { label: "Avg Win", value: fmtUSD(m.avgWin), cls: "pos" },
    { label: "Avg Loss", value: fmtUSD(m.avgLoss), cls: "neg" },
    { label: "Final Balance", value: fmtUSD(m.balance), cls: m.balance >= bt.backtestParameters?.capital ? "pos" : "neg" },
    { label: "Capital", value: fmtUSD(bt.backtestParameters?.capital), cls: "" },
  ];
}

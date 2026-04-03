export function fmtDate(ts) { return new Date(ts * 1000).toLocaleDateString("en-US", { month: "short", day: "numeric", year: "numeric" }); }
export function fmtTime(ts) { return new Date(ts * 1000).toLocaleTimeString("en-US", { hour: "2-digit", minute: "2-digit" }); }
export function fmtNum(n, d = 2) { return n?.toFixed(d) ?? "—"; }
export function fmtPct(n) { return n != null ? (n * 100).toFixed(1) + "%" : "—"; }
export function fmtUSD(n) { return n != null ? "$" + n.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 }) : "—"; }

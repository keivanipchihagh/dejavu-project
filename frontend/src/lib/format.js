/**
 * Formatting helpers for prices, percentages and timestamps.
 * Trading UI rule: prices use the symbol's natural precision; percentages
 * always carry a sign so direction reads at a glance.
 */

/**
 * Format a numeric price with a fixed precision. The currency suffix
 * is intentionally NOT baked in — callers concatenate `${formatPrice(p)} USDT`
 * when they want one. Avoids litter when the caller doesn't (e.g.
 * dropdown previews where the broker column already says the quote).
 */
export function formatPrice(value, { precision = 2 } = {}) {
  if (value == null || Number.isNaN(value)) return '—';
  const n = Number(value);
  return n.toLocaleString('en-US', {
    minimumFractionDigits: precision,
    maximumFractionDigits: precision,
  });
}

export function formatNumber(value, precision = 2) {
  if (value == null || Number.isNaN(value)) return '—';
  return Number(value).toLocaleString('en-US', {
    minimumFractionDigits: precision,
    maximumFractionDigits: precision,
  });
}

export function formatPercent(value, precision = 2) {
  if (value == null || Number.isNaN(value)) return '—';
  const n = Number(value);
  const sign = n > 0 ? '+' : '';
  return `${sign}${n.toFixed(precision)}%`;
}

/**
 * Pick a sensible price precision for a given price magnitude.
 * Big assets (BTC) → 2 decimals; small ones (SHIB) → up to 8.
 */
export function pickPrecision(price) {
  const n = Math.abs(Number(price) || 0);
  if (n >= 100) return 2;
  if (n >= 1) return 3;
  if (n >= 0.01) return 5;
  return 8;
}

export function formatRelativeTime(timestampMs) {
  if (!timestampMs) return '';
  const diff = Date.now() - timestampMs;
  if (diff < 5_000) return 'just now';
  if (diff < 60_000) return `${Math.round(diff / 1000)}s ago`;
  if (diff < 3_600_000) return `${Math.round(diff / 60_000)}m ago`;
  if (diff < 86_400_000) return `${Math.round(diff / 3_600_000)}h ago`;
  return `${Math.round(diff / 86_400_000)}d ago`;
}

/**
 * Turn a snake_case (or kebab-case) identifier into a display label.
 *   "overbought_threshold" → "Overbought threshold"
 *   "rsi-period"           → "Rsi period"
 * Used to surface strategy/indicator parameter names in the UI without
 * shipping a separate display_name through the proto.
 */
export function humanizeIdentifier(s) {
  if (!s) return '';
  const spaced = String(s).replace(/[_-]+/g, ' ').trim();
  if (!spaced) return '';
  return spaced.charAt(0).toUpperCase() + spaced.slice(1);
}

export function formatTime(timestampMs) {
  if (!timestampMs) return '';
  return new Date(timestampMs).toLocaleTimeString('en-US', {
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hour12: false,
  });
}

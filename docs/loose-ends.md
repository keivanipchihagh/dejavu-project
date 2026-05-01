# Loose ends

Living list of partial / placeholder work in the frontend that needs follow-up. Prioritized; cross items off as they ship. Add new entries when a session leaves something dangling.

## P0 — broken or wrong right now

### 1. `mocks/brokers.js` + `mocks/timeframes.js` carry stale ids

These two files are now demoted to "alertStream-only fixtures" but still hardcode old market ids (`101`, `201`, `301`) that don't match the real backend ids (`1`, `2`, `10001`, `10002`). Mock alert toasts can show "Binance / SOL/USDT" even though the backend only has Nobitex BTC/ETH and KuCoin BTC/ETH.

**Fix**: have `mocks/alertStream.js` (and `mocks/candles.js`) read brokers/markets/timeframes from `MarketContext` (passed in or via a hook), not from the local mock files. After that, delete `mocks/brokers.js` and `mocks/timeframes.js` entirely.

*Effort: S.*

### 2. `mocks/candles.js` is the *real* candle source for the chart

The backend has TimescaleDB candlesticks but the chart never calls `/candlesticks/list`. The mock generates a deterministic random walk per (market, timeframe).

**Fix**: write a real `useCandles` that calls the API for history + (eventually) subscribes to a WebSocket for live ticks. Drop the mock.

*Effort: M.*

### 3. `mocks/backtest.js::runMockBacktest` runs entirely client-side

Backend has the `RunBacktest` RPC. The mock fabricates trades + metrics in the browser.

**Fix**: wire `runBacktest()` in `BacktestsContext` to the real RPC. Drop the mock. Drop `lib/normalize.js::normalizeBacktest`'s synthesized equity curve once the backend ships one.

*Effort: M.*

### 4. `features/chart/mockSeries.js` and `mockSignals.js` produce fake outputs

Procedural lines/markers that look plausible but aren't tied to real strategy/indicator math. Backend has `RunIndicator` and `RunStrategy`.

**Fix**: depends on #2 (need real candles first). Then replace each switch case with a `RunIndicator`/`RunStrategy` call.

*Effort: M, blocked on #2.*

## P1 — visible to the user but not actively broken

### 5. Backtest config shape mismatch (local vs remote)

`localRuns` (mock-runner output) has `market.basePrice`; `remoteRuns` from `/backtests/list` don't carry broker/market/timeframe at all (the proto's `BacktestParameters` doesn't include them). Remote rows fall back to "—" in the history table.

**Fix**: extend `BacktestParameters` in the proto to include `broker_id`, `market_id`, `timeframe_id`. Migrate stored rows. Update the normalizer to read from the proto instead of fallback.

*Effort: S backend, S frontend.*

### 6. "Latest →" jump button uses a text arrow

Looks unloved next to the rest of the UI. Replace with an icon from `icons/icons.jsx`.

*Effort: trivial.*

### 7. `AccountMenu.jsx` reads `USER` from `mocks/strategies.js`

Hardcoded user data; no auth flow on the frontend yet.

**Fix**: either wire to `/auth/login` + JWT storage + a `useUser` hook, or hide the avatar until auth lands.

*Effort: M for full auth, XS to hide.*

### 8. Wheel listener re-attaches on every candle tick

`features/chart/Chart.jsx`'s non-passive wheel listener depends on `[visibleCandles.length, pan]`. Stable-ref pattern would attach once.

*Effort: XS.*

### 9. `IndicatorDetailModal` and `StrategyDetailModal` are 95% the same code

~250 lines × 2 with identical loading states, parameter form, color picker, submit flow.

**Fix**: one `<DetailModal type="indicator">` parameterized component.

*Effort: S.*

### 10. No way to pin the chart's hover candle

Standard trading UI: click to pin, click again to unpin.

*Effort: S.*

### 11. Markdown component doesn't sanitize `href`

ReactMarkdown is XSS-safe for content, but `[click me](javascript:...)` would still run. Add a URL allowlist (http/https/relative) in `components/Markdown/Markdown.jsx`.

*Effort: XS.*

## P2 — observability & resilience

### 12. No global error boundary

A single null deref crashes the whole app to a blank page. Add `<ErrorBoundary>` around the route outlet with a fallback UI + reload button + toast.

*Effort: S.*

### 13. No analytics / instrumentation

Wire `toastFromError` to call a no-op `lib/track.js::trackEvent(name, props)` so we can swap in Sentry/Posthog later without touching call sites.

*Effort: XS scaffold.*

### 14. Stale-while-revalidate for catalogs

Catalog modals show cached data forever. If backend adds a new indicator, the user sees old data until reload. **Comes free with TanStack Query** — `staleTime` config in the catalog factory.

*Effort: included with the TanStack Query migration.*

## P3 — polish

### 15. Bell badge at >9 alerts

Shows `9+` per code path; verify the position-absolute pulse-ring overlay still composes correctly.

*Effort: trivial verify.*

### 16. Sidebar tooltip on the active item

Click an item → it becomes active → hovering the same item re-shows the tooltip, slightly silly because the active state already says what page you're on. Suppress tooltip on the currently-active item.

*Effort: XS.*

### 17. Mock alert stream fires immediately

Great for demos, jarring during real use. Gate on `import.meta.env.DEV` or a setting.

*Effort: trivial.*

## Tests to write (priority within itself)

- `lib/normalize.js` — pure functions; easiest win; prevents proto-shape regressions. Especially `normalizeBacktest` (timestamp coercion, missing fields).
- `lib/api.js` — mock `fetch`; verify ApiError shape on 4xx/5xx; abort signal handling.
- `BacktestsContext` — local + remote merge; current selection tracking; delete behavior.
- `MarketContext` — null guards; default selection picking; fetch error → toast.
- `features/workbench/EquityCurve.jsx` — visual but pure-prop; snapshot is fine here.

Stack: **Vitest + React Testing Library**. Set up via the Dockerfile — never `npm install` on the host.

## Architecture refactors (separate from this list)

For the "clean code / structure / pattern" wishlist, see `docs/refactors.md` (TODO: write that file from the session-A list once we've worked through some of it). Top-3 next:

1. **TanStack Query** — single biggest change; eliminates whole classes of state-management bugs.
2. **Catalog context factory + split brokers/markets/timeframes out of `MarketContext`** — makes the layering doc actually true.
3. **`AppOverlays` + `AppProviders`** extraction — keeps `App.jsx` and `AppLayout.jsx` readable as features grow.

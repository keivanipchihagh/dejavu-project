# Loose ends

Living list of partial / placeholder work in the frontend that needs follow-up. Prioritized; cross items off as they ship. Add new entries when a session leaves something dangling.

## P0 — broken or wrong right now

### 1. ~~`mocks/brokers.js` + `mocks/timeframes.js` carry stale ids~~ ✅ done

`mocks/alertStream.js` now takes brokers/markets/timeframes/strategies from `AlertsContext`, which sources them from `MarketContext` + the strategies catalog. `mocks/brokers.js` and `mocks/timeframes.js` are deleted; `STRATEGIES` is gone from the strategies mock (file renamed `mocks/user.js` since only `USER` remained).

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

### 6. ~~"Latest →" jump button uses a text arrow~~ ✅ done

Added `ChevronRightIcon` to `icons.jsx` and swapped the unicode arrow on the chart's "Latest" pill for it. The button is now `inline-flex` with a 4px gap so the icon centers vertically.

### 7. `AccountMenu.jsx` reads `USER` from `mocks/user.js`

Hardcoded user data; no auth flow on the frontend yet.

**Fix**: either wire to `/auth/login` + JWT storage + a `useUser` hook, or hide the avatar until auth lands.

*Effort: M for full auth, XS to hide.*

### 8. ~~Wheel listener re-attaches on every candle tick~~ ✅ done

`Chart.jsx` now keeps `{ pan, hasCandles }` in a ref written on every render and reads it inside a stable handler. The wheel listener attaches once on mount.

### 9. `IndicatorDetailModal` and `StrategyDetailModal` are 95% the same code

~250 lines × 2 with identical loading states, parameter form, color picker, submit flow.

**Fix**: one `<DetailModal type="indicator">` parameterized component.

*Effort: S.*

### 10. No way to pin the chart's hover candle

Standard trading UI: click to pin, click again to unpin.

*Effort: S.*

### 11. ~~Markdown component doesn't sanitize `href`~~ ✅ done

`components/Markdown/Markdown.jsx` now passes every link href through a `safeHref` allowlist (http/https/mailto + relative `/`, `#`, `?`); anything else (`javascript:`, `data:`, etc.) is dropped.

## P2 — observability & resilience

### 12. No global error boundary

A single null deref crashes the whole app to a blank page. Add `<ErrorBoundary>` around the route outlet with a fallback UI + reload button + toast.

*Effort: S.*

### 13. No analytics / instrumentation

Wire `toastFromError` to call a no-op `lib/track.js::trackEvent(name, props)` so we can swap in Sentry/Posthog later without touching call sites.

*Effort: XS scaffold.*

### 14. ~~Stale-while-revalidate for catalogs~~ ✅ done

Inherits from `lib/queryClient.js` defaults: `staleTime: 5min`, `gcTime: 30min`, `refetchOnWindowFocus: false`. Reopening a catalog modal after the staleness window shows cached data instantly and triggers a background refetch — no manual reload required.

## P3 — polish

### 15. ~~Bell badge at >9 alerts~~ ✅ done

`AlertsBell` actually renders a single dot (`{unreadCount > 0 && <span className={styles.dot} />}`), not a numeric badge — there is no `9+` code path. Item was a stale plan from an earlier design.

### 16. ~~Sidebar tooltip on the active item~~ ✅ done

`SidebarItem` uses `useMatch` to detect the active route and passes `label={null}` to `Tooltip` for that item; Tooltip already short-circuits when label is falsy.

### 17. ~~Mock alert stream fires immediately~~ ✅ done

`AlertsContext` now gates `subscribeAlertStream` on `import.meta.env.DEV`. Production builds get a silent stack until the real WebSocket lands.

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

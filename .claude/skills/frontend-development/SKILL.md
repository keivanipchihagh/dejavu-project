---
name: frontend-development
description: Use when working on any frontend code — components, pages, contexts, hooks, styles, or API calls within frontend/.
---

# Frontend Development

## Stack

- **Vite + React 18 + plain JSX** (no TypeScript)
- **CSS Modules** + global tokens in `src/styles/variables.css`
- **react-router-dom** for routing (single Dashboard page; routes table in `src/routes.jsx`)
- **react-markdown + remark-gfm** for indicator/strategy descriptions
- **Custom SVG icons** in `src/icons/` — never import an icon library
- Production: Vite builds `dist/`, Express (`server.js`) serves it and proxies `/api` to artemis

## Drift rule

Whenever you change project structure, add a new shared pattern, or rename a load-bearing concept, **update the file tree in `CLAUDE.md` and the relevant section here in the same task**. If you introduce a deep, non-obvious flow, add a doc under `references/` and link it from the bottom of this skill. The user has been explicit: insist on this — don't defer it.

## Architecture

Three-layer state model. Read this before adding context.

```
┌──────────────────────────┐
│ *CatalogContext          │  cached server data (lazy-fetched, deduped)
│   IndicatorsCatalog      │  e.g. summaries[], details Map<id, full>
│   StrategiesCatalog      │
│   MarketContext (markets, brokers, timeframes also live here)
└──────────────────────────┘
            │
            ▼
┌──────────────────────────┐
│ *Context                 │  in-memory selection / applied state
│   IndicatorsContext      │  what the user has applied to the chart
│   StrategiesContext      │
│   BacktestsContext       │  past runs (local + remote)
│   AlertsContext          │  alert stack + history
└──────────────────────────┘
            │
            ▼
┌──────────────────────────┐
│ *ModalContext            │  cross-component modal coordination
│   IndicatorsModalContext │  catalog open? detail target?
│   StrategiesModalContext │
└──────────────────────────┘

ToastsContext sits at the top — every other context can pushToast() on failure.
```

Provider tree is in `src/App.jsx`. Order matters: `ToastsProvider` wraps everything else, then `MarketProvider`, then catalog providers, then state providers, then modal providers.

## Folders

- `lib/` — pure utilities. `api.js` is the **only** place that calls `fetch`. `normalize.js` converts proto-shaped JSON (camelCase oneof defaults) into the flat shape components consume.
- `context/` — providers + their hooks (`useFoo`). One context per concern.
- `hooks/` — generic hooks (`useCandles`, `useResizeObserver`, `useEscape`, `useOnClickOutside`). Do not add hooks that read from a context — those go on the context.
- `icons/` — `Icon.jsx` (base wrapper, currentColor), `Logo.jsx`, plus a flat `icons.jsx` exporting one component per icon. Add new icons here, not inline.
- `components/` — reusable primitives (`Modal`, `Dropdown`, `Tooltip`, `Markdown`). Each component owns its own `.module.css`.
- `features/` — feature-scoped UI. Each feature folder contains its components + their CSS modules. Cross-feature reuse goes through `components/` or `hooks/`.
- `pages/` — top-level routed pages + `AppLayout` (the persistent shell).
- `mocks/` — fixtures for things the backend doesn't ship yet. **Anything backend-connected must not have a mock fallback.**
- `styles/` — `variables.css` (tokens), `themes.css` (dark/light overrides), `reset.css`, `global.css` (imports the rest).

## Patterns

### API calls

- All HTTP goes through `lib/api.js`. Add new methods there; never call `fetch` from a component.
- Errors are `ApiError { status, body }`. Catch them in the calling context and route to a toast via `toastFromError(err, fallbackTitle)`.
- Page-load fetches go in a context's mount `useEffect`. Idempotent: dedupe with a `useRef` promise so React 18 strict-mode double-mount doesn't double-fire.

### Toasts

Every failed network call surfaces a toast. Pattern:

```js
const { pushToast } = useToasts();
api.somethingThatFails()
  .catch((err) => {
    pushToast(toastFromError(err, 'Failed to do thing'));
    throw err; // let callers chain if they need to
  });
```

For success notifications, push directly: `pushToast({ kind: 'success', title: 'Saved' })`.

### CSS

- **Variables only** — never hardcode colors or spacing in component CSS. Tokens are in `src/styles/variables.css`. Light-theme overrides in `themes.css`.
- The accent is **electric blue** (`#5da9ff`), intentionally distinct from the candle greens (`#3ddc97`). Don't use accent for direction (up/down).
- Use CSS module class composition via `cx()` from `lib/classNames.js`.

### Mocks

If `lib/api.js` has a `listX()` method, the corresponding `mocks/x.js` (if it exists) is fixture-only for things backend doesn't yet ship — usually streamed events the API can't reproduce (alert stream, candle ticks). When backend gains the endpoint, delete the mock.

### Proto → JSON

Proto `snake_case` arrives as `camelCase` (gateway convention). The proto `oneof default` (`default_int`, `default_float`, ...) flattens via `normalizeParameter` in `lib/normalize.js`. int64 fields arrive as strings — coerce.

## Recipes

### Add a backend-connected resource

1. Add the endpoint method to `lib/api.js` (`listX`, `getX`, etc.).
2. Add a normalizer in `lib/normalize.js` if the wire shape ≠ the UI shape.
3. If it's catalog data (rarely changes), create `XCatalogContext` with `summaries`, `ensureSummaries`, `ensureDetails`, `getDetails`, `getSummary`. Fetch on mount; toast on failure. Pattern: copy `IndicatorsCatalogContext`.
4. Wire the provider into `App.jsx` (under ToastsProvider).
5. Components read via `useXCatalog()`. Show empty state when `summaries == null`; loading state when `summariesLoading`.

### Add a new modal

1. Render it in `pages/AppLayout.jsx` so it's mounted once and survives route changes.
2. Use `components/Modal/Modal.jsx`. Stacked modals (modal-on-modal) pass `stacked={true}` to skip body-scroll-lock.
3. Coordinate via a `*ModalContext` if it's opened from multiple places (catalog + chart legend). Otherwise local state.

### Add to the chart

- Indicators / strategies attach via `IndicatorsContext.apply(...)` / `StrategiesContext.apply(...)`. Their math/series live in `features/chart/mockSeries.js` and `mockSignals.js` — these are temporary; replace with real backend computation when shipping.
- The chart legend chip pattern: read def from the catalog (`getDetails(id)` falling back to `getSummary(id)` falling back to id) so the chip renders even before the full fetch resolves.

### Add a route

1. Drop a folder under `src/pages/`.
2. Register in `src/routes.jsx`. Set `nav: true` + `icon` to expose in the sidebar rail.
3. The home `/` is intentionally empty — render `<Empty />`. The chart lives at `/dashboard`.

## Build

No local `npm` per user policy. Always:

```bash
docker compose build frontend
docker compose up -d frontend
```

For dependency changes, regenerate the lockfile inside a throwaway container:

```bash
docker run --rm -v "$PWD/frontend":/app -w /app node:24-alpine \
  npm install --legacy-peer-deps --package-lock-only
```

The Dockerfile uses `npm ci --legacy-peer-deps` (Vite/plugin-react peer mismatch).

## Hard rules

- **Never** install npm deps locally; only inside containers.
- **Never** create component-level CSS without using `*.module.css` — never write to `global.css`.
- **Never** call `fetch` outside `lib/api.js`.
- **Never** drop a backend error message; always route to a toast via `toastFromError`.
- **Never** hardcode colors or spacing — use CSS variables.
- **Never** read `market.basePrice` etc. without guarding for `null` — context data starts null until fetched.

## References

Add deep-dive docs under `references/` only when a flow is non-obvious. Currently none. Link them here when added.

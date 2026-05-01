# Backtest replay mode — design

Status: **design, not yet implemented**.

When the user selects a past backtest from the history list, the chart should switch from "live ticking" to a frozen view of that run: the candles the backtest used, the BUY/SELL signals it generated, and a clear path back to live. This doc covers the state model, the user-facing affordances, and the open seams worth being explicit about.

## Goals

- Show the backtest's actual candles (not a refetch of current market data).
- Render BUY/SELL signal markers on the price pane.
- Communicate clearly that the chart is *frozen*, so users don't think the live feed is broken.
- Make resuming live trivial.
- Fail safe: a stale backtest record (e.g. broker/market id deleted) does not crash the chart.

## Non-goals

- Editing a past backtest. Replays are read-only.
- Re-running the backtest from the chart view. Use the Run modal.
- Synchronizing replay across browser tabs. Single-tab feature.

## State model — Option A (locked in)

`MarketContext` owns chart mode. Replay is a market-context override: it locks the broker/market/timeframe to whatever the backtest used and stops driving live data into the chart.

```ts
// New surface added to MarketContext
mode: 'live' | 'replay'
replay: {
  backtestId: string,
  brokerId: number,
  marketId: number,
  timeframeId: number,
} | null

enterReplay({ backtestId, brokerId, marketId, timeframeId })
resumeLive()
```

While `mode === 'replay'`:
- The active `broker`, `market`, `timeframe` getters resolve from `replay.*Id` against the same catalogs (so legend rendering keeps working).
- `selectBrokerMarket` / `setTimeframeId` no-op (or throw, depending on what feels right; I'd no-op + warn so a stray call doesn't blow up).
- The mock live ticker effect still runs but its output is ignored by the chart in replay mode (or we early-return inside the effect when in replay; cleaner).
- When SSE candle streaming lands (per `docs/streaming.md`), `useCandles` skips opening the EventSource entirely while in replay.

## Wiring: how a click on a history row enters replay

`BacktestsContext.selectRun(id)` already sets `currentId`. Extend it (or have the modal call both) so it also calls `MarketContext.enterReplay({...})` derived from the selected backtest's `config.broker.id / market.id / timeframe.id`.

The cleanest layering: `BacktestsContext.selectRun` becomes the single coordinator. It reads the run, looks up the IDs, calls `useMarket().enterReplay(...)`. `BacktestHistoryModal` keeps calling `selectRun(id)` and doesn't need to know about replay.

```js
// inside BacktestsContext
const selectRun = useCallback((id) => {
  const run = history.find((r) => r.id === id);
  if (!run) return;
  setCurrentId(id);
  enterReplay({
    backtestId: id,
    brokerId:    run.config.broker?.id,
    marketId:    run.config.market?.id,
    timeframeId: run.config.timeframe?.id,
  });
}, [history, enterReplay]);
```

Symmetrically, deselecting (`setCurrentId(null)`) or `resumeLive()` clears replay. `deleteRemoteRun` already nulls `currentId` when the deleted run was selected — we'd also call `resumeLive()` from that branch.

## Where the chart gets its candles in replay

Two places candles can come from:

1. The selected `current` backtest record (already in memory as `BacktestsContext.current.candles` once we surface the field — the proto's `Backtest.candlesticks` is normalized but currently dropped on the floor by the normalizer; we'll keep it as `current.candlesticks` in flat form).
2. A separate `/backtests/get/:id` round-trip on selection.

**Recommendation: option 1 for now.** `/backtests/list` already ships the candles, the listing payload is what populates the cache. Pay the lazy-fetch cost only if listings start getting too heavy (track it in `docs/loose-ends.md` if so).

`Chart.jsx`'s candle source becomes:

```js
const candles = mode === 'replay'
  ? current?.candlesticks ?? []
  : liveCandles;
```

Same shape, no other changes downstream — pan/zoom/legend/oscillator panes all keep working unchanged.

## Signals on the chart

`backtest.signals[]` from the proto is `[{ id, side: 'BUY'|'SELL', timestamp }]`. We render them on the price pane as small triangles at the candle whose timestamp matches:

- BUY → green up-triangle, anchored to the candle's `low`, slight offset below the wick.
- SELL → red down-triangle, anchored to the candle's `high`, slight offset above the wick.

Implementation slots into `PricePane` as a new optional `signals` prop. Rendered after the candle wicks, before the crosshair, so the marker is on top of the candle but underneath any hover affordance.

In live mode `signals` is empty/undefined → no markers. In replay it's `current.signals`. No conditional logic in PricePane other than "iterate the array."

### Open question on signals
The mock `mockSignals.js` already produces synthetic signals from the *applied chart strategy*. In replay we want the *backtest's* signals, which may not match what's currently applied to the chart. **Recommendation: in replay mode, hide the live mock signals entirely and only render the backtest's signals.** Eliminates duplicate/confusing triangles.

## UX — what the user sees

### Replay banner (inside the chart)

A pinned banner at the top of the price pane, full-width, slim. Accent-colored background so it reads as a non-default state.

```
[REPLAY]  RSI · Nobitex · BTC/USDT · 15M · Mar 4 – Mar 7   [Resume live]
```

- "REPLAY" pill is the visual anchor.
- Right side: a `Resume live` button that calls `resumeLive()`.
- Banner is part of the chart pane (lives inside `Chart.jsx`), not the topbar — so it travels with the chart's visual weight and you can't miss it when looking at the candles.

### Topbar dropdowns

In replay, broker / market / timeframe dropdowns are **disabled** (greyed out, not hidden) with a tooltip:

> "Locked while viewing a backtest. Resume live to change the market."

Hidden would be cleaner visually but tells the user nothing about why the controls vanished. Disabled + tooltip is the right tradeoff.

### Live-edge "Latest" pill

The chart's existing "Latest →" pill makes no sense in replay (there's no live edge). Hide it. The banner already provides the way back.

### Indicators applied to the chart

User-applied indicators (the chips in the chart legend) keep rendering, recomputed against the backtest's candles. Continuity > purity here — if the user has an EMA on the chart in live mode, they probably want to see that EMA against the backtest data too.

### Alerts

Alert toasts keep firing in the background. The alert stream reflects live market state regardless of which chart view the user is on; muting alerts would surprise people and risk missing a real signal. We leave them on. Worst case it's noisy and we add a "snooze in replay" toggle later.

## Visual + data flow summary

```
History modal click
        │
        ▼
BacktestsContext.selectRun(id)
        │     ├─ setCurrentId(id)
        │     └─ MarketContext.enterReplay({ ids from run })
        ▼
MarketContext.mode = 'replay'
        │
        ├─▶ Topbar: dropdowns disabled, tooltip
        ├─▶ Chart: banner shown, "Latest" pill hidden,
        │         candles read from current.candlesticks,
        │         signals overlaid from current.signals
        └─▶ useCandles: skips SSE subscribe (when SSE lands)

Resume live (banner button)
        │
        ▼
MarketContext.resumeLive()
        │
        ├─▶ mode = 'live', replay = null
        ├─▶ Topbar dropdowns re-enabled
        ├─▶ Chart banner gone, "Latest" pill back
        └─▶ Live data resumes (mock or SSE)
```

`currentId` does NOT clear on resume. The user might want to go to the History tab and see the same backtest highlighted — replay just unbinds the chart from it. If we want the workbench tab to also reset, that's a separate `setCurrentId(null)` call we can add to `resumeLive` later.

## Failure modes

| What goes wrong | Behavior |
|---|---|
| Selected backtest's broker/market/timeframe id was deleted | `MarketContext` falls back to `{ id, name: '' }` shape (already does this in the normalizer). Banner shows blank fields but doesn't crash. Could also add a warning toast: "This backtest references a market that no longer exists." |
| Backtest's `candlesticks[]` is empty | Chart shows the existing empty-state. Banner still visible. |
| User refreshes while in replay | Replay state is in-memory only; chart returns to live mode on reload. Acceptable for now — persisting replay across reloads needs URL state, which we don't have. |
| `selectRun(id)` called with an id that's not in `history` | No-op + log. Already the existing behavior. |

## What I'd build first vs defer

**First slice** (one PR-sized chunk):

1. `MarketContext`: add `mode`, `replay`, `enterReplay()`, `resumeLive()`. Make `selectBrokerMarket` / `setTimeframeId` no-op while in replay.
2. `BacktestsContext.selectRun`: also call `enterReplay(...)`. `deleteRemoteRun`: also call `resumeLive()` if it was the selected run.
3. Surface `current.candlesticks` from the normalizer (today it's dropped).
4. `Chart.jsx`: read candles from `current.candlesticks` when in replay; hide "Latest" pill; render banner.
5. `PricePane`: optional `signals` prop, triangle markers at signal timestamps.
6. Topbar dropdowns: disabled state in replay with tooltip.

**Defer:**

- Click a signal → trade detail popover.
- Equity-curve overlay on the chart.
- URL state so replay survives reload.
- Snooze alerts in replay.
- Multi-strategy backtests (stacked signal markers, color per strategy).

## Open questions still on the table

1. **Resume live should also deselect (clear `currentId`), or just unbind the chart?**
   - Argument for clearing: simpler mental model — you're either viewing a backtest or not.
   - Argument for keeping: workbench tab still shows the metrics + trades after you go back to live, which is useful.
   - **My recommendation: keep `currentId`.** Workbench tab is its own surface and benefits from the data staying around.

2. **Should the chart legend show backtest metadata** (strategy, date range, total return) somewhere visible besides the banner?
   - The banner already covers strategy + market. Date range and metrics live in the workbench tab below the chart. I'd say no — duplication.

3. **What happens to the chart's pan/zoom state when entering replay?**
   - Reset to "show last N bars of the backtest"? Keep current pan offset (might land in the middle of the backtest)? Reset to "show all bars of the backtest"?
   - **My recommendation: reset to "show last N bars" (the chart's default state).** Same affordance as opening the page fresh.

4. **What if the user enters replay, then enters replay on a different backtest?**
   - Currently every `selectRun` overwrites `replay.*`. That's fine. No special handling.

# Real-time streaming — design

Status: **design, not yet implemented**. Scope: live candlesticks only. Alerts will follow the same pattern in a separate iteration.

## Goals

- Push live candlesticks to the browser as athena writes them, with no polling.
- Reuse the existing services (athena writes, artemis serves) and not introduce a new front-facing service.
- Survive normal-life failure modes (network blip, laptop sleep, pod restart) without gaps the user can see.
- Stay simple: one transport (SSE), one fan-out mechanism (Redis pub/sub), one source of truth for "what did I miss" (the DB).

## Non-goals

- Bidirectional streaming. The browser never needs to send mid-stream messages.
- Auth. All streams are open until JWT-on-EventSource is solved separately.
- Multiple concurrent timeframe streams per tab. UI shows one chart at a time.
- Alerts (covered in a future doc; same plumbing).

## Topology

```
broker WS ─▶ athena ingester ─▶ TimescaleDB (durable)
                              └▶ Redis pub/sub        (ephemeral fan-out)
                                    │
                                    ▼
                  artemis SSE handler ─▶ browser EventSource
```

Athena is the only writer. Artemis is the only service the browser talks to. Athena cannot be HPA'd because of its singleton ingestion jobs; artemis can scale freely because every artemis pod subscribes to the same Redis channels and serves whichever browsers happened to connect to it.

## Transport: Server-Sent Events

- One-way, server → browser. Matches our access pattern exactly.
- Built-in reconnect via `EventSource`.
- Built-in `Last-Event-ID` header for resume cursors.
- Plays with our existing HTTP gateway — no separate WS server.
- Trivially proxiable through the frontend's `server.js`.

WebSockets give us nothing we need here and cost an upgrade dance, custom heartbeats, and grpc-gateway can't translate streaming RPCs to WS for free anyway.

## Fan-out: Redis pub/sub

- Every artemis pod wants every message for the channel it's subscribed to. Pub/sub is exactly that shape.
- We don't need replay. The DB has it.
- Channel naming: `candles.<broker_id>.<market_id>.<timeframe_id>`. Integer IDs, dot-separated, stable between athena (publisher) and artemis (subscriber).

Streams (XADD/XREAD) would force us to manage consumer groups and offsets for no benefit, since reconnect-and-resync is solved by the DB.

## Endpoint

`GET /api/v1/candlesticks/stream?broker_id=&market_id=&timeframe_id=`

- Query params: all three IDs required. 400 otherwise.
- Response: `text/event-stream`.
- On connect:
  1. Read `Last-Event-ID` header (a Unix-second candle timestamp, or absent on first connect).
  2. Catch-up phase:
     - If `Last-Event-ID` is present: query the candlesticks repo for rows with `timestamp > Last-Event-ID` for this `(broker, market, timeframe)`, capped by the same N as `/candlesticks/list`.
     - If absent (first-time connect): query the most recent N candles via the same repo function `/candlesticks/list` already uses.
     - Emit each as a `candle` event with `id: <timestamp>`. Indistinguishable on the wire from live events.
  3. Subscribe to `candles.<broker>.<market>.<timeframe>` on Redis.
  4. Forward each pub/sub message as one SSE event with `id: <timestamp>`.
- On disconnect: unsubscribe from Redis, close the channel, log the close.
- No server-side connection lifetime cap. (Reconnects already cover sleep/wake/proxy timeouts. We'll add a cap if we ever observe leaks.)

### Initial frame on every connection

Before any data, send `retry: 1000\n\n` once. Tells the browser to retry after 1s on disconnect. Browser caches this for the life of the EventSource. Client-side adds exponential backoff after 3 consecutive failures (the EventSource API doesn't expose retry counters directly, so this is implemented by closing/reopening the connection from a wrapper hook).

### Heartbeat

`:keepalive\n\n` every 15s. SSE comment line, no event delivered to the client. Two purposes:
- Detects dead connections — a failing write means the goroutine cleans up.
- Keeps proxies/load balancers from closing the connection as idle (most kill at 30–60s).

### Event shape — candles

```
retry: 1000

id: 1714579200
event: candle
data: {"timestamp":1714579200,"open":67400,"high":67500,"low":67350,"close":67480,"volume":12.5,"closed":false}

id: 1714579260
event: candle
data: {"timestamp":1714579260,"open":67480,"high":67520,"low":67455,"close":67510,"volume":8.2,"closed":true}

:keepalive

id: 1714579320
event: candle
data: ...
```

The payload deliberately omits `broker_id`, `market_id`, `timeframe_id` — the client requested by those IDs and already knows them. Saves bytes on every event without losing information.

`closed` distinguishes a forming candle (the bar that's currently building) from a closed one. The frontend uses this only as metadata; dedup logic uses `timestamp` (next section).

## Frontend dedup rule

Last-write-wins by timestamp:

- Incoming event timestamp **==** last bar's timestamp → replace last bar.
- Incoming event timestamp **>** last bar's timestamp → append.
- Incoming event timestamp **<** last bar's timestamp → ignore. (Should not happen; would only occur on a misordered pub/sub delivery, which Redis pub/sub does not do within a single channel.)

This handles three cases uniformly:
1. Forming-candle ticks: same timestamp, OHLC keeps updating → row replaced repeatedly.
2. Bar close → new bar: timestamp advances → append.
3. Catch-up after reconnect: timestamps strictly greater than `Last-Event-ID`, all appended in order.

## Backpressure / "slow browser"

The producer (Redis subscription handler in artemis) and the consumer (HTTP writer goroutine) are decoupled by a Go channel of capacity **1**. On every pub/sub message:

```go
select {
case clientChan <- event:
    // handed off
default:
    // channel full → slow consumer → drop and disconnect
    closeClient()
}
```

**Why buffer of 1, not 256, not 0**:
- 0 (unbuffered): producer blocks until consumer reads. Either we add `select`+`default` (which is what 1 already gives us with hand-off semantics) or we starve the producer.
- 1: producer hands off one event, moves on. If a second event arrives before the first writes, the channel is full → drop and disconnect. Client reconnects; the catch-up phase queries the DB and delivers everything missed in order. The buffer is a one-event handoff slot, not a queue.
- 256: same drop-on-full behavior, just delays it for hundreds of events of latency. Provides no semantic benefit because reconnect+DB always delivers a clean replay. More buffer just hides the slowness for longer.

**Documentation requirement**: the helper that owns this channel must carry a doc comment that explains the buffer-of-1 + drop-and-disconnect contract, so a future reader doesn't "fix" it by bumping the cap.

The DB is the source of truth for "what did I miss." Pub/sub is purely "what's happening right now."

## Catch-up bound

`/candlesticks/list` has a fixed N-bar cap in the repo SQL. The SSE catch-up uses the same function and inherits the same cap. If the gap exceeds N (laptop slept for 6 hours on a 1-minute chart), older bars beyond the cap are silently dropped from the catch-up. **This is fine** — the chart only renders the last N bars anyway, so older missing bars wouldn't be visible.

We do not need to engineer for the truncation case. If we ever need to, options are:
1. Force the client to fully refetch via a separate `/candlesticks/list` call before resuming the stream.
2. Add a `truncated: true` flag to the first event of a truncated catch-up.

## Athena: publisher

A new package `services/athena/internal/publisher/` with a thin Redis publisher. The ingester's batch-upsert path gets one new step *after* the DB write succeeds:

```go
if err := candlestickRepo.BatchUpsert(ctx, batch); err != nil {
    return err
}
for _, c := range batch {
    channel := fmt.Sprintf("candles.%d.%d.%d", c.BrokerId, c.MarketId, c.TimeframeId)
    if err := publisher.Publish(ctx, channel, c); err != nil {
        log.Warn("candle publish failed", "channel", channel, "err", err)
        // continue — DB is source of truth; clients will catch up on reconnect
    }
}
```

Failure handling: log and continue. Never block the DB write or fail the upstream batch on a publish failure.

## Artemis: handler shape

Two files (one per stream type, matching project structure):

- `services/artemis/api/candlestick.go` — gets a new `StreamCandlesticks` HTTP handler. (Not a gRPC streaming RPC; this is HTTP-only via `http.HandlerFunc` registered alongside the gateway mux.)
- A future `services/artemis/api/alert.go` will get the alert stream handler when we tackle that.

Both call into a shared internal helper for the subscribe/forward/heartbeat boilerplate. Sketch of the helper signature:

```go
// streamFromRedis subscribes to a Redis pub/sub channel, forwards every
// message to the SSE writer, and emits keepalive comments every 15s.
//
// The producer→consumer hand-off uses a Go channel of capacity 1: if the
// client can't keep up with one event, we drop and disconnect. Reconnect
// resyncs from the DB via the catchUp callback. Do NOT bump the buffer:
// more buffer hides slowness without preventing it; reconnect+DB-replay
// is the only correct backpressure resolution.
func streamFromRedis(
    ctx context.Context,
    w http.ResponseWriter,
    redisChannel string,
    catchUp func(lastEventID string) ([]Event, error),
    initialEvents func() ([]Event, error),
) error
```

The candlestick handler wires its own `catchUp` (calls the candlesticks repo with `timestamp > lastEventID`) and `initialEvents` (calls the same repo's "last N" query) into this helper.

## Logging and metrics

**Logs** (logrus, with `service=artemis`, `stream=candlesticks`, `channel=<redisChannel>`):

| Level | Event |
|---|---|
| info | SSE open (channel name, query params) |
| info | SSE close (channel, duration, reason) |
| info | catch-up complete (bar count, lastEventID) |
| warn | backpressure-triggered disconnect (channel, dropped event timestamp) |
| warn | publish failure on athena side (channel, err) |
| error | Redis subscribe failure |
| error | DB catch-up query failure |

**Metrics** (Prometheus, in addition to logs):

| Metric | Type | Labels | Purpose |
|---|---|---|---|
| `artemis_sse_connections_open` | gauge | `stream` | currently connected clients per stream |
| `artemis_sse_connections_total` | counter | `stream` | lifetime opens — divide by gauge for churn |
| `artemis_sse_disconnects_total` | counter | `stream`, `reason` (client_close, backpressure, error) | reason breakdown |
| `artemis_sse_events_emitted_total` | counter | `stream`, `phase` (catchup, live) | throughput |
| `artemis_sse_catchup_bars` | histogram | `stream` | size distribution of resyncs |
| `athena_candle_publish_failures_total` | counter | — | Redis publish failures from athena |

## Frontend

A single shared `useEventSource(url)` hook handles `EventSource` lifecycle: open, message, error, reconnect with exponential backoff after 3 consecutive failures. Exposes `lastEventId` and `state`.

`useCandles(brokerId, marketId, timeframeId)`:

1. Open `useEventSource('/api/v1/candlesticks/stream?broker_id=...&market_id=...&timeframe_id=...')`.
2. Maintain `candles[]` in a reducer keyed by timestamp (last-write-wins per the dedup rule).
3. Catch-up events flow in first (server-side, before Redis subscribe), then live events flow in.
4. On `useEventSource` reconnect: nothing special on the client side — the browser sets `Last-Event-ID` automatically, the server replays the gap, the reducer applies them.
5. Returns `{ candles, isLoading, isConnected }`.

No `useQuery` for history. The SSE handler is the single source of bars (catch-up + live). One mental model.

`Chart.jsx` stops importing from `mocks/candles.js` and consumes `useCandles` directly.

## Mocks to delete

- `frontend/src/mocks/candles.js`
- `frontend/src/mocks/syntheticPrice.js` if no other consumer remains after candles is real (audit at implementation time).
- `frontend/src/features/chart/mockSeries.js` and `mockSignals.js` are out of scope here; they depend on real `RunIndicator` / `RunStrategy` calls (different design, see `docs/loose-ends.md`).

The alert stream mock stays for now (alerts are still mocked until the alert-stream design lands).

## Failure-mode table

| What fails | Behavior | Recovery |
|---|---|---|
| Network blip | EventSource auto-reconnects after 1s (server-suggested retry). | Server reads `Last-Event-ID`, replays gap from DB, resumes live. |
| Laptop sleep / long pause | TCP eventually dies; on wake, reconnect fires. | Same as above. Catch-up may be truncated to N bars; chart only renders N bars anyway. |
| Artemis pod restart | All connections drop. | Browsers reconnect (potentially to a different pod), catch up from DB. |
| Athena pod restart | Publish gap. | DB still has the candles. On next browser reconnect, gap is replayed from DB. |
| Redis down | Athena publishes fail (logged); artemis subscribes fail (logged). | DB still has the candles; next browser reconnect after Redis recovers replays gap. Live events delayed until Redis is back. |
| Backpressure (slow client) | Buffer-1 channel fills, server closes connection. | Browser reconnects, replays gap. |
| Bad query params | 400 Bad Request, no SSE opened. | Frontend bug — fix the caller. |

## Phased ship plan

When we come back to implement:

1. **Athena publisher.** Add `services/athena/internal/publisher/`. Wire into the candlestick batch-upsert path. Verify with `redis-cli SUBSCRIBE 'candles.*'` that messages flow.
2. **Artemis handler scaffold.** Add `streamFromRedis` helper and a stub `StreamCandlesticks` handler that just emits keepalives. Verify with `curl -N`.
3. **Artemis catch-up.** Wire the existing candlesticks repo's "last N" + "since timestamp" queries into the handler.
4. **Frontend `useEventSource` hook.** Generic enough to also serve alerts later.
5. **Frontend `useCandles` rewrite.** Delete the candles mock. Wire `Chart.jsx` to the new hook.
6. **End-to-end test.** Open the chart, watch live ticks; kill artemis, verify reconnect; sleep laptop, verify catch-up.

Each step is independently shippable and reversible up until step 5 (the mock deletion). Steps 1–3 are pure backend additions; step 4 is a pure frontend addition; step 5 is the cutover.

## Open questions for the alert-stream doc (later)

- Do we enrich the alert event server-side, or have the frontend join broker/market/strategy/timeframe from its TanStack Query cache? (Leaning client-join — catalogs are already hot.)
- `ListAlerts(since=)` for the page-load seed, capped at 50.
- Channel naming: `alerts.<user_id>` once auth is real; `alerts.demo` (or similar) until then.

These are not decided. They'll get their own doc.

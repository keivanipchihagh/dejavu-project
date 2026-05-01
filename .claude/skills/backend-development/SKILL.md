---
name: backend-development
description: Use when working on any backend Go code — new services, APIs, repositories, handlers, broker adapters, or fixes within backend/.
---

# Backend Development

## Drift rule

Whenever a model/field renames across services, a new shared pattern lands, or service responsibilities shift, **update `CLAUDE.md` and the relevant section here in the same task**. For deep flows (alerting, ingestion pipeline, auth), add a doc under `references/` instead of bloating this file. The user has been explicit: insist — don't defer it.

## Services

### Artemis
Backtesting and strategy analysis. Exposes a full gRPC + HTTP gateway API. Owns all domain tables (markets, brokers, timeframes, candlesticks, backtests, optimizations, alerts, wishlists, users, newsletters). Hosts strategy and indicator registries. Auth (register/login via bcrypt + JWT) lives here. All frontend-facing business logic routes through artemis.

### Athena
Market data ingestion. Connects to Binance, KuCoin, and Nobitex via WebSocket and streams 1-minute OHLCV candles into TimescaleDB. Reuses artemis repositories directly (same DB, same tables — no separate schema). Markets are scoped per broker via `Market.BrokerId`; each athena broker only subscribes to its own. Runs an aggregator goroutine that batches candle events and calls `UpsertBatch` periodically. Has a per-candle alert evaluator that calls into artemis via gRPC. Health-check only on its own API.

## Service Rules

- Single module: all services use `backend/go.mod`. No separate modules.
- Shared code lives in `backend/pkg/` (postgres, http, grpc, jwt, logger, prometheus, redis, configs).

## Domain vocabulary

These are the canonical names. **Do not** reintroduce the old terms; they were renamed deliberately.

- **Market** (was Symbol): a tradable pair on a broker. Fields: `id`, `brokerId`, `symbol` ("BTC"), `base` ("USDT"), `enabled`. Display string is `symbol/base` ("BTC/USDT").
- **Timeframe** (was Interval): candle resolution. Fields: `id` (int32 PK), `acronym` ("1m"), `name` ("1 Minute"), `seconds`, `enabled`. Continuous-aggregate views are still named by acronym (`candlesticks_1m`, etc.).
- **Candlestick** keys: `(brokerId, marketId, timeframeId, timestamp)`.
- **Alert** keys the same triple: `(brokerId, marketId, timeframeId)`.

## Adding a Model

1. Create `pkg/models/{name}.go` — plain struct, JSON tags, `String()` method.
2. Then follow → [Adding a Repository](#adding-a-repository).

## Adding a Repository

1. Create `pkg/repositories/{name}.go` with an interface and a `RepositoryImpl[T]` wrapper.
2. `PrimaryKeys` should match the DB unique columns — enables correct `ON CONFLICT` in `CreateOrUpdate`.
3. Prefer `RepositoryImpl` methods; use raw SQL only when needed.
4. Generate mocks with `make mocks`.

## Adding an API

- All HTTP APIs use JWT by default; mark as public via `SkipJwtForPath`/`SkipJwtForMethod` in `api/api.go` to disable.
- `api/{name}.go`: transport + validation only (no business logic). RPCs call `s.handler.{Method}(...)` and return proto responses.
- Use `api/proto/internal_structs.proto` for messages, `internal.proto` for RPCs. Run `make proto` after any `.proto` edit.
- Implement business logic per [Adding a Handler](#adding-a-handler).

### Converter naming convention

Strict naming so direction is unambiguous — never inline struct construction in RPC bodies.

| Direction       | Single                              | Slice                                |
|-----------------|-------------------------------------|--------------------------------------|
| model → proto   | `xModelToProto(x *models.X) *pb.X`  | `xModelsToProto(xs []models.X) []*pb.X` |
| proto → model   | `xProtoToModel(x *pb.X) models.X`   | `xProtosToModels(xs []*pb.X) []models.X` |

### List vs Get summaries

`List` returns lightweight summaries (id + display fields). `Get` returns the full record (description, parameters). When adding fields that the catalog UI needs for filtering (category, tags), include them in the summary serializer too — otherwise the frontend has to N+1.

### Caching strategy

- Use `s.cacheKey("x", id)` for item keys, `s.cacheKey("xs")` for list keys.
- Cache reads (`List`, `Get`) with `s.cacheGet` / `s.cacheSet`.
- Invalidate the list key on every mutation (Create / Update / Delete / Run).
- Invalidate the item key on Update and Delete.

### Error handling

- On handler errors: `s.logger.WithField("error", err).Error("x action failed")` then return `pkg.InternalError`. Never expose internal errors to callers.
- On validation errors (bad UUID, invalid field): return the specific domain error from `pkg/errors.go` directly, no logging needed.

## Adding a Handler

- One handler file per domain: `internal/handler/{name}.go`.
- Method signature: `(ctx context.Context, modelParams...) (result, error)` — never proto types, never write to response.
- Log errors via `h.logger.WithError(err).Error(...)` before returning.
- Only return domain errors from `pkg/errors.go` (as gRPC `status.Error`).
- Tests in `{name}_test.go`, use `setupHandlerTestSuite(t)`, mocks with `.EXPECT()`, assertions with `require.NoError` and `assert.Equal`.

## Migrations

DB migrations are hand-applied SQL files under `scripts/migrations/`, named `YYYY-MM-DD[_letter]_description.sql`. Apply via:

```bash
docker exec -i dejavu-timescaledb psql -U "$POSTGRES_USERNAME" -d timescaledb < scripts/migrations/<file>.sql
```

Make migrations **idempotent** (use `IF EXISTS`/`IF NOT EXISTS`, `DO $$ ... $$ BEGIN IF NOT EXISTS ... END $$`) so they're safe to re-run. Stop services that write to the affected tables before running.

## Build

```bash
docker compose build artemis athena
docker compose up -d
```

Never `go run` on the host.

## Architecture references

Read these only when the task touches the relevant subsystem:

- [Signal Alerting](references/signal-alerting.md) — alert trigger logic, Redis stream consumer, candlestick caching.

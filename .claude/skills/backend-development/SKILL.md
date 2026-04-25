---
name: backend-development
description: Use when working on any backend Go code — new services, APIs, repositories, handlers, broker adapters, or fixes within backend/.
---

# Backend Development

## Services

### Artemis
Backtesting and strategy analysis. Exposes a full gRPC + HTTP gateway API. Owns all domain tables (symbols, brokers, intervals, candlesticks, backtests, optimizations, wishlists, users, newsletters). Hosts strategy and indicator registries. Auth (register/login via bcrypt + JWT) lives here. All frontend-facing business logic routes through artemis.

### Athena
Market data ingestion. Connects to Binance, KuCoin, and Nobitex via WebSocket and streams 1-minute OHLCV candles into TimescaleDB. Reuses artemis repositories directly (same DB, same tables — no separate schema). Runs a single aggregator goroutine that batches `CandleEvent`s and calls `UpsertBatch` every 2s or 500 events. Health-check only service — no domain APIs.

## Service Rules

- Single module: all services use `backend/go.mod`. No separate modules.
- Shared code lives in `backend/pkg/` (postgres, http, grpc, jwt, logger, prometheus, configs, etc.).

## Adding a Model

1. Create `pkg/models/{name}.go` — plain struct, JSON tags, and `String()` method.
2. Then follow → [Adding a Repository](#adding-a-repository)

## Adding a Repository

1. Create `pkg/repositories/{name}.go` with an interface and a `RepositoryImpl[T]` wrapper.
2. `PrimaryKeys` should match the DB unique columns—enables correct `ON CONFLICT` in `CreateOrUpdate`.
3. Prefer `RepositoryImpl` methods; use raw SQL only when needed.
4. Generate mocks with `make mocks`.

## Adding an API

- All HTTP APIs use JWT by default; mark as public via `SkipJwtForPath`/`SkipJwtForMethod` in `api/api.go` to disable.
- `api/{name}.go`: transport + validation only (no business logic)
  - RPCs call `s.handler.{Method}(...)`, return proto response
- Use `api/proto/internal_structs.proto` for messages, `internal.proto` for RPCs. Run `make proto` after any `.proto` edit.
- Implement business logic per [Adding a Handler](#adding-a-handler)

### Converter naming convention

All converters follow strict naming so direction is unambiguous:

| Direction | Single | Slice |
|---|---|---|
| model → proto | `xModelToProto(x *models.X) *pb.X` | `xModelsToProto(xs []models.X) []*pb.X` |
| proto → model | `xProtoToModel(x *pb.X) models.X` | `xProtosToModels(xs []*pb.X) []models.X` |

No inline struct construction inside RPC method bodies — always delegate to a converter.

### Caching strategy

- Use `s.cacheKey("x", id)` for item keys, `s.cacheKey("xs")` for list keys.
- Cache reads (`List`, `Get`) with `s.cacheGet` / `s.cacheSet`.
- Invalidate list key on every mutation (Create/Update/Delete/Run).
- Invalidate item key on Update and Delete.

### Error handling

- On handler errors: log with `s.logger.Errorf("x action failed: %s", err)` then return `pkg.InternalError` — never expose internal errors to callers.
- On validation errors (bad UUID, invalid field): return the specific domain error from `pkg/errors.go` directly, no logging needed.

## Adding a Handler

- One handler file per domain: `internal/handler/{name}.go`
- Method signature: `(ctx context.Context, modelParams...) (result, error)` — never proto types, never write to response
- Log errors via `h.logger.WithError(err).Error(...)` before returning
- Only return domain errors from `pkg/errors.go` (as gRPC `status.Error`)
- Tests in `{name}_test.go`, use `setupHandlerTestSuite(t)`, mocks with `.EXPECT()`, assertions with `require.NoError` and `assert.Equal`

## Architecture References

Read these only when the task touches the relevant subsystem:

- [Signal Alerting](references/signal-alerting.md) — alert trigger logic, Redis stream consumer, candlestick caching strategy

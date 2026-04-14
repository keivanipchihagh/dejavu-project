---
name: backend-development
description: Use when working on any backend Go code — new services, APIs, repositories, handlers, broker adapters, or fixes within backend/.
---

# Backend Development

## Services

### Artemis
Backtesting and strategy analysis. Exposes a full gRPC + HTTP gateway API. Owns all domain tables (symbols, brokers, intervals, candlesticks, backtests, optimizations, wishlists, users, newsletters). Hosts strategy and indicator registries. Auth (register/login via bcrypt + JWT) lives here. All frontend-facing business logic routes through artemis.

### Athena
Market data ingestion. Connects to Binance, KuCoin, and Nobitex via WebSocket and streams 1-minute OHLCV candles into TimescaleDB. Reuses artemis repositories directly (same DB, same tables — no separate schema). Runs a single aggregator goroutine that batches `CandleEvent`s and calls `UpsertBatch` every 2s or 500 events. gRPC + HTTP is present for health checks only (v1).

## Service Rules

- All services must expose **gRPC + HTTP gateway**.
- Single module: all services use `backend/go.mod`. No separate modules.
- Shared code lives in `backend/pkg/` (postgres, http, grpc, jwt, logger, prometheus, configs, etc.).

## Adding a Model

1. Create `pkg/models/{name}.go` — plain struct, JSON tags, and `String()` method.
2. Then follow → [Adding a Repository](#adding-a-repository)

## Adding a Repository

1. Create `pkg/repositories/{name}.go` with an interface and a `RepositoryImpl[T]` wrapper.
2. `PrimaryKeys` should match the DB unique columns—enables correct `ON CONFLICT` in `CreateOrUpdate`.
3. Prefer `RepositoryImpl` methods; use raw SQL only when needed.
4. Run `make proto` after changes.

## Adding an API

- All APIs use JWT by default; mark as public via `SkipJwtForPath`/`SkipJwtForMethod` in `api/api.go` to disable.
- `api/{name}.go`: transport + validation only (no business logic)
  - Place private converters (`xToModel`/`xToProto`) at file top
  - RPCs call `s.handler.{Method}(...)`, return proto response
- Use `api/proto/internal_structs.proto` for messages, `internal.proto` for RPCs.
- Implement business logic per [Adding a Handler](#adding-a-handler)


## Adding a Handler

- One handler file per domain: `internal/handler/{name}.go`
- Method signature: `(ctx context.Context, modelParams...) (result, error)` — never proto types, never write to response
- Log errors via `h.logger.WithError(err).Error(...)` before returning
- Only return domain errors from `pkg/errors.go` (as gRPC `status.Error`)
- Tests in `{name}_test.go`, use `setupHandlerTestSuite(t)`, mocks with `.EXPECT()`, assertions with `require.NoError` and `assert.Equal`

## Build & Verify

```bash
go build ./services/{name}/...    # Compile check (run from backend/)
make mocks                        # Generate mocks for all services
make proto                        # Regenerate proto files for all services
make test                         # All tests with coverage
docker compose build {name}       # Docker build check
```

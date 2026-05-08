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

## Constructors

Always validate arguments in constructors and panic if they're invalid. For example, if `Trade` needs positive quantity, check if the quantity is greater than 0 and panic if it's not.
```go
if quantity < 0 {
	panic("Trade quantity must be non-negative")
}
```

## Environment variables

Service-specific env vars **must** be prefixed with the service name (`ARTEMIS_`, `ATHENA_`). The service's `internal/config/config.go` declares an envconfig struct, and `envconfig.Process("", &cfg)` parses `<PREFIX>_<FIELD>` into the right struct tag (e.g. `ATHENA_INGESTER_FLUSH_INTERVAL` → `cfg.Ingester.FlushInterval` via `envconfig:"athena_ingester"` + `envconfig:"flush_interval"`).

When adding a new tunable:

1. Add the field to the relevant config struct with an `envconfig:"<field>"` tag.
2. Add `<SERVICE>_<FIELD>=<default>` to `.env` under the service's section.
3. Read it via the typed config — never `os.Getenv` directly inside a package.

## Domain vocabulary

These are the canonical names. **Do not** reintroduce the old terms; they were renamed deliberately.

- **Market** (was Symbol): a tradable pair on a broker. Fields: `id`, `brokerId`, `symbol` ("BTC"), `base` ("USDT"), `enabled`. Display string is `symbol/base` ("BTC/USDT").
- **Timeframe** (was Interval): candle resolution. Fields: `id` (int32 PK), `acronym` ("1m"), `name` ("1 Minute"), `seconds`, `enabled`, `group` ("Minutes" / "Hours" / "Days" — for the frontend dropdown grouping; `"group"` is a SQL reserved word, quoted in the column slice). Continuous-aggregate views are still named by acronym (`candlesticks_1m`, etc.).
- **Candlestick** keys: `(brokerId, marketId, timeframeId, timestamp)`.
- **Alert** keys: `(userId, brokerId, marketId, timeframeId)` — see Auth & user-scoped data.

## Identity sizes

User identifiers are **`int32`** end-to-end:

- DB: `users.id SERIAL` (integer, not bigint).
- Go model: `User.Id int32`; user-scoped models carry `UserId int32`.
- Proto: `User.id int32`; `Backtest.user_id`, `Alert.user_id`, `Optimization.user_id` int32.
- JWT `Claims.UserId int32` (and `SessionId int32`).

Resist the temptation to widen to int64 — every layer is aligned, and a one-leg widening will compile and silently truncate elsewhere.

## Enum convention

Go iota-based enums (`OrderSide`, `OrderType`, `OrderStatus`, `Signal.Side`) reserve **`0` for `*Unspecified`** and start real values at `1`. This mirrors the proto convention (`ORDER_SIDE_UNSPECIFIED = 0; ORDER_SIDE_BUY = 1; ...`) so model→proto converters are identity casts — no `+1` shift needed. Numeric literals (e.g. in plpgsql migrations that write JSONB blobs) must use the same `1=BUY, 2=SELL` semantics.

## Auth & user-scoped data

JWT is enforced at two layers — both are required because grpc-gateway dials gRPC over the network and `context.Value()` set by HTTP middleware does NOT survive that hop, only metadata does:

1. **HTTP middleware** (`pkg/http/middlewares.go::JwtMiddleware`): every route returns 401 unless its path matches `SkipJwtForPath` in `services/artemis/api/api.go`. Public paths today: `/health`, `/wishlists`, `/newsletters`, `/auth/login`, `/auth/register`. Add new public paths there.
2. **gRPC interceptor** (`pkg/grpc/interceptors.go::unaryJwtInterceptor`): reads the bearer token from metadata (`authorization` or `grpcgateway-authorization`) and writes claims into the request context. Missing/invalid tokens pass through *without* claims (so internal callers like athena → artemis still work without tokens); the HTTP layer is what rejects unauthenticated browser traffic.

In an RPC handler, pull the user id with `jwt.GetUserIdFromContext(ctx)`. The middleware already guaranteed presence for HTTP routes, so the `ok` flag can be ignored for user-scoped endpoints. Thread the id through the handler → repo:

```go
userId, _ := jwt.GetUserIdFromContext(ctx)
backtests, err := s.handler.ListBacktests(ctx, userId)
```

### User-scoped tables

`backtests`, `optimizations`, `alerts` carry `user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE` + an index. Their repo signatures take userId:

```go
List(ctx, userId int32)
Get(ctx, id, userId int32)
Delete(ctx, id, userId int32)
```

Create-style methods take a model that already has `UserId` set by the handler. `UpdateAlert` reloads the row scoped to userId before writing so cross-user updates fail with `ErrAlertNotFound` instead of overwriting another user's row.

When adding a new user-scoped table:

1. Add `UserId int32` to the model (json tag `user_id`).
2. Add `user_id` to the repo's column slice + table schema (FK to users(id) ON DELETE CASCADE + index).
3. Update the repo interface to take userId on `List`, `Get`, `Delete`. Plumb through the handler. The API layer reads userId from ctx.
4. Use `s.userCacheKey(userId, "x")` instead of `s.cacheKey("x")` so cache entries are namespaced per user.
5. Migration: defensive `ALTER TABLE ... ADD COLUMN IF NOT EXISTS`, backfill (or assign to a seed user), `SET NOT NULL`, FK + index. Idempotent.

Catalog tables (`brokers`, `markets`, `timeframes`, `candlesticks`) are shared — they don't need scoping.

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

- Use `s.cacheKey("x", id)` for item keys, `s.cacheKey("xs")` for list keys (catalog/shared resources).
- For **user-scoped** resources, use `s.userCacheKey(userId, "x", id)` and `s.userCacheKey(userId, "xs")` so cache entries are namespaced per user (the userId is appended at the tail so the resource path stays the visible prefix when grepping Redis keys).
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

Cross-stack design notes live at the repo root under `docs/`:

- `docs/replay.md` — Backtest replay-mode design.
- `docs/streaming.md` — Candle SSE design (athena publishes to Redis pub/sub, artemis serves SSE; not yet implemented).

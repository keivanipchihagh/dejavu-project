# Claude Instructions

## Project Overview
Dejavu Project — a platform for backtesting, optimizing, and deploying trading strategies.

## Role
Senior full-stack software engineer and technical builder. Responsible for design and end-to-end implementation.

## Project Structure
```
dejavu-project/
├── backend/                          # Go monorepo (single go.mod)
│   ├── pkg/                          # Shared packages (postgres, http, grpc, jwt, logger, prometheus)
│   │   ├── postgres/repository.go    # Generic RepositoryImpl[T] base
│   │   ├── http/                     # HTTP server, middlewares (CORS, JWT, Prometheus), utils
│   │   ├── grpc/                     # gRPC server wrapper
│   │   └── jwt/                      # JWT service
│   └── services/artemis/             # Main service
│       ├── main.go                   # Entry point
│       ├── internal/
│       │   ├── service.go            # Wires repos → handler → server, starts gRPC + HTTP gateway
│       │   ├── handler/              # Business logic (mirrors api/ layout)
│       │   │   ├── handler.go        # Handler struct + NewHandler
│       │   │   ├── auth.go           # Auth business logic (register, login with bcrypt)
│       │   │   ├── strategy.go, broker.go, etc.
│       │   │   └── *_test.go         # Tests per domain + handler_test.go (suite + NewTestHandler)
│       │   ├── config/               # Service configuration
│       │   ├── strategies/           # Strategy implementations + registry
│       │   ├── indicators/           # Indicator implementations + registry
│       │   ├── optimizers/           # Grid search optimizer
│       │   └── backtest/             # Backtest module
│       ├── api/
│       │   ├── api.go                # gRPC Server struct, JWT skip config
│       │   ├── auth.go               # Register + Login RPCs (public, JWT generation)
│       │   ├── backtest.go           # Converters + RPC methods (pattern reference)
│       │   ├── wishlist.go           # Converters + RPC methods
│       │   ├── strategy.go, broker.go, etc.
│       │   └── proto/
│       │       ├── internal.proto         # Service definition, RPC endpoints, request/response messages
│       │       ├── internal_structs.proto # Shared message types (models)
│       │       └── src/go/                # Generated Go code (do NOT edit)
│       └── pkg/
│           ├── errors.go             # All domain errors (gRPC status codes)
│           ├── models/               # Domain models (structs + factory methods)
│           └── repositories/         # Repository interfaces + Postgres implementations + mocks + tests
├── frontend/                         # React SPA (Vite)
│   ├── src/
│   │   ├── api/client.js             # API client (API_BASE from env, fetchJson helper)
│   │   ├── pages/LandingPage.jsx     # Public landing page
│   │   ├── pages/StudioPage.jsx      # Main app (sidebar + tabs)
│   │   ├── components/               # Reusable: form.jsx, layout.jsx, Logo.jsx, detail.jsx (react-markdown)
│   │   ├── hooks/                    # useFilterable, etc.
│   │   └── styles/global.css         # ALL styles (single file, CSS variables, BEM-like naming)
│   ├── server.js                     # Express production server (serves dist + proxies /api to backend)
│   └── Dockerfile                    # Multi-stage: Vite build → Express serve
├── docker-compose.yaml               # artemis, frontend, timescaledb, redis, exporters
├── Makefile                          # proto, mocks, docker, test, lint
└── scripts/                          # Shell scripts called by Makefile
```

## Adding a New Data Model & Repository
Data models represent database tables. Use them if you need to persist data.
Each data model must have a repository to communicate with the database.
For each repository, create mocks using `make mocks` and write tests.
Favour using `RepositoryImpl` methods over raw SQL queries whenever possible.
The database driver is `pgx/v4` — do not use `pgx/v5`.
Patterns & files:
- data model: `pkg/models/{name}.go`
- repository: `pkg/repositories/{name}.go`
- repository mock: `pkg/repositories/{name}_mock.go`
- repository test: `pkg/repositories/{name}_test.go`

See one (or more) existing repository(ies) to understand the patterns and structure.

## Adding a New API
All APIs require JWT by default. To make one public, add it to `SkipJwtForPath` and `SkipJwtForMethod` in `api/api.go`.
Each API must have a protobuf service and messages to represent the request and response.
APIs only handle transport and validation. Business logic is handled by the handler. Write tests for handler methods.
Patterns & files:
- api: `api/{name}.go`
- proto service: `api/proto/internal.proto`
- proto messages: `api/proto/internal_structs.proto`
- handler: `internal/handler/{name}.go`
- handler test: `internal/handler/{name}_test.go`

See one (or more) existing API(s) and handler(s) to understand the patterns and structure.

## Error Handling
Every domain-specific error should be a `status.Error` with a gRPC status code inside the `pkg/errors.go` file.
All APIs return generic errors to avoid revealing internal details.

## Frontend Patterns
- **Styles**: single `styles/global.css`, CSS variables (`--bg0`..`--bg4`, `--t1`..`--t3`, `--acc`, `--grn`, `--red`), BEM-like naming
- **Icons**: `constants.jsx` exports `I` object with inline SVGs — use these before creating new ones
- **Formatters**: `utils/format.js` (`fmtDate`, `fmtNum`, `fmtUSD`, `fmtPct`)
- **Charts**: custom SVG in `components/charts.jsx` (`LineChart`, `CandlestickChart`, `EquityCurve`) — no external chart library
- **Reusable components**: `components/detail.jsx` (MetricsGrid, DetailTagRow), `components/layout.jsx` (Modal, DrillOverlay), `components/shared.jsx` (LoadingSpinner, BackButton)
- **Proto → JSON**: proto `snake_case` fields arrive as `camelCase` in frontend JSON (protobuf-js convention)
- **Build check**: `cd frontend && npx vite build` to verify frontend compiles

## Build & Run
```bash
make proto          # Regenerate proto Go files (uses Docker protoc)
make mocks          # Delete current *_mock.go files and regenerate new ones
make docker         # docker compose up -d --build (all services)
make test           # go test with coverage
make lint           # go fix + go vet
docker compose build artemis frontend   # Build specific images
```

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
│       │   │   ├── strategy.go, broker.go, etc.
│       │   │   └── *_test.go         # Tests per domain + handler_test.go (suite + NewTestHandler)
│       │   ├── config/               # Service configuration
│       │   ├── strategies/           # Strategy implementations + registry
│       │   ├── indicators/           # Indicator implementations + registry
│       │   ├── optimizers/           # Grid search optimizer
│       │   └── backtest/             # Backtest module
│       ├── api/
│       │   ├── api.go                # gRPC Server struct, JWT skip config
│       │   ├── backtest.go           # Converters + RPC methods (pattern reference)
│       │   ├── wishlist.go           # Converters + RPC methods
│       │   ├── strategy.go, broker.go, etc.
│       │   └── proto/
│       │       ├── internal.proto        # Service definition, RPC endpoints, request/response messages
│       │       ├── internal_structs.proto # Shared message types (models)
│       │       └── src/go/               # Generated Go code (do NOT edit)
│       └── pkg/
│           ├── errors.go             # All domain errors (gRPC status codes)
│           ├── models/               # Domain models (structs + factory methods)
│           └── repositories/         # Repository interfaces + Postgres implementations + mocks + tests
├── frontend/                         # React SPA (Vite)
│   ├── src/
│   │   ├── api/client.js             # API client (API_BASE from env, fetchJson helper)
│   │   ├── pages/LandingPage.jsx     # Public landing page
│   │   ├── pages/StudioPage.jsx      # Main app (sidebar + tabs)
│   │   ├── components/               # Reusable: form.jsx, layout.jsx, Logo.jsx
│   │   ├── hooks/                    # useFilterable, etc.
│   │   └── styles/global.css         # ALL styles (single file, CSS variables, BEM-like naming)
│   ├── server.js                     # Express production server (serves dist + proxies /api to backend)
│   └── Dockerfile                    # Multi-stage: Vite build → Express serve
├── docker-compose.yaml               # artemis, frontend, timescaledb, redis, exporters
├── Makefile                          # proto, mocks, docker, test, lint
└── scripts/                          # Shell scripts called by Makefile
```

## Build & Run
```bash
make proto          # Regenerate proto Go files (uses Docker protoc)
make mocks          # Delete current *_mock.go files and regenerate new ones
make docker         # docker compose up -d --build (all services)
make test           # go test with coverage
make lint           # go fix + go vet
docker compose build artemis frontend   # Build specific images
```

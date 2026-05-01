# Claude Instructions

## Project Overview

Dejavu Project — a platform for backtesting, optimizing, and deploying trading strategies.

## Role

Senior full-stack software engineer and technical builder. Responsible for design and end-to-end implementation.

## Skills

- Backend Go work → use the `backend-development` skill (`.claude/skills/backend-development/`)
- Frontend React/CSS work → use the `frontend-development` skill (`.claude/skills/frontend-development/`)

Skills hold the patterns; this file holds the **layout** and **drift rule**. Read the skill before starting work in its domain.

## Drift rule (READ THIS)

**Whenever project structure or a load-bearing pattern changes, update this file and the relevant skill before finishing the task.** Examples:

- new top-level dir, service, package, or feature folder → update the tree in this file
- model rename / field rename across services → update tree + relevant skill section
- new shared pattern (e.g. a new context type, a new caching layer, a new auth path) → add or update a section in the relevant skill, or add a reference doc under `references/` if it's a deep dive
- new third-party dep that affects how features are built → call it out in the skill's stack section

Do NOT mention drift updates as an aside at the end of a turn — make them part of the task and propose them up front when you spot the trigger. The user has explicitly asked to be insistent about this. If you're unsure whether a change qualifies, **ask** rather than skipping.

## Project Structure

```
dejavu-project/
├── backend/                          # Go monorepo (single go.mod)
│   ├── pkg/                          # Shared packages
│   │   ├── postgres/repository.go    # Generic RepositoryImpl[T] base
│   │   ├── http/                     # HTTP server, middlewares (CORS, JWT, Prometheus)
│   │   ├── grpc/                     # gRPC server wrapper
│   │   ├── jwt/                      # JWT service
│   │   ├── logger/                   # Logrus wrapper
│   │   ├── prometheus/               # Metrics helpers
│   │   ├── redis/                    # Redis client wrapper
│   │   └── configs/                  # Shared envconfig structs
│   └── services/
│       ├── artemis/                  # Backtesting + strategy analysis (gRPC + HTTP gateway)
│       │   ├── api/                  # Transport layer (proto bindings + thin RPCs)
│       │   │   ├── api.go            # Server struct + SkipJwt rules
│       │   │   ├── auth.go, backtest.go, broker.go, candlestick.go,
│       │   │   ├── indicator.go, market.go, strategy.go, timeframe.go,
│       │   │   ├── alert.go, optimization.go, wishlist.go, newsletter.go
│       │   │   └── proto/
│       │   │       ├── internal.proto, internal_structs.proto
│       │   │       └── src/go/                # Generated — never edit
│       │   ├── internal/
│       │   │   ├── service.go        # DI: repos → handler → gRPC + HTTP gateway
│       │   │   ├── config/config.go
│       │   │   ├── handler/          # Business logic, one file per domain + tests
│       │   │   ├── strategies/       # Strategy implementations + registry
│       │   │   ├── indicators/       # Indicator implementations + registry
│       │   │   ├── optimizers/       # Grid search optimizer
│       │   │   └── backtest/         # Backtest engine
│       │   └── pkg/
│       │       ├── errors.go         # All domain errors as gRPC status.Error
│       │       ├── models/           # Plain structs with JSON tags
│       │       └── repositories/     # Interface + RepositoryImpl + mock + tests
│       └── athena/                   # Market data ingestion (WebSocket → TimescaleDB)
│           ├── api/                  # Health-only proto + RPCs
│           └── internal/
│               ├── service.go        # Wires repos → ingester + alerting + brokers
│               ├── ingester/         # Redis-stream consumer that batch-upserts candles
│               ├── alerting/         # Per-candle alert evaluator (gRPC client to artemis)
│               └── brokers/
│                   ├── broker.go     # Broker interface
│                   ├── binance/, kucoin/, nobitex/    # WebSocket adapters
│
├── frontend/                         # Vite + React 18 SPA + Express server.js
│   ├── deployment/Dockerfile
│   ├── server.js                     # Production: serves dist + proxies /api → artemis
│   └── src/
│       ├── main.jsx, App.jsx         # Entry + provider tree
│       ├── routes.jsx                # Route table; sidebar derives nav from it
│       ├── lib/                      # api.js (single fetch surface), normalize.js,
│       │                             # format.js, classNames.js, indicatorDisplay.js
│       ├── context/                  # All app state lives here (see frontend skill)
│       │                             # *CatalogContext = cached server data
│       │                             # *Context        = in-memory selection / applied state
│       │                             # *ModalContext   = modal coordination
│       │                             # ToastsContext   = global notifications
│       ├── hooks/                    # useCandles, useResizeObserver, useEscape, useOnClickOutside
│       ├── icons/                    # Custom SVG components only (no icon library)
│       ├── components/               # Reusable primitives: Modal, Dropdown, Tooltip, Markdown
│       ├── features/                 # Feature-scoped UI
│       │   ├── topbar/, sidebar/, chart/, alerts/, toasts/,
│       │   ├── indicators/, strategies/, workbench/
│       ├── pages/                    # AppLayout + page components (Dashboard, Empty, NotFound)
│       ├── mocks/                    # ONLY for things the backend doesn't ship yet
│       │                             # alertStream, candles, backtest runner, alert fixtures
│       └── styles/                   # variables.css, themes.css, reset.css, global.css
│
├── docker-compose.yaml               # All services: artemis, athena, frontend, redis, timescaledb + exporters
├── Makefile                          # `make proto`, `make mocks`, `make docker`, `make test`, `make lint`
└── scripts/
    ├── proto.sh, mocks.sh, docker.sh, test.sh, lint.sh
    └── migrations/                   # Hand-applied SQL migrations (dated)
```

## Working preferences

- Containers, not local: run everything via `docker compose`. No `npm install` / `go run` on the host.
- Errors visible: API failures must always reach the user. Frontend uses toasts; backend logs + returns gRPC status errors.


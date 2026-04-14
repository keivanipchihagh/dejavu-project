# Claude Instructions

## Project Overview
Dejavu Project — a platform for backtesting, optimizing, and deploying trading strategies.

## Role
Senior full-stack software engineer and technical builder. Responsible for design and end-to-end implementation.

## Project Structure
```
dejavu-project/
├── backend/                          # Go monorepo (single go.mod)
│   ├── pkg/                          # Shared packages
│   │   ├── postgres/repository.go    # Generic RepositoryImpl[T] base
│   │   ├── http/                     # HTTP server, middlewares (CORS, JWT, Prometheus), utils
│   │   ├── grpc/                     # gRPC server wrapper
│   │   ├── jwt/                      # JWT service
│   │   ├── logger/                   # Logrus wrapper
│   │   ├── prometheus/               # Metrics helpers
│   │   └── configs/                  # Shared envconfig structs (GrpcServerConfig, HttpServerConfig, etc.)
│   └── services/
│       ├── artemis/                  # Backtesting & strategy analysis service (gRPC + HTTP gateway)
│       │   ├── main.go
│       │   ├── api/
│       │   │   ├── api.go            # Server struct, SkipJwtForPath, SkipJwtForMethod
│       │   │   ├── auth.go           # Register + Login RPCs (public)
│       │   │   ├── backtest.go       # Backtest RPCs + proto↔model converters
│       │   │   ├── broker.go, candlestick.go, indicator.go, interval.go
│       │   │   ├── optimization.go, strategy.go, symbol.go, wishlist.go, newsletter.go
│       │   │   └── proto/
│       │   │       ├── internal.proto         # Service + RPC definitions
│       │   │       ├── internal_structs.proto # Shared message types
│       │   │       └── src/go/                # Generated — do NOT edit
│       │   ├── internal/
│       │   │   ├── service.go        # Wires repos → handler → gRPC + HTTP gateway
│       │   │   ├── config/config.go  # envconfig structs
│       │   │   ├── handler/          # Business logic; one file per domain, tests alongside
│       │   │   │   ├── handler.go    # Handler struct + NewHandler
│       │   │   │   ├── auth.go       # Register + login (bcrypt)
│       │   │   │   ├── backtest.go, broker.go, candlestick.go, indicator.go, interval.go
│       │   │   │   ├── optimization.go, strategy.go, symbol.go, wishlist.go, newsletter.go
│       │   │   │   └── *_test.go     # One test file per handler; handler_test.go has suite + NewTestHandler
│       │   │   ├── strategies/       # Strategy implementations + registry
│       │   │   ├── indicators/       # Indicator implementations + registry
│       │   │   ├── optimizers/       # Grid search optimizer
│       │   │   └── backtest/         # Backtest engine
│       │   └── pkg/
│       │       ├── errors.go         # All domain errors as gRPC status.Error
│       │       ├── models/           # Plain structs with JSON tags (backtest, broker, candlestick, etc.)
│       │       ├── repositories/     # Interface + RepositoryImpl wrapper + mock + tests per domain
│       │       └── utils/            # math.go, parse.go, email.go
│       └── athena/                   # Market data ingestion service (WebSocket → TimescaleDB)
│           ├── main.go
│           ├── api/
│           │   ├── api.go            # Server struct, SkipJwtForPath, SkipJwtForMethod, Health RPC
│           │   └── proto/
│           │       ├── internal.proto         # AthenaService — Health RPC only (v1)
│           │       └── src/go/                # Generated — do NOT edit
│           └── internal/
│               ├── service.go         # Wires config → repos → pipeline → brokers → gRPC/HTTP
│               ├── config/config.go   # Per-broker + pipeline tuning envconfig
│               ├── handler/handler.go # Minimal — health only
│               └── brokers/
│                   ├── broker.go     # Broker interface, CandleEvent, BrokerSymbol types
│                   ├── binance/      # broker.go, websocket.go, mapper.go (combined stream, server-ping)
│                   ├── kucoin/       # broker.go, websocket.go, mapper.go (public token, 24h reconnect)
│                   └── nobitex/      # broker.go, websocket.go, mapper.go (Centrifugo, token auth)
├── frontend/                         # React SPA (Vite)
│   ├── src/
│   │   ├── api/client.js             # fetchJson helper, API_BASE from env
│   │   ├── constants.jsx             # I object — all inline SVG icons
│   │   ├── utils/format.js           # fmtDate, fmtNum, fmtUSD, fmtPct
│   │   ├── hooks/                    # useFilterable, etc.
│   │   ├── pages/
│   │   │   ├── LandingPage.jsx       # Public landing (naturally scrollable, never height-constrained)
│   │   │   ├── StudioPage.jsx        # Main app shell (sidebar + tabs)
│   │   │   └── details/              # Detail pages (e.g. BacktestDetail.jsx)
│   │   ├── components/
│   │   │   ├── charts.jsx            # Custom SVG: LineChart, CandlestickChart, EquityCurve
│   │   │   ├── detail.jsx            # MetricsGrid, DetailTagRow
│   │   │   ├── layout.jsx            # Modal, DrillOverlay
│   │   │   ├── shared.jsx            # LoadingSpinner, BackButton
│   │   │   └── form.jsx              # Form components
│   │   └── styles/global.css         # ALL styles — single file, CSS variables, BEM-like naming
│   ├── server.js                     # Express: serves dist + proxies /api → backend
│   └── Dockerfile                    # Multi-stage: Vite build → Express serve
├── docker-compose.yaml               # artemis, athena, frontend, timescaledb, redis, exporters
├── Makefile                          # proto, mocks, docker, test, lint
└── scripts/                          # Shell scripts called by Makefile
```

## Build & Run
```bash
make proto                                      # Regenerate proto Go files — auto-discovers all api/proto/ dirs
make mocks                                      # Regenerate all *_mock.go files
make docker                                     # docker compose up -d --build
docker compose build artemis athena frontend    # Build specific images
```

## Skills
- Backend work → use the `backend` skill for patterns, conventions, and exchange API notes
- Frontend work → use the `frontend` skill for style, component, and build patterns

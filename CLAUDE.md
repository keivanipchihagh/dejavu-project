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
│   │   ├── http/                     # HTTP server + middlewares (CORS, JwtMiddleware, Prometheus)
│   │   ├── grpc/                     # gRPC server wrapper + unaryJwtInterceptor
│   │   ├── jwt/                      # JWT service: Claims (UserId int32), WithClaims, GetUserIdFromContext
│   │   ├── logger/                   # Logrus wrapper
│   │   ├── prometheus/               # Metrics helpers
│   │   ├── redis/                    # Redis client wrapper
│   │   └── configs/                  # Shared envconfig structs
│   └── services/
│       ├── artemis/                  # Backtesting + strategy analysis (gRPC + HTTP gateway)
│       │   ├── api/                  # Transport layer (proto bindings + thin RPCs)
│       │   │   ├── api.go            # Server struct, SkipJwtForPath, userCacheKey helper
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
│       │       ├── models/           # Plain structs with JSON tags (User.Id int32; user-scoped models carry UserId int32)
│       │       └── repositories/     # Interface + RepositoryImpl + mock + tests; user-scoped repos take userId on List/Get/Delete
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
│       ├── main.jsx                  # BrowserRouter root
│       ├── App.jsx                   # Top-level shell: QueryClient + Theme + Toasts + Auth.
│       │                             # Renders <Landing/> when !user; <AppProviders><AppLayout/>
│       │                             # otherwise. `/` redirects to `/dashboard` when authed.
│       ├── AppProviders.jsx          # Domain providers; only mounted post-login.
│       ├── routes.jsx                # In-app route table (logged-in pages); sidebar derives nav.
│       │                             # `/` is NOT here — App.jsx routes it explicitly.
│       ├── lib/                      # api.js (single fetch surface; setAuthToken + 401 handler),
│       │                             # alertSound.js (WebAudio chime), normalize.js, format.js,
│       │                             # classNames.js, indicatorDisplay.js, queryClient.js
│       ├── context/                  # All app state lives here (see frontend skill)
│       │                             # AuthContext         = token + user; persists to localStorage
│       │                             # *CatalogContext     = cached server data (factory: createCatalogContext)
│       │                             # *Context            = in-memory selection / applied state
│       │                             # *ModalContext       = modal coordination
│       │                             # ToastsContext       = global notifications
│       ├── hooks/                    # useCandles, useResizeObserver, useEscape, useOnClickOutside
│       ├── icons/                    # Custom SVG components only (no icon library)
│       ├── components/               # Reusable primitives: Modal, Dropdown, Tooltip, Markdown
│       ├── features/                 # Feature-scoped UI
│       │   ├── topbar/, sidebar/, chart/, alerts/, toasts/,
│       │   ├── indicators/, strategies/, workbench/
│       ├── pages/                    # AppLayout + AppOverlays + page components
│       │   ├── AppLayout.jsx         # Sidebar + topbar + <Outlet />
│       │   ├── AppOverlays.jsx       # Globally-mounted modals + AlertsStack (toasts in App.jsx)
│       │   ├── Landing/              # Landing page + AuthModal (login / register, mode-switch link)
│       │   ├── Dashboard/, Empty.jsx, NotFound.jsx
│       ├── mocks/                    # ONLY for things the backend doesn't ship yet
│       │                             # alertStream, candles, syntheticPrice (live ticker seed)
│       └── styles/                   # variables.css, themes.css, reset.css, global.css
│
├── docs/                             # Design notes (separate from /references in skills)
│   ├── replay.md                     # Backtest replay-mode design
│   └── streaming.md                  # Candle-stream SSE design (not yet implemented)
├── docker-compose.yaml               # All services: artemis, athena, frontend, redis, timescaledb + exporters
├── Makefile                          # `make proto`, `make mocks`, `make docker`, `make test`, `make lint`
└── scripts/
    ├── proto.sh, mocks.sh, docker.sh, test.sh, lint.sh
    └── migrations/                   # Hand-applied SQL migrations (dated YYYY-MM-DD[_letter])
```

## Auth model

- HTTP: `JwtMiddleware` rejects anything not on `SkipJwtForPath` with 401. Public paths: `/health`, `/wishlists`, `/newsletters`, `/auth/login`, `/auth/register`.
- gRPC: `unaryJwtInterceptor` reads bearer from metadata (`authorization` or `grpcgateway-authorization`) and writes claims to ctx. **Required** because grpc-gateway dials gRPC over the network — `context.Value()` set by HTTP middleware doesn't survive that hop, only metadata does.
- Handlers pull user id with `jwt.GetUserIdFromContext(ctx)` and thread it through to repos. Repo signatures: `List(ctx, userId)`, `Get(ctx, id, userId)`, `Delete(ctx, id, userId)`.
- User-scoped tables: `backtests`, `optimizations`, `alerts`. Each has `user_id` FK with `ON DELETE CASCADE` and an index. Catalog tables (`brokers`, `markets`, `timeframes`, `candlesticks`) are shared.
- Frontend: `AuthContext` owns token+user, persists to localStorage, feeds bearer to `lib/api.js`. A 401 from any request triggers logout (via `setUnauthorizedHandler`) → App.jsx flips back to Landing.

## Communication

- **Compact reports.** End-of-task summary: a small table or short bullet list of what changed (file → 1-line note), one or two sentences of context, done. No multi-section recaps, no restating the plan, no walls of prose. Reserve long-form output for explicit "explain"/"analyze"/"why" questions.
- **Compact changelogs.** Same rule — bullets of what changed, one line each. No paragraphs of motivation unless the user asks.

## Comments

- Comments describe the **current state** of the code. Never reference past behavior, recent changes, or what a function "now does differently." That belongs in the commit message.

## Working preferences

- Always deploy relevant Docker containers after changes.
- Always write commit message for the changes you just made.

## Test account (local stack)

For smoke-testing the running stack against:

- Email:    `keivanipchihagh@gmail.com`
- Password: `1234`

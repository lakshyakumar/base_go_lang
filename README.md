# Backend Service

A Go HTTP API server with PostgreSQL, structured logging, database migrations, runtime configuration, request validation, and a processor mode for background jobs.

---

## Table of Contents

- [Prerequisites](#prerequisites)
- [Project Structure](#project-structure)
- [Architecture Deep Dive](#architecture-deep-dive)
- [Components](#components)
- [Getting Started](#getting-started)
- [Environment Variables](#environment-variables)
- [Makefile Commands](#makefile-commands)
- [Running the Application](#running-the-application)
- [Docker](#docker)
- [Testing](#testing)
- [Pre-commit Hook](#pre-commit-hook)
- [Linting and Formatting](#linting-and-formatting)
- [CI Pipeline](#ci-pipeline)

---

## Prerequisites

| Tool | Version | Purpose |
|------|---------|---------|
| [Go](https://golang.org/dl/) | 1.25+ | Build and run |
| [Docker](https://docs.docker.com/get-docker/) | 24+ | Container builds and integration tests |
| [Docker Compose](https://docs.docker.com/compose/) | v2 | Local development stack |
| [golangci-lint](https://golangci-lint.run/usage/install/) | latest | Linting |
| [swag](https://github.com/swaggo/swag) | v1.16.4 | Swagger doc generation |
| [Make](https://www.gnu.org/software/make/) | any | Task runner |

---

## Project Structure

```
.
├── cmd/
│   └── server/
│       ├── main.go                        # Entrypoint — server or processor mode
│       └── processor/
│           ├── root.go                    # Cobra root command
│           └── webhook_processor.go       # start-webhook-processor sub-command
├── config/
│   └── config.go                          # All env vars in one struct (caarlos0/env)
├── constants/
│   └── constants.go                       # App-wide constants (UPPER_SNAKE_CASE)
├── docs/                                  # Auto-generated — do not edit by hand
│   ├── docs.go                            # Embedded swagger spec (Go)
│   ├── swagger.json                       # OpenAPI 2.0 spec (JSON)
│   └── swagger.yaml                       # OpenAPI 2.0 spec (YAML)
├── internal/
│   ├── api/
│   │   ├── router.go                      # Chi router + global middleware setup
│   │   ├── health.router.go               # Route registration for /health
│   │   ├── app_config.router.go           # Route registration for /configs
│   │   ├── handlers/
│   │   │   ├── health_handler.go          # GET /health, GET /health/live
│   │   │   ├── health_handler_test.go     # Handler unit tests (httptest, no I/O)
│   │   │   ├── app_config_handler.go      # GET /configs, GET /configs/{key}
│   │   │   └── app_config_handler_test.go # Handler unit tests
│   │   ├── middlewares/
│   │   │   ├── middleware.go              # LowercaseMiddleware
│   │   │   └── middleware_test.go         # Middleware unit tests
│   │   ├── params/
│   │   │   ├── health_params.go           # Request/response structs for health domain
│   │   │   └── app_config_params.go       # Request/response structs for config domain
│   │   └── validators/
│   │       ├── validators.go              # Custom validator tags + SetupValidators()
│   │       ├── bind.go                    # BindAndValidate(), ValidateStruct(), error types
│   │       └── validators_test.go         # Validator unit tests
│   ├── database/
│   │   ├── database.go                    # Pool creation (pgxpool.ParseConfig), migrations runner, seeder runner
│   │   ├── migrations/                    # Goose SQL migration files (YYYYMMDDHHMM_name.sql)
│   │   └── seeds/
│   │       ├── seeder.go                  # Ordered seeder runner
│   │       ├── currencies_seed.go         # Default currencies (USDC, USDT, BTC, ETH, SOL)
│   │       └── app_configs_seed.go        # Default runtime config values
│   ├── models/
│   │   ├── base_model.go                  # BaseModel (UUID ID, CreatedAt, UpdatedAt) + NewBaseModel()
│   │   └── app_config.go                  # AppConfig DB model
│   ├── registry/
│   │   ├── registry.go                    # Application dependency graph — wires pool → services → handlers
│   │   └── registry_getter.go             # Typed handler getters
│   ├── repository/
│   │   ├── health_repo.go                 # HealthRepo interface (Ping, GetPoolStats)
│   │   ├── health_repo_impl.go            # pgx implementation
│   │   ├── app_config_repo.go             # AppConfigRepo interface
│   │   ├── app_config_repo_impl.go        # pgx implementation
│   │   ├── webhook_repo.go                # WebhookRepo interface
│   │   ├── webhook_repo_impl.go           # pgx implementation
│   │   ├── integration_test.go            # TestMain, truncate helper, assertFastEnough timing helper
│   │   ├── health_repo_integration_test.go
│   │   ├── app_config_repo_integration_test.go
│   │   └── webhook_repo_integration_test.go
│   ├── service/
│   │   ├── registry.go                    # ServiceRegistry — lazy service initialisation
│   │   ├── registry_getter.go             # Typed service getters
│   │   ├── service_constants.go           # Service ID constants (HEALTH_SERVICE, APP_CONFIG_SERVICE)
│   │   ├── health_service.go              # HealthService interface
│   │   ├── health_service_impl.go         # Liveness + readiness with pool stats
│   │   ├── health_service_test.go         # Service unit tests (fake repo, no I/O)
│   │   ├── app_config_service.go          # AppConfigService interface
│   │   ├── app_config_service_impl.go     # GetByKey, GetAll, Set, SyncFromEnv
│   │   ├── app_config_service_test.go     # Service unit tests
│   │   └── webhook_job.go                 # Background webhook processor job
│   └── utils/
│       └── utils.go                       # Shared utility functions
├── pkg/
│   └── logger/
│       └── logger.go                      # Logrus + lumberjack rotation + Sentry hook
├── .github/
│   └── workflows/
│       └── ci.yml                         # GitHub Actions: test, lint, integration-test, docker build
├── .golangci.yml                          # Linter configuration
├── .env.example                           # Template for required environment variables
├── docker-compose.yml                     # Local development stack (Postgres + API)
├── Dockerfile                             # Multi-stage production image
└── Makefile                               # All development commands
```

---

## Architecture Deep Dive

### Entrypoint — `cmd/server/`

Every file under `cmd/` belongs to the compiled binary. Nothing in `cmd/` should contain business logic.

| File | Purpose |
|------|---------|
| `main.go` | Startup sequence: setup validators → load config → configure Sentry → connect DB (with retry) → run migrations → run seeds → sync app config from env → serve HTTP. Also holds the Swagger `@title` / `@host` / `@BasePath` annotations that `swag init` reads. |
| `processor/root.go` | Cobra root command. When `len(os.Args) > 1`, `main.go` hands control here instead of starting the HTTP server. |
| `processor/webhook_processor.go` | `start-webhook-processor` sub-command. Polls the DB on a configurable interval. Add further sub-commands alongside this file. |

### Config — `config/`

| File | Purpose |
|------|---------|
| `config.go` | Single source of truth for every environment variable. Struct tags on `Config` drive both parsing (`env`) and defaults (`envDefault`). The database connection pool settings (`DB_MAX_CONNS`, `DB_MIN_CONNS`, etc.) live here too. No `os.Getenv` call is ever made outside this package. |

### Constants — `constants/`

| File | Purpose |
|------|---------|
| `constants.go` | App-wide sentinel values: network names (`NETWORK_ETHEREUM`), currency codes (`CURRENCY_USDC`), API version prefix. These are the canonical identifiers used throughout the codebase — never hardcode strings that appear here. |

### Auto-generated docs — `docs/`

This directory is **entirely auto-generated** by `make swagger`. Never edit it by hand — your changes will be overwritten. Commit the generated files so the binary can embed the spec at build time.

| File | Purpose |
|------|---------|
| `docs.go` | Go source that embeds the spec and registers it with `swaggo/swag`. Imported as a blank import (`_ "…/docs"`) in `main.go`. |
| `swagger.json` / `swagger.yaml` | The OpenAPI 2.0 specification, served as `/swagger/doc.json` and consumed by the Swagger UI at `/swagger/index.html`. |

### API layer — `internal/api/`

The API layer is split into four sub-packages. Each sub-package has a single, well-defined job.

#### `router.go` + `*.router.go`

| File | Purpose |
|------|---------|
| `router.go` | Assembles the Chi router. Applies all global middleware (RequestID, RealIP, Logger, Recoverer, CORS). Mounts the Swagger UI at `/swagger/*` only when `ENV` is not `production` or `prod`. Calls each `register*Routes` function. The only file that imports from every handler package. |
| `health.router.go` | Registers `/health` and `/health/live`. One file per domain — add new route files alongside this one when new domains arrive. |
| `app_config.router.go` | Registers `/configs` and `/configs/{key}`. |

#### `handlers/`

One file per domain. Handlers have a strict contract: read the request, call exactly one service method, write the response. No business logic lives here.

| File | Purpose |
|------|---------|
| `health_handler.go` | `GetHealth` (liveness) and `GetLive` (readiness). Both contain Swagger annotations (`@Summary`, `@Router`, etc.) that `swag init` reads to generate the spec. |
| `app_config_handler.go` | `GetAllConfigs` and `GetConfigByKey`. Translates `ErrAppConfigNotFound` → 404. |
| `*_handler_test.go` | Unit tests using `httptest.NewRecorder`. All dependencies are replaced by in-process fakes — no network, no database. |

The `writeJSON` and `errorBody` helpers are defined in `health_handler.go` and shared by all handlers in the package.

#### `middlewares/`

| File | Purpose |
|------|---------|
| `middleware.go` | `LowercaseMiddleware(fields map[string]bool)` — reads the JSON request body, lowercases the values of the specified top-level string fields, and rewrites the body before passing it downstream. Apply per-route with `r.With(...)`. Pair with `blockchain_network` and `currency_code` validators so input is normalised before validation runs. |
| `middleware_test.go` | Unit tests covering: field lowercasing, unspecified fields left unchanged, empty body passthrough, invalid JSON → 400, non-string values left untouched. |

#### `params/`

Pure data structs — no methods, no logic.

| File | Purpose |
|------|---------|
| `health_params.go` | `LivenessResponse`, `HealthResponse`, `HealthChecks`, `PoolStats`. `PoolStats` is populated by `HealthRepo.GetPoolStats()` and surfaced in `GET /health/live` so pool utilisation is visible without a DB shell. |
| `app_config_params.go` | `AppConfigItem`, `ListAppConfigsResponse`, `AppConfigResponse`. |

#### `validators/`

A standalone validation layer that has no knowledge of HTTP handlers. Uses `go-playground/validator/v10` directly — not wired through any framework.

| File | Purpose |
|------|---------|
| `validators.go` | Declares the package-wide `V *validator.Validate` instance. `SetupValidators()` registers JSON tag names as error field names and registers every custom tag. Called once from `main()` at startup. |
| `bind.go` | `BindAndValidate(r, &v)` — decodes the JSON body then validates the struct in one call. `ValidateStruct(&v)` — validates an already-populated struct (use for query/path params). Returns `ErrInvalidJSON` or `ValidationErrors` so handlers can produce typed error responses. |
| `validators_test.go` | One test per custom tag for valid and invalid inputs. Tests for `BindAndValidate` covering valid body, invalid JSON, missing required fields, and JSON-tag-name usage in errors. |

**Custom validation tags:**

| Tag | Accepts | Notes |
|-----|---------|-------|
| `currency_code` | `USDC USDT BTC ETH SOL` | Must match `currencies` table. Extend when new currencies are seeded. |
| `blockchain_network` | `ethereum bitcoin tron solana` | Lowercase. Pair with `LowercaseMiddleware`. |
| `blockchain_family` | `ETH_Family BTC_Family TRX_Family SOL_Family` | Protocol family grouping. |
| `tx_hash` | 64-char hex, optional `0x` prefix | Covers Ethereum (0x-prefixed) and Bitcoin/Tron (plain hex). |
| `order_direction` | `ASC DESC` | Case-insensitive. |
| `password_complexity` | ≥8 chars, upper + lower + digit + special | — |
| `identifier_format` | `^[a-zA-Z][a-zA-Z0-9_]*[a-zA-Z0-9]$` | Usernames, slug names, identifiers. |

### Database — `internal/database/`

| File | Purpose |
|------|---------|
| `database.go` | `NewPool` — parses the connection URL into a `pgxpool.Config`, applies all pool settings from `config.Config` (`MaxConns`, `MinConns`, `MaxConnLifetime`, `MaxConnIdleTime`, `HealthCheckPeriod`, `ConnectTimeout`), then creates the pool with exponential-backoff retry. `RunMigrations` wraps goose via `database/sql` adapter. `RunSeeders` runs the ordered seeder list. |
| `migrations/*.sql` | Goose SQL files. Naming: `YYYYMMDDHHMM_description.sql`. Each file has a `-- +goose Up` and `-- +goose Down` block. Use `IF NOT EXISTS` / `IF EXISTS` guards so migrations are idempotent on re-run. |
| `seeds/seeder.go` | Ordered list of seeders. Each seeder is a function called once when `RUN_SEEDS=true`. All seeders must be idempotent (`ON CONFLICT DO NOTHING`). |
| `seeds/currencies_seed.go` | Seeds USDC, USDT, BTC, ETH, SOL into the `currencies` table. |
| `seeds/app_configs_seed.go` | Seeds default runtime config values (e.g. `WEBHOOK_PROCESSOR_INTERVAL_SECS=10`). |

### Models — `internal/models/`

Thin structs that map 1-to-1 with database rows. No methods, no business logic.

| File | Purpose |
|------|---------|
| `base_model.go` | `BaseModel` — embedded in every domain model. Provides `ID uuid.UUID`, `CreatedAt time.Time`, `UpdatedAt time.Time`. `NewBaseModel()` calls `uuid.New()` to generate a random UUID in Go before insert, so the ID is available on the struct immediately without a DB round-trip. DB columns still carry `DEFAULT gen_random_uuid()` as a fallback. |
| `app_config.go` | `AppConfig` — maps to the `app_configs` table. |

**Rules for models:**
- Always embed `BaseModel` — never define a custom `ID`, `CreatedAt`, or `UpdatedAt`.
- No `float32`, `float64`, or `decimal.Decimal` for money fields. Use `*big.Int` stored as `NUMERIC(78, 0)`.
- JSON tags use `camelCase`.

### Application Registry — `internal/registry/`

The top-level dependency graph that `main.go` builds once and passes into the router.

| File | Purpose |
|------|---------|
| `registry.go` | `New(cfg, pool)` — wires the pool into `ServiceRegistry`, then wires services into handlers. `Startup(ctx)` runs one-time post-init work (currently `SyncFromEnv`). `Close()` closes the pool. |
| `registry_getter.go` | Typed getters (`GetHealthHandler()`, `GetAppConfigHandler()`) so `main.go` doesn't import from the handlers package directly. Add a getter here each time a new handler is added. |

### Repository layer — `internal/repository/`

DB operations only. No business logic. No calling services or other repos.

Each domain gets exactly two files:

| Pattern | Purpose |
|---------|---------|
| `*_repo.go` | The interface. Defines method signatures only. This is what the service layer depends on. |
| `*_repo_impl.go` | The `pgx` implementation. Holds the `*pgxpool.Pool`. Never imported directly by services — only via the interface. |
| `*_integration_test.go` | Tests against a real Postgres instance (testcontainers). Gated by `//go:build integration`. Run with `make test/integration`. |
| `integration_test.go` | Package-level `TestMain` (starts the Postgres container, runs migrations, calls `os.Exit(m.Run())`). `truncate(t, tables...)` clears state between tests. `assertFastEnough(t, start, label)` asserts the operation completed within `500ms` and logs the actual duration. |

**Method naming rules:**
- Descriptive, never generic: `GetAppConfigByKey`, `GetAllAppConfigs`, not `Get` or `List`.
- All methods accept a `context.Context` as the first argument.
- Multi-table writes use explicit transactions (`Begin` / `Commit` / `Rollback`).

### Service layer — `internal/service/`

All business logic. Services access data only through their own repository. Cross-domain data goes via the other domain's service, never via a foreign repository.

Each domain gets exactly two files:

| Pattern | Purpose |
|---------|---------|
| `*_service.go` | The interface. Defines the public API that handlers depend on. |
| `*_service_impl.go` | The implementation. Imports only its own repository interface. No direct DB handles. |
| `*_service_test.go` | Unit tests. All repos are replaced with in-process fakes — no network, no DB. |
| `*_job.go` | Background workers that run in processor mode. One job per file. |

| File | Purpose |
|------|---------|
| `registry.go` | `ServiceRegistry` — stores services by string ID. `GetService(id)` initialises on first call, stores the instance *before* calling `Init()` to prevent circular dependency loops. |
| `registry_getter.go` | Typed getters (`GetHealthService()`, `GetAppConfigService()`). Returns the correct interface type without the caller needing to type-assert. |
| `service_constants.go` | String ID constants used as registry keys (`HEALTH_SERVICE`, `APP_CONFIG_SERVICE`). Every service must have a constant here. |
| `health_service_impl.go` | `Liveness()` — returns OK with no dependency probes. `Check()` — pings the DB and includes pool utilisation stats (`TotalConns`, `IdleConns`, `AcquiredConns`, `MaxConns`) in the response. |
| `app_config_service_impl.go` | `SyncFromEnv()` — on startup, checks every key in `app_configs` against OS environment variables and upserts any that are set, so ENV vars override DB defaults without replacing them permanently. |
| `webhook_job.go` | Polls the DB every `WEBHOOK_PROCESSOR_INTERVAL_SECS` seconds. Placeholder for Phase 1 webhook processing logic. |

### Logger — `pkg/logger/`

| File | Purpose |
|------|---------|
| `logger.go` | Logrus singleton (`logger.Log`). Lumberjack rotation when `LOG_FILE` is set. Sentry hook for `Error` / `Fatal` / `Panic` when `SENTRY_DSN` is set. Log level controlled by `LOG_LEVEL` env var; defaults to `debug` (dev) or `info` (`SERVER=PRODUCTION`). |

**Log format:** `<StructName> -> <MethodName>: <message>`

Use the correct level:
- `Errorf` — errors (always followed by `return`)
- `Infof` — operation completions, startup events
- `Warnf` — hold expirations, degraded state, retries
- `Debugf` — balance reads, lock acquisitions, routine lookups

`fmt.Println` and `fmt.Printf` are banned. Always use `logger.Log.*f()`.

---

## Components

### Layer Boundaries (strict)

```
HTTP Handler → Service → Repository → DB
```

- **Handlers**: validate input using `validators.BindAndValidate`, call one service method, write response. No business logic.
- **Services**: all business logic. Access data only via their own repository. Cross-domain data goes through the other domain's service.
- **Repositories**: DB operations only. No business logic, no calling other repos or services.

### App Config — runtime configuration

Key/value pairs stored in the `app_configs` table. Seeds set defaults on first run. On every startup, `SyncFromEnv` checks each key against OS environment variables — if a matching env var is set, its value is upserted to the DB. The application always reads config from the DB at runtime, never directly from the environment.

### Connection Pool

The pool is created with `pgxpool.ParseConfig` + `pgxpool.NewWithConfig` so every pool knob is explicit and overridable via environment variables. Pool utilisation (total, idle, acquired, constructing connections) is surfaced in `GET /health/live` without requiring a DB shell.

### Swagger UI

Available at **`http://localhost:8080/swagger/index.html`** (replace the port if `PORT` is overridden).

The Swagger UI is only mounted when `ENV` is not `production` or `prod`. Since the default value of `ENV` is `production`, you must explicitly set `ENV=development` (or any non-production value) to access it locally.

```bash
# .env or shell — enable Swagger in local development
ENV=development
```

The spec is auto-generated from handler annotations by `make swagger`. Regenerate whenever routes or request/response types change.

---

## Getting Started

```bash
# 1. Copy the example env file and fill in values
cp .env.example .env

# 2. Start the full stack (Postgres + API) with Docker Compose
make compose/up

# 3. Or run locally against a running Postgres instance
make run
```

---

## Environment Variables

### Server

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | HTTP listen port |
| `ENV` | `production` | Environment name. Set to `development` (or any non-`production`/`prod` value) to enable the Swagger UI at `/swagger/index.html` |
| `VERSION` | `0.1.0` | Application version |
| `SERVER` | `development` | Set to `PRODUCTION` to enable production log level and Sentry release mode |

### Database

| Variable | Default | Description |
|----------|---------|-------------|
| `DATABASE_URL` | — | PostgreSQL connection string (`postgres://user:pass@host:5432/db?sslmode=disable`) |
| `DB_MAX_CONNS` | `10` | Upper bound on open connections. Rule of thumb: `(CPU cores × 2) + disk spindles` |
| `DB_MIN_CONNS` | `2` | Connections kept warm when idle. Prevents cold-start latency spikes |
| `DB_MAX_CONN_LIFETIME` | `1h` | Max age of any connection before it is recycled |
| `DB_MAX_CONN_IDLE_TIME` | `30m` | How long an idle connection is held before closing |
| `DB_CONNECT_TIMEOUT` | `10s` | Per-attempt dial timeout when establishing a new connection |
| `DB_HEALTH_CHECK_PERIOD` | `30s` | How often pgxpool probes idle connections in the background |
| `RUN_SEEDS` | `false` | Set to `true` to run data seeders on startup |

### Logging

| Variable | Default | Description |
|----------|---------|-------------|
| `LOG_LEVEL` | — | Override log level: `trace` `debug` `info` `warn` `error` `fatal` `panic` |
| `LOG_FILE` | — | Absolute path for rotating log file. Unset = stdout only |

### Processors

| Variable | Default | Description |
|----------|---------|-------------|
| `WEBHOOK_PROCESSOR_INTERVAL_SECS` | `10` | Poll interval in seconds for the webhook processor |

### TLS / Observability

| Variable | Default | Description |
|----------|---------|-------------|
| `SSL_CERT_PATH` | — | Directory containing `fullchain.pem` and `privkey.pem` for HTTPS |
| `SENTRY_DSN` | — | Sentry DSN. Unset = Sentry disabled |

---

## Makefile Commands

Run `make` or `make help` to print the full command reference.

### Build

```bash
make build          # Compile binary to ./bin/api
make build/race     # Compile with race detector enabled
```

### Run

```bash
make run                # Start the HTTP API server
make run/processor      # Start the webhook processor (local, CLI mode)
```

### Test

```bash
make test               # Run all unit tests
make test/race          # Run all unit tests with race detector
make test/verbose       # Run all unit tests with verbose output
make test/cover         # Run unit tests and generate coverage.html
make test/cover-check   # Check coverage meets threshold (default 70%)
make test/integration   # Run repository integration tests (requires Docker)
```

### Swagger

```bash
make swagger            # Regenerate docs/ from handler annotations (requires swag CLI)
```

### Pre-commit

```bash
make pre-commit         # Run every pre-commit hook check locally
```

### Lint and Format

```bash
make fmt            # Format all Go files with gofmt
make fmt/check      # Check formatting without modifying files (exits 1 if unformatted)
make vet            # Run go vet
make lint           # Run golangci-lint
make lint/fix       # Run golangci-lint with auto-fix
```

### Dependencies

```bash
make tidy           # go mod tidy
make deps           # go mod download
```

### Docker

```bash
make docker/build                    # Build image — tagged <module-name>:latest
make docker/build DOCKER_TAG=v1.2.3  # Build with a specific tag
make docker/run                      # Run the image as API server (reads .env)
make docker/run/processor            # Run the image as webhook processor (reads .env)
make docker/push                     # Push the image to the registry
```

### Docker Compose

```bash
make compose/up         # Build images and start all services in the background
make compose/down       # Stop and remove all services
make compose/logs       # Tail logs from all running services
make compose/restart    # Stop then start all services
```

### CI

```bash
make ci             # Full CI check: fmt/check + vet + lint + test/race
make check          # Quick check: fmt/check + vet + test
```

### Clean

```bash
make clean          # Remove ./bin and coverage files
```

---

## Running the Application

The same binary runs in two modes depending on whether CLI arguments are passed.

### API server — local

```bash
make run
```

Starts the HTTP server on `PORT` (default `8080`). To access Swagger UI, set `ENV=development` in your `.env` file first, then open `http://localhost:8080/swagger/index.html`.

### Webhook processor — local

```bash
make run/processor
```

Runs the `start-webhook-processor` Cobra sub-command. Polls the database every `WEBHOOK_PROCESSOR_INTERVAL_SECS` seconds. Reads the same `.env` as the API server — no separate config needed.

---

## Docker

### API server — single container

```bash
make docker/build
make docker/run      # reads .env, exposes port 8080
```

### Webhook processor — single container

```bash
make docker/build
make docker/run/processor   # reads .env, runs start-webhook-processor
```

The processor container runs the same image as the API server. The command appended to `docker run` (`start-webhook-processor`) switches the binary into processor mode. No port mapping is needed since the processor makes no inbound connections.

The multi-stage `Dockerfile` compiles the binary in a `golang:1.22-alpine` builder stage and copies it into a minimal `alpine:3.19` runtime image.

### Full stack with Compose

```bash
make compose/up      # Start API + Postgres
make compose/logs    # Stream logs
make compose/down    # Stop everything
```

---

## Testing

### Unit tests

Handler, service, and middleware tests use in-process fakes — no network, no database, no external dependencies.

```bash
make test           # Run all unit tests
make test/race      # With Go race detector (used in CI)
make test/verbose   # Verbose output
make test/cover     # Generate coverage.html
```

### Coverage threshold

Coverage is measured across `internal/service/...` and `internal/api/handlers/...` and `internal/api/middlewares/...` and `internal/api/validators/...` — the packages that contain business logic with unit tests. Infrastructure packages (`registry`, `webhook_job`) are included in the measurement but intentionally have lower coverage since they are exercised by integration tests.

```bash
make test/cover-check                          # Check against default threshold (70%)
COVERAGE_THRESHOLD=80 make test/cover-check   # Check against a stricter threshold
```

### Integration tests

Repository implementations are tested against a real PostgreSQL instance spun up automatically via [testcontainers-go](https://golang.testcontainers.org/). Docker must be running.

```bash
make test/integration
```

Integration tests are gated behind the `//go:build integration` build tag so they never run during `make test`. The container is started once per package in `TestMain`, migrations are applied, and tables are truncated between tests to prevent state leakage.

Each integration test also asserts that the DB operation completes within `500ms` (`assertFastEnough`) and logs the actual duration — slow tests are a signal of a missing index or a sequential scan.

---

## Pre-commit Hook

A git hook at `.git/hooks/pre-commit` runs automatically on every `git commit`. The same checks can be run manually at any time with:

```bash
make pre-commit
```

**Run this before committing** to catch failures without being blocked mid-commit.

### What it checks

| Step | What runs | Skippable |
|------|-----------|-----------|
| Formatting | `gofmt -l .` | `SKIP_LINT=1` |
| Static analysis | `go vet ./...` | `SKIP_LINT=1` |
| Linting | `golangci-lint run` (if installed) | `SKIP_LINT=1` |
| Unit tests | `go test ./...` | `SKIP_TESTS=1` |
| Coverage threshold | service + handler packages vs. `COVERAGE_THRESHOLD` | `SKIP_COVERAGE=1` or `SKIP_TESTS=1` |
| Docker build | `docker build` | `SKIP_DOCKER=1` |

### Skip flags

```bash
SKIP_LINT=1 git commit -m "wip"
SKIP_TESTS=1 git commit -m "wip"
SKIP_COVERAGE=1 git commit -m "wip"
SKIP_DOCKER=1 git commit -m "wip"

SKIP_DOCKER=1 make pre-commit
SKIP_LINT=1 SKIP_DOCKER=1 make pre-commit
```

### Coverage threshold

The default threshold is **60%**. Override it per-run:

```bash
COVERAGE_THRESHOLD=80 make pre-commit
COVERAGE_THRESHOLD=80 git commit -m "..."
```

---

## Linting and Formatting

Linting is configured in `.golangci.yml`. The enabled linters include `errcheck`, `staticcheck`, `goimports`, `misspell`, and `unused`.

```bash
make fmt        # Fix formatting
make vet        # Static analysis
make lint       # Full lint run
make ci         # Everything together (same as CI pipeline)
```

---

## CI Pipeline

GitHub Actions runs on every push and pull request.

| Job | What it does |
|-----|-------------|
| `test` | `go test ./... -race` — all unit tests with race detector |
| `lint` | `gofmt` check + `go vet` + `golangci-lint` |
| `integration-test` | `go test -tags integration ./internal/repository/...` — spins up a Postgres container via testcontainers |
| `build` | `docker build` — verifies the production image compiles and assembles correctly |

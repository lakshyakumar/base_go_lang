# base_go_lang Backend

A Go HTTP API server for a crypto payment rail. Wraps PayRam for deposit-link generation, owns the internal ledger, and exposes a REST API for users, roles, permissions, activity logs, and app config.

The service ships with PostgreSQL (pgxpool + goose), structured logging (logrus + lumberjack + Sentry), request validation (go-playground/validator), JWT-based auth with OTP sign-up and refresh tokens, RBAC (roles + permissions + cache), a per-IP token-bucket rate limiter, transactional email (SMTP), audit-log middleware, Swagger UI, and a processor mode for background jobs.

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
│       ├── main.go                         # Entrypoint — server or processor mode
│       └── processor/
│           ├── root.go                     # Cobra root command
│           └── webhook_processor.go        # start-webhook-processor sub-command
├── config/
│   └── config.go                           # All env vars in one struct (caarlos0/env) + MustJWTSecret / MustSMTPConfig
├── constants/
│   └── constants.go                        # App-wide constants (UPPER_SNAKE_CASE)
├── docs/                                   # Auto-generated — do not edit by hand
│   ├── docs.go                             # Embedded swagger spec (Go)
│   ├── swagger.json                        # OpenAPI 2.0 spec (JSON)
│   └── swagger.yaml                        # OpenAPI 2.0 spec (YAML)
├── internal/
│   ├── api/
│   │   ├── router.go                       # Chi router + global middleware setup
│   │   ├── health.router.go                # /health + /health/live
│   │   ├── app_config.router.go            # /configs
│   │   ├── auth.router.go                  # /auth/* (signup, OTP, login, refresh, logout, me)
│   │   ├── user.router.go                  # /users/* (admin-gated reads + writes, /users/me)
│   │   ├── role.router.go                  # /roles/* and /permissions (permission-gated)
│   │   ├── currency.router.go              # /currencies (read-only)
│   │   ├── activity_log.router.go          # /activities (single permission-aware endpoint)
│   │   ├── handlers/
│   │   │   ├── response.go                 # Shared writeSuccess / writeError envelope + correlation ID
│   │   │   ├── health_handler.go           # GET /health, GET /health/live
│   │   │   ├── app_config_handler.go       # GET /configs, GET /configs/{key}
│   │   │   ├── auth_handler.go             # Signup start/verify, login, refresh, logout, /me
│   │   │   ├── user_handler.go             # List / get / update / delete users, /users/me
│   │   │   ├── role_handler.go             # Role CRUD, assignRole, revokeRole, listPermissions
│   │   │   ├── currency_handler.go         # List currencies
│   │   │   ├── activity_log_handler.go     # GET /activities — scope decided from caller permission
│   │   │   └── *_handler_test.go           # Handler unit tests (httptest, no I/O)
│   │   ├── middlewares/
│   │   │   ├── middleware.go               # LowercaseMiddleware
│   │   │   ├── request_context.go          # InjectRequestID + context keys (UserIDKey, RequestIDKey)
│   │   │   ├── request_logger.go           # Structured access-log middleware
│   │   │   ├── auth_middleware.go          # JWT verification → UserIDKey + roles in context
│   │   │   ├── permission_middleware.go    # RequirePermission(resource, action) via PermissionService
│   │   │   ├── rate_limiter.go             # Per-IP token-bucket limiter (global + auth-path variants)
│   │   │   ├── activity_logger.go          # Records non-GET requests to the audit log (composed inside authMW)
│   │   │   └── *_test.go                   # Middleware unit tests
│   │   ├── params/
│   │   │   ├── pagination.go               # PaginationConditions + ParseFromQuery (limit/offset/sortBy/order/f.*/dateFrom.*/dateTo.*)
│   │   │   ├── health_params.go            # Health domain request/response
│   │   │   ├── app_config_params.go        # App config domain request/response
│   │   │   ├── auth_params.go              # Auth domain request/response
│   │   │   ├── user_params.go              # User domain request/response
│   │   │   ├── role_params.go              # Role + permission domain request/response
│   │   │   ├── currency_params.go          # Currency domain request/response
│   │   │   └── activity_log_params.go      # Activity log domain request/response
│   │   └── validators/
│   │       ├── validators.go               # Custom validator tags + SetupValidators()
│   │       ├── bind.go                     # BindAndValidate, ValidateStruct, error types
│   │       └── validators_test.go          # Validator unit tests
│   ├── database/
│   │   ├── database.go                     # Pool creation (pgxpool.ParseConfig), migrations runner, seeder runner
│   │   ├── migrations/                     # Goose migrations (Go, YYYYMMDDHHMM_name.go)
│   │   │   ├── 202604141800_create_currencies.go
│   │   │   ├── 202604141801_create_app_configs.go
│   │   │   ├── 202604142000_create_users.go
│   │   │   ├── 202604142001_create_user_tokens.go      # email-verification / password-reset OTPs
│   │   │   ├── 202604142002_create_refresh_tokens.go   # rotating refresh-token family
│   │   │   ├── 202604151000_create_roles.go
│   │   │   ├── 202604151001_create_permissions.go
│   │   │   ├── 202604151002_create_role_permissions.go
│   │   │   ├── 202604151003_create_user_roles.go
│   │   │   └── 202604151100_create_activity_logs.go
│   │   └── seeds/
│   │       ├── seeder.go                   # Ordered seeder runner
│   │       ├── currencies_seed.go          # Default currencies (USDC, USDT, BTC, ETH, SOL)
│   │       ├── app_configs_seed.go         # Default runtime config values
│   │       └── permissions_seed.go         # Canonical permission catalogue (resource:action pairs)
│   ├── models/
│   │   ├── base_model.go                   # BaseModel (UUID ID, CreatedAt, UpdatedAt) + NewBaseModel()
│   │   ├── app_config.go, currency.go      # Runtime config + currency master data
│   │   ├── user.go, user_token.go          # User + OTP (email verification, password reset)
│   │   ├── refresh_token.go                # Rotating refresh-token chain (family_id + parent_id)
│   │   ├── role.go, permission.go          # RBAC master data
│   │   ├── role_permission.go, user_role.go # RBAC join tables
│   │   └── activity_log.go                 # Audit-log row
│   ├── registry/
│   │   ├── registry.go                     # Application dependency graph — pool → services → handlers → middleware
│   │   └── registry_getter.go              # Typed handler getters
│   ├── repository/
│   │   ├── *_repo.go / *_repo_impl.go      # One pair per domain (health, app_config, currency, user,
│   │   │                                   # user_token, refresh_token, role, permission, role_permission,
│   │   │                                   # user_role, activity_log, webhook)
│   │   ├── integration_test.go             # TestMain, truncate helper, assertFastEnough timing helper
│   │   └── *_integration_test.go           # Tag-gated integration tests (//go:build integration)
│   ├── service/
│   │   ├── registry.go                     # ServiceRegistry — lazy init with store-before-init
│   │   ├── registry_getter.go              # Typed service getters
│   │   ├── service_constants.go            # Service ID constants (e.g. AUTH_SERVICE, PERMISSION_SERVICE)
│   │   ├── health_service{,_impl,_test}.go # Liveness + readiness with pool stats
│   │   ├── app_config_service{,_impl,_test}.go # GetByKey, GetAll, Set, SyncFromEnv, ApplyConfigToggles source
│   │   ├── auth_service{,_impl,_test}.go   # Signup (OTP), login, JWT issuance, logout, /me
│   │   ├── user_service{,_impl,_test}.go   # User CRUD + password reset
│   │   ├── user_token_service{,_impl,_test}.go # OTP issue/verify/consume
│   │   ├── refresh_token_service{,_impl}.go # Rotation with reuse-detection → revoke family
│   │   ├── role_service{,_impl,_test}.go   # Role CRUD, SeedSystemRoles, ApplyConfigToggles, Assign/Revoke
│   │   ├── permission_service{,_impl,_test}.go # RegisterAll, HasPermission (cache + SuperAdmin *)
│   │   ├── permission_cache{,_memory,_test}.go # In-memory sync.Map cache with TTL
│   │   ├── currency_service{,_impl,_test}.go # Read-only list
│   │   ├── activity_log_service{,_impl,_test}.go # Record, ListByUserID, ListAll
│   │   ├── email_service{,_impl}.go        # SMTP verification + transactional send
│   │   ├── money{,_test}.go                # *big.Int helpers — parse/format by decimals, never floats
│   │   └── webhook_job.go                  # Background webhook processor job
│   └── utils/
│       └── utils.go                        # Shared utility functions
├── pkg/
│   └── logger/
│       └── logger.go                       # Logrus + lumberjack rotation + Sentry hook
├── .github/
│   └── workflows/
│       └── ci.yml                          # GitHub Actions: test, lint, integration-test, docker build
├── .golangci.yml                           # Linter configuration
├── .env.example                            # Template for required environment variables
├── docker-compose.yml                      # Local development stack (Postgres + API)
├── Dockerfile                              # Multi-stage production image
└── Makefile                                # All development commands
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
| `router.go` | Assembles the Chi router. Applies global middleware (RequestID, RealIP, InjectRequestID, RequestLogger, Recoverer, global rate limiter, CORS). Mounts health routes at the root (unversioned, for LBs/k8s probes) and every domain under `/api/v1`. Mounts Swagger UI at `/swagger/*` only when `ENV` is not `production` or `prod`. |
| `health.router.go` | Registers `/health` and `/health/live`. |
| `app_config.router.go` | Registers `/configs` and `/configs/{key}`. |
| `auth.router.go` | Registers `/auth/*` — signup start/verify, login, refresh, logout, `/auth/me`. Uses `AuthLimiter` (stricter per-IP rate limit) on every route. |
| `user.router.go` | Registers `/users/*`. Authenticated, and each admin-scoped route is further gated by `RequirePermission(resource, action)`. |
| `role.router.go` | Registers `/roles/*`, `/permissions`, `/users/{id}/roles`. Permission-gated. |
| `currency.router.go` | Registers `/currencies`. Authenticated read-only. |
| `activity_log.router.go` | Registers **one** route: `GET /activities`. No `RequirePermission` gate — the handler checks `activities:list` itself and scopes the response shape to what the caller is entitled to see. |

#### `handlers/`

One file per domain. Handlers have a strict contract: read the request, call exactly one service method, write the response. No business logic lives here.

| File | Purpose |
|------|---------|
| `response.go` | `writeSuccess` / `writeError` — single envelope for every endpoint (`{success, data, error, requestId}`), pulls `RequestIDKey` from context for correlation. |
| `health_handler.go` | `GetHealth` (liveness) and `GetLive` (readiness with pool stats). |
| `app_config_handler.go` | `GetAllConfigs` and `GetConfigByKey`. Translates `ErrAppConfigNotFound` → 404. |
| `auth_handler.go` | Signup (email+password → email OTP → verify), login (returns access + refresh), refresh (rotates chain), logout (revokes family), `GET /auth/me`. |
| `user_handler.go` | `ListUsers`, `GetUser`, `UpdateUser`, `DeleteUser`, `GetMe`, `UpdateMe`, `ChangePassword`, `RequestPasswordReset`, `ConfirmPasswordReset`. |
| `role_handler.go` | Role CRUD, `AssignRole`, `RevokeRole`, `ListPermissions`. |
| `currency_handler.go` | `ListCurrencies`. |
| `activity_log_handler.go` | `ListActivities` — permission-aware single endpoint. See [Activity Log](#activity-log--single-permission-aware-endpoint) below. |
| `*_handler_test.go` | Unit tests using `httptest.NewRecorder`. All dependencies are replaced by in-process fakes — no network, no database. |

#### `middlewares/`

| File | Purpose |
|------|---------|
| `middleware.go` | `LowercaseMiddleware(fields map[string]bool)` — reads the JSON request body, lowercases the specified top-level string fields, rewrites the body. Pair with `blockchain_network` and `currency_code` validators so input is normalised before validation runs. |
| `request_context.go` | Context-key constants (`UserIDKey`, `RolesKey`, `RequestIDKey`) and `UserIDFromContext` helper. `InjectRequestID` copies chi's request ID into the app context so logs, handlers, and the response envelope all share the same correlation key. |
| `request_logger.go` | Structured access log — one line per request with method, path, status, latency, request ID, user ID. |
| `auth_middleware.go` | Verifies the `Authorization: Bearer <jwt>` header, checks token-type = "access", stores the resolved `user_id` and `roles` in the context. 401s on missing / expired / malformed tokens. |
| `permission_middleware.go` | `RequirePermission(resource, action)` factory — reads `UserIDKey` from context, calls `PermissionService.HasPermission`, 403s on deny. Short-circuits when the caller has the SuperAdmin `*` sentinel. |
| `rate_limiter.go` | Per-IP token bucket (`golang.org/x/time/rate`). Two instances wired in `Registry.New`: a global limiter applied to every route and a stricter auth-path limiter mounted inside `/auth/*`. |
| `activity_logger.go` | Composed **inside** `AuthMiddleware` so it can read `UserIDKey`. Records every non-GET / non-HEAD / non-OPTIONS request asynchronously via a detached `context.WithTimeout(context.Background(), 5s)` so audit writes don't extend request latency or fail the response when the DB is slow. |
| `*_test.go` | Unit tests for each middleware using httptest recorders. |

#### `params/`

Pure data structs — no methods, no logic.

| File | Purpose |
|------|---------|
| `pagination.go` | `PaginationConditions` + `ParseFromQuery(r)` — one grammar for every list endpoint: `?limit`, `?offset`, `?sortBy`, `?order`, `?f.<col>=` (ILIKE contains-filter on a whitelisted column), `?dateFrom.<col>=` / `?dateTo.<col>=` (RFC3339 range). The repo layer whitelists which columns are sortable / filterable per domain — unknown columns are dropped, not errored. |
| `health_params.go` | `LivenessResponse`, `HealthResponse`, `HealthChecks`, `PoolStats`. `PoolStats` is populated by `HealthRepo.GetPoolStats()` and surfaced in `GET /health/live`. |
| `app_config_params.go` | `AppConfigItem`, `ListAppConfigsResponse`, `AppConfigResponse`. |
| `auth_params.go` | Signup / verify / login / refresh / logout request and response shapes. |
| `user_params.go` | User CRUD request/response shapes. |
| `role_params.go` | Role, permission, and role-assignment shapes. |
| `currency_params.go` | Currency list item. |
| `activity_log_params.go` | `ListActivityLogsResponse` + individual row shape. |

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
| `database.go` | `NewPool` — parses the connection URL into a `pgxpool.Config`, applies all pool settings from `config.Config` (`MaxConns`, `MinConns`, `MaxConnLifetime`, `MaxConnIdleTime`, `HealthCheckPeriod`, `ConnectTimeout`), then creates the pool with exponential-backoff retry. `RunMigrations` wraps goose. `RunSeeders` runs the ordered seeder list. |
| `migrations/*.go` | **Goose Go migrations** (not SQL), each a `YYYYMMDDHHMM_description.go` file registering Up / Down funcs. The `permissions`, `roles`, `role_permissions`, `user_roles`, and `activity_logs` tables ship here. Every migration is idempotent — use `IF NOT EXISTS` / `IF EXISTS` guards so re-runs are safe. |
| `seeds/seeder.go` | Ordered list of seeders. Each seeder is a function called once when `RUN_SEEDS=true`. All seeders must be idempotent (`ON CONFLICT DO NOTHING`). |
| `seeds/currencies_seed.go` | Seeds USDC, USDT, BTC, ETH, SOL into the `currencies` table. |
| `seeds/app_configs_seed.go` | Seeds default runtime config values (e.g. `WEBHOOK_PROCESSOR_INTERVAL_SECS=10`). |
| `seeds/permissions_seed.go` | Canonical permission catalogue as `(resource, action)` pairs (e.g. `users:list`, `roles:create`, `activities:list`). `PermissionService.RegisterAll(ctx, DefaultPermissions)` upserts these on startup so the catalogue is always in sync with code, and `RoleService.SeedSystemRoles` binds them to SuperAdmin / Admin / User. |

### Models — `internal/models/`

Thin structs that map 1-to-1 with database rows. No methods, no business logic.

| File | Purpose |
|------|---------|
| `base_model.go` | `BaseModel` — embedded in every domain model. Provides `ID uuid.UUID`, `CreatedAt time.Time`, `UpdatedAt time.Time`. `NewBaseModel()` calls `uuid.New()` to generate the UUID in Go before insert; DB columns carry `DEFAULT gen_random_uuid()` as a fallback. |
| `app_config.go` | `app_configs` row — runtime key/value config. |
| `currency.go` | `currencies` row — code, name, decimals. |
| `user.go` | `users` row — email, password hash, email-verified flag, status. |
| `user_token.go` | `user_tokens` row — one-time codes for email verification and password reset (hashed + expires_at + consumed_at). |
| `refresh_token.go` | `refresh_tokens` row — rotating refresh-token chain (`family_id`, `parent_id`, `revoked_at`, `replaced_by`). |
| `role.go` / `permission.go` | RBAC master-data rows. |
| `role_permission.go` / `user_role.go` | RBAC join-table rows. |
| `activity_log.go` | `activity_logs` row — user ID, method, path, status code, request ID, timestamp. |

**Rules for models:**
- Always embed `BaseModel` — never define a custom `ID`, `CreatedAt`, or `UpdatedAt`.
- No `float32`, `float64`, or `decimal.Decimal` for money fields. Use `*big.Int` stored as `NUMERIC(78, 0)`.
- JSON tags use `camelCase`.

### Application Registry — `internal/registry/`

The top-level dependency graph that `main.go` builds once and passes into the router.

| File | Purpose |
|------|---------|
| `registry.go` | `New(cfg, pool)` — wires the pool into `ServiceRegistry`, then wires services into handlers, then composes the auth middleware chain (`baseAuth(activityLogger(next))`) so audit-log writes can see `UserIDKey` from the auth middleware. `Startup(ctx)` runs one-time post-init work in a fixed order: (1) `VerifySMTP`, (2) `SyncFromEnv`, (3) `PermissionService.RegisterAll`, (4) `RoleService.SeedSystemRoles`, (5) `RoleService.ApplyConfigToggles`. Order matters — permissions must be registered before roles reference them. `Close()` closes the pool. |
| `registry_getter.go` | Typed getters (`GetAuthHandler()`, `GetActivityLogHandler()`, etc.) so `main.go` doesn't import from the handlers package directly. Add a getter here each time a new handler is added. |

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
| `registry_getter.go` | Typed getters (`GetHealthService()`, `GetAuthService()`, `GetPermissionService()`, etc.). Returns the correct interface type without the caller needing to type-assert. |
| `service_constants.go` | String ID constants used as registry keys (`AUTH_SERVICE`, `PERMISSION_SERVICE`, `ROLE_SERVICE`, etc.). Every service must have a constant here. |
| `health_service_impl.go` | `Liveness()` — returns OK with no dependency probes. `Check()` — pings the DB and includes pool utilisation stats (`TotalConns`, `IdleConns`, `AcquiredConns`, `MaxConns`) in the response. |
| `app_config_service_impl.go` | `SyncFromEnv()` — on startup, checks every key in `app_configs` against OS environment variables and upserts any that are set, so ENV vars override DB defaults without replacing them permanently. |
| `auth_service_impl.go` | Signup (issues email OTP via `UserTokenService`), verify, login, `/me`, logout. Issues short-lived access JWTs and delegates refresh-token rotation to `RefreshTokenService`. |
| `user_service_impl.go` | User CRUD, `UpdateMe`, `ChangePassword`, `RequestPasswordReset` (issues OTP + sends email), `ConfirmPasswordReset` (consumes OTP, resets hash). |
| `user_token_service_impl.go` | Issue / verify / consume single-use codes (email verification, password reset) — codes are hashed at rest with SHA-256, TTL enforced, single-use via `consumed_at`. |
| `refresh_token_service_impl.go` | Rotating refresh-token family. On refresh, issues a new token linked via `parent_id` and marks the old one consumed. **Reuse detection:** if a consumed token is presented again, the entire family is revoked — the frontend is forced to re-login. |
| `role_service_impl.go` | Role CRUD. `SeedSystemRoles(ctx)` creates SuperAdmin (`*` sentinel), Admin, and User on every startup. `ApplyConfigToggles(ctx)` reads `app_configs.ROLE_*_ENABLED` keys and enables / disables role rows accordingly. `AssignRole` / `RevokeRole` mutate `user_roles`. |
| `permission_service_impl.go` | `RegisterAll(ctx, seeds)` upserts the canonical permission catalogue. `HasPermission(ctx, userID, resource, action)` is cache-backed — on miss, calls `ResolveUserPermissions` (joins `user_roles` → `role_permissions` → `permissions`) and caches the `PermissionSet`. Short-circuits true when the set contains the `*` sentinel (SuperAdmin). |
| `permission_cache_memory.go` | Sync.Map-backed cache with a TTL from `PERMISSION_CACHE_TTL_MINUTES`. Invalidated on role assignment / revocation and on role-permission edits so permission changes take effect in the next request. |
| `currency_service_impl.go` | Read-only list of currencies. |
| `activity_log_service_impl.go` | `Record(ctx, input)` — fire-and-forget audit write (called by `ActivityLogger` middleware). `ListByUserID(ctx, userID, p)` / `ListAll(ctx, p)` — paginated reads for the `/activities` endpoint. |
| `email_service_impl.go` | `VerifySMTP()` on startup (fail-fast on bad credentials). `Send(ctx, to, subject, body)` for transactional messages — OTP codes, password-reset links. |
| `money.go` | Helpers to parse / format monetary amounts as `*big.Int` in the smallest unit (micros, wei, sats). **Floats and `decimal.Decimal` are banned from financial code paths.** |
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

### Auth — JWT + OTP + rotating refresh tokens

Three surfaces, one narrative:

1. **Signup (`POST /auth/signup`)** — creates a `users` row in `status=pending_verification` and emits an email OTP via `UserTokenService`. `POST /auth/signup/verify` consumes the code and flips the user to `active`.
2. **Login (`POST /auth/login`)** — verifies password hash (bcrypt), issues a short-lived access JWT (default 15 min, set by `ACCESS_TOKEN_EXPIRY_MINUTES`) and a refresh token (default 7 days, `REFRESH_TOKEN_EXPIRY_MINUTES`). The JWT embeds `user_id`, `roles`, and `token_type=access`; `AuthMiddleware` rejects anything without `access`.
3. **Refresh (`POST /auth/refresh`)** — rotates the refresh-token chain. Each token has a `family_id`, a `parent_id`, and is consumed on use. **Reuse detection:** if a consumed token is presented again, the entire family is revoked — the frontend is forced through full login. This is the standard mitigation for stolen refresh tokens.

Password reset uses the same OTP primitive: `POST /users/password-reset` issues a code, `POST /users/password-reset/confirm` consumes it and updates the hash. All codes are hashed at rest and single-use.

### RBAC — roles, permissions, and caching

Permissions are `(resource, action)` pairs (e.g. `users:list`, `roles:create`, `activities:list`). Roles are collections of permissions. A single user can hold multiple roles; the effective permission set is their union.

**Three system roles are seeded on every startup** by `RoleService.SeedSystemRoles`:

| Role | Effective permissions |
|------|----------------------|
| **SuperAdmin** | The `*` wildcard — `HasPermission` short-circuits to true for any `(resource, action)` |
| **Admin** | Every registered permission except cross-tenant destructive ones |
| **User** | Self-service subset (`users:read-self`, `users:update-self`, etc.) |

Enforcement happens in two layers:

- **Route-level** via `RequirePermission(resource, action)` middleware. Used for all endpoints where access is binary (can / can't).
- **Handler-level** via `PermissionService.HasPermission` directly — used for endpoints whose response *scope* depends on the caller's permission (e.g. `GET /activities`, see below).

**Caching:** `PermissionCache` (in-memory `sync.Map` with TTL from `PERMISSION_CACHE_TTL_MINUTES`) holds the resolved `PermissionSet` per user. The cache is invalidated on role assignment / revocation and on role-permission edits so grant changes take effect in the next request.

### Activity Log — single permission-aware endpoint

The activity log is **one route**: `GET /api/v1/activities`. Scope of the response is decided inside the handler from the caller's `activities:list` permission:

| Caller has `activities:list` | `?userId` query param | Behaviour |
|------------------------------|-----------------------|-----------|
| no                           | absent                | Own log only |
| no                           | == caller's own       | Own log (no-op scoping) |
| no                           | != caller's own       | **403 PERMISSION_DENIED** |
| yes                          | absent                | Every user's log |
| yes                          | present               | That user's log |

The same `?limit`, `?offset`, `?sortBy`, `?order`, `?f.<col>=`, `?dateFrom.<col>=`, `?dateTo.<col>=` grammar from `params.PaginationConditions` layers on top of whichever scope was chosen.

**Writes:** `ActivityLogger` middleware, composed inside `AuthMiddleware`, records every non-`GET`/`HEAD`/`OPTIONS` request asynchronously via a detached `context.WithTimeout(context.Background(), 5s)` so an audit-write failure never extends request latency or propagates to the response.

### Rate Limiting

Per-IP token buckets via `golang.org/x/time/rate`. Two instances wired in `Registry.New`:

| Limiter | Scope | Env control |
|---------|-------|-------------|
| Global | Every request | `RATE_LIMIT_GLOBAL_RATE` (req/sec), `RATE_LIMIT_GLOBAL_BURST` |
| Auth | Mounted inside `/auth/*` — stacks on top of the global limiter | `RATE_LIMIT_AUTH_RATE`, `RATE_LIMIT_AUTH_BURST` |

Client IP resolution honours `X-Forwarded-For` / `X-Real-IP` (via chi's `middleware.RealIP`, applied before the limiter runs).

### Email (SMTP)

`EmailService.VerifySMTP()` runs during `Registry.Startup` and **fails the whole startup** on bad credentials — no silent "emails won't send" state in production. Transactional send is used for OTPs (signup, password reset). Configuration is pulled by `config.MustSMTPConfig()` — if any of `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASSWORD`, `SMTP_FROM` is missing, startup panics.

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
| `APP_URL` | `http://localhost:8080` | Public base URL — used in email templates (password-reset links, OTP flows) |
| `IS_TESTNET` | `true` | Whether the service runs against testnet chains. Gates network-level behaviour downstream |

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

### Auth

| Variable | Default | Description |
|----------|---------|-------------|
| `JWT_SECRET` | — (**required**) | HMAC secret for signing access JWTs. Must be at least 32 bytes. `MustJWTSecret()` panics on startup if missing or too short |
| `ACCESS_TOKEN_EXPIRY_MINUTES` | `15` | Access-token lifetime. Keep short — a stolen JWT is valid until expiry |
| `REFRESH_TOKEN_EXPIRY_MINUTES` | `10080` (7 days) | Refresh-token lifetime. Rotation-on-use + reuse detection mitigate theft |
| `PERMISSION_CACHE_TTL_MINUTES` | `5` | TTL for the in-memory permission cache. Invalidated on role assignment / revocation |

### Rate Limiting

| Variable | Default | Description |
|----------|---------|-------------|
| `RATE_LIMIT_GLOBAL_RATE` | `100` | Global per-IP request rate (req/sec) |
| `RATE_LIMIT_GLOBAL_BURST` | `200` | Global per-IP burst size |
| `RATE_LIMIT_AUTH_RATE` | `5` | Auth-path per-IP request rate (req/sec) — stacks on top of global |
| `RATE_LIMIT_AUTH_BURST` | `10` | Auth-path per-IP burst size |

### Email (SMTP)

Every `SMTP_*` var is **required**. `config.MustSMTPConfig()` panics on startup if any is missing, and `EmailService.VerifySMTP()` fails startup on bad credentials.

| Variable | Default | Description |
|----------|---------|-------------|
| `SMTP_HOST` | — (**required**) | SMTP server hostname |
| `SMTP_PORT` | — (**required**) | SMTP server port (typically `587` for STARTTLS, `465` for implicit TLS) |
| `SMTP_USER` | — (**required**) | Auth username |
| `SMTP_PASSWORD` | — (**required**) | Auth password / app-specific password |
| `SMTP_FROM` | — (**required**) | From address for transactional mail |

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

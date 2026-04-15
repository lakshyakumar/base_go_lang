# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/)
and this project adheres to [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).

---

## [Unreleased]

### feat: auth, RBAC, activity log, rate limiting, email — Phase 0 completion

**Auth**
- `feat(auth)`: JWT-based auth — short-lived access tokens (HS256, `ACCESS_TOKEN_EXPIRY_MINUTES`, `token_type=access` claim) + rotating refresh tokens with family tracking (`family_id`, `parent_id`, `revoked_at`, `replaced_by`) and reuse detection — presenting a consumed token revokes the entire family
- `feat(auth)`: signup with email-OTP verification — `POST /auth/signup` → `POST /auth/signup/verify`; OTPs hashed at rest (SHA-256), single-use via `consumed_at`, TTL enforced
- `feat(auth)`: login / refresh / logout / `GET /auth/me` endpoints; `AuthMiddleware` verifies Bearer JWTs and injects `UserIDKey` + `RolesKey` into request context
- `feat(auth)`: password-reset flow via OTP — `POST /users/password-reset` + `POST /users/password-reset/confirm`

**RBAC**
- `feat(rbac)`: roles + permissions + join tables (`roles`, `permissions`, `role_permissions`, `user_roles`); canonical permission catalogue in `permissions_seed.go`
- `feat(rbac)`: `RoleService.SeedSystemRoles` creates SuperAdmin (`*` sentinel), Admin, and User on every startup; `ApplyConfigToggles` toggles role rows from `app_configs.ROLE_*_ENABLED`
- `feat(rbac)`: `PermissionService.HasPermission` — cache-backed resolution with SuperAdmin short-circuit via `*` sentinel; in-memory `sync.Map` cache with `PERMISSION_CACHE_TTL_MINUTES` TTL, invalidated on role-assignment and role-permission edits
- `feat(rbac)`: `RequirePermission(resource, action)` middleware for route-level gates; used across `/users`, `/roles`, `/permissions`

**Activity log**
- `feat(activity-log)`: `activity_logs` table + `ActivityLogger` middleware composed **inside** `AuthMiddleware` so it can read `UserIDKey`; records every non-GET/HEAD/OPTIONS request on a detached `context.WithTimeout(context.Background(), 5s)` so audit writes can't extend latency or fail the response
- `feat(activity-log)`: single permission-aware endpoint `GET /api/v1/activities` — scope decided from caller's `activities:list` permission (own vs. all vs. `?userId=<uuid>`); consolidates three prior routes (`/me/activities`, `/users/{id}/activities`, `/activities`) into one
- `feat(activity-log)`: pagination grammar reused from `params.PaginationConditions` — `?limit`, `?offset`, `?sortBy`, `?order`, `?f.<col>=`, `?dateFrom.<col>=`, `?dateTo.<col>=`

**Users + roles + currencies**
- `feat(users)`: user CRUD, `/users/me`, update-me, change-password; admin-scoped reads gated by `users:list` permission
- `feat(roles)`: role CRUD, `AssignRole` / `RevokeRole`, `/permissions` listing
- `feat(currencies)`: read-only `GET /currencies` backed by the seeded `currencies` table
- `feat(email)`: `EmailService` with fail-fast `VerifySMTP()` on startup; transactional sends for OTPs

**Infra**
- `feat(rate-limit)`: per-IP token-bucket limiter via `golang.org/x/time/rate` — global limiter on every route (`RATE_LIMIT_GLOBAL_RATE`/`BURST`) + stricter auth-path limiter inside `/auth/*` (`RATE_LIMIT_AUTH_RATE`/`BURST`)
- `feat(response)`: shared `writeSuccess` / `writeError` envelope (`{success, data, error, requestId}`) with correlation ID from `InjectRequestID`
- `feat(api)`: versioned API surface — every domain mounted under `/api/v1`; health endpoints stay at root for LB/k8s probes
- `feat(migrations)`: Goose Go migrations for `users`, `user_tokens`, `refresh_tokens`, `roles`, `permissions`, `role_permissions`, `user_roles`, `activity_logs`
- `feat(money)`: `*big.Int` helpers in `internal/service/money.go` — parse / format by decimals, no floats anywhere in financial code paths

### refactor: consolidate activity-log routes into one permission-aware endpoint

- `refactor(activity-log)`: removed `/me/activities` and `/users/{userId}/activities`; `GET /api/v1/activities` now returns the caller's own log by default and every user's log (or `?userId=<uuid>` scoped) when the caller has `activities:list` — non-admin callers passing `?userId` for another user receive `403 PERMISSION_DENIED` to avoid silent scope-narrowing. Handler performs the permission check directly (instead of `RequirePermission` middleware) since the response scope depends on it.

### test

- `test(auth)`: handler + service coverage for signup / verify / login / refresh / logout / me
- `test(rbac)`: `PermissionService.HasPermission` (cache hit / miss, SuperAdmin short-circuit), `RoleService.SeedSystemRoles` (idempotent re-run), `RequirePermission` middleware (allow / deny / service-error)
- `test(activity-log)`: 11-row matrix covering auth gate (missing / malformed user ID), non-admin scoping, non-admin-other-user 403, admin list-all, admin scoped-to-target, bad `?userId` → 400, permission-service error → 500, service error → 500
- `test(middleware)`: `ActivityLogger` skips GET/HEAD/OPTIONS, skips anonymous requests, swallows record errors
- `test(rate-limit)`: per-IP bucket fill / drain / refill

### chore

- `chore(registry)`: `Startup(ctx)` now runs five ordered steps — `VerifySMTP` → `SyncFromEnv` → `RegisterAll` permissions → `SeedSystemRoles` → `ApplyConfigToggles`; order matters because roles reference permissions

---

### feat: UUID IDs, Swagger docs, integration test timing

- `feat(models)`: `NewBaseModel()` constructor — generates a random `uuid.UUID` via `uuid.New()` in Go before insert; DB columns retain `DEFAULT gen_random_uuid()` as a fallback
- `feat(swagger)`: OpenAPI 2.0 docs generated by `swaggo/swag`; annotations on all handlers and `main.go`; UI served at `GET /swagger/index.html`; `make swagger` regenerates `docs/` from source
- `test(integration)`: `assertFastEnough` helper added to `integration_test.go` — wraps every repository call with `time.Since` and fails the test if it exceeds `500ms`; all integration tests now log and assert query duration

### feat: project foundation (Phase 0)

**Core infrastructure**
- `feat(config)`: struct-tag driven environment config via `caarlos0/env` + `godotenv`; all env vars in one place, no `os.Getenv` elsewhere
- `feat(logger)`: structured logrus logger with lumberjack log rotation, Sentry hook for Error/Fatal/Panic, `LOG_LEVEL` + `SERVER` env control
- `feat(database)`: pgx/v5 connection pool with exponential-backoff retry (3 s → 30 s cap), goose migrations via embedded SQL, seeder runner
- `feat(migrations)`: `202604141800_create_currencies` — UUID primary key, code, name, decimals columns
- `feat(seeds)`: default currencies seeded on startup when `RUN_SEEDS=true` (USDC, USDT, BTC, ETH, SOL)

**Service layer**
- `feat(service)`: lazy-init `ServiceRegistry` with store-before-init pattern to prevent circular dependency loops
- `feat(health)`: `HealthService` — `Liveness()` (no DB probe) and `Check()` (DB ping probe) methods
- `feat(registry)`: application `Registry` wiring pool → ServiceRegistry → handlers

**API**
- `feat(api)`: chi router with CORS middleware
- `feat(health)`: `GET /health` — liveness probe, always 200 while process is up
- `feat(health)`: `GET /health/live` — readiness probe, 503 when DB unreachable

**Processor**
- `feat(processor)`: cobra-based CLI processor mode — `len(os.Args) > 1` dispatches to cobra, else starts HTTP server
- `feat(webhook-processor)`: `start-webhook-processor` command polls DB every `WEBHOOK_PROCESSOR_INTERVAL_SECS` seconds and logs currency count

**Infrastructure**
- `feat(docker)`: multi-stage Dockerfile (builder → alpine runtime), docker-compose with Postgres healthcheck
- `feat(tls)`: optional HTTPS on `:8443` when `SSL_CERT_PATH` is set
- `feat(sentry)`: Sentry DSN integration via `SENTRY_DSN` env var

### fix

- `fix(service/registry)`: corrected `NewHealthService` call to pass `repository.NewHealthRepo(r.DB)` instead of raw `*pgxpool.Pool`

### test

- `test(handlers)`: 5 tests covering `GET /health` and `GET /health/live` — OK, degraded, and error paths
- `test(service)`: 4 tests covering `HealthService.Liveness` and `HealthService.Check` — healthy DB, unhealthy DB, and no-repo-call assertion

### chore

- `chore(ci)`: GitHub Actions workflow — `test`, `lint` (gofmt + go vet + golangci-lint), `integration-test`, and `docker build` jobs on every push and pull request
- `chore(lint)`: `.golangci.yml` with errcheck, staticcheck, goimports, misspell, and unused linters
- `chore(hooks)`: `pre-commit` git hook — gofmt, go vet, golangci-lint, go test, coverage threshold, docker build; each step skippable via `SKIP_LINT/SKIP_TESTS/SKIP_COVERAGE/SKIP_DOCKER=1`
- `chore(coverage)`: coverage threshold check in pre-commit hook — measures `internal/service` and `internal/api/handlers`; default threshold 60%, configurable via `COVERAGE_THRESHOLD=N`; `make pre-commit` runs the same checks locally before committing
- `chore(integration-tests)`: repository integration tests using testcontainers-go — `postgres:16-alpine` started once per `TestMain`, migrations applied, tables truncated between tests; gated behind `//go:build integration`; run via `make test/integration`
- `chore(makefile)`: `make pre-commit` mirrors every git hook check so failures can be caught before attempting a commit; `make test/cover-check` runs the coverage threshold check standalone
- `chore(logs)`: error-site logging — `logger.Log.Errorf` added before every `fmt.Errorf` return across config, database, and seed packages

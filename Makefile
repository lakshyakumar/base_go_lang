# ── Variables ──────────────────────────────────────────────────────────────────
BINARY        := api
BUILD_DIR     := ./bin
MAIN          := ./cmd/server
MODULE        := $(shell go list -m)
DOCKER_IMAGE  := $(shell basename $(MODULE))
DOCKER_TAG    ?= latest

# ── Build ──────────────────────────────────────────────────────────────────────
.PHONY: build
build:
	@echo "==> Building $(BINARY)..."
	@mkdir -p $(BUILD_DIR)
	go build -ldflags="-w -s" -o $(BUILD_DIR)/$(BINARY) $(MAIN)

.PHONY: build/race
build/race:
	@echo "==> Building $(BINARY) with race detector..."
	@mkdir -p $(BUILD_DIR)
	go build -race -o $(BUILD_DIR)/$(BINARY) $(MAIN)

# ── Run ────────────────────────────────────────────────────────────────────────
.PHONY: run
run:
	@echo "==> Starting API server..."
	go run $(MAIN)

.PHONY: run/processor
run/processor:
	@echo "==> Starting webhook processor..."
	go run $(MAIN) start-webhook-processor

# ── Test ───────────────────────────────────────────────────────────────────────
.PHONY: test
test:
	@echo "==> Running tests..."
	go test ./... -count=1 -timeout 120s

.PHONY: test/race
test/race:
	@echo "==> Running tests with race detector..."
	go test ./... -race -count=1 -timeout 120s

.PHONY: test/verbose
test/verbose:
	@echo "==> Running tests (verbose)..."
	go test ./... -v -count=1 -timeout 120s

.PHONY: test/cover
test/cover:
	@echo "==> Running tests with coverage..."
	go test ./... -count=1 -coverprofile=coverage.out -timeout 120s
	go tool cover -html=coverage.out -o coverage.html
	@echo "==> Coverage report: coverage.html"

.PHONY: test/cover-check
test/cover-check:
	@THRESHOLD=$${COVERAGE_THRESHOLD:-70}; \
	COVERED_PKGS="./internal/service/... ./internal/api/handlers/..."; \
	COVERFILE=$$(mktemp /tmp/coverage-check.XXXXXX.out); \
	echo "==> Checking coverage against $${THRESHOLD}% threshold..."; \
	go test $$COVERED_PKGS -coverprofile=$$COVERFILE -covermode=atomic -count=1 -timeout 120s > /dev/null 2>&1 \
	  || (rm -f $$COVERFILE; echo "ERROR: tests failed during coverage collection"; exit 1); \
	PCT=$$(go tool cover -func=$$COVERFILE | grep "^total:" | awk '{print $$3}' | tr -d '%'); \
	rm -f $$COVERFILE; \
	echo "Coverage: $${PCT}% (threshold: $${THRESHOLD}%)"; \
	awk "BEGIN { exit ($${PCT} + 0 < $${THRESHOLD} + 0) ? 1 : 0 }" \
	  || (echo "FAIL: $${PCT}% is below $${THRESHOLD}% — run 'make test/cover' for the full report"; exit 1)

.PHONY: test/integration
test/integration:
	@echo "==> Running integration tests (requires Docker)..."
	go test -tags integration ./internal/repository/... -v -count=1 -timeout 300s

# ── Lint & Format ──────────────────────────────────────────────────────────────
.PHONY: fmt
fmt:
	@echo "==> Formatting code..."
	gofmt -w .

.PHONY: fmt/check
fmt/check:
	@echo "==> Checking formatting..."
	@UNFORMATTED=$$(gofmt -l .); \
	if [ -n "$$UNFORMATTED" ]; then \
		echo "The following files need formatting:"; \
		echo "$$UNFORMATTED"; \
		exit 1; \
	fi
	@echo "All files are formatted."

.PHONY: vet
vet:
	@echo "==> Running go vet..."
	go vet ./...

.PHONY: lint
lint:
	@echo "==> Running golangci-lint..."
	golangci-lint run ./...

.PHONY: lint/fix
lint/fix:
	@echo "==> Running golangci-lint with auto-fix..."
	golangci-lint run --fix ./...

# ── Swagger ────────────────────────────────────────────────────────────────────
.PHONY: swagger
swagger:
	@echo "==> Generating Swagger docs..."
	@command -v swag >/dev/null 2>&1 || (echo "ERROR: swag not installed — run: go install github.com/swaggo/swag/cmd/swag@v1.16.4"; exit 1)
	swag init -g cmd/server/main.go -o docs
	@echo "==> Docs written to docs/. UI served at /swagger/index.html"

# ── Dependencies ───────────────────────────────────────────────────────────────
.PHONY: tidy
tidy:
	@echo "==> Tidying modules..."
	go mod tidy

.PHONY: deps
deps:
	@echo "==> Downloading dependencies..."
	go mod download

# ── Docker ─────────────────────────────────────────────────────────────────────
.PHONY: docker/build
docker/build:
	@echo "==> Building Docker image $(DOCKER_IMAGE):$(DOCKER_TAG)..."
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

.PHONY: docker/run
docker/run:
	@echo "==> Running Docker container..."
	docker run --rm \
		--env-file .env \
		-p 8080:8080 \
		$(DOCKER_IMAGE):$(DOCKER_TAG)

.PHONY: docker/run/processor
docker/run/processor:
	@echo "==> Running webhook processor in Docker..."
	docker run --rm \
		--env-file .env \
		$(DOCKER_IMAGE):$(DOCKER_TAG) \
		start-webhook-processor

.PHONY: docker/push
docker/push:
	@echo "==> Pushing $(DOCKER_IMAGE):$(DOCKER_TAG)..."
	docker push $(DOCKER_IMAGE):$(DOCKER_TAG)

# ── Docker Compose ─────────────────────────────────────────────────────────────
.PHONY: compose/up
compose/up:
	@echo "==> Starting services..."
	docker compose up --build -d

.PHONY: compose/down
compose/down:
	@echo "==> Stopping services..."
	docker compose down

.PHONY: compose/logs
compose/logs:
	docker compose logs -f

.PHONY: compose/restart
compose/restart: compose/down compose/up

# ── Database ───────────────────────────────────────────────────────────────────
.PHONY: db/migrate
db/migrate:
	@echo "==> Running migrations (via app)..."
	go run $(MAIN) -- --migrate-only 2>/dev/null || \
		echo "Tip: migrations run automatically on startup."

.PHONY: db/seed
db/seed:
	@echo "==> Running seeds via compose..."
	RUN_SEEDS=true docker compose run --rm api

# ── CI helpers ─────────────────────────────────────────────────────────────────
.PHONY: ci
ci: fmt/check vet lint test/race

.PHONY: check
check: fmt/check vet test

# pre-commit — identical checks to .git/hooks/pre-commit.
# Run this before committing to catch failures without being blocked mid-commit.
# All SKIP_* and COVERAGE_THRESHOLD env vars work the same way as in the hook.
.PHONY: pre-commit
pre-commit:
	@echo "==> pre-commit checks"
	@echo ""
	@echo "--- lint ---"
	@if [ "$(SKIP_LINT)" = "1" ]; then \
	  echo "SKIP lint (SKIP_LINT=1)"; \
	else \
	  UNFORMATTED=$$(gofmt -l .); \
	  if [ -n "$$UNFORMATTED" ]; then \
	    echo "FAIL gofmt — unformatted files:"; echo "$$UNFORMATTED"; exit 1; \
	  fi; echo "PASS gofmt"; \
	  go vet ./... && echo "PASS go vet" || (echo "FAIL go vet"; exit 1); \
	  if command -v golangci-lint >/dev/null 2>&1; then \
	    golangci-lint run ./... && echo "PASS golangci-lint" || (echo "FAIL golangci-lint"; exit 1); \
	  else echo "SKIP golangci-lint (not installed)"; fi; \
	fi
	@echo ""
	@echo "--- swagger ---"
	@if command -v swag >/dev/null 2>&1; then \
	  swag init -g cmd/server/main.go -o docs --parseDependency --parseInternal -q && echo "PASS swagger docs regenerated"; \
	elif [ -f "$(HOME)/go/bin/swag" ]; then \
	  $(HOME)/go/bin/swag init -g cmd/server/main.go -o docs --parseDependency --parseInternal -q && echo "PASS swagger docs regenerated"; \
	else echo "SKIP swagger (swag not installed)"; fi
	@echo ""
	@echo "--- tests ---"
	@if [ "$(SKIP_TESTS)" = "1" ]; then \
	  echo "SKIP tests (SKIP_TESTS=1)"; \
	  echo "SKIP coverage (SKIP_TESTS=1)"; \
	else \
	  go test ./... -count=1 -timeout 120s && echo "PASS go test" || (echo "FAIL go test"; exit 1); \
	  if [ "$(SKIP_COVERAGE)" = "1" ]; then \
	    echo "SKIP coverage (SKIP_COVERAGE=1)"; \
	  else \
	    THRESHOLD=$${COVERAGE_THRESHOLD:-60}; \
	    COVERFILE=$$(mktemp /tmp/pre-commit-coverage.XXXXXX.out); \
	    go test ./internal/service/... ./internal/api/handlers/... \
	      -coverprofile=$$COVERFILE -covermode=atomic -count=1 -timeout 120s > /dev/null 2>&1 \
	      || (rm -f $$COVERFILE; echo "FAIL coverage collection"; exit 1); \
	    PCT=$$(go tool cover -func=$$COVERFILE | grep "^total:" | awk '{print $$3}' | tr -d '%'); \
	    rm -f $$COVERFILE; \
	    echo "INFO coverage $${PCT}% (threshold: $${THRESHOLD}%)"; \
	    awk "BEGIN { exit ($${PCT} + 0 < $${THRESHOLD} + 0) ? 1 : 0 }" \
	      && echo "PASS coverage $${PCT}% >= $${THRESHOLD}%" \
	      || (echo "FAIL coverage $${PCT}% is below $${THRESHOLD}% — run 'make test/cover'"; exit 1); \
	  fi; \
	fi
	@echo ""
	@echo "--- docker ---"
	@if [ "$(SKIP_DOCKER)" = "1" ]; then \
	  echo "SKIP docker build (SKIP_DOCKER=1)"; \
	elif command -v docker >/dev/null 2>&1; then \
	  docker build -q -t $(DOCKER_IMAGE):pre-commit . && echo "PASS docker build" || (echo "FAIL docker build"; exit 1); \
	else \
	  echo "SKIP docker build (docker not found)"; \
	fi
	@echo ""
	@echo "==> all checks passed"

# ── Clean ──────────────────────────────────────────────────────────────────────
.PHONY: clean
clean:
	@echo "==> Cleaning build artifacts..."
	rm -rf $(BUILD_DIR) coverage.out coverage.html

# ── Help ───────────────────────────────────────────────────────────────────────
.PHONY: help
help:
	@echo ""
	@echo "Usage: make <target>"
	@echo ""
	@echo "Build"
	@echo "  build            Compile the binary to ./bin/api"
	@echo "  build/race       Compile with race detector enabled"
	@echo ""
	@echo "Run"
	@echo "  run              Start the HTTP API server"
	@echo "  run/processor    Start the webhook processor (CLI mode)"
	@echo ""
	@echo "Test"
	@echo "  test             Run all tests"
	@echo "  test/race        Run all tests with race detector"
	@echo "  test/verbose     Run all tests with verbose output"
	@echo "  test/cover       Run all tests and generate HTML coverage report"
	@echo "  test/cover-check Check coverage meets threshold (default 70%, override with COVERAGE_THRESHOLD=N)"
	@echo "  test/integration Run repository integration tests against a live Docker Postgres"
	@echo ""
	@echo "Lint & Format"
	@echo "  fmt              Format all Go files with gofmt"
	@echo "  fmt/check        Check formatting without modifying files"
	@echo "  vet              Run go vet"
	@echo "  lint             Run golangci-lint"
	@echo "  lint/fix         Run golangci-lint with auto-fix"
	@echo ""
	@echo "Swagger"
	@echo "  swagger          Generate OpenAPI docs from annotations (requires swag CLI)"
	@echo ""
	@echo "Dependencies"
	@echo "  tidy             Run go mod tidy"
	@echo "  deps             Download all module dependencies"
	@echo ""
	@echo "Docker"
	@echo "  docker/build          Build the Docker image"
	@echo "  docker/run            Run the Docker image as API server (requires .env file)"
	@echo "  docker/run/processor  Run the Docker image as webhook processor (requires .env file)"
	@echo "  docker/push           Push the Docker image to the registry"
	@echo ""
	@echo "Docker Compose"
	@echo "  compose/up       Build and start all services in the background"
	@echo "  compose/down     Stop and remove all services"
	@echo "  compose/logs     Tail logs from all services"
	@echo "  compose/restart  Stop then start all services"
	@echo ""
	@echo "CI"
	@echo "  pre-commit       Run every pre-commit hook check locally (lint + test + coverage + docker)"
	@echo "  ci               Full CI check: fmt/check + vet + lint + test/race"
	@echo "  check            Quick check: fmt/check + vet + test"
	@echo ""
	@echo "Clean"
	@echo "  clean            Remove compiled binaries and coverage reports"
	@echo ""

.DEFAULT_GOAL := help

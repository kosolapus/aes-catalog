SHELL := /bin/bash
GO ?= go
SERVICES := ontology repository gateway projection interceptor validation

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

.PHONY: proto
proto: ## Generate Go code from proto definitions
	buf generate

.PHONY: proto-lint
proto-lint: ## Lint proto files
	buf lint

.PHONY: proto-breaking
proto-breaking: ## Check proto breaking changes against main
	buf breaking --against '.git#branch=main'

.PHONY: test
test: ## Run unit tests
	$(GO) test -race -count=1 ./...

.PHONY: test-short
test-short: ## Run unit tests without integration (no Docker required)
	$(GO) test -race -short -count=1 ./...

.PHONY: coverage
coverage: ## Run tests with coverage report
	$(GO) test -race -short -coverprofile=coverage.out -covermode=atomic ./pkg/... ./internal/...
	$(GO) tool cover -func=coverage.out | tail -1

COVERAGE_MIN ?= 80
.PHONY: coverage-gate
coverage-gate: ## Full coverage (unit+integration+contract) with a >=$(COVERAGE_MIN)% gate
	$(GO) test -race -count=1 -covermode=atomic \
		-coverpkg=./internal/...,./pkg/... -coverprofile=coverage.out \
		./internal/... ./pkg/... ./tests/integration/... ./tests/contract/...
	@total=$$($(GO) tool cover -func=coverage.out | tail -1 | awk '{gsub("%","",$$NF); print $$NF}'); \
	echo "total coverage: $$total% (gate: $(COVERAGE_MIN)%)"; \
	awk -v t=$$total -v min=$(COVERAGE_MIN) 'BEGIN {exit (t < min)}'

.PHONY: lint
lint: ## Run golangci-lint
	golangci-lint run ./...

.PHONY: build
build: ## Build all service binaries into bin/
	@for svc in $(SERVICES); do \
		echo "building $$svc"; \
		CGO_ENABLED=0 $(GO) build -o bin/aes-$$svc ./cmd/$$svc || exit 1; \
	done

.PHONY: docker-build
docker-build: ## Build Docker images for all services
	@for svc in $(SERVICES); do \
		docker build -f deploy/docker/Dockerfile --build-arg SERVICE=$$svc -t aes-$$svc:local . || exit 1; \
	done

.PHONY: compose-infra
compose-infra: ## Start infra profile (Kafka, PG, Redis, MinIO)
	docker compose -f deploy/compose/docker-compose.yaml --profile infra up -d

.PHONY: compose-dev
compose-dev: ## Start dev profile (infra + services)
	docker compose -f deploy/compose/docker-compose.yaml --profile dev up -d --build

.PHONY: compose-down
compose-down: ## Stop and remove all compose services
	docker compose -f deploy/compose/docker-compose.yaml --profile dev --profile infra down -v

.PHONY: migrate-up
migrate-up: ## Apply DB migrations (requires AES_PG_DSN or default local)
	$(GO) run ./cmd/migrate up

.PHONY: migrate-down
migrate-down: ## Roll back last DB migration
	$(GO) run ./cmd/migrate down

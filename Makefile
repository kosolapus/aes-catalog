SHELL := /bin/bash
GO ?= go
SERVICES := ontology repository registry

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

COVERAGE_MIN ?= 55
SERVICE_PKGS := repository ontology registry
COVER_PKGS := ./internal/repository/...,./internal/ontology/...,./internal/registry/...,./internal/federation/...,./pkg/...
.PHONY: coverage-gate
coverage-gate: ## Full coverage with gate per service (slim catalog floor)
	$(GO) test -race -count=1 -covermode=atomic \
		-coverpkg=$(COVER_PKGS) -coverprofile=coverage.out \
		./internal/... ./pkg/... ./tests/integration/... ./tests/contract/...
	@for pkg in $(SERVICE_PKGS); do \
		pct=$$($(GO) tool cover -func=coverage.out | awk -v p="github.com/aes-platform/aes/internal/$$pkg/" '$$1 ~ p {split($$3,a,"%"); t+=a[1]; n++} END {if(n>0) printf "%.1f", t/n; else print "0"}'); \
		echo "$$pkg coverage: $$pct% (gate: $(COVERAGE_MIN)%)"; \
		awk -v t=$$pct -v min=$(COVERAGE_MIN) 'BEGIN {exit (t+0 < min+0)}' || { echo "coverage gate failed for $$pkg"; exit 1; }; \
	done

.PHONY: seed-tools
seed-tools: ## Seed baseline static DSL tools into the repository
	$(GO) run ./cmd/seed-tools

.PHONY: seed-ontology
seed-ontology: ## Seed demo technology stack ontology graph
	$(GO) run ./cmd/seed-ontology

.PHONY: seed-demo
seed-demo: seed-ontology seed-tools ## Seed ontology and tools for local demo

.PHONY: lint
lint: ## Run golangci-lint
	golangci-lint run ./...

.PHONY: build
build: ## Build all service binaries into bin/
	@mkdir -p bin
	@for s in $(SERVICES) migrate; do \
		$(GO) build -o bin/$$s ./cmd/$$s; \
	done

.PHONY: docker-build
docker-build: ## Build Docker images for all services
	@for s in $(SERVICES) migrate; do \
		docker build -f deploy/docker/Dockerfile --build-arg SERVICE=$$s -t aes-$$s:dev .; \
	done

.PHONY: compose-infra
compose-infra: ## Start infra profile (Postgres)
	docker compose -f deploy/compose/docker-compose.yaml --profile infra up -d

.PHONY: compose-dev
compose-dev: ## Start slim catalog demo stack
	docker compose -f deploy/compose/docker-compose.yaml --profile demo up -d --build

.PHONY: compose-down
compose-down: ## Stop and remove all compose services
	docker compose -f deploy/compose/docker-compose.yaml --profile demo --profile infra down

.PHONY: migrate-up
migrate-up: ## Apply DB migrations
	$(GO) run ./cmd/migrate up

.PHONY: openapi
openapi: proto ## OpenAPI note
	@echo "OpenAPI spec at docs/user/openapi.yaml"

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

.PHONY: seed-catalog-refs
seed-catalog-refs: ## Backfill taxonomy/entity types from artifact ontology_refs
	$(GO) run ./cmd/seed-catalog-refs

.PHONY: seed-sdlc-role
seed-sdlc-role: ## Four sibling AI SDLC packages + ontology composed_of (no nested pins)
	python3 scripts/seed-sdlc-role.py
	$(MAKE) seed-catalog-refs

.PHONY: seed-frontend-react-harness
seed-frontend-react-harness: ## Import presets/frontend-react-harness (Cursor plugin dir) as package + approve + verify export
	python3 scripts/seed-frontend-react-harness.py
	$(MAKE) seed-catalog-refs

.PHONY: check-frontend-react-harness
check-frontend-react-harness: ## Dry-run: what the preset import would create/update
	python3 scripts/seed-frontend-react-harness.py --check

.PHONY: seed-backend-drizzle
seed-backend-drizzle: ## Import presets/backend-drizzle (DB/ORM/Drizzle rules + skill) + approve + verify export
	python3 scripts/seed-backend-drizzle.py
	AES_PG_DSN='$(AES_PG_DSN)' $(MAKE) seed-catalog-refs

.PHONY: check-backend-drizzle
check-backend-drizzle: ## Dry-run: what the backend-drizzle preset import would create/update
	python3 scripts/seed-backend-drizzle.py --check

.PHONY: slice-sdlc-testing
slice-sdlc-testing: ## Cut sdlc-testing-framework into presets/sdlc-testing layers
	python3 scripts/slice-sdlc-testing.py

.PHONY: seed-sdlc-testing
seed-sdlc-testing: ## Import testing-domain layers, approve, wire composed_of / requires
	python3 scripts/seed-sdlc-testing.py
	$(MAKE) seed-catalog-refs

.PHONY: check-sdlc-testing
check-sdlc-testing: ## Dry-run import of the testing-domain layers
	python3 scripts/seed-sdlc-testing.py --check

.PHONY: export-package
export-package: ## Export an approved package as a Cursor plugin (NAME=pkg OUT=./out [TARGET=cursor-plugin|cursor])
	$(GO) run ./cmd/export-package -name $(NAME) -target $(or $(TARGET),cursor-plugin) -out $(OUT)

.PHONY: export-ref
export-ref: ## Export every approved package under an ontology ref as a multi-plugin repo (REF=role.ai-sdlc OUT=./out)
	$(GO) run ./cmd/export-package -ref $(REF) -target $(or $(TARGET),cursor-plugin) -out $(OUT)

.PHONY: check-sdlc-role
check-sdlc-role: ## Report drift between live DSC files and the catalog AI SDLC set
	python3 scripts/seed-sdlc-role.py --check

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

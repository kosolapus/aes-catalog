#!/usr/bin/env bash
# Acceptance test suite (E08-F06-T02): runs every automated AC from
# TRS §14 in one pass. Requires Docker (testcontainers) and Go.
set -euo pipefail
cd "$(dirname "$0")/.."

step() { echo; echo "== $* =="; }

step "AC: unit tests + shared libraries (E00)"
go test -race -short ./pkg/... ./internal/...

step "AC: contract tests — event schemas (ADR-002)"
go test -race -count=1 ./tests/contract/...

step "AC: integration — ontology, repository, gateway, projection, interceptor, validation"
go test -race -count=1 -run Integration ./tests/integration/...

step "AC-1: agent task via projected tools; AC-2/3: full evolution cycle; PII scrubbing"
go test -race -count=1 ./tests/e2e/...

step "AC-4: token-cost reduction >= 20%; dashboards exist (set AES_ACCEPTANCE_COMPOSE=1 to also time compose startup)"
go test -race -count=1 ./tests/acceptance/...

step "AC: lint"
golangci-lint run ./...

step "AC: helm chart renders for all environments"
helm lint deploy/helm/aes-platform >/dev/null
for env in dev staging prod; do
  helm template acc deploy/helm/aes-platform \
    -f "deploy/helm/aes-platform/values-$env.yaml" >/dev/null
done

step "AC: alert rules are valid"
docker run --rm -v "$PWD/deploy/observability:/rules:ro" \
  --entrypoint promtool prom/prometheus:v2.53.0 check rules /rules/alerts.yml

echo
echo "ACCEPTANCE PASS"

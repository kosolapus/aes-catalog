#!/usr/bin/env bash
# Acceptance test suite (E08-F06-T02): runs every automated AC from
# TRS §14 in one pass. Requires Docker (testcontainers) and Go.
#
# Opt-in suites (not run by default — need cluster or full compose stack):
#   AES_ACCEPTANCE_COMPOSE=1  — TestComposeDemoStartup / TestComposeDevStartup
#   AES_KIND_TESTS=1          — TestHelmInstall, TestRollingUpdate, mTLS, sandbox kind tests
#   AES_LOAD_NIGHTLY=1        — NFR load tests with enforced thresholds
set -euo pipefail
cd "$(dirname "$0")/.."

step() { echo; echo "== $* =="; }

step "AC: unit tests + shared libraries (E00)"
go test -race -short ./pkg/... ./internal/...

step "AC: contract tests — event schemas (ADR-002)"
go test -race -count=1 ./tests/contract/...

step "AC: Schema Registry protobuf serde (O1)"
go test -race -count=1 -run 'TestSchemaRegister|TestSchemaRegistry' ./pkg/kafka/...

step "AC-Q1 + integration: per-service coverage gate (ADR-006; includes integration once)"
make coverage-gate

step "AC-1: agent task via projected tools (mock)"
go test -race -count=1 ./tests/experiments/aes/... -run TestAgentTaskViaProjection

step "AC-1/2/3: full evolution cycle; PII scrubbing"
go test -race -count=1 ./tests/e2e/...

step "AC-4: token-cost reduction >= 20%; dashboards exist"
go test -race -count=1 -run 'TestTokenCost|TestDashboard' ./tests/acceptance/...

if [[ "${AES_ACCEPTANCE_COMPOSE:-}" == "1" ]]; then
  step "AC-D1/D3: compose demo startup (<= 5 min)"
  go test -race -count=1 -run TestComposeDemoStartup ./tests/acceptance/... -v
  step "AC: compose dev profile (hot-reload gateway)"
  go test -race -count=1 -run TestComposeDevStartup ./tests/acceptance/... -v
else
  echo
  echo "== AC-D1 compose startup: SKIPPED (set AES_ACCEPTANCE_COMPOSE=1 to run) =="
fi

if [[ "${AES_KIND_TESTS:-}" == "1" ]]; then
  step "AC-D2/D4: kind helm install + rolling update (deploy-e2e)"
  go test -count=1 -timeout 15m -run 'TestHelmInstall|TestRollingUpdate' ./tests/deploy/... -v
  step "AC: kind mTLS + sandbox isolation (opt-in)"
  go test -count=1 -timeout 15m ./tests/deploy/... -v
else
  echo
  echo "== kind deploy/sandbox/mTLS tests: SKIPPED (set AES_KIND_TESTS=1; CI job deploy-e2e runs on main) =="
fi

if [[ "${AES_LOAD_NIGHTLY:-}" == "1" ]]; then
  step "AC-5: NFR load tests (p99, throughput, cache hit ratio)"
  go test -race -count=1 -timeout 30m ./tests/load/...
else
  echo
  echo "== NFR load tests: SKIPPED (set AES_LOAD_NIGHTLY=1; nightly CI job load-nightly) =="
fi

step "AC: lint"
golangci-lint run ./...

step "AC: helm chart renders for all environments"
helm lint deploy/helm/aes-platform >/dev/null
for env in dev staging prod kind; do
  helm template acc deploy/helm/aes-platform \
    -f "deploy/helm/aes-platform/values-$env.yaml" >/dev/null
done

step "AC: alert rules are valid"
docker run --rm -v "$PWD/deploy/observability:/rules:ro" \
  --entrypoint promtool prom/prometheus:v2.53.0 check rules /rules/alerts.yml

echo
echo "ACCEPTANCE PASS"

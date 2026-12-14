#!/usr/bin/env bash
# Smoke test for the docker-compose demo stack (E07-F02-T03).
# Checks health endpoints of every AES service and runs a basic MCP flow
# against the gateway. Exits 0 on success.
set -euo pipefail

GATEWAY=${AES_SMOKE_GATEWAY:-http://localhost:8090}
API_KEY=${AES_SMOKE_API_KEY:-aes-dev}
TIMEOUT=${AES_SMOKE_TIMEOUT:-300}

# name:port pairs of the compose port mappings.
SERVICES=(
  "gateway:8080"
  "ontology:8081"
  "repository:8082"
  "projection:8083"
  "interceptor:8084"
  "validation:8085"
  "registry:8086"
  "telemetry:8087"
)

fail() { echo "SMOKE FAIL: $*" >&2; exit 1; }

wait_healthy() {
  local name=$1 port=$2 deadline=$((SECONDS + TIMEOUT))
  until curl -fsS "http://localhost:${port}/healthz" >/dev/null 2>&1; do
    if (( SECONDS >= deadline )); then
      fail "$name /healthz not up after ${TIMEOUT}s"
    fi
    sleep 2
  done
  echo "OK  $name /healthz"
}

echo "== Health checks =="
for entry in "${SERVICES[@]}"; do
  wait_healthy "${entry%%:*}" "${entry##*:}"
done

echo "== Readiness checks =="
for entry in "${SERVICES[@]}"; do
  name=${entry%%:*} port=${entry##*:}
  curl -fsS "http://localhost:${port}/readyz" >/dev/null \
    || fail "$name /readyz not ready"
  echo "OK  $name /readyz"
done

echo "== Admin UI =="
curl -fsS "http://localhost:3001/api/health" \
  | grep -q '"status":"ok"' || fail "admin /api/health"
echo "OK  admin /api/health"

echo "== Registry REST =="
curl -fsS "http://localhost:8186/api/v1/tool-sources" >/dev/null \
  || fail "registry REST /api/v1/tool-sources"
echo "OK  registry REST"

echo "== Telemetry REST =="
curl -fsS "http://localhost:8187/api/v1/sessions" >/dev/null \
  || fail "telemetry REST /api/v1/sessions"
curl -fsS "http://localhost:8187/api/v1/metrics/product" >/dev/null \
  || fail "telemetry REST /api/v1/metrics/product"
echo "OK  telemetry REST"

echo "== Admin BFF sessions =="
curl -fsS "http://localhost:3001/api/sessions" >/dev/null \
  || fail "admin BFF /api/sessions"
echo "OK  admin BFF sessions"

echo "== Admin UI scoped-style lint =="
if rg -n ':(deep|global)\(' web/admin/app/components/features/ 2>/dev/null; then
  fail "components/features/ must not use :deep/:global (ADR-016)"
fi
echo "OK  no :deep/:global in features/"

echo "== MCP flow =="
mcp() {
  curl -fsS -X POST "${GATEWAY}/mcp" \
    -H "Authorization: Bearer ${API_KEY}" \
    -H "Content-Type: application/json" \
    -d "$1"
}

INIT=$(mcp '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}')
echo "$INIT" | grep -q '"result"' || fail "initialize: $INIT"
echo "OK  initialize"

PING=$(mcp '{"jsonrpc":"2.0","id":2,"method":"ping"}')
echo "$PING" | grep -q '"result"' || fail "ping: $PING"
echo "OK  ping"

TOOLS=$(mcp '{"jsonrpc":"2.0","id":3,"method":"tools/list","params":{}}')
echo "$TOOLS" | grep -q '"tools"' || fail "tools/list: $TOOLS"
echo "OK  tools/list"

ECHO=$(mcp '{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"echo","arguments":{"text":"smoke"}}}')
echo "$ECHO" | grep -q 'smoke' || fail "tools/call echo: $ECHO"
echo "OK  tools/call"

echo "== Admin UI revalidation =="
bash "$(dirname "$0")/admin-ui-revalidate.sh" || fail "admin-ui-revalidate"

echo "SMOKE PASS"

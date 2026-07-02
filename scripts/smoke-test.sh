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

echo "SMOKE PASS"

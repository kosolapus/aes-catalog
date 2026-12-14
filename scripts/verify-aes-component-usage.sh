#!/usr/bin/env bash
# Verify correct AES MCP component usage (ADR-018 meta-tool workflow).
# stack = project technology stack; catalog_ready counts only (no tool names).
set -euo pipefail

GATEWAY=${AES_VERIFY_GATEWAY:-http://localhost:8090}
API_KEY=${AES_VERIFY_API_KEY:-aes-dev}
SESSION=${AES_VERIFY_SESSION:-verify-$(date +%s)}

fail() { echo "VERIFY FAIL: $*" >&2; exit 1; }
pass() { echo "OK  $*"; }

mcp() {
  curl -fsS -X POST "${GATEWAY}/mcp" \
    -H "Authorization: Bearer ${API_KEY}" \
    -H "Content-Type: application/json" \
    -H "Mcp-Session-Id: ${SESSION}" \
    -d "$1"
}

tool_names() {
  mcp "$1" | jq -r '.result.tools[]?.name // empty' | sort -u
}

call_is_error() {
  mcp "$1" | jq -e '.result.isError == true' >/dev/null
}

call_text() {
  mcp "$1" | jq -r '.result.content[0].text // empty'
}

echo "== AES component usage (session ${SESSION}) =="

INIT=$(mcp '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}')
echo "$INIT" | jq -e '.result.protocolVersion' >/dev/null || fail "initialize: $INIT"
pass "initialize"

PING=$(mcp '{"jsonrpc":"2.0","id":2,"method":"ping"}')
echo "$PING" | jq -e '.result' >/dev/null || fail "ping: $PING"
pass "ping"

NAMES=$(tool_names '{"jsonrpc":"2.0","id":3,"method":"tools/list"}')
[[ "$NAMES" == "aes_set_task_context" ]] \
  || fail "tools/list without context = [$NAMES], want [aes_set_task_context]"
pass "tools/list gated (meta-only before context)"

call_is_error '{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"echo","arguments":{"x":1}}}' \
  || fail "echo without context should return isError"
pass "catalog tools blocked before aes_set_task_context"

CTX=$(call_text '{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"aes_set_task_context","arguments":{"domain":"data","stack":["go","postgres"],"responsibility":"read","risk_tolerance":"low","skill_level":"mid"}}}')
echo "$CTX" | jq -e '.ok == true' >/dev/null || fail "aes_set_task_context: $CTX"
echo "$CTX" | jq -e '.catalog_ready.total >= 0' >/dev/null || fail "missing catalog_ready: $CTX"
echo "$CTX" | jq -e 'has("applied_refs") | not' >/dev/null || fail "must not expose applied_refs: $CTX"
pass "aes_set_task_context returns catalog_ready counts only"

NAMES=$(tool_names '{"jsonrpc":"2.0","id":6,"method":"tools/list"}')
for want in aes_set_task_context aes_task_begin; do
  echo "$NAMES" | grep -qx "$want" || fail "tools/list after context missing $want; got [$NAMES]"
done
CATALOG=$(echo "$NAMES" | grep -Ev '^aes_' || true)
if [[ -z "$CATALOG" ]]; then
  fail "tools/list after context returned no catalog tools; run make seed-tools"
fi
pass "tools/list exposes projection catalog ($(echo "$CATALOG" | tr '\n' ' ')...)"

BEGIN=$(call_text '{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"aes_task_begin","arguments":{"goal":"component-usage-check","task_id":"verify-001"}}}')
echo "$BEGIN" | jq -e '.task_id == "verify-001"' >/dev/null || fail "aes_task_begin: $BEGIN"
pass "aes_task_begin"

NAMES=$(tool_names '{"jsonrpc":"2.0","id":8,"method":"tools/list"}')
echo "$NAMES" | grep -qx "aes_task_end" || fail "active task should expose aes_task_end; got [$NAMES]"
pass "tools/list switches begin -> end during active task"

if echo "$NAMES" | grep -qx "echo"; then
  ECHO=$(call_text '{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"echo","arguments":{"phase":"verify"}}}')
  echo "$ECHO" | grep -q '"phase":"verify"' || fail "echo: $ECHO"
  pass "echo (from tools/list)"
fi

END=$(call_text '{"jsonrpc":"2.0","id":12,"method":"tools/call","params":{"name":"aes_task_end","arguments":{"success":true,"summary":"verify-aes-component-usage"}}}')
echo "$END" | jq -e '.success == true and .context_cleared == true' >/dev/null || fail "aes_task_end: $END"
pass "aes_task_end"

NAMES=$(tool_names '{"jsonrpc":"2.0","id":13,"method":"tools/list"}')
[[ "$NAMES" == "aes_set_task_context" ]] \
  || fail "tools/list after task end = [$NAMES], want [aes_set_task_context]"
pass "tools/list reset after aes_task_end"

echo "VERIFY PASS"

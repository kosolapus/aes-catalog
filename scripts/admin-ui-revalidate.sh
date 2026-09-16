#!/usr/bin/env bash
# Mandatory Admin UI revalidation gate after image rebuild.
set -euo pipefail

ADMIN_URL=${ADMIN_REVALIDATE_URL:-http://localhost:3001}
ADMIN_DIR=${ADMIN_DIR:-web/admin}
FAIL() { echo "ADMIN REVALIDATION FAIL: $*" >&2; exit 1; }

echo "== Admin UI health =="
curl -fsS "${ADMIN_URL}/api/health" | grep -q '"status":"ok"' || FAIL "health"
echo "OK  health"

echo "== Admin UI nav HTML =="
HTML=$(curl -fsS "${ADMIN_URL}/")
echo "$HTML" | grep -qi 'experiments\|эксперимент' || FAIL "experiments nav missing"
echo "$HTML" | grep -qi 'sessions\|сессии' || FAIL "sessions nav missing"
echo "OK  nav links"

echo "== Admin UI routes =="
curl -fsS -o /dev/null -w '' "${ADMIN_URL}/experiments" || FAIL "/experiments"
curl -fsS -o /dev/null -w '' "${ADMIN_URL}/sessions" || FAIL "/sessions"
curl -fsS -o /dev/null -w '' "${ADMIN_URL}/reviews" || FAIL "/reviews"
curl -fsS -o /dev/null -w '' "${ADMIN_URL}/tool-sources" || FAIL "/tool-sources"
echo "OK  routes"

echo "== Admin BFF APIs =="
curl -fsS "${ADMIN_URL}/api/sessions" >/dev/null || FAIL "/api/sessions"
curl -fsS "${ADMIN_URL}/api/reviews" >/dev/null || FAIL "/api/reviews"
curl -fsS "${ADMIN_URL}/api/metrics/product" >/dev/null || FAIL "/api/metrics/product"
echo "OK  BFF APIs"

echo "== Auth config (dev expects disabled) =="
AUTH=$(curl -fsS "${ADMIN_URL}/api/auth/providers")
echo "$AUTH" | grep -q '"enabled"' || FAIL "auth providers response"
if [[ "${ADMIN_EXPECT_AUTH:-0}" == "1" ]]; then
  echo "$AUTH" | grep -q '"enabled":true' || FAIL "expected auth enabled"
else
  echo "$AUTH" | grep -q '"enabled":false' || echo "WARN auth enabled (set ADMIN_EXPECT_AUTH=1 if intentional)"
fi
echo "OK  auth providers"

echo "== Static checks =="
if rg -n ':(deep|global)\(' "${ADMIN_DIR}/app/components/features/" 2>/dev/null; then
  FAIL ":deep/:global in features/"
fi
echo "OK  no :deep/:global"

echo "== Admin build/lint =="
(
  cd "${ADMIN_DIR}"
  pnpm run lint
  pnpm run typecheck
  pnpm run build
)
echo "OK  lint typecheck build"

if command -v npx >/dev/null 2>&1; then
  echo "== impeccable scan =="
  npx impeccable --json "${ADMIN_DIR}/app" >/dev/null 2>&1 || FAIL "impeccable findings"
  echo "OK  impeccable"
fi

if [[ "${ADMIN_REVALIDATE_E2E:-0}" == "1" ]]; then
  echo "== Playwright e2e =="
  (cd "${ADMIN_DIR}" && pnpm run e2e)
  echo "OK  e2e"
fi

echo ""
echo "ADMIN UI REVALIDATION PASS"
echo "Checklist:"
echo "  [x] Experiments in sidebar"
echo "  [x] Dev: auth disabled by default (unless ADMIN_EXPECT_AUTH=1)"
echo "  [x] BFF sessions/reviews/metrics reachable"
echo "  [x] lint + typecheck + build pass"
echo "  [x] no :deep/:global in features/"

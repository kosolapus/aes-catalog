#!/usr/bin/env bash
# Проверка удалённого стенда из контейнера Playwright.
#
#   stand-tester.sh health                         docker, env-файл, стенд отвечает
#   stand-tester.sh run --slug <KEY> [--grep <pattern>]
#
# Сценарии агент пишет в artifacts/stand-tester/<KEY>/scenarios/*.spec.ts до run.
# Учётные данные (STAND_URL, STAND_USER, STAND_PASSWORD) — только в tools/.env
# рядом с остальными инструментами харнесса; переопределить: HARNESS_ENV_FILE=<path>.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="${STAND_TESTER_ROOT:-$PWD}"
TOOLS_DIR="$(cd "$HERE/../../../tools" 2>/dev/null && pwd || echo "$HERE/../../../tools")"
export HARNESS_ENV_FILE="${HARNESS_ENV_FILE:-$TOOLS_DIR/.env}"

cmd="${1:-}"; shift || true
slug=""; grep_pat=""
while [ $# -gt 0 ]; do
  case "$1" in
    --slug) slug="$2"; shift 2 ;;
    --grep) grep_pat="$2"; shift 2 ;;
    *) echo "unknown arg: $1" >&2; exit 2 ;;
  esac
done

compose() {
  docker compose -f "$HERE/docker-compose.yml" --project-name stand-tester "$@"
}

health() {
  command -v docker >/dev/null || { echo "blocked: docker не найден"; exit 3; }
  docker info >/dev/null 2>&1 || { echo "blocked: docker daemon не отвечает"; exit 3; }
  [ -f "$HARNESS_ENV_FILE" ] || { echo "blocked: нет $HARNESS_ENV_FILE (скопируйте tools/env.example → tools/.env)"; exit 3; }
  # Значения не печатаем — tools/stand-health.mjs сообщает только наличие ключей и код ответа.
  node "$TOOLS_DIR/stand-health.mjs" >/dev/null || { echo "blocked: stand-health не прошёл (стенд недоступен или STAND_* не заданы)"; exit 3; }
  local tmp; tmp="$(mktemp -d)"
  cp "$HERE/playwright.config.ts" "$HERE/preflight.spec.ts" "$tmp/"
  mkdir -p "$tmp/scenarios"
  RUN_DIR="$tmp" compose run --rm stand-tester >/dev/null 2>&1 || true
  node "$HERE/verdict.mjs" "$tmp" >/dev/null 2>&1 || true
  local verdict; verdict="$(node -e 'const r=require(process.argv[1]);process.stdout.write(r.verdict==="blocked"&&r.blocker.startsWith("сценарии")?"pass":r.verdict)' "$tmp/result.json" 2>/dev/null || echo blocked)"
  rm -rf "$tmp"
  if [ "$verdict" = "pass" ]; then echo "ok: стенд доступен из контейнера"; else echo "blocked: preflight не прошёл — стенд недоступен или логин не задан"; exit 3; fi
}

run() {
  [ -n "$slug" ] || { echo "usage: stand-tester.sh run --slug <KEY>" >&2; exit 2; }
  local run_dir="$ROOT/artifacts/stand-tester/$slug"
  mkdir -p "$run_dir/scenarios"
  cp "$HERE/playwright.config.ts" "$HERE/preflight.spec.ts" "$run_dir/"
  if ! ls "$run_dir"/scenarios/*.spec.ts >/dev/null 2>&1; then
    echo "warning: $run_dir/scenarios пуст — прогон завершится blocked" >&2
  fi
  rm -f "$run_dir/results.json" "$run_dir/result.json" "$run_dir/report.md"
  RUN_DIR="$run_dir" STAND_GREP="$grep_pat" compose run --rm stand-tester
  node "$HERE/verdict.mjs" "$run_dir"
  echo "report: $run_dir/report.md"
}

case "$cmd" in
  health) health ;;
  run) run ;;
  up) docker compose -f "$HERE/docker-compose.yml" --project-name stand-tester pull stand-tester ;;
  *) sed -n '2,9p' "$0"; exit 2 ;;
esac

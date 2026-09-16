#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if [[ -z "${AES_PG_DSN:-}" ]]; then
  echo "AES_PG_DSN is required" >&2
  exit 1
fi

go run ./cmd/seed-ontology

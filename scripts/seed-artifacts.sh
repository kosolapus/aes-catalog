#!/usr/bin/env bash
# Seed the repository with N synthetic artifacts (E08-F01-T03).
# Defaults target the docker-compose stack from the host.
set -euo pipefail

COUNT=${1:-10000}
export AES_PG_DSN=${AES_PG_DSN:-postgres://aes:aes@localhost:5432/aes?sslmode=disable}

cd "$(dirname "$0")/.."
go run ./cmd/seed -count "$COUNT"

# Verify the count via SQL (psql in the postgres container if available).
if docker ps --format '{{.Names}}' | grep -q '^aes-postgres-1$'; then
  n=$(docker exec aes-postgres-1 psql -U aes -d aes -tAc \
    "SELECT count(*) FROM artifacts WHERE name LIKE 'loadtest-%'")
  echo "artifacts seeded: $n"
fi

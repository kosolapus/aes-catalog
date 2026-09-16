# Seeding & Evolution

AES ships with baseline tools and automatically evolves new artifacts from agent logs.

## Baseline seed

```bash
# after starting demo stack
export AES_PG_DSN=postgres://aes:aes@localhost:5432/aes?sslmode=disable
make seed-tools
```

Seeds (`internal/seed/static_tools.go`):

| Tool | Ontology | Artifact status |
| :--- | :--- | :--- |
| `echo` | `DSLTool` | `APPROVED` |
| `fetch` | `DSLTool` | `APPROVED` |
| `parse` | `DSLTool` | `APPROVED` |
| `store` | `DSLTool` | `APPROVED` |
| `get_data` | `DSLTool` | `APPROVED` |

Idempotent — re-running seed does not create duplicates.

## Load seed (performance testing)

```bash
./scripts/seed-artifacts.sh 10000
```

Creates 10K synthetic artifacts for projection load tests:

```bash
AES_LOAD_PROJECTION_ADDR=localhost:9093 \
  go test ./tests/load/ -run TestProjectionLatencyP99 -v
```

## Evolution loop

```
1. Agent calls tools via Gateway
2. Gateway → Kafka: agent.trace.completed
3. Interceptor: pattern mining, dedup, risk scoring
4. Interceptor → Kafka: artifact.candidate.created
5. Validation: canary / sandbox / human review
6. Validation → Kafka: artifact.published
7. Projection: cache invalidation, new tool in tools/list
8. Feedback: tools/call selection → projection.feedback → interceptor boost
```

## Human review

High-risk candidates enter the queue:

```bash
curl http://localhost:8085/api/v1/reviews
```

Verdicts: Approve → `APPROVED`, Reject → `REJECTED`, Edit → re-validation.

Admin UI: http://localhost:3001 (`admin` profile).

## Canary auto-rollback

Low-risk artifacts publish as `EXPERIMENTAL`. Validation monitors error_rate and latency:

```bash
AES_VALIDATION_CANARY_MIN_USAGE=50
AES_VALIDATION_CANARY_INTERVAL=1m
```

When thresholds are exceeded — automatic rollback (deprecation).

## Audit trail

REST contract for audit events:

```bash
curl http://localhost:8087/api/v1/audit/events
```

Full audit log on all transitions ([ADR-013](../../adr/ADR-013-implementation-closure.md) §11, Wave 3).

## Full stack startup checklist

```bash
cp deploy/compose/.env.example deploy/compose/.env
docker compose -f deploy/compose/docker-compose.yaml \
  --profile demo,admin up -d --build
./scripts/smoke-test.sh
make seed-tools
```

Verify:

```bash
curl -s -X POST http://localhost:8090/mcp \
  -H "Authorization: Bearer aes-dev" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}' \
  | jq '.result.tools | length'
```

## E2E evolution test

```bash
go test ./tests/e2e/ -run TestEvolution -v
```

## References

- [Static DSL tools](static-dsl-tools.md)
- [Skills, routines, reflexes](skills-routines-reflexes.md)
- [runbook.md §2 Artifact rollback](../../runbook.md)

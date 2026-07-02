# AES Operations Runbook (E08-F06-T01)

Applies to the docker-compose demo stack and the Helm deployment
(`deploy/helm/aes-platform`). Service ports: HTTP probes/metrics `:8080`,
gRPC `:9090`, gateway MCP `:8090`.

## 1. Deploy

### docker-compose (dev/demo)

```bash
cp deploy/compose/.env.example deploy/compose/.env   # adjust as needed
docker compose -f deploy/compose/docker-compose.yaml --profile demo up -d --build
./scripts/smoke-test.sh                              # must print SMOKE PASS
# optional monitoring:
docker compose -f deploy/compose/docker-compose.yaml --profile observability up -d
```

Grafana: http://localhost:3000 (anonymous admin), Prometheus: http://localhost:9099.

### Helm (staging/prod)

```bash
helm upgrade --install aes deploy/helm/aes-platform \
  -n aes --create-namespace \
  -f deploy/helm/aes-platform/values-staging.yaml
kubectl -n aes rollout status deploy/aes-gateway
```

Database migrations run automatically as a `pre-install`/`pre-upgrade`
Job (`aes-migrate`). If the hook fails the release is aborted — fix the
migration, then retry the upgrade.

## 2. Rollback

### Helm

```bash
helm -n aes history aes
helm -n aes rollback aes <REVISION>
```

SQL migrations are forward-only in releases; a code rollback is safe
because migrations are additive (new tables/columns). To roll back the
last migration manually:

```bash
AES_MIGRATE_PG_DSN="$AES_PG_DSN" go run ./cmd/migrate down
```

### Artifact rollback (bad skill in production)

Deprecate the artifact — it disappears from projection within one cache
TTL (or instantly after `artifact.deprecated` invalidation):

```bash
grpcurl -d '{"artifact_id":"<uuid>"}' repository:9090 \
  repository.v1.RepositoryService/GetArtifact   # confirm target
# Canary rollback happens automatically; manual deprecation is done by
# publishing artifact.validated{new_status: DEPRECATED} or via SQL:
docker exec aes-postgres-1 psql -U aes -d aes \
  -c "UPDATE artifacts SET status='deprecated' WHERE id='<uuid>'"
```

## 3. Scaling

| Service | Signal | Action |
| :--- | :--- | :--- |
| gateway | CPU > 70%, MCP latency | HPA scales 2→10 automatically (prod values 3→20) |
| projection | p99 > 50ms (`aes-projection` dashboard) | HPA on CPU; check cache hit ratio first — a cold Redis hurts more than CPU |
| interceptor | consumer lag > 1000 (`aes-kafka` dashboard) | scale replicas; partitions of `agent.trace.completed` must be ≥ replicas |
| repository | slow vector search | scale vertically (pgvector is in PG); check `artifact_embeddings` index |
| validation | review queue backlog | add reviewers; tune risk thresholds, not replicas |

Kafka partitions are the interceptor scaling unit: `kafka-topics --alter
--topic agent.trace.completed --partitions <N>` before adding replicas.

## 4. Kafka lag troubleshooting

1. Locate the lagging group:
   `kafka-consumer-groups --bootstrap-server kafka:29092 --describe --all-groups`
2. Check the `AES / Kafka Health` dashboard: lag by group, DLQ rate.
3. If DLQ is growing: inspect `<topic>.dlq` messages — poison events land
   there with the original key. Fix the handler bug, then replay:
   `kafka-console-consumer --topic <topic>.dlq ... | kafka-console-producer --topic <topic> ...`
4. If lag grows without DLQ: the consumer is alive but slow — scale
   (see above) or check PG latency (repository writer blocks on Upsert).
5. Consumer stuck after rebalance: restart the pod; offsets are committed
   after each poll so at-least-once delivery plus per-event dedup makes
   restarts safe.

## 5. Database migrations

```bash
export AES_MIGRATE_PG_DSN="$AES_PG_DSN"
go run ./cmd/migrate up     # apply all pending
go run ./cmd/migrate down   # revert the last one
```

Rules: migrations are embedded in the binary (`migrations/`), sequential,
and must be reversible. A `dirty` state after a crash requires manual
inspection of `schema_migrations` before re-running.

## 6. Health & diagnostics

- `GET :8080/healthz` — liveness (process up).
- `GET :8080/readyz` — readiness (PG/Kafka/Redis reachable).
- `GET :8080/metrics` — Prometheus.
- Logs are JSON on stdout; correlate by `correlation_id` (equals MCP
  session id across gateway → Kafka → interceptor).
- mTLS: enable per service with `AES_<SVC>_TLS_CERT/_TLS_KEY/_TLS_CA`;
  in Kubernetes mount cert-manager secrets and set the env vars in values.

## 7. Full reset (demo stack)

```bash
docker compose -f deploy/compose/docker-compose.yaml --profile demo down -v
docker compose -f deploy/compose/docker-compose.yaml --profile demo up -d --build
```

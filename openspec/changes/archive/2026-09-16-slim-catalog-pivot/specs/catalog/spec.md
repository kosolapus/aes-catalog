# Delta for Catalog

## ADDED Requirements

### Requirement: Direct catalog writes
The repository service MUST accept create/update of artifacts and status transitions via gRPC/REST without Kafka.

#### Scenario: Admin transitions status
- GIVEN an existing artifact in Postgres
- WHEN Admin calls TransitionStatus to `approved`
- THEN the artifact status is persisted in repository
- AND an audit event is recorded

#### Scenario: Upsert without Kafka
- GIVEN Kafka is not running
- WHEN UpsertArtifact is called with valid metadata and content
- THEN the artifact row and version history are stored

### Requirement: Catalog services without event bus
The catalog stack MUST run with Postgres and the ontology, repository, and registry services only.

#### Scenario: Compose demo profile
- GIVEN the slim compose profile
- WHEN services start
- THEN ontology, repository, registry, and admin become healthy
- AND kafka, interceptor, gateway, projection, validation, and telemetry are absent

### Requirement: Seed baseline tools
The system MUST seed baseline DSL tools as catalog `tool` artifacts via direct repository writes.

#### Scenario: seed-demo
- GIVEN a migrated Postgres
- WHEN `make seed-demo` runs
- THEN baseline tools are listed via repository ListArtifacts

// Package testutil provides testcontainers-go helpers for integration
// tests: PostgreSQL (with pgvector), Kafka, Redis and MinIO.
// All helpers skip the test automatically when -short is set.
package testutil

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tckafka "github.com/testcontainers/testcontainers-go/modules/kafka"
	"github.com/testcontainers/testcontainers-go/network"
	"github.com/testcontainers/testcontainers-go/wait"
)

// SkipIfShort marks integration tests so `go test -short` stays Docker-free.
func SkipIfShort(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("integration test skipped in -short mode")
	}
}

var postgresStartMu sync.Mutex

func mappedPortWithRetry(ctx context.Context, c testcontainers.Container, port string, attempts int) (string, error) {
	var lastErr error
	for i := 0; i < attempts; i++ {
		p, err := c.MappedPort(ctx, port)
		if err == nil {
			return p.Port(), nil
		}
		lastErr = err
		time.Sleep(time.Duration(100*(i+1)) * time.Millisecond)
	}
	return "", lastErr
}

// StartPostgres runs a pgvector-enabled PostgreSQL 16 container and returns
// its DSN. The container is terminated on test cleanup.
func StartPostgres(t *testing.T) string {
	t.Helper()
	SkipIfShort(t)
	// Serialize container creation to avoid Docker port-mapping races under
	// heavy integration test loads (acceptance-test.sh, coverage-gate).
	postgresStartMu.Lock()
	defer postgresStartMu.Unlock()

	ctx := context.Background()

	req := testcontainers.ContainerRequest{
		Image:        "pgvector/pgvector:pg16",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     "aes",
			"POSTGRES_PASSWORD": "aes",
			"POSTGRES_DB":       "aes",
		},
		WaitingFor: wait.ForAll(
			wait.ForListeningPort("5432/tcp").WithStartupTimeout(60*time.Second),
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).WithStartupTimeout(60*time.Second),
		),
	}
	pg, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Fatalf("start postgres: %v", err)
	}
	t.Cleanup(func() { _ = pg.Terminate(context.Background()) })

	host, err := pg.Host(ctx)
	if err != nil {
		t.Fatalf("postgres host: %v", err)
	}
	port, err := mappedPortWithRetry(ctx, pg, "5432/tcp", 5)
	if err != nil {
		t.Fatalf("postgres port: %v", err)
	}
	return fmt.Sprintf("postgres://aes:aes@%s:%s/aes?sslmode=disable", host, port)
}

// StartKafka runs a single-node Kafka (KRaft) container and returns broker
// addresses.
func StartKafka(t *testing.T) []string {
	t.Helper()
	brokers, _ := StartKafkaContainer(t)
	return brokers
}

// StartKafkaContainer runs Kafka and returns broker addresses plus the
// container handle (for co-located testcontainers such as Schema Registry).
func StartKafkaContainer(t *testing.T) ([]string, testcontainers.Container) {
	t.Helper()
	SkipIfShort(t)
	ctx := context.Background()

	net, err := network.New(ctx)
	if err != nil {
		t.Fatalf("create network: %v", err)
	}
	t.Cleanup(func() { _ = net.Remove(context.Background()) })

	kc, err := tckafka.Run(ctx, "confluentinc/confluent-local:7.6.1",
		network.WithNetwork([]string{"kafka"}, net),
	)
	if err != nil {
		t.Fatalf("start kafka: %v", err)
	}
	t.Cleanup(func() { _ = kc.Terminate(context.Background()) })

	brokers, err := kc.Brokers(ctx)
	if err != nil {
		t.Fatalf("kafka brokers: %v", err)
	}
	return brokers, kc
}

// StartSchemaRegistry runs a Confluent Schema Registry container wired to the
// given Kafka container and returns its HTTP base URL (http://host:port).
func StartSchemaRegistry(t *testing.T, kafka testcontainers.Container) string {
	t.Helper()
	SkipIfShort(t)
	ctx := context.Background()

	networks, err := kafka.Networks(ctx)
	if err != nil || len(networks) == 0 {
		t.Fatalf("kafka networks: %v", err)
	}
	netName := networks[0]

	req := testcontainers.ContainerRequest{
		Image:        "confluentinc/cp-schema-registry:7.6.1",
		ExposedPorts: []string{"8081/tcp"},
		Networks:     []string{netName},
		NetworkAliases: map[string][]string{
			netName: {"schema-registry"},
		},
		Env: map[string]string{
			"SCHEMA_REGISTRY_HOST_NAME":                    "schema-registry",
			"SCHEMA_REGISTRY_KAFKASTORE_BOOTSTRAP_SERVERS": "kafka:9092",
			"SCHEMA_REGISTRY_LISTENERS":                    "http://0.0.0.0:8081",
		},
		WaitingFor: wait.ForHTTP("/subjects").WithPort("8081/tcp").WithStartupTimeout(90 * time.Second),
	}
	sr, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Fatalf("start schema registry: %v", err)
	}
	t.Cleanup(func() { _ = sr.Terminate(context.Background()) })

	host, err := sr.Host(ctx)
	if err != nil {
		t.Fatalf("schema registry host: %v", err)
	}
	port, err := sr.MappedPort(ctx, "8081")
	if err != nil {
		t.Fatalf("schema registry port: %v", err)
	}
	return fmt.Sprintf("http://%s:%s", host, port.Port())
}

// StartRedis runs a Redis 7 container and returns its address host:port.
func StartRedis(t *testing.T) string {
	t.Helper()
	SkipIfShort(t)
	ctx := context.Background()

	req := testcontainers.ContainerRequest{
		Image:        "redis:7-alpine",
		ExposedPorts: []string{"6379/tcp"},
		WaitingFor:   wait.ForLog("Ready to accept connections").WithStartupTimeout(30 * time.Second),
	}
	rc, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Fatalf("start redis: %v", err)
	}
	t.Cleanup(func() { _ = rc.Terminate(context.Background()) })

	host, _ := rc.Host(ctx)
	port, _ := rc.MappedPort(ctx, "6379")
	return fmt.Sprintf("%s:%s", host, port.Port())
}

// StartMinio runs a MinIO container and returns endpoint, access key and
// secret key.
func StartMinio(t *testing.T) (endpoint, accessKey, secretKey string) {
	t.Helper()
	SkipIfShort(t)
	ctx := context.Background()

	req := testcontainers.ContainerRequest{
		Image:        "minio/minio:latest",
		ExposedPorts: []string{"9000/tcp"},
		Env: map[string]string{
			"MINIO_ROOT_USER":     "aesminio",
			"MINIO_ROOT_PASSWORD": "aesminio123",
		},
		Cmd:        []string{"server", "/data"},
		WaitingFor: wait.ForHTTP("/minio/health/ready").WithPort("9000/tcp").WithStartupTimeout(60 * time.Second),
	}
	mc, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Fatalf("start minio: %v", err)
	}
	t.Cleanup(func() { _ = mc.Terminate(context.Background()) })

	host, _ := mc.Host(ctx)
	port, _ := mc.MappedPort(ctx, "9000")
	return fmt.Sprintf("%s:%s", host, port.Port()), "aesminio", "aesminio123"
}

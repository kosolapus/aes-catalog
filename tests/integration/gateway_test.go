package integration

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	repositoryv1 "github.com/aes-platform/aes/gen/repository/v1"
	"github.com/aes-platform/aes/internal/gateway"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/kafka"
	"github.com/aes-platform/aes/pkg/testutil"
)

// setupGatewayStack: PG + repository store + repo gRPC (bufconn) + MCP handler.
func setupGatewayStack(t *testing.T, tracer gateway.Tracer) (http.Handler, *repository.Store) {
	t.Helper()
	dsn := testutil.StartPostgres(t)

	src, _ := iofs.New(migrations.FS, ".")
	m, err := migrate.NewWithSourceInstance("iofs", src, dsn)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Up(); err != nil {
		t.Fatal(err)
	}
	m.Close()

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	store := repository.NewStore(db)

	lis := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	repositoryv1.RegisterRepositoryServiceServer(server, repository.NewGRPCServer(store))
	go server.Serve(lis)
	t.Cleanup(server.Stop)

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	client := repositoryv1.NewRepositoryServiceClient(conn)

	executor := gateway.NewBuiltinExecutor()
	executor.Register("echo", func(_ context.Context, args map[string]any) (map[string]any, error) {
		return map[string]any{"echo": args}, nil
	})

	mcp := gateway.NewMCPHandler(
		gateway.NewRepoToolSource(client),
		executor,
		gateway.NewRepoResourceSource(client),
		tracer,
		nil,
	)
	auth := gateway.NewAuth(map[string]gateway.Role{"test-key": gateway.RoleAgent})
	mux := http.NewServeMux()
	mux.Handle("/mcp", auth.Middleware(gateway.RoleAgent, mcp))
	return mux, store
}

func mcpCall(t *testing.T, h http.Handler, body string) map[string]any {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer test-key")
	req.Header.Set("Mcp-Session-Id", "sess-e2e")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	return resp
}

// TestIntegrationMCPEndToEnd covers E03-AC-1/2 and E03-F04-T02:
// seed artifact -> tools/list exposes it, tools/call works, resources readable.
func TestIntegrationMCPEndToEnd(t *testing.T) {
	h, store := setupGatewayStack(t, nil)
	ctx := context.Background()

	// Seed one approved artifact (static tool).
	seeded, err := store.Upsert(ctx, repository.Artifact{
		Name:        "http_get",
		Description: "HTTP GET request",
		Type:        repository.TypeSkill,
		Status:      repository.StatusDraft,
		Content:     map[string]any{"kind": "builtin"},
		ParametersSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"url": map[string]any{"type": "string"},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	// draft -> verified -> approved (ADR-008 path)
	if err := store.UpdateStatus(ctx, seeded.ID, repository.StatusVerified); err != nil {
		t.Fatal(err)
	}
	if err := store.UpdateStatus(ctx, seeded.ID, repository.StatusApproved); err != nil {
		t.Fatal(err)
	}

	// tools/list returns the approved artifact
	resp := mcpCall(t, h, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	tools := resp["result"].(map[string]any)["tools"].([]any)
	if len(tools) != 1 {
		t.Fatalf("tools = %d, want 1", len(tools))
	}
	if tools[0].(map[string]any)["name"] != "http_get" {
		t.Errorf("tool name = %v", tools[0])
	}

	// tools/call on builtin echo
	resp = mcpCall(t, h, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"echo","arguments":{"x":1}}}`)
	result := resp["result"].(map[string]any)
	if result["isError"] == true {
		t.Errorf("echo failed: %v", result)
	}

	// resources/list + resources/read
	resp = mcpCall(t, h, `{"jsonrpc":"2.0","id":3,"method":"resources/list"}`)
	resources := resp["result"].(map[string]any)["resources"].([]any)
	if len(resources) != 1 {
		t.Fatalf("resources = %d, want 1", len(resources))
	}
	uri := resources[0].(map[string]any)["uri"].(string)

	resp = mcpCall(t, h, `{"jsonrpc":"2.0","id":4,"method":"resources/read","params":{"uri":"`+uri+`"}}`)
	contents := resp["result"].(map[string]any)["contents"].([]any)
	if len(contents) != 1 {
		t.Fatalf("contents = %d, want 1", len(contents))
	}
	text := contents[0].(map[string]any)["text"].(string)
	if text == "" {
		t.Error("resource text empty")
	}
}

// TestIntegrationTraceEventPublish covers E03-AC-3: tools/call publishes a
// TraceEvent to agent.trace.completed through a real broker.
func TestIntegrationTraceEventPublish(t *testing.T) {
	brokers := testutil.StartKafka(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	if err := kafka.EnsureTopics(ctx, brokers, kafka.TopicAgentTraceCompleted); err != nil {
		t.Fatal(err)
	}

	producer, err := kafka.NewProducer(brokers)
	if err != nil {
		t.Fatal(err)
	}
	defer producer.Close()
	tracePub := gateway.NewTracePublisher(producer, nil)

	h, _ := setupGatewayStack(t, tracePub)

	mcpCall(t, h, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"echo","arguments":{"email":"a@b.co"}}}`)
	tracePub.Flush()

	consumer, err := kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: brokers,
		GroupID: "trace-verify",
		Topics:  []string{kafka.TopicAgentTraceCompleted},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer consumer.Close()

	received := make(chan *eventsv1.TraceEvent, 1)
	runCtx, stop := context.WithCancel(ctx)
	defer stop()
	go func() {
		_ = consumer.Run(runCtx, func(ctx context.Context, topic string, key, value []byte) error {
			var ev eventsv1.TraceEvent
			if err := kafka.Decode(value, &ev); err != nil {
				return err
			}
			select {
			case received <- &ev:
			default:
			}
			return nil
		})
	}()

	select {
	case ev := <-received:
		if ev.ToolName != "echo" || ev.SessionId != "sess-e2e" {
			t.Errorf("event = %+v", ev)
		}
		if ev.InputParams.AsMap()["email"] == "a@b.co" {
			t.Error("PII not scrubbed in published event")
		}
	case <-ctx.Done():
		t.Fatal("timed out waiting for trace event")
	}
}

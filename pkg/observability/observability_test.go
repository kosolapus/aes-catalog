package observability

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func freePortAddr(t *testing.T) string {
	t.Helper()
	return "127.0.0.1:0"
}

func TestInitAndShutdown(t *testing.T) {
	obs, err := Init(Config{ServiceName: "aes-test", HTTPAddr: freePortAddr(t)})
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer func() {
		if err := obs.Shutdown(context.Background()); err != nil {
			t.Errorf("Shutdown: %v", err)
		}
	}()

	if obs.Tracer("test") == nil {
		t.Error("Tracer() = nil")
	}
	if obs.Registry() == nil {
		t.Error("Registry() = nil")
	}
}

func TestHealthEndpoints(t *testing.T) {
	obs, err := Init(Config{ServiceName: "aes-test", HTTPAddr: freePortAddr(t)})
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer obs.Shutdown(context.Background())

	base := fmt.Sprintf("http://%s", obs.Addr())

	resp, err := http.Get(base + "/healthz")
	if err != nil {
		t.Fatalf("GET /healthz: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("/healthz = %d, want 200", resp.StatusCode)
	}
}

func TestReadinessReflectsChecks(t *testing.T) {
	obs, err := Init(Config{ServiceName: "aes-test", HTTPAddr: freePortAddr(t)})
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer obs.Shutdown(context.Background())

	ready := false
	obs.AddReadinessCheck("dep", func(ctx context.Context) error {
		if ready {
			return nil
		}
		return fmt.Errorf("not ready")
	})

	base := fmt.Sprintf("http://%s", obs.Addr())

	resp, _ := http.Get(base + "/readyz")
	resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("/readyz = %d, want 503 while dep not ready", resp.StatusCode)
	}

	ready = true
	resp, _ = http.Get(base + "/readyz")
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("/readyz = %d, want 200 when dep ready", resp.StatusCode)
	}
}

func TestMetricsEndpointServesPrometheus(t *testing.T) {
	obs, err := Init(Config{ServiceName: "aes-test", HTTPAddr: freePortAddr(t)})
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer obs.Shutdown(context.Background())

	c := obs.NewCounter("aes_test_events_total", "test counter")
	c.Inc()

	base := fmt.Sprintf("http://%s", obs.Addr())
	resp, err := http.Get(base + "/metrics")
	if err != nil {
		t.Fatalf("GET /metrics: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("/metrics = %d, want 200", resp.StatusCode)
	}
	if !strings.Contains(string(body), "aes_test_events_total 1") {
		t.Errorf("/metrics missing counter, body:\n%s", body)
	}
}

func TestShutdownStopsServer(t *testing.T) {
	obs, err := Init(Config{ServiceName: "aes-test", HTTPAddr: freePortAddr(t)})
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	addr := obs.Addr()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := obs.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}

	_, err = http.Get(fmt.Sprintf("http://%s/healthz", addr))
	if err == nil {
		t.Error("server still responding after Shutdown")
	}
}

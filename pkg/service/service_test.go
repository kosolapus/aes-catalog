package service

import (
	"context"
	"fmt"
	"net/http"
	"syscall"
	"testing"
	"time"
)

func TestRunStartsAndServesHealth(t *testing.T) {
	svc := New(Options{Name: "aes-test", HTTPAddr: "127.0.0.1:0"})

	errCh := make(chan error, 1)
	go func() { errCh <- svc.Run(context.Background()) }()

	waitReady(t, svc)

	resp, err := http.Get(fmt.Sprintf("http://%s/healthz", svc.Addr()))
	if err != nil {
		t.Fatalf("GET /healthz: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("/healthz = %d, want 200", resp.StatusCode)
	}

	svc.Stop()
	select {
	case err := <-errCh:
		if err != nil {
			t.Errorf("Run returned %v, want nil on graceful stop", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after Stop")
	}
}

func TestGracefulShutdownOnSignal(t *testing.T) {
	svc := New(Options{Name: "aes-test", HTTPAddr: "127.0.0.1:0"})

	errCh := make(chan error, 1)
	go func() { errCh <- svc.Run(context.Background()) }()
	waitReady(t, svc)

	// Simulate SIGTERM delivered to the process group of this test binary.
	if err := syscall.Kill(syscall.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}

	select {
	case err := <-errCh:
		if err != nil {
			t.Errorf("Run returned %v, want nil on SIGTERM", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after SIGTERM")
	}
}

func TestOnShutdownHooksRun(t *testing.T) {
	svc := New(Options{Name: "aes-test", HTTPAddr: "127.0.0.1:0"})

	hookRan := make(chan struct{})
	svc.OnShutdown(func(ctx context.Context) error {
		close(hookRan)
		return nil
	})

	go svc.Run(context.Background())
	waitReady(t, svc)
	svc.Stop()

	select {
	case <-hookRan:
	case <-time.After(5 * time.Second):
		t.Fatal("shutdown hook did not run")
	}
}

func waitReady(t *testing.T, svc *Service) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if svc.Addr() != "" {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("service did not start")
}

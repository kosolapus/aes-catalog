package grpc

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/aes-platform/aes/pkg/logging"
)

func testInvoke(t *testing.T, interceptor grpc.UnaryServerInterceptor, handler grpc.UnaryHandler) (any, error) {
	t.Helper()
	info := &grpc.UnaryServerInfo{FullMethod: "/test.Service/Method"}
	return interceptor(context.Background(), "req", info, handler)
}

func TestRecoveryMiddlewareConvertsPanic(t *testing.T) {
	var buf bytes.Buffer
	log := logging.NewWithWriter(&buf, "info", "test")

	_, err := testInvoke(t, RecoveryInterceptor(log), func(ctx context.Context, req any) (any, error) {
		panic("boom")
	})

	if err == nil {
		t.Fatal("want error after panic, got nil")
	}
	if status.Code(err) != codes.Internal {
		t.Errorf("code = %v, want Internal", status.Code(err))
	}
	if !strings.Contains(buf.String(), "boom") {
		t.Errorf("panic not logged: %s", buf.String())
	}
}

func TestRecoveryMiddlewarePassesThrough(t *testing.T) {
	log := logging.NewWithWriter(&bytes.Buffer{}, "info", "test")

	resp, err := testInvoke(t, RecoveryInterceptor(log), func(ctx context.Context, req any) (any, error) {
		return "ok", nil
	})
	if err != nil || resp != "ok" {
		t.Errorf("got (%v, %v), want (ok, nil)", resp, err)
	}
}

func TestLoggingMiddlewareLogsMethodAndError(t *testing.T) {
	var buf bytes.Buffer
	log := logging.NewWithWriter(&buf, "info", "test")

	wantErr := status.Error(codes.NotFound, "missing")
	_, err := testInvoke(t, LoggingInterceptor(log), func(ctx context.Context, req any) (any, error) {
		return nil, wantErr
	})

	if !errors.Is(err, wantErr) {
		t.Fatalf("error not propagated: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "/test.Service/Method") {
		t.Errorf("method not logged: %s", out)
	}
	if !strings.Contains(out, "NotFound") {
		t.Errorf("error code not logged: %s", out)
	}
}

func TestMetricsMiddlewareCounts(t *testing.T) {
	reg := prometheus.NewRegistry()
	interceptor := MetricsInterceptor(reg)

	_, _ = testInvoke(t, interceptor, func(ctx context.Context, req any) (any, error) {
		return "ok", nil
	})
	_, _ = testInvoke(t, interceptor, func(ctx context.Context, req any) (any, error) {
		return nil, status.Error(codes.Internal, "fail")
	})

	mfs, err := reg.Gather()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, mf := range mfs {
		if mf.GetName() == "aes_grpc_requests_total" {
			found = true
			total := 0.0
			for _, m := range mf.GetMetric() {
				total += m.GetCounter().GetValue()
			}
			if total != 2 {
				t.Errorf("requests_total = %v, want 2", total)
			}
		}
	}
	if !found {
		t.Error("aes_grpc_requests_total not registered")
	}
}

func TestCorrelationIDPropagation(t *testing.T) {
	interceptor := CorrelationInterceptor()
	md := metadata.New(map[string]string{correlationHeader: "sess-42"})
	ctx := metadata.NewIncomingContext(context.Background(), md)

	var gotID string
	info := &grpc.UnaryServerInfo{FullMethod: "/test.Service/Method"}
	_, err := interceptor(ctx, "req", info, func(ctx context.Context, req any) (any, error) {
		gotID, _ = logging.TraceID(ctx)
		return "ok", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if gotID != "sess-42" {
		t.Errorf("trace id in handler ctx = %q, want sess-42", gotID)
	}
}

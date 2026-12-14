package grpc

import (
	"context"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// flakyInvoker fails n times, then succeeds.
type flakyInvoker struct {
	failures int
	code     codes.Code
	calls    int
}

func (f *flakyInvoker) invoke(context.Context, string, any, any, *grpc.ClientConn, ...grpc.CallOption) error {
	f.calls++
	if f.calls <= f.failures {
		return status.Error(f.code, "transient")
	}
	return nil
}

func TestRetryRecoversFromTransientFailure(t *testing.T) {
	inv := &flakyInvoker{failures: 2, code: codes.Unavailable}
	interceptor := RetryInterceptor(RetryConfig{MaxAttempts: 3, BaseBackoff: time.Millisecond})

	err := interceptor(context.Background(), "/svc/Method", nil, nil, nil, inv.invoke)
	if err != nil {
		t.Fatalf("call failed after retries: %v", err)
	}
	if inv.calls != 3 {
		t.Errorf("calls = %d, want 3", inv.calls)
	}
}

func TestRetryGivesUpAfterMaxAttempts(t *testing.T) {
	inv := &flakyInvoker{failures: 100, code: codes.Unavailable}
	interceptor := RetryInterceptor(RetryConfig{MaxAttempts: 3, BaseBackoff: time.Millisecond})

	err := interceptor(context.Background(), "/svc/Method", nil, nil, nil, inv.invoke)
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("err = %v, want Unavailable", err)
	}
	if inv.calls != 3 {
		t.Errorf("calls = %d, want 3", inv.calls)
	}
}

func TestRetrySkipsBusinessErrors(t *testing.T) {
	inv := &flakyInvoker{failures: 100, code: codes.NotFound}
	interceptor := RetryInterceptor(RetryConfig{MaxAttempts: 3, BaseBackoff: time.Millisecond})

	err := interceptor(context.Background(), "/svc/Method", nil, nil, nil, inv.invoke)
	if status.Code(err) != codes.NotFound {
		t.Fatalf("err = %v, want NotFound", err)
	}
	if inv.calls != 1 {
		t.Errorf("calls = %d, want 1 (no retry on business errors)", inv.calls)
	}
}

func TestRetryRespectsContextCancellation(t *testing.T) {
	inv := &flakyInvoker{failures: 100, code: codes.Unavailable}
	interceptor := RetryInterceptor(RetryConfig{MaxAttempts: 10, BaseBackoff: 50 * time.Millisecond})

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	err := interceptor(ctx, "/svc/Method", nil, nil, nil, inv.invoke)
	if err == nil {
		t.Fatal("expected error after context cancellation")
	}
}

func TestBreakerOpensAfterConsecutiveFailures(t *testing.T) {
	inv := &flakyInvoker{failures: 1000, code: codes.Unavailable}
	interceptor := BreakerInterceptor("test-upstream")

	ctx := context.Background()
	for i := 0; i < 5; i++ {
		_ = interceptor(ctx, "/svc/Method", nil, nil, nil, inv.invoke)
	}
	callsBefore := inv.calls

	// Circuit is open: invoker is not reached, calls fail fast.
	err := interceptor(ctx, "/svc/Method", nil, nil, nil, inv.invoke)
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("err = %v, want Unavailable from open circuit", err)
	}
	if inv.calls != callsBefore {
		t.Errorf("invoker reached %d times while circuit open", inv.calls-callsBefore)
	}
}

func TestBreakerIgnoresBusinessErrors(t *testing.T) {
	inv := &flakyInvoker{failures: 1000, code: codes.NotFound}
	interceptor := BreakerInterceptor("test-upstream-2")

	ctx := context.Background()
	for i := 0; i < 10; i++ {
		_ = interceptor(ctx, "/svc/Method", nil, nil, nil, inv.invoke)
	}
	// NotFound never trips the breaker: every call reaches the invoker.
	if inv.calls != 10 {
		t.Errorf("calls = %d, want 10 (breaker must not trip on NotFound)", inv.calls)
	}
}

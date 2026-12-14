package grpc

import (
	"context"
	"time"

	"github.com/sony/gobreaker/v2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RetryConfig tunes the client retry interceptor (TRS §11).
type RetryConfig struct {
	// MaxAttempts is the total number of tries (initial + retries).
	MaxAttempts int
	// BaseBackoff doubles per attempt: base, 2*base, 4*base, ...
	BaseBackoff time.Duration
}

// DefaultRetryConfig retries twice with 100ms exponential backoff.
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{MaxAttempts: 3, BaseBackoff: 100 * time.Millisecond}
}

// retryable status codes: transient transport/server conditions only.
// Business errors (NotFound, InvalidArgument, ...) never retry.
func retryable(err error) bool {
	switch status.Code(err) {
	case codes.Unavailable, codes.ResourceExhausted, codes.Aborted, codes.DeadlineExceeded:
		return true
	default:
		return false
	}
}

// RetryInterceptor retries transient failures with exponential backoff.
func RetryInterceptor(cfg RetryConfig) grpc.UnaryClientInterceptor {
	if cfg.MaxAttempts <= 0 {
		cfg.MaxAttempts = 3
	}
	if cfg.BaseBackoff <= 0 {
		cfg.BaseBackoff = 100 * time.Millisecond
	}
	return func(ctx context.Context, method string, req, reply any,
		cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		var err error
		backoff := cfg.BaseBackoff
		for attempt := 0; attempt < cfg.MaxAttempts; attempt++ {
			if attempt > 0 {
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(backoff):
				}
				backoff *= 2
			}
			err = invoker(ctx, method, req, reply, cc, opts...)
			if err == nil || !retryable(err) {
				return err
			}
		}
		return err
	}
}

// BreakerInterceptor wraps calls in a gobreaker circuit breaker (TRS §11):
// after consecutive failures the circuit opens and calls fail fast,
// protecting a struggling upstream from the retry storm.
func BreakerInterceptor(name string) grpc.UnaryClientInterceptor {
	cb := gobreaker.NewCircuitBreaker[any](gobreaker.Settings{
		Name:    name,
		Timeout: 10 * time.Second, // open -> half-open probe interval
		ReadyToTrip: func(c gobreaker.Counts) bool {
			return c.ConsecutiveFailures >= 5
		},
		IsSuccessful: func(err error) bool {
			// Only transient infrastructure failures trip the breaker.
			return err == nil || !retryable(err)
		},
	})
	return func(ctx context.Context, method string, req, reply any,
		cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		_, err := cb.Execute(func() (any, error) {
			return nil, invoker(ctx, method, req, reply, cc, opts...)
		})
		if err == gobreaker.ErrOpenState || err == gobreaker.ErrTooManyRequests {
			return status.Error(codes.Unavailable, "circuit breaker open: "+name)
		}
		return err
	}
}

// ClientOptions returns dial options with the standard resilience chain:
// circuit breaker outside, retry inside (a broken circuit is not retried).
func ClientOptions(breakerName string, retry RetryConfig) []grpc.DialOption {
	return []grpc.DialOption{
		grpc.WithChainUnaryInterceptor(
			BreakerInterceptor(breakerName),
			RetryInterceptor(retry),
		),
	}
}

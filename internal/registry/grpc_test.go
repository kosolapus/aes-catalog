package registry

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	registryv1 "github.com/aes-platform/aes/gen/registry/v1"
)

type stubSyncer struct {
	syncFn func(ctx context.Context, id string) (ToolSource, int, error)
}

func (s stubSyncer) Sync(ctx context.Context, id string) (ToolSource, int, error) {
	return s.syncFn(ctx, id)
}

func (s stubSyncer) HealthCheck(context.Context, string) error {
	return nil
}

func TestSyncToolSource_ReturnsFailedPrecondition(t *testing.T) {
	srv := NewGRPCServer(nil, stubSyncer{
		syncFn: func(_ context.Context, id string) (ToolSource, int, error) {
			return ToolSource{
				ID:        id,
				Status:    registryv1.ToolSourceStatus_TOOL_SOURCE_STATUS_ERROR,
				LastError: "initialize: mcp rpc: Not Acceptable",
			}, 0, errors.New("initialize: mcp rpc: Not Acceptable")
		},
	}, nil, nil)

	_, err := srv.SyncToolSource(context.Background(), &registryv1.SyncToolSourceRequest{Id: "src-1"})
	if err == nil {
		t.Fatal("expected error")
	}
	st, ok := status.FromError(err)
	if !ok {
		t.Fatalf("not a gRPC status: %v", err)
	}
	if st.Code() != codes.FailedPrecondition {
		t.Fatalf("code = %v, want FailedPrecondition", st.Code())
	}
	if st.Code() == codes.Internal {
		t.Fatal("must not map provider errors to Internal(13)")
	}
}

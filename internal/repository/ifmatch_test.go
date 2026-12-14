package repository

import (
	"context"
	"testing"

	"google.golang.org/grpc/metadata"
)

func TestIfMatchResolution(t *testing.T) {
	if got := ifMatch(context.Background(), `W/"abc"`); got != "abc" {
		t.Fatalf("field = %q", got)
	}
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("grpcgateway-if-match", `"hdr"`))
	if got := ifMatch(ctx, ""); got != "hdr" {
		t.Fatalf("header = %q", got)
	}
	if got := ifMatch(ctx, "field-wins"); got != "field-wins" {
		t.Fatalf("precedence = %q", got)
	}
	if got := ifMatch(context.Background(), "*"); got != "" {
		t.Fatalf("wildcard = %q", got)
	}
}

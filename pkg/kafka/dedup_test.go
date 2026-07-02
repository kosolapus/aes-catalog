package kafka

import (
	"context"
	"testing"
	"time"
)

func TestMemoryDeduperFirstSeen(t *testing.T) {
	d := NewMemoryDeduper(time.Minute)
	ctx := context.Background()

	dup, err := d.Seen(ctx, "ev-1")
	if err != nil {
		t.Fatal(err)
	}
	if dup {
		t.Error("first occurrence reported as duplicate")
	}
}

func TestMemoryDeduperDetectsDuplicate(t *testing.T) {
	d := NewMemoryDeduper(time.Minute)
	ctx := context.Background()

	_, _ = d.Seen(ctx, "ev-1")
	dup, err := d.Seen(ctx, "ev-1")
	if err != nil {
		t.Fatal(err)
	}
	if !dup {
		t.Error("second occurrence not reported as duplicate")
	}
}

func TestMemoryDeduperTTLExpiry(t *testing.T) {
	d := NewMemoryDeduper(10 * time.Millisecond)
	ctx := context.Background()

	_, _ = d.Seen(ctx, "ev-1")
	time.Sleep(20 * time.Millisecond)

	dup, _ := d.Seen(ctx, "ev-1")
	if dup {
		t.Error("expired entry still reported as duplicate")
	}
}

func TestMemoryDeduperDistinctIDs(t *testing.T) {
	d := NewMemoryDeduper(time.Minute)
	ctx := context.Background()

	_, _ = d.Seen(ctx, "ev-1")
	dup, _ := d.Seen(ctx, "ev-2")
	if dup {
		t.Error("distinct id reported as duplicate")
	}
}

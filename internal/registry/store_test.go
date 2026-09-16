package registry

import (
	"testing"
	"time"

	registryv1 "github.com/aes-platform/aes/gen/registry/v1"
)

func TestReconcilableSource(t *testing.T) {
	now := time.Now()
	past := now.Add(-5 * time.Minute)
	recent := now.Add(-30 * time.Second)
	retry := 2 * time.Minute

	cases := []struct {
		name string
		src  ToolSource
		want bool
	}{
		{
			name: "active",
			src:  ToolSource{Status: registryv1.ToolSourceStatus_TOOL_SOURCE_STATUS_ACTIVE},
			want: true,
		},
		{
			name: "disabled",
			src:  ToolSource{Status: registryv1.ToolSourceStatus_TOOL_SOURCE_STATUS_DISABLED},
			want: false,
		},
		{
			name: "error after retry window",
			src:  ToolSource{Status: registryv1.ToolSourceStatus_TOOL_SOURCE_STATUS_ERROR, LastSyncAt: &past},
			want: true,
		},
		{
			name: "error within retry window",
			src:  ToolSource{Status: registryv1.ToolSourceStatus_TOOL_SOURCE_STATUS_ERROR, LastSyncAt: &recent},
			want: false,
		},
		{
			name: "error never synced",
			src:  ToolSource{Status: registryv1.ToolSourceStatus_TOOL_SOURCE_STATUS_ERROR},
			want: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := reconcilableSource(tc.src, retry, now); got != tc.want {
				t.Fatalf("reconcilableSource() = %v, want %v", got, tc.want)
			}
		})
	}
}

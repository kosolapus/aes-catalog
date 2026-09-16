package federation

import (
	"context"
	"testing"

	registryv1 "github.com/aes-platform/aes/gen/registry/v1"
)

func TestNamespacedName(t *testing.T) {
	got := NamespacedName("src-1", "fetch")
	if got != "src-1__fetch" {
		t.Fatalf("got %q", got)
	}
	id, name, ok := ParseNamespacedName(got)
	if !ok || id != "src-1" || name != "fetch" {
		t.Fatalf("parse failed: %v %q %q", ok, id, name)
	}
}

func TestBuiltinProvider(t *testing.T) {
	p := NewBuiltinProvider(func(ctx context.Context, name string, args map[string]any) (map[string]any, error) {
		return map[string]any{"tool": name}, nil
	})
	src := Source{
		Kind:   registryv1.ToolSourceKind_TOOL_SOURCE_KIND_BUILTIN,
		Config: map[string]any{"tools": []any{"echo"}},
	}
	tools, err := p.ListTools(context.Background(), src)
	if err != nil {
		t.Fatal(err)
	}
	if len(tools) != 1 || tools[0].Name != "echo" {
		t.Fatalf("tools: %+v", tools)
	}
	out, err := p.CallTool(context.Background(), src, "echo", map[string]any{"x": 1})
	if err != nil {
		t.Fatal(err)
	}
	if out["tool"] != "echo" {
		t.Fatalf("out: %+v", out)
	}
}

func TestFactoryUnknownKind(t *testing.T) {
	f := NewFactory()
	_, err := f.ListTools(context.Background(), Source{Kind: registryv1.ToolSourceKind_TOOL_SOURCE_KIND_UNSPECIFIED})
	if err == nil {
		t.Fatal("expected error")
	}
}

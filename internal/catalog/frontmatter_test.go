package catalog_test

import (
	"strings"
	"testing"

	"github.com/aes-platform/aes/internal/catalog"
)

func TestSplitFrontMatter_Zero(t *testing.T) {
	fields, body, ok := catalog.SplitFrontMatter("# Title\n\nbody")
	if ok || fields != nil || body != "# Title\n\nbody" {
		t.Fatalf("got ok=%v fields=%v body=%q", ok, fields, body)
	}
	if _, _, ok := catalog.SplitFrontMatter("---\nname: x\nno closing"); ok {
		t.Fatal("unterminated block accepted")
	}
}

func TestSplitFrontMatter_OrderFoldedAndLists(t *testing.T) {
	src := "---\nname: sdlc-devops\ndescription: >-\n  DevOps SDLC: ветки,\n  push и PR\nglobs:\n  - \"**/*.go\"\n  - docs/**\nalwaysApply: false\n---\n\n# Body\n"
	fields, body, ok := catalog.SplitFrontMatter(src)
	if !ok {
		t.Fatal("front matter not detected")
	}
	if len(fields) != 4 || fields[0].Key != "name" || fields[3].Key != "alwaysApply" {
		t.Fatalf("fields = %+v", fields)
	}
	if d, _ := catalog.GetField(fields, "description"); d != "DevOps SDLC: ветки, push и PR" {
		t.Fatalf("description = %q", d)
	}
	if g, _ := catalog.GetField(fields, "globs"); g != "**/*.go,docs/**" {
		t.Fatalf("globs = %q", g)
	}
	if body != "# Body\n" {
		t.Fatalf("body = %q", body)
	}
}

func TestJoinFrontMatter_RoundTripsSpecialValues(t *testing.T) {
	fields := []catalog.FrontMatterField{
		{Key: "name", Value: "a"},
		{Key: "description", Value: "Use when: creating PRs. Not #review"},
		{Key: "multi", Value: "line one\nline two"},
		{Key: "empty", Value: ""},
	}
	text := catalog.JoinFrontMatter(fields, "body\n")
	back, body, ok := catalog.SplitFrontMatter(text)
	if !ok || body != "body\n" {
		t.Fatalf("round trip failed: ok=%v body=%q text=\n%s", ok, body, text)
	}
	for _, f := range fields {
		if v, _ := catalog.GetField(back, f.Key); v != f.Value {
			t.Fatalf("%s = %q, want %q (text:\n%s)", f.Key, v, f.Value, text)
		}
	}
	if !strings.HasPrefix(text, "---\nname: a\n") {
		t.Fatalf("order lost:\n%s", text)
	}
}

func TestPluginName(t *testing.T) {
	cases := map[string]string{
		"pkg.sdlc.roles": "pkg.sdlc.roles",
		"Shift DSC__x":   "shift-dsc-x",
		"--weird--":      "weird",
		"":               "unnamed",
	}
	for in, want := range cases {
		if got := catalog.PluginName(in); got != want || !catalog.ValidPluginName(got) {
			t.Fatalf("PluginName(%q) = %q, want %q", in, got, want)
		}
	}
}

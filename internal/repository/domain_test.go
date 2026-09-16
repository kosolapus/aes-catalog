package repository

import (
	"testing"
)

func TestStatusTransitions(t *testing.T) {
	// Catalog lifecycle: review/archive + legacy experimental→verified→approved.
	allowed := []struct{ from, to Status }{
		{StatusDraft, StatusExperimental},
		{StatusDraft, StatusVerified},
		{StatusDraft, StatusInReview},
		{StatusDraft, StatusRejected},
		{StatusDraft, StatusDeprecated},
		{StatusInReview, StatusApproved},
		{StatusInReview, StatusRejected},
		{StatusExperimental, StatusVerified},
		{StatusExperimental, StatusDeprecated},
		{StatusVerified, StatusApproved},
		{StatusVerified, StatusRejected},
		{StatusApproved, StatusDeprecated},
		{StatusApproved, StatusArchived},
	}
	for _, tr := range allowed {
		if !CanTransition(tr.from, tr.to) {
			t.Errorf("transition %s -> %s should be allowed", tr.from, tr.to)
		}
	}

	forbidden := []struct{ from, to Status }{
		{StatusRejected, StatusApproved},   // terminal
		{StatusDeprecated, StatusApproved}, // terminal
		{StatusArchived, StatusApproved},   // terminal
		{StatusDraft, StatusApproved},      // must pass review or verification
		{StatusExperimental, StatusApproved},
		{StatusApproved, StatusDraft},
	}
	for _, tr := range forbidden {
		if CanTransition(tr.from, tr.to) {
			t.Errorf("transition %s -> %s should be forbidden", tr.from, tr.to)
		}
	}
}

func TestContentHashDeterministic(t *testing.T) {
	content := map[string]any{"steps": []any{"a", "b"}, "name": "x"}
	h1 := ContentHash(content)
	h2 := ContentHash(map[string]any{"name": "x", "steps": []any{"a", "b"}}) // key order differs

	if h1 != h2 {
		t.Errorf("hash not canonical: %s != %s", h1, h2)
	}
	if len(h1) != 64 {
		t.Errorf("hash length = %d, want 64 (sha256 hex)", len(h1))
	}
}

func TestContentHashChanges(t *testing.T) {
	h1 := ContentHash(map[string]any{"v": 1.0})
	h2 := ContentHash(map[string]any{"v": 2.0})
	if h1 == h2 {
		t.Error("different content produced same hash")
	}
}

func TestArtifactValidation(t *testing.T) {
	valid := Artifact{
		Name:   "fetch-skill",
		Type:   TypeSkill,
		Status: StatusDraft,
	}
	if err := valid.Validate(); err != nil {
		t.Errorf("valid artifact rejected: %v", err)
	}

	if err := (Artifact{Type: TypeSkill, Status: StatusDraft}).Validate(); err == nil {
		t.Error("empty name accepted")
	}
	if err := (Artifact{Name: "x", Type: Type("bad"), Status: StatusDraft}).Validate(); err == nil {
		t.Error("invalid type accepted")
	}
	if err := (Artifact{Name: "x", Type: TypeSkill, Status: Status("bad")}).Validate(); err == nil {
		t.Error("invalid status accepted")
	}
}

func TestSemverNext(t *testing.T) {
	tests := []struct {
		current string
		bump    Bump
		want    string
	}{
		{"0.1.0", BumpPatch, "0.1.1"},
		{"0.1.0", BumpMinor, "0.2.0"},
		{"0.1.9", BumpMajor, "1.0.0"},
		{"1.2.3", BumpMinor, "1.3.0"},
	}
	for _, tt := range tests {
		got, err := NextVersion(tt.current, tt.bump)
		if err != nil {
			t.Errorf("NextVersion(%s, %v): %v", tt.current, tt.bump, err)
			continue
		}
		if got != tt.want {
			t.Errorf("NextVersion(%s, %v) = %s, want %s", tt.current, tt.bump, got, tt.want)
		}
	}

	if _, err := NextVersion("not-semver", BumpPatch); err == nil {
		t.Error("invalid semver accepted")
	}
}

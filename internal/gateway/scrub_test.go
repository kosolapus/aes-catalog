package gateway

import "testing"

func TestScrubEmail(t *testing.T) {
	in := "contact john.doe+test@example.com for details"
	out := ScrubPII(in)
	if out == in {
		t.Error("email not scrubbed")
	}
	if want := "contact [EMAIL] for details"; out != want {
		t.Errorf("got %q, want %q", out, want)
	}
}

func TestScrubPhone(t *testing.T) {
	cases := []string{
		"call +1-555-123-4567 now",
		"call (555) 123-4567 now",
		"call 555-123-4567 now",
	}
	for _, in := range cases {
		out := ScrubPII(in)
		if out == in {
			t.Errorf("phone not scrubbed in %q", in)
		}
	}
}

func TestScrubSSN(t *testing.T) {
	out := ScrubPII("ssn: 123-45-6789")
	if out != "ssn: [SSN]" {
		t.Errorf("got %q", out)
	}
}

func TestScrubPreservesNonPII(t *testing.T) {
	in := "GET https://api.example.com/v1/items?page=2 returned 200 in 42ms"
	if out := ScrubPII(in); out != in {
		t.Errorf("non-PII modified: %q -> %q", in, out)
	}
}

func TestScrubMap(t *testing.T) {
	in := map[string]any{
		"note":   "email me at a@b.co",
		"nested": map[string]any{"phone": "555-123-4567"},
		"list":   []any{"ssn 123-45-6789", 42.0},
		"count":  7.0,
	}
	out := ScrubMap(in)

	if out["note"] != "email me at [EMAIL]" {
		t.Errorf("note = %q", out["note"])
	}
	nested := out["nested"].(map[string]any)
	if nested["phone"] == "555-123-4567" {
		t.Error("nested phone not scrubbed")
	}
	list := out["list"].([]any)
	if list[0] == "ssn 123-45-6789" {
		t.Error("list entry not scrubbed")
	}
	if list[1] != 42.0 || out["count"] != 7.0 {
		t.Error("non-string values modified")
	}
	// original untouched
	if in["note"] != "email me at a@b.co" {
		t.Error("input map mutated")
	}
}

package mcpserver

import "testing"

func TestRevisionNote(t *testing.T) {
	cases := []struct{ commented, delivered, want string }{
		{"", "abc", "[revision unknown]"},
		{"abcdef0123456789", "abcdef0123456789", "[@abcdef012345, this revision]"},
		{"abcdef0123456789", "abcdef01", "[@abcdef012345, this revision]"},
		{"0000000000000000", "abcdef0123456789", "[@000000000000, older revision]"},
	}
	for _, c := range cases {
		if got := revisionNote(c.commented, c.delivered); got != c.want {
			t.Errorf("revisionNote(%q,%q) = %q, want %q", c.commented, c.delivered, got, c.want)
		}
	}
}

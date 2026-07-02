// Package gateway implements the MCP Gateway (E03): JSON-RPC handler,
// API-key auth with RBAC, PII scrubbing and trace event publishing.
package gateway

import "regexp"

// ADR-010: regex-based PII scrubbing before events leave the gateway.
var (
	reEmail = regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)
	// SSN first: phone pattern would otherwise partially match 123-45-6789.
	reSSN   = regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`)
	rePhone = regexp.MustCompile(`(\+?\d{1,2}[\s\-.])?(\(\d{3}\)|\d{3})[\s\-.]\d{3}[\s\-.]\d{4}\b`)
)

// ScrubPII replaces e-mail, SSN and phone patterns with placeholders.
func ScrubPII(s string) string {
	s = reEmail.ReplaceAllString(s, "[EMAIL]")
	s = reSSN.ReplaceAllString(s, "[SSN]")
	s = rePhone.ReplaceAllString(s, "[PHONE]")
	return s
}

// ScrubMap returns a deep copy of m with every string value scrubbed.
func ScrubMap(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = scrubValue(v)
	}
	return out
}

func scrubValue(v any) any {
	switch t := v.(type) {
	case string:
		return ScrubPII(t)
	case map[string]any:
		return ScrubMap(t)
	case []any:
		out := make([]any, len(t))
		for i, e := range t {
			out[i] = scrubValue(e)
		}
		return out
	default:
		return v
	}
}

package export

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/aes-platform/aes/internal/catalog"
)

// ErrUnsupportedTarget is returned for export targets without an adapter.
var ErrUnsupportedTarget = errors.New("compat: unsupported")

// Compatibility describes whether a target can be rendered today.
type Compatibility struct {
	Target    string `json:"target"`
	Supported bool   `json:"supported"`
	// Compat is `supported` or `unsupported`, mirroring the export delta spec.
	Compat string `json:"compat"`
	Reason string `json:"reason,omitempty"`
}

// DefaultTarget is used when a caller does not name a target.
const DefaultTarget = TargetCursorPlugin

// knownTargets are the SOTA harnesses named in the pivot; only Cursor has
// adapters, the rest are declared unsupported instead of half-rendered.
var knownTargets = map[string]string{
	"claude":  "Claude Code adapter is out of scope for this change",
	"copilot": "GitHub Copilot adapter is out of scope for this change",
	"agents":  "AGENTS.md adapter is out of scope for this change",
}

// NormalizeTarget lowercases and defaults an operator-supplied target.
func NormalizeTarget(target string) string {
	t := strings.ToLower(strings.TrimSpace(target))
	if t == "" {
		return DefaultTarget
	}
	return t
}

// Compat reports the compatibility of an export target.
func Compat(target string) Compatibility {
	t := NormalizeTarget(target)
	if _, ok := layouts[t]; ok {
		return Compatibility{Target: t, Supported: true, Compat: "supported"}
	}
	reason, known := knownTargets[t]
	if !known {
		reason = fmt.Sprintf("unknown export target %q", target)
	}
	return Compatibility{Target: t, Supported: false, Compat: "unsupported", Reason: reason}
}

// Targets lists every target Compat knows about, supported first.
func Targets() []string {
	out := []string{TargetCursorPlugin, TargetCursor}
	rest := make([]string, 0, len(knownTargets))
	for t := range knownTargets {
		rest = append(rest, t)
	}
	sort.Strings(rest)
	return append(out, rest...)
}

// Render dispatches a snapshot to the adapter of the requested target.
// Unsupported targets fail with ErrUnsupportedTarget and produce no files.
func Render(target string, snap catalog.Snapshot) (Bundle, error) {
	compat := Compat(target)
	if !compat.Supported {
		return nil, fmt.Errorf("%w: target %q: %s", ErrUnsupportedTarget, compat.Target, compat.Reason)
	}
	return render(layouts[compat.Target], snap, true)
}

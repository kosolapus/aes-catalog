package catalog

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Semver is a release version `major.minor.patch`.
type Semver struct{ Major, Minor, Patch int }

// ParseSemver reads `x.y.z` (a leading `v` is accepted).
func ParseSemver(raw string) (Semver, error) {
	s := strings.TrimPrefix(strings.TrimSpace(raw), "v")
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return Semver{}, fmt.Errorf("invalid version %q: want x.y.z", raw)
	}
	var out [3]int
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return Semver{}, fmt.Errorf("invalid version %q", raw)
		}
		out[i] = n
	}
	return Semver{out[0], out[1], out[2]}, nil
}

func (v Semver) String() string { return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch) }

// Less orders versions ascending.
func (v Semver) Less(o Semver) bool {
	if v.Major != o.Major {
		return v.Major < o.Major
	}
	if v.Minor != o.Minor {
		return v.Minor < o.Minor
	}
	return v.Patch < o.Patch
}

// Bump returns the next version for a bump kind (major|minor|patch).
func (v Semver) Bump(kind string) Semver {
	switch kind {
	case "major":
		return Semver{v.Major + 1, 0, 0}
	case "minor":
		return Semver{v.Major, v.Minor + 1, 0}
	default:
		return Semver{v.Major, v.Minor, v.Patch + 1}
	}
}

// Range is a parsed version constraint.
type Range struct {
	raw      string
	any      bool
	min, max Semver // min inclusive, max exclusive
	exact    bool
}

// ParseRange reads `latest`, `*`, “, `1.2.3`, `^1.2`, `^1.2.3`, `~1.2`,
// `~1.2.3`, `1`, `1.x`, `1.2.x`.
func ParseRange(raw string) (Range, error) {
	s := strings.TrimSpace(raw)
	r := Range{raw: s}
	switch s {
	case "", "latest", "*", "x":
		r.any = true
		return r, nil
	}
	op := ""
	if strings.HasPrefix(s, "^") || strings.HasPrefix(s, "~") {
		op, s = s[:1], s[1:]
	}
	parts := strings.Split(strings.TrimPrefix(s, "v"), ".")
	if len(parts) == 0 || len(parts) > 3 {
		return Range{}, fmt.Errorf("invalid version range %q", raw)
	}
	nums := []int{}
	wild := false
	for _, p := range parts {
		if p == "x" || p == "*" {
			wild = true
			continue
		}
		if wild {
			return Range{}, fmt.Errorf("invalid version range %q", raw)
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return Range{}, fmt.Errorf("invalid version range %q", raw)
		}
		nums = append(nums, n)
	}
	if len(nums) == 0 {
		if op != "" {
			return Range{}, fmt.Errorf("invalid version range %q", raw)
		}
		r.any = true
		return r, nil
	}
	for len(nums) < 3 {
		nums = append(nums, -1)
	}
	base := Semver{nums[0], max0(nums[1]), max0(nums[2])}
	r.min = base
	switch {
	case op == "" && nums[2] >= 0 && nums[1] >= 0:
		r.exact = true
	case op == "~" || (op == "" && nums[1] >= 0):
		// ~1.2.3 → <1.3.0; 1.2.x → <1.3.0; ~1 → <2.0.0
		if nums[1] < 0 {
			r.max = Semver{base.Major + 1, 0, 0}
		} else {
			r.max = Semver{base.Major, base.Minor + 1, 0}
		}
	case op == "^":
		switch {
		case base.Major > 0 || nums[1] < 0:
			r.max = Semver{base.Major + 1, 0, 0}
		case base.Minor > 0 || nums[2] < 0:
			r.max = Semver{0, base.Minor + 1, 0}
		default:
			r.max = Semver{0, 0, base.Patch + 1}
		}
	default: // "1" or "1.x"
		r.max = Semver{base.Major + 1, 0, 0}
	}
	return r, nil
}

func max0(n int) int {
	if n < 0 {
		return 0
	}
	return n
}

func (r Range) String() string {
	if r.raw == "" {
		return "latest"
	}
	return r.raw
}

// IsLatest reports whether the range accepts any version.
func (r Range) IsLatest() bool { return r.any }

// Matches reports whether v satisfies the range.
func (r Range) Matches(v Semver) bool {
	switch {
	case r.any:
		return true
	case r.exact:
		return v == r.min
	default:
		return !v.Less(r.min) && v.Less(r.max)
	}
}

// Best picks the highest version in versions that satisfies the range.
// Unparseable versions are skipped.
func (r Range) Best(versions []string) (string, bool) {
	var ok []Semver
	for _, raw := range versions {
		v, err := ParseSemver(raw)
		if err == nil && r.Matches(v) {
			ok = append(ok, v)
		}
	}
	if len(ok) == 0 {
		return "", false
	}
	sort.Slice(ok, func(i, j int) bool { return ok[j].Less(ok[i]) })
	return ok[0].String(), true
}

// Newest returns the highest parseable version, regardless of any range.
func Newest(versions []string) (string, bool) {
	all, _ := ParseRange("latest")
	return all.Best(versions)
}

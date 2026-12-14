package catalog

import "testing"

func TestRangeBest(t *testing.T) {
	versions := []string{"1.0.0", "1.4.2", "1.5.0", "2.0.0", "0.3.1", "bogus"}
	cases := map[string]string{
		"":       "2.0.0",
		"latest": "2.0.0",
		"^1.4":   "1.5.0",
		"~1.4":   "1.4.2",
		"1.4.x":  "1.4.2",
		"1":      "1.5.0",
		"1.0.0":  "1.0.0",
		"^0.3":   "0.3.1",
		"^2":     "2.0.0",
	}
	for rng, want := range cases {
		r, err := ParseRange(rng)
		if err != nil {
			t.Fatalf("%q: %v", rng, err)
		}
		got, ok := r.Best(versions)
		if !ok || got != want {
			t.Errorf("Best(%q) = %q,%v want %q", rng, got, ok, want)
		}
	}
	if r, _ := ParseRange("^3"); func() bool { _, ok := r.Best(versions); return ok }() {
		t.Error("^3 matched")
	}
	if _, err := ParseRange("^x.y"); err == nil {
		t.Error("garbage range accepted")
	}
}

func TestSemverBump(t *testing.T) {
	v, _ := ParseSemver("1.4.2")
	if v.Bump("major").String() != "2.0.0" || v.Bump("minor").String() != "1.5.0" || v.Bump("patch").String() != "1.4.3" {
		t.Error("bump")
	}
}

func TestSuggestBump(t *testing.T) {
	a := ReleaseAtom{Kind: "skill", Name: "a", ArtifactID: "1", Revision: "r1"}
	b := ReleaseAtom{Kind: "rule", Name: "b", ArtifactID: "2", Revision: "r2"}
	b2 := b
	b2.Revision = "r3"
	aliased := a
	aliased.Alias = "other"
	cases := []struct {
		name       string
		prev, next []ReleaseAtom
		want       string
	}{
		{"same", []ReleaseAtom{a, b}, []ReleaseAtom{a, b}, ""},
		{"revision", []ReleaseAtom{a, b}, []ReleaseAtom{a, b2}, "patch"},
		{"added", []ReleaseAtom{a}, []ReleaseAtom{a, b}, "minor"},
		{"removed", []ReleaseAtom{a, b}, []ReleaseAtom{a}, "major"},
		{"renamed", []ReleaseAtom{a}, []ReleaseAtom{aliased}, "major"},
	}
	for _, tc := range cases {
		if got := SuggestBump(tc.prev, tc.next); got != tc.want {
			t.Errorf("%s: got %q want %q", tc.name, got, tc.want)
		}
	}
}

func TestFreezeAtomsRejectsPathCollision(t *testing.T) {
	atoms := []ResolvedAtom{
		{Pin: PackagePin{Kind: "skill", ID: "x"}},
		{Pin: PackagePin{Kind: "skill", ID: "y", Alias: "x"}},
	}
	atoms[0].Artifact.Name, atoms[0].Artifact.ID = "x", "1"
	atoms[1].Artifact.Name, atoms[1].Artifact.ID = "y", "2"
	if _, err := FreezeAtoms(atoms); err == nil {
		t.Fatal("collision accepted")
	}
}

func TestParsePinRevision(t *testing.T) {
	p, err := ParsePin("skill:qa-video@9f2c1e7")
	if err != nil || p.Revision != "9f2c1e7" || p.Version != "" {
		t.Fatalf("pin = %+v, %v", p, err)
	}
	p, _ = ParsePin("skill:qa-video@1.2.0")
	if p.Revision != "" || p.Version != "1.2.0" {
		t.Fatalf("legacy pin = %+v", p)
	}
}

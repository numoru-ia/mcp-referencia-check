package catalog

import "testing"

func TestCompare(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"2.4.3", "2.4.3", 0},
		{"2.4.2", "2.4.3", -1},
		{"2.10.0", "2.4.3", 1},
		{"2026.11.27", "2026.12.5", -1},
		{"2026.12.11", "2026.12.5", 1},
		{"v2.4.3", "2.4.3", 0},
		{"2.4", "2.4.0", 0},
		{"2.4.3-rc.1", "2.4.3", 0},
	}
	for _, c := range cases {
		if got := Compare(c.a, c.b); got != c.want {
			t.Errorf("Compare(%q,%q)=%d want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestDateVersionedRanksAboveFix(t *testing.T) {
	// The trap described in the v2.8.0 release notes: 2026.8.31 compares as
	// newer than 2.4.3, so a plain version comparison calls it up to date.
	if !DateVersioned("2026.8.31") || DateVersioned("2.4.3") {
		t.Fatal("DateVersioned misclassifies")
	}
	if Compare("2026.8.31", "2.4.3") != 1 {
		t.Fatal("expected the date version to rank above the semantic one")
	}
}

func TestCatalogNamesUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range Packages {
		if seen[p.Name] {
			t.Fatalf("duplicate %s", p.Name)
		}
		seen[p.Name] = true
		if p.Source == "" {
			t.Fatalf("%s has no source", p.Name)
		}
	}
	if _, ok := Lookup("mcp-server-git"); !ok {
		t.Fatal("lookup failed")
	}
}

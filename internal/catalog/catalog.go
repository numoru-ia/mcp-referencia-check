// Package catalog holds the minimum fixed versions of the MCP reference
// servers (github.com/modelcontextprotocol/servers), taken from the release
// notes of v2.7.0 (2026-12-05) and v2.8.0 (2026-12-11). It is a snapshot: check
// the repository's security advisories page for anything newer.
package catalog

import (
	"strconv"
	"strings"
)

// Snapshot is the date the table below was last checked against the sources.
const Snapshot = "2026-12-17"

// Ecosystem is the package registry a server is published to.
type Ecosystem string

const (
	NPM  Ecosystem = "npm"
	PyPI Ecosystem = "pypi"
)

// Package is one reference server and the lowest version with every fix
// published so far.
type Package struct {
	Name      string
	Ecosystem Ecosystem
	// MinFixed is empty when no advisory has been published for the package.
	MinFixed string
	// Source is the release whose notes name MinFixed.
	Source string
}

const (
	relV270 = "https://github.com/modelcontextprotocol/servers/releases/tag/v2.7.0"
	relV280 = "https://github.com/modelcontextprotocol/servers/releases/tag/v2.8.0"
)

// Packages is the catalog of reference servers this tool recognises.
var Packages = []Package{
	{Name: "@modelcontextprotocol/server-filesystem", Ecosystem: NPM, MinFixed: "2.4.3", Source: relV280},
	{Name: "@modelcontextprotocol/server-memory", Ecosystem: NPM, MinFixed: "2.2.3", Source: relV270},
	{Name: "@modelcontextprotocol/server-everything", Ecosystem: NPM, MinFixed: "2.4.1", Source: relV270},
	{Name: "@modelcontextprotocol/server-sequential-thinking", Ecosystem: NPM, Source: relV280},
	{Name: "mcp-server-git", Ecosystem: PyPI, MinFixed: "2026.12.5", Source: relV270},
	{Name: "mcp-server-fetch", Ecosystem: PyPI, MinFixed: "2026.12.11", Source: relV280},
	{Name: "mcp-server-time", Ecosystem: PyPI, Source: relV280},
}

// Lookup returns the catalog entry for a package name.
func Lookup(name string) (Package, bool) {
	for _, p := range Packages {
		if p.Name == name {
			return p, true
		}
	}
	return Package{}, false
}

// Compare compares dotted numeric versions ("2.4.3", "2026.12.5"). Non-numeric
// suffixes after a segment's digits are ignored. It returns -1, 0 or 1.
func Compare(a, b string) int {
	as, bs := segments(a), segments(b)
	for i := 0; i < len(as) || i < len(bs); i++ {
		var x, y int
		if i < len(as) {
			x = as[i]
		}
		if i < len(bs) {
			y = bs[i]
		}
		switch {
		case x < y:
			return -1
		case x > y:
			return 1
		}
	}
	return 0
}

func segments(v string) []int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	var out []int
	for _, s := range strings.Split(v, ".") {
		j := 0
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		n, _ := strconv.Atoi(s[:j])
		out = append(out, n)
	}
	return out
}

// DateVersioned reports whether an npm version belongs to the old date line
// (2025.x, 2026.x) that the TypeScript servers used before 1.0.0. Package
// managers rank those above every semantic version, so they never offer the
// fixed 2.x releases as an upgrade.
func DateVersioned(v string) bool {
	s := segments(v)
	return len(s) > 0 && s[0] >= 2000
}

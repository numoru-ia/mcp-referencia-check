// Package scan reads MCP client configuration files, finds the MCP reference
// servers they launch and checks the pinned version against the catalog.
//
// It never runs the configured commands and never talks to the network.
package scan

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/numoru-ia/mcp-referencia-check/internal/catalog"
)

// Status is the verdict for one configured server.
type Status string

const (
	// OK: pinned at or above the lowest fixed version.
	OK Status = "ok"
	// Vulnerable: pinned below the lowest fixed version.
	Vulnerable Status = "vulnerable"
	// DateVersioned: an npm date version (2025.x/2026.x) from before the 2.x
	// fixes; package managers will not offer 2.x as an upgrade.
	DateVersioned Status = "date-versioned"
	// Unpinned: no version in the config; what runs depends on the launcher,
	// its cache or the local install.
	Unpinned Status = "unpinned"
	// Latest: pinned to the "latest" tag; resolved when the launcher fetches.
	Latest Status = "latest-tag"
	// NoAdvisory: a reference server with no published advisory so far.
	NoAdvisory Status = "no-advisory"
)

// Failing reports whether the status should fail a CI check.
func (s Status) Failing() bool { return s == Vulnerable || s == DateVersioned }

// Finding is one reference server found in one configuration file.
type Finding struct {
	File     string
	Server   string
	Package  string
	Version  string
	MinFixed string
	Status   Status
	Detail   string
	Source   string
}

type serverEntry struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

type configFile struct {
	MCPServers map[string]serverEntry `json:"mcpServers"`
	Servers    map[string]serverEntry `json:"servers"`
}

// File scans one JSON configuration file. Entries live under "mcpServers" or
// "servers"; each has a "command" and "args".
func File(path string, installed map[string]string) ([]Finding, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Bytes(path, raw, installed)
}

// Bytes scans configuration content already read from path.
func Bytes(path string, raw []byte, installed map[string]string) ([]Finding, error) {
	var cfg configFile
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	entries := map[string]serverEntry{}
	for k, v := range cfg.Servers {
		entries[k] = v
	}
	for k, v := range cfg.MCPServers {
		entries[k] = v
	}
	names := make([]string, 0, len(entries))
	for k := range entries {
		names = append(names, k)
	}
	sort.Strings(names)

	var out []Finding
	for _, name := range names {
		e := entries[name]
		tokens := append([]string{e.Command}, e.Args...)
		pkg, ver, ok := Detect(tokens)
		if !ok {
			continue
		}
		if ver == "" {
			if v, has := installed[pkg.Name]; has {
				ver = v
			}
		}
		f := Evaluate(pkg, ver)
		f.File, f.Server = path, name
		out = append(out, f)
	}
	return out, nil
}

// Detect finds the first reference server named in a command line and the
// version pinned there, if any.
func Detect(tokens []string) (catalog.Package, string, bool) {
	for _, t := range tokens {
		t = strings.TrimSpace(t)
		// The last path element covers absolute paths to an installed binary.
		base := t
		if i := strings.LastIndex(base, "/"); i >= 0 && !strings.HasPrefix(base, "@") {
			base = base[i+1:]
		}
		for _, p := range catalog.Packages {
			if v, ok := match(p, t); ok {
				return p, v, true
			}
			if p.Ecosystem == catalog.PyPI {
				module := strings.ReplaceAll(p.Name, "-", "_")
				if base == p.Name || t == module {
					return p, "", true
				}
			}
		}
	}
	return catalog.Package{}, "", false
}

func match(p catalog.Package, t string) (string, bool) {
	if t == p.Name {
		return "", true
	}
	if !strings.HasPrefix(t, p.Name) {
		return "", false
	}
	rest := t[len(p.Name):]
	for _, sep := range []string{"==", "@"} {
		if strings.HasPrefix(rest, sep) {
			return strings.TrimSpace(rest[len(sep):]), true
		}
	}
	return "", false
}

// Evaluate gives the verdict for a package at a version ("" if unpinned).
func Evaluate(p catalog.Package, version string) Finding {
	f := Finding{Package: p.Name, Version: version, MinFixed: p.MinFixed, Source: p.Source}
	switch {
	case p.MinFixed == "":
		f.Status = NoAdvisory
		f.Detail = "no advisory published for this server as of " + catalog.Snapshot
	case version == "":
		f.Status = Unpinned
		f.Detail = "no version in the config: check what the launcher actually runs and pin >= " + p.MinFixed
	case version == "latest":
		f.Status = Latest
		f.Detail = "resolved when the launcher fetches; pin >= " + p.MinFixed + " to make it explicit"
	case p.Ecosystem == catalog.NPM && catalog.DateVersioned(version):
		f.Status = DateVersioned
		f.Detail = "date version from before the 2.x fixes; npm ranks it above " + p.MinFixed +
			" and will not offer the upgrade: install " + p.Name + "@" + p.MinFixed + " explicitly"
	case catalog.Compare(version, p.MinFixed) < 0:
		f.Status = Vulnerable
		f.Detail = "below " + p.MinFixed + ", the lowest version with every published fix"
	default:
		f.Status = OK
		f.Detail = "at or above " + p.MinFixed
	}
	return f
}

package scan

import "testing"

func TestDetectForms(t *testing.T) {
	cases := []struct {
		tokens  []string
		pkg     string
		version string
	}{
		{[]string{"npx", "-y", "@modelcontextprotocol/server-filesystem@2.4.1", "/tmp"}, "@modelcontextprotocol/server-filesystem", "2.4.1"},
		{[]string{"npx", "-y", "@modelcontextprotocol/server-memory"}, "@modelcontextprotocol/server-memory", ""},
		{[]string{"uvx", "mcp-server-git==2026.11.27", "--repository", "."}, "mcp-server-git", "2026.11.27"},
		{[]string{"uvx", "mcp-server-fetch@2026.12.11"}, "mcp-server-fetch", "2026.12.11"},
		{[]string{"uvx", "--from", "mcp-server-git==2026.12.5", "mcp-server-git"}, "mcp-server-git", "2026.12.5"},
		{[]string{"python", "-m", "mcp_server_git"}, "mcp-server-git", ""},
		{[]string{"/home/u/.local/bin/mcp-server-git"}, "mcp-server-git", ""},
	}
	for _, c := range cases {
		p, v, ok := Detect(c.tokens)
		if !ok || p.Name != c.pkg || v != c.version {
			t.Errorf("Detect(%v) = %q %q %v, want %q %q", c.tokens, p.Name, v, ok, c.pkg, c.version)
		}
	}
	if _, _, ok := Detect([]string{"npx", "-y", "@acme/mcp-server-gitlab"}); ok {
		t.Error("matched an unrelated package")
	}
	if _, _, ok := Detect([]string{"uvx", "mcp-server-gitlab"}); ok {
		t.Error("matched mcp-server-gitlab as mcp-server-git")
	}
}

func TestEvaluate(t *testing.T) {
	cfg := []byte(`{
	  "mcpServers": {
	    "fs-old":   {"command": "npx", "args": ["-y", "@modelcontextprotocol/server-filesystem@2026.8.31", "/tmp"]},
	    "fs-new":   {"command": "npx", "args": ["-y", "@modelcontextprotocol/server-filesystem@2.4.3", "/tmp"]},
	    "git":      {"command": "uvx", "args": ["mcp-server-git==2026.11.27"]},
	    "fetch":    {"command": "uvx", "args": ["mcp-server-fetch"]},
	    "time":     {"command": "uvx", "args": ["mcp-server-time"]},
	    "other":    {"command": "node", "args": ["server.js"]}
	  },
	  "servers": {
	    "mem": {"command": "npx", "args": ["@modelcontextprotocol/server-memory@latest"]}
	  }
	}`)
	got, err := Bytes("x.json", cfg, map[string]string{"mcp-server-fetch": "2026.12.5"})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]Status{
		"fs-old": DateVersioned,
		"fs-new": OK,
		"git":    Vulnerable,
		"fetch":  Vulnerable, // version from -installed
		"time":   NoAdvisory,
		"mem":    Latest,
	}
	if len(got) != len(want) {
		t.Fatalf("got %d findings, want %d: %+v", len(got), len(want), got)
	}
	for _, f := range got {
		if want[f.Server] != f.Status {
			t.Errorf("%s: status %s, want %s", f.Server, f.Status, want[f.Server])
		}
	}
}

func TestBadJSON(t *testing.T) {
	if _, err := Bytes("bad.json", []byte("{"), nil); err == nil {
		t.Fatal("expected an error")
	}
}

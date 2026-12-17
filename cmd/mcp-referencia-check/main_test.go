package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunCI(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "c.json")
	if err := os.WriteFile(cfg, []byte(`{"mcpServers":{"git":{"command":"uvx","args":["mcp-server-git==2026.11.18"]}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	if code := run([]string{"-ci", "-md", cfg}, &out, &errb); code != 2 {
		t.Fatalf("exit %d, want 2; stderr %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "**vulnerable**") {
		t.Fatalf("missing markdown verdict:\n%s", out.String())
	}
	if code := run([]string{"-installed", "broken", cfg}, &out, &errb); code != 1 {
		t.Fatalf("bad -installed: exit %d, want 1", code)
	}
	if code := run(nil, &out, &errb); code != 1 {
		t.Fatalf("no args: exit %d, want 1", code)
	}
}

package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadMCPFileParsesServerTimeout(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".mcp.json")
	if err := os.WriteFile(path, []byte(`{"mcpServers":{"slow":{"type":"stdio","command":"python3","timeout_sec":600}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := LoadMCPFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got := file.MCPServers["slow"]
	if got.TimeoutSec != 600 {
		t.Fatalf("timeout_sec=%d want 600", got.TimeoutSec)
	}
}

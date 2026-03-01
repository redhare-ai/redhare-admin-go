package bootstrap

import (
	"os"
	"path/filepath"
	"testing"
)

// TestLoadBootstrapConfigFromSplitFiles provides functionality for TestLoadBootstrapConfigFromSplitFiles.
func TestLoadBootstrapConfigFromSplitFiles(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "server.yaml"), `
server:
  rest:
    addr: ":7788"
    timeout: 10s
    enable_swagger: true
`)
	writeFile(t, filepath.Join(dir, "data.yaml"), `
data:
  database:
    driver: "postgres"
    source: "host=localhost port=5432"
`)

	cfg, err := loadBootstrapConfig(dir)
	if err != nil {
		t.Fatalf("loadBootstrapConfig() error = %v", err)
	}

	if got := cfg.GetServer().GetRest().GetAddr(); got != ":7788" {
		t.Fatalf("server.rest.addr = %q, want %q", got, ":7788")
	}
	if got := cfg.GetData().GetDatabase().GetDriver(); got != "postgres" {
		t.Fatalf("data.database.driver = %q, want %q", got, "postgres")
	}
}

// TestLoadBootstrapConfigPrefersBootstrapFile provides functionality for TestLoadBootstrapConfigPrefersBootstrapFile.
func TestLoadBootstrapConfigPrefersBootstrapFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "bootstrap.yaml"), `
server:
  rest:
    addr: ":9999"
`)
	writeFile(t, filepath.Join(dir, "server.yaml"), `
server:
  rest:
    addr: ":7788"
`)

	cfg, err := loadBootstrapConfig(dir)
	if err != nil {
		t.Fatalf("loadBootstrapConfig() error = %v", err)
	}

	if got := cfg.GetServer().GetRest().GetAddr(); got != ":9999" {
		t.Fatalf("server.rest.addr = %q, want %q", got, ":9999")
	}
}

// TestLoadBootstrapConfigNoFiles provides functionality for TestLoadBootstrapConfigNoFiles.
func TestLoadBootstrapConfigNoFiles(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	_, err := loadBootstrapConfig(dir)
	if err == nil {
		t.Fatalf("loadBootstrapConfig() error = nil, want non-nil")
	}
}

func writeFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write file %s failed: %v", path, err)
	}
}

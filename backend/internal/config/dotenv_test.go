package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDotEnv_StripsUTF8BOM(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	// Prefix with UTF-8 BOM (EF BB BF) as written by PowerShell 5.1 Set-Content -Encoding UTF8
	content := append([]byte{0xEF, 0xBB, 0xBF}, []byte("# comment\nTEST_BOM_DB_URL=postgres://user:pass@localhost:5432/db\nTEST_BOM_JWT=secret123456789012345678901234567890\n")...)
	if err := os.WriteFile(envPath, content, 0o600); err != nil {
		t.Fatalf("failed to write temp .env: %v", err)
	}

	t.Cleanup(func() {
		_ = os.Unsetenv("TEST_BOM_DB_URL")
		_ = os.Unsetenv("TEST_BOM_JWT")
	})

	if err := LoadDotEnv(envPath); err != nil {
		t.Fatalf("LoadDotEnv failed: %v", err)
	}
	if got := os.Getenv("TEST_BOM_DB_URL"); got != "postgres://user:pass@localhost:5432/db" {
		t.Fatalf("unexpected TEST_BOM_DB_URL: %q", got)
	}
	if got := os.Getenv("TEST_BOM_JWT"); got != "secret123456789012345678901234567890" {
		t.Fatalf("unexpected TEST_BOM_JWT: %q", got)
	}
}

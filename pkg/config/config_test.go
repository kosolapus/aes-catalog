package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFromEnv(t *testing.T) {
	t.Setenv("AES_TEST_PG_DSN", "postgres://localhost/aes")
	t.Setenv("AES_TEST_PORT", "9090")
	t.Setenv("AES_TEST_DEBUG", "true")

	cfg := New("test")

	if got := cfg.String("pg_dsn", ""); got != "postgres://localhost/aes" {
		t.Errorf("String(pg_dsn) = %q, want postgres://localhost/aes", got)
	}
	if got := cfg.Int("port", 0); got != 9090 {
		t.Errorf("Int(port) = %d, want 9090", got)
	}
	if got := cfg.Bool("debug", false); !got {
		t.Errorf("Bool(debug) = false, want true")
	}
}

func TestDefaults(t *testing.T) {
	cfg := New("nonexistent")

	if got := cfg.String("missing", "fallback"); got != "fallback" {
		t.Errorf("String default = %q, want fallback", got)
	}
	if got := cfg.Int("missing", 42); got != 42 {
		t.Errorf("Int default = %d, want 42", got)
	}
	if got := cfg.Bool("missing", true); !got {
		t.Errorf("Bool default = false, want true")
	}
}

func TestEnvOverridesFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(file, []byte("log_level: debug\nport: 1234\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("AES_SVC_PORT", "5678")

	cfg := New("svc", WithFile(file))

	// env wins over file
	if got := cfg.Int("port", 0); got != 5678 {
		t.Errorf("Int(port) = %d, want 5678 (env overrides file)", got)
	}
	// file value used when env missing
	if got := cfg.String("log_level", "info"); got != "debug" {
		t.Errorf("String(log_level) = %q, want debug (from file)", got)
	}
}

func TestFileNotExistIgnored(t *testing.T) {
	cfg := New("svc", WithFile("/nonexistent/config.yaml"))
	if got := cfg.String("anything", "default"); got != "default" {
		t.Errorf("String = %q, want default", got)
	}
}

func TestRequiredMissing(t *testing.T) {
	cfg := New("svc2")
	err := cfg.Require("pg_dsn", "kafka_brokers")
	if err == nil {
		t.Fatal("Require() = nil, want error for missing keys")
	}
}

func TestRequiredPresent(t *testing.T) {
	t.Setenv("AES_SVC3_PG_DSN", "dsn")
	cfg := New("svc3")
	if err := cfg.Require("pg_dsn"); err != nil {
		t.Fatalf("Require() = %v, want nil", err)
	}
}

func TestInvalidIntFallsBackToDefault(t *testing.T) {
	t.Setenv("AES_SVC4_PORT", "not-a-number")
	cfg := New("svc4")
	if got := cfg.Int("port", 8080); got != 8080 {
		t.Errorf("Int(port) = %d, want default 8080 on parse error", got)
	}
}

func TestDuration(t *testing.T) {
	t.Setenv("AES_SVC5_CACHE_TTL", "5m")
	cfg := New("svc5")
	if got := cfg.Duration("cache_ttl", 0); got.Minutes() != 5 {
		t.Errorf("Duration(cache_ttl) = %v, want 5m", got)
	}
}

func TestEmptyServicePrefixReadsGlobalVars(t *testing.T) {
	t.Setenv("AES_PG_DSN", "postgres://global")
	c := New("")
	if got := c.String("pg_dsn", ""); got != "postgres://global" {
		t.Errorf("global pg_dsn = %q, want postgres://global", got)
	}
}

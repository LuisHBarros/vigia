package config

import (
	"log/slog"
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoadDefaults(t *testing.T) {
	// Empty values (as in a blank .env line) must behave like unset ones.
	cfg, err := load(env(map[string]string{
		"VIGIA_DB_URL":    "postgres://localhost/vigia",
		"VIGIA_HTTP_ADDR": "",
		"VIGIA_WORKERS":   "",
	}))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	want := Config{
		DBURL:           "postgres://localhost/vigia",
		HTTPAddr:        ":8080",
		Workers:         32,
		LogLevel:        slog.LevelInfo,
		ShutdownTimeout: 10 * time.Second,
	}
	if cfg != want {
		t.Fatalf("got %+v, want %+v", cfg, want)
	}
}

func TestLoadOverrides(t *testing.T) {
	cfg, err := load(env(map[string]string{
		"VIGIA_DB_URL":           "postgres://db/vigia",
		"VIGIA_HTTP_ADDR":        "127.0.0.1:9000",
		"VIGIA_WORKERS":          "8",
		"VIGIA_LOG_LEVEL":        "DEBUG",
		"VIGIA_SHUTDOWN_TIMEOUT": "3s",
		"VIGIA_CHECKS_FILE":      "/etc/vigia/checks.yaml",
	}))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.HTTPAddr != "127.0.0.1:9000" || cfg.Workers != 8 || cfg.LogLevel != slog.LevelDebug || cfg.ShutdownTimeout != 3*time.Second || cfg.ChecksFile != "/etc/vigia/checks.yaml" {
		t.Fatalf("overrides not applied: %+v", cfg)
	}
}

func TestLoadReportsAllErrors(t *testing.T) {
	_, err := load(env(map[string]string{
		"VIGIA_WORKERS":          "0",
		"VIGIA_LOG_LEVEL":        "loud",
		"VIGIA_SHUTDOWN_TIMEOUT": "soon",
	}))
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, want := range []string{"VIGIA_DB_URL", "VIGIA_WORKERS", "VIGIA_LOG_LEVEL", "VIGIA_SHUTDOWN_TIMEOUT"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not mention %s: %v", want, err)
		}
	}
}

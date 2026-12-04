// Package config loads Vigia's runtime configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config is Vigia's runtime configuration.
type Config struct {
	DBURL           string        // VIGIA_DB_URL (required)
	HTTPAddr        string        // VIGIA_HTTP_ADDR, default ":8080"
	Workers         int           // VIGIA_WORKERS, default 32
	LogLevel        slog.Level    // VIGIA_LOG_LEVEL: debug|info|warn|error, default info
	ShutdownTimeout time.Duration // VIGIA_SHUTDOWN_TIMEOUT, default 10s
	ChecksFile      string        // VIGIA_CHECKS_FILE: optional YAML of static checks
}

// Load reads the configuration from the process environment.
func Load() (Config, error) { return load(os.Getenv) }

// load reads the configuration through getenv. An empty variable counts as
// unset, so a .env line like `VIGIA_WORKERS=` falls back to the default.
// All problems are reported together.
func load(getenv func(string) string) (Config, error) {
	cfg := Config{
		DBURL:           getenv("VIGIA_DB_URL"),
		ChecksFile:      getenv("VIGIA_CHECKS_FILE"),
		HTTPAddr:        ":8080",
		Workers:         32,
		LogLevel:        slog.LevelInfo,
		ShutdownTimeout: 10 * time.Second,
	}
	var errs []error

	if cfg.DBURL == "" {
		errs = append(errs, errors.New("VIGIA_DB_URL is required"))
	}
	if v := getenv("VIGIA_HTTP_ADDR"); v != "" {
		cfg.HTTPAddr = v
	}
	if v := getenv("VIGIA_WORKERS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			errs = append(errs, fmt.Errorf("VIGIA_WORKERS must be a positive integer, got %q", v))
		} else {
			cfg.Workers = n
		}
	}
	if v := getenv("VIGIA_LOG_LEVEL"); v != "" {
		if err := cfg.LogLevel.UnmarshalText([]byte(strings.ToLower(v))); err != nil {
			errs = append(errs, fmt.Errorf("VIGIA_LOG_LEVEL must be debug, info, warn or error, got %q", v))
		}
	}
	if v := getenv("VIGIA_SHUTDOWN_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d <= 0 {
			errs = append(errs, fmt.Errorf("VIGIA_SHUTDOWN_TIMEOUT must be a positive duration like 10s, got %q", v))
		} else {
			cfg.ShutdownTimeout = d
		}
	}

	return cfg, errors.Join(errs...)
}

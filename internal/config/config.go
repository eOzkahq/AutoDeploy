package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// Config holds the runtime configuration for the AutoDeploy control plane.
type Config struct {
	ListenAddr string
	DBDriver   string
	DBDSN      string
	WorkDir    string
	LogLevel   string
}

// Default returns safe baseline configuration values for single-node installs.
func Default() Config {
	return Config{
		ListenAddr: ":8080",
		DBDriver:   "sqlite",
		DBDSN:      "autodeploy.db",
		WorkDir:    "/var/lib/autodeploy",
		LogLevel:   "info",
	}
}

// Load reads defaults, applies AUTODEPLOY_* environment overrides, and validates the result.
func Load() (Config, error) {
	cfg := Default()

	if v := strings.TrimSpace(os.Getenv("AUTODEPLOY_LISTEN_ADDR")); v != "" {
		cfg.ListenAddr = v
	}
	if v := strings.TrimSpace(os.Getenv("AUTODEPLOY_DB_DRIVER")); v != "" {
		cfg.DBDriver = strings.ToLower(v)
	}
	if v := strings.TrimSpace(os.Getenv("AUTODEPLOY_DB_DSN")); v != "" {
		cfg.DBDSN = v
	}
	if v := strings.TrimSpace(os.Getenv("AUTODEPLOY_WORK_DIR")); v != "" {
		cfg.WorkDir = v
	}
	if v := strings.TrimSpace(os.Getenv("AUTODEPLOY_LOG_LEVEL")); v != "" {
		cfg.LogLevel = strings.ToLower(v)
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate checks that all required configuration fields are well-formed.
func (c Config) Validate() error {
	if strings.TrimSpace(c.ListenAddr) == "" {
		return errors.New("config: listen address must not be empty")
	}
	switch c.DBDriver {
	case "sqlite", "postgres":
	default:
		return fmt.Errorf("config: unsupported db driver %q (expected sqlite or postgres)", c.DBDriver)
	}
	if strings.TrimSpace(c.DBDSN) == "" {
		return errors.New("config: database DSN must not be empty")
	}
	if strings.TrimSpace(c.WorkDir) == "" {
		return errors.New("config: work directory must not be empty")
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("config: invalid log level %q (expected debug, info, warn, or error)", c.LogLevel)
	}
	return nil
}

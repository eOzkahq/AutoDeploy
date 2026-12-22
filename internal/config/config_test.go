package config

import "testing"

func TestDefaultConfigIsValid(t *testing.T) {
	cfg := Default()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected default config to be valid, got: %v", err)
	}
}

func TestLoadEnvOverrides(t *testing.T) {
	t.Setenv("AUTODEPLOY_LISTEN_ADDR", "127.0.0.1:9090")
	t.Setenv("AUTODEPLOY_DB_DRIVER", "POSTGRES")
	t.Setenv("AUTODEPLOY_DB_DSN", "postgres://user:pass@localhost:5432/autodeploy")
	t.Setenv("AUTODEPLOY_WORK_DIR", "/tmp/autodeploy-test")
	t.Setenv("AUTODEPLOY_LOG_LEVEL", "DEBUG")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected Load() error: %v", err)
	}
	if cfg.ListenAddr != "127.0.0.1:9090" {
		t.Errorf("ListenAddr = %q, want 127.0.0.1:9090", cfg.ListenAddr)
	}
	if cfg.DBDriver != "postgres" {
		t.Errorf("DBDriver = %q, want postgres", cfg.DBDriver)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("LogLevel = %q, want debug", cfg.LogLevel)
	}
}

func TestValidateRejectsInvalidConfigs(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Config)
	}{
		{"empty listen addr", func(c *Config) { c.ListenAddr = "" }},
		{"unsupported db driver", func(c *Config) { c.DBDriver = "mysql" }},
		{"empty dsn", func(c *Config) { c.DBDSN = "   " }},
		{"empty work dir", func(c *Config) { c.WorkDir = "" }},
		{"invalid log level", func(c *Config) { c.LogLevel = "trace" }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := Default()
			tc.mutate(&cfg)
			if err := cfg.Validate(); err == nil {
				t.Fatalf("expected validation error for %s, got nil", tc.name)
			}
		})
	}
}

package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	yamlContent := `
server:
  host: "localhost"
  port: "8080"
  read_timeout: "10s"
  write_timeout: "10s"
  backend_url: "https://httpbin.org"

postgres:
  host: "localhost"
  port: "5433"
  user: "postgres"
  password: "testpassword"
  database: "rate_limiter"
  ssl_mode: "disable"

redis:
  host: "localhost"
  port: "6379"
  password: ""
  db: 0

rate_limit:
  default_capacity: 10
  default_refill_rate: 5.5
`

	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.yaml")

	err := os.WriteFile(
		configPath,
		[]byte(yamlContent),
		0600,
	)
	if err != nil {
		t.Fatalf("failed to create test config: %v", err)
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.Server.Host != "localhost" {
		t.Errorf("expected localhost, got %s", cfg.Server.Host)
	}

	if cfg.Server.Port != "8080" {
		t.Errorf("expected port 8080, got %s", cfg.Server.Port)
	}

	if cfg.Server.BackendURL != "https://httpbin.org" {
		t.Errorf("unexpected backend URL: %s", cfg.Server.BackendURL)
	}

	if cfg.Postgres.Port != "5433" {
		t.Errorf("expected PostgreSQL port 5433, got %s", cfg.Postgres.Port)
	}

	if cfg.Postgres.Database != "rate_limiter" {
		t.Errorf("unexpected database: %s", cfg.Postgres.Database)
	}

	if cfg.Redis.Port != "6379" {
		t.Errorf("expected Redis port 6379, got %s", cfg.Redis.Port)
	}

	if cfg.Redis.DB != 0 {
		t.Errorf("expected Redis DB 0, got %d", cfg.Redis.DB)
	}

	if cfg.RateLimit.DefaultCapacity != 10 {
		t.Errorf(
			"expected capacity 10, got %d",
			cfg.RateLimit.DefaultCapacity,
		)
	}

	if cfg.RateLimit.DefaultRefillRate != 5.5 {
		t.Errorf(
			"expected refill rate 5.5, got %f",
			cfg.RateLimit.DefaultRefillRate,
		)
	}
}

func TestLoadConfigMissingFile(t *testing.T) {
	_, err := LoadConfig("nonexistent_config.yaml")

	if err == nil {
		t.Error("expected error for missing configuration file")
	}
}

func TestLoadConfigInvalidYAML(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "invalid.yaml")

	invalidYAML := `
server:
  host: localhost
    port: 8080
`

	err := os.WriteFile(
		configPath,
		[]byte(invalidYAML),
		0600,
	)
	if err != nil {
		t.Fatalf("failed to create invalid YAML file: %v", err)
	}

	_, err = LoadConfig(configPath)

	if err == nil {
		t.Error("expected error for invalid YAML")
	}
}

func TestLoadConfigEmptyFile(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "empty.yaml")

	err := os.WriteFile(
		configPath,
		[]byte(""),
		0600,
	)
	if err != nil {
		t.Fatalf("failed to create empty config file: %v", err)
	}

	_, err = LoadConfig(configPath)

	if err == nil {
		t.Error("expected validation error for empty configuration")
	}
}

func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*Config)
		wantErr bool
	}{
		{
			name:    "valid configuration",
			modify:  func(c *Config) {},
			wantErr: false,
		},
		{
			name: "missing server host",
			modify: func(c *Config) {
				c.Server.Host = ""
			},
			wantErr: true,
		},
		{
			name: "invalid server port",
			modify: func(c *Config) {
				c.Server.Port = "70000"
			},
			wantErr: true,
		},
		{
			name: "invalid backend URL",
			modify: func(c *Config) {
				c.Server.BackendURL = "invalid-url"
			},
			wantErr: true,
		},
		{
			name: "invalid read timeout",
			modify: func(c *Config) {
				c.Server.ReadTimeout = "invalid"
			},
			wantErr: true,
		},
		{
			name: "invalid Redis DB",
			modify: func(c *Config) {
				c.Redis.DB = -1
			},
			wantErr: true,
		},
		{
			name: "invalid rate limit capacity",
			modify: func(c *Config) {
				c.RateLimit.DefaultCapacity = 0
			},
			wantErr: true,
		},
		{
			name: "invalid refill rate",
			modify: func(c *Config) {
				c.RateLimit.DefaultRefillRate = 0
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{}

			cfg.Server.Host = "localhost"
			cfg.Server.Port = "8080"
			cfg.Server.ReadTimeout = "10s"
			cfg.Server.WriteTimeout = "10s"
			cfg.Server.BackendURL = "https://httpbin.org"

			cfg.Postgres.Host = "localhost"
			cfg.Postgres.Port = "5433"
			cfg.Postgres.User = "postgres"
			cfg.Postgres.Database = "rate_limiter"
			cfg.Postgres.SSLMode = "disable"

			cfg.Redis.Host = "localhost"
			cfg.Redis.Port = "6379"

			cfg.RateLimit.DefaultCapacity = 10
			cfg.RateLimit.DefaultRefillRate = 1

			tt.modify(cfg)

			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoadConfigPostgresPasswordFromEnv(t *testing.T) {
	yamlContent := `
server:
  host: "localhost"
  port: "8080"
  read_timeout: "10s"
  write_timeout: "10s"
  backend_url: "https://httpbin.org"

postgres:
  host: "localhost"
  port: "5433"
  user: "postgres"
  password: "yamlpassword"
  database: "rate_limiter"
  ssl_mode: "disable"

redis:
  host: "localhost"
  port: "6379"
  password: ""
  db: 0

rate_limit:
  default_capacity: 10
  default_refill_rate: 5.5
`

	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.yaml")

	if err := os.WriteFile(configPath, []byte(yamlContent), 0600); err != nil {
		t.Fatalf("failed to create test config: %v", err)
	}

	t.Setenv("POSTGRES_PASSWORD", "envpassword")

	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.Postgres.Password != "envpassword" {
		t.Errorf("expected environment password to override YAML password")
	}
}

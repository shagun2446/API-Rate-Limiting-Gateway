package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server struct {
		Host         string `yaml:"host"`
		Port         string `yaml:"port"`
		ReadTimeout  string `yaml:"read_timeout"`
		WriteTimeout string `yaml:"write_timeout"`
		BackendURL   string `yaml:"backend_url"`
	} `yaml:"server"`

	Postgres struct {
		Host     string `yaml:"host"`
		Port     string `yaml:"port"`
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		Database string `yaml:"database"`
		SSLMode  string `yaml:"ssl_mode"`
	} `yaml:"postgres"`

	Redis struct {
		Host     string `yaml:"host"`
		Port     string `yaml:"port"`
		Password string `yaml:"password"`
		DB       int    `yaml:"db"`
	} `yaml:"redis"`

	RateLimit struct {
		DefaultCapacity   int     `yaml:"default_capacity"`
		DefaultRefillRate float64 `yaml:"default_refill_rate"`
	} `yaml:"rate_limit"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var cfg Config

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}
	// Server environment overrides.
	if value := os.Getenv("PORT"); value != "" {
		cfg.Server.Port = value
	}

	// PostgreSQL environment overrides.
	if value := os.Getenv("POSTGRES_HOST"); value != "" {
		cfg.Postgres.Host = value
	}

	if value := os.Getenv("POSTGRES_PORT"); value != "" {
		cfg.Postgres.Port = value
	}

	if value := os.Getenv("POSTGRES_USER"); value != "" {
		cfg.Postgres.User = value
	}

	if value := os.Getenv("POSTGRES_PASSWORD"); value != "" {
		cfg.Postgres.Password = value
	}

	if value := os.Getenv("POSTGRES_DB"); value != "" {
		cfg.Postgres.Database = value
	}

	// Redis environment overrides.
	if value := os.Getenv("REDIS_HOST"); value != "" {
		cfg.Redis.Host = value
	}

	if value := os.Getenv("REDIS_PORT"); value != "" {
		cfg.Redis.Port = value
	}

	if value := os.Getenv("REDIS_PASSWORD"); value != "" {
		cfg.Redis.Password = value
	}

	if value := os.Getenv("REDIS_DB"); value != "" {
		db, err := strconv.Atoi(value)
		if err != nil {
			return nil, fmt.Errorf("invalid REDIS_DB: %w", err)
		}

		cfg.Redis.DB = db
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &cfg, nil
}

func (cfg *Config) Validate() error {
	if cfg == nil {
		return fmt.Errorf("configuration is nil")
	}

	if cfg.Server.Host == "" {
		return fmt.Errorf("server host is required")
	}

	if err := validatePort(cfg.Server.Port); err != nil {
		return fmt.Errorf("invalid server port: %w", err)
	}

	if _, err := time.ParseDuration(cfg.Server.ReadTimeout); err != nil {
		return fmt.Errorf("invalid server read timeout: %w", err)
	}

	if _, err := time.ParseDuration(cfg.Server.WriteTimeout); err != nil {
		return fmt.Errorf("invalid server write timeout: %w", err)
	}

	backendURL, err := url.ParseRequestURI(cfg.Server.BackendURL)
	if err != nil || backendURL.Host == "" ||
		(backendURL.Scheme != "http" && backendURL.Scheme != "https") {
		return fmt.Errorf("invalid backend URL")
	}

	if cfg.Postgres.Host == "" ||
		cfg.Postgres.User == "" ||
		cfg.Postgres.Database == "" ||
		cfg.Postgres.SSLMode == "" {
		return fmt.Errorf("postgres host, user, database and ssl_mode are required")
	}

	if err := validatePort(cfg.Postgres.Port); err != nil {
		return fmt.Errorf("invalid postgres port: %w", err)
	}

	if cfg.Redis.Host == "" {
		return fmt.Errorf("redis host is required")
	}

	if err := validatePort(cfg.Redis.Port); err != nil {
		return fmt.Errorf("invalid redis port: %w", err)
	}

	if cfg.Redis.DB < 0 {
		return fmt.Errorf("redis DB cannot be negative")
	}

	if cfg.RateLimit.DefaultCapacity <= 0 {
		return fmt.Errorf("default rate limit capacity must be greater than zero")
	}

	if cfg.RateLimit.DefaultRefillRate <= 0 {
		return fmt.Errorf("default rate limit refill rate must be greater than zero")
	}

	return nil
}

func validatePort(port string) error {
	value, err := strconv.Atoi(port)
	if err != nil || value < 1 || value > 65535 {
		return fmt.Errorf("port must be between 1 and 65535")
	}

	return nil
}

// ValidateHostPort checks whether a host and port form a valid TCP address.
func ValidateHostPort(host, port string) error {
	if net.ParseIP(host) == nil && host == "" {
		return fmt.Errorf("host is required")
	}

	return validatePort(port)
}

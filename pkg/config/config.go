// Package config provides configuration management for the application.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/internal/utils"
	"gopkg.in/yaml.v3"
)

// Config holds all configuration for the application.
type Config struct {
	// Domain configuration
	Domains []string `yaml:"domains" env:"CEA_DOMAINS"`

	// Scheduling configuration
	CronSchedule string `yaml:"cron_schedule" env:"CEA_CRON_SCHEDULE"`

	// CFST tool settings
	CFSTVersion string   `yaml:"cfst_version" env:"CEA_CFST_VERSION"`
	CFSTBinPath string   `yaml:"cfst_bin_path" env:"CEA_CFST_BIN_PATH"`
	CFSTArgs    []string `yaml:"cfst_args"`

	// File paths
	HostsPath  string `yaml:"hosts_path" env:"CEA_HOSTS_PATH"`
	BackupPath string `yaml:"backup_path" env:"CEA_BACKUP_PATH"`
	StateDir   string `yaml:"state_dir" env:"CEA_STATE_DIR"`

	// Logging configuration
	LogLevel  string `yaml:"log_level" env:"CEA_LOG_LEVEL"`
	LogFormat string `yaml:"log_format" env:"CEA_LOG_FORMAT"`
}

// DefaultConfig returns a Config with default values.
func DefaultConfig() *Config {
	return &Config{
		Domains:      []string{},
		CronSchedule: "*/30 * * * *",
		CFSTVersion:  "v2.3.4",
		CFSTBinPath:  "/usr/local/bin/cfst",
		CFSTArgs:     []string{"-o", "result.csv"},
		HostsPath:    "/etc/hosts",
		BackupPath:   "/etc/hosts.cea.backup",
		StateDir:     "/var/lib/cea",
		LogLevel:     "info",
		LogFormat:    "json",
	}
}

// Load loads configuration from all sources with the following priority:
// 1. Environment variables (highest)
// 2. .env file in current directory
// 3. YAML configuration file
// 4. Default values (lowest)
func Load(configPath string) (*Config, error) {
	cfg := DefaultConfig()

	// Load from YAML file if provided
	if configPath != "" {
		if err := cfg.loadFromYAML(configPath); err != nil {
			return nil, fmt.Errorf("failed to load config file: %w", err)
		}
	}

	// Load from .env file if exists
	dotenvPath := filepath.Join(".", ".env")
	if utils.FileExists(dotenvPath) {
		if err := LoadDotEnv(dotenvPath); err != nil {
			return nil, fmt.Errorf("failed to load .env file: %w", err)
		}
	}

	// Override with environment variables
	cfg.loadFromEnv()

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return cfg, nil
}

// loadFromYAML loads configuration from a YAML file.
func (c *Config) loadFromYAML(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	return yaml.Unmarshal(data, c)
}

// loadFromEnv loads configuration from environment variables.
func (c *Config) loadFromEnv() {
	if v := os.Getenv("CEA_DOMAINS"); v != "" {
		c.Domains = parseDomainList(v)
	}
	if v := os.Getenv("CEA_CRON_SCHEDULE"); v != "" {
		c.CronSchedule = v
	}
	if v := os.Getenv("CEA_CFST_VERSION"); v != "" {
		c.CFSTVersion = v
	}
	if v := os.Getenv("CEA_CFST_BIN_PATH"); v != "" {
		c.CFSTBinPath = v
	}
	if v := os.Getenv("CEA_HOSTS_PATH"); v != "" {
		c.HostsPath = v
	}
	if v := os.Getenv("CEA_BACKUP_PATH"); v != "" {
		c.BackupPath = v
	}
	if v := os.Getenv("CEA_STATE_DIR"); v != "" {
		c.StateDir = v
	}
	if v := os.Getenv("CEA_LOG_LEVEL"); v != "" {
		c.LogLevel = v
	}
	if v := os.Getenv("CEA_LOG_FORMAT"); v != "" {
		c.LogFormat = v
	}
}

// Validate validates the configuration.
func (c *Config) Validate() error {
	// Domains are optional at startup but required for optimization
	if len(c.Domains) > 0 {
		if err := utils.ValidateDomains(c.Domains); err != nil {
			return fmt.Errorf("invalid domains: %w", err)
		}
	}

	// Validate cron schedule
	if err := utils.ValidateCronSpec(c.CronSchedule); err != nil {
		return fmt.Errorf("invalid cron schedule: %w", err)
	}

	// Validate log level
	validLogLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
	if !validLogLevels[strings.ToLower(c.LogLevel)] {
		return fmt.Errorf("invalid log level: %s (must be debug, info, warn, or error)", c.LogLevel)
	}

	// Validate log format
	validLogFormats := map[string]bool{"text": true, "json": true}
	if !validLogFormats[strings.ToLower(c.LogFormat)] {
		return fmt.Errorf("invalid log format: %s (must be text or json)", c.LogFormat)
	}

	return nil
}

// parseDomainList parses a comma or space separated list of domains.
func parseDomainList(s string) []string {
	// Replace commas with spaces and split
	s = strings.ReplaceAll(s, ",", " ")
	fields := strings.Fields(s)

	result := make([]string, 0, len(fields))
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f != "" {
			result = append(result, f)
		}
	}

	return result
}

package config

import (
	"os"
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.CronSchedule != "0 */2 * * *" {
		t.Errorf("DefaultConfig() CronSchedule = %v, want %v", cfg.CronSchedule, "0 */2 * * *")
	}

	if cfg.CFSTVersion != "v2.3.4" {
		t.Errorf("DefaultConfig() CFSTVersion = %v, want %v", cfg.CFSTVersion, "v2.3.4")
	}

	if cfg.HostsPath != "/etc/hosts" {
		t.Errorf("DefaultConfig() HostsPath = %v, want %v", cfg.HostsPath, "/etc/hosts")
	}

	if cfg.LogLevel != "info" {
		t.Errorf("DefaultConfig() LogLevel = %v, want %v", cfg.LogLevel, "info")
	}

	if cfg.LogFormat != "json" {
		t.Errorf("DefaultConfig() LogFormat = %v, want %v", cfg.LogFormat, "json")
	}

	if !cfg.HealthCheckEnabled {
		t.Error("DefaultConfig() HealthCheckEnabled should be true")
	}

	if cfg.HealthCheckThreshold != 3 {
		t.Errorf("DefaultConfig() HealthCheckThreshold = %v, want %v", cfg.HealthCheckThreshold, 3)
	}
}

func TestParseDomainList(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "comma separated",
			input: "example.com,cdn.example.com,api.example.com",
			want:  []string{"example.com", "cdn.example.com", "api.example.com"},
		},
		{
			name:  "space separated",
			input: "example.com cdn.example.com api.example.com",
			want:  []string{"example.com", "cdn.example.com", "api.example.com"},
		},
		{
			name:  "mixed separators",
			input: "example.com, cdn.example.com api.example.com",
			want:  []string{"example.com", "cdn.example.com", "api.example.com"},
		},
		{
			name:  "with extra whitespace",
			input: "  example.com ,  cdn.example.com  ",
			want:  []string{"example.com", "cdn.example.com"},
		},
		{
			name:  "single domain",
			input: "example.com",
			want:  []string{"example.com"},
		},
		{
			name:  "empty string",
			input: "",
			want:  []string{},
		},
		{
			name:  "only whitespace",
			input: "   ",
			want:  []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseDomainList(tt.input)

			if len(got) != len(tt.want) {
				t.Errorf("parseDomainList() length = %v, want %v", len(got), len(tt.want))
				return
			}

			for i, domain := range got {
				if domain != tt.want[i] {
					t.Errorf("parseDomainList()[%d] = %v, want %v", i, domain, tt.want[i])
				}
			}
		})
	}
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*Config)
		wantErr bool
	}{
		{
			name:    "valid default config",
			modify:  func(c *Config) {},
			wantErr: false,
		},
		{
			name: "valid with domains",
			modify: func(c *Config) {
				c.Domains = []string{"example.com", "cdn.example.com"}
			},
			wantErr: false,
		},
		{
			name: "invalid log level",
			modify: func(c *Config) {
				c.LogLevel = "invalid"
			},
			wantErr: true,
		},
		{
			name: "invalid log format",
			modify: func(c *Config) {
				c.LogFormat = "invalid"
			},
			wantErr: true,
		},
		{
			name: "invalid health check threshold",
			modify: func(c *Config) {
				c.HealthCheckThreshold = 0
			},
			wantErr: true,
		},
		{
			name: "invalid health check request count",
			modify: func(c *Config) {
				c.HealthCheckRequestCount = 0
			},
			wantErr: true,
		},
		{
			name: "invalid health check timeout",
			modify: func(c *Config) {
				c.HealthCheckTimeout = 10 * time.Millisecond
			},
			wantErr: true,
		},
		{
			name: "valid debug log level",
			modify: func(c *Config) {
				c.LogLevel = "debug"
			},
			wantErr: false,
		},
		{
			name: "valid text log format",
			modify: func(c *Config) {
				c.LogFormat = "text"
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultConfig()
			tt.modify(cfg)

			err := cfg.Validate()

			if tt.wantErr && err == nil {
				t.Error("Validate() expected error, got nil")
			}

			if !tt.wantErr && err != nil {
				t.Errorf("Validate() unexpected error: %v", err)
			}
		})
	}
}

func TestLoadFromEnv(t *testing.T) {
	// Save original env vars
	origDomains := os.Getenv("CEA_DOMAINS")
	origCron := os.Getenv("CEA_CRON_SCHEDULE")
	origLogLevel := os.Getenv("CEA_LOG_LEVEL")

	// Restore after test
	defer func() {
		os.Setenv("CEA_DOMAINS", origDomains)
		os.Setenv("CEA_CRON_SCHEDULE", origCron)
		os.Setenv("CEA_LOG_LEVEL", origLogLevel)
	}()

	// Set test env vars
	os.Setenv("CEA_DOMAINS", "test1.com,test2.com")
	os.Setenv("CEA_CRON_SCHEDULE", "0 */4 * * *")
	os.Setenv("CEA_LOG_LEVEL", "debug")

	cfg := DefaultConfig()
	cfg.loadFromEnv()

	if len(cfg.Domains) != 2 {
		t.Errorf("loadFromEnv() Domains count = %v, want 2", len(cfg.Domains))
	}

	if cfg.Domains[0] != "test1.com" {
		t.Errorf("loadFromEnv() Domains[0] = %v, want test1.com", cfg.Domains[0])
	}

	if cfg.CronSchedule != "0 */4 * * *" {
		t.Errorf("loadFromEnv() CronSchedule = %v, want 0 */4 * * *", cfg.CronSchedule)
	}

	if cfg.LogLevel != "debug" {
		t.Errorf("loadFromEnv() LogLevel = %v, want debug", cfg.LogLevel)
	}
}

func TestLoadFromEnvHealthCheck(t *testing.T) {
	// Save original env vars
	origEnabled := os.Getenv("CEA_HEALTH_CHECK_ENABLED")
	origTimeout := os.Getenv("CEA_HEALTH_CHECK_TIMEOUT")
	origThreshold := os.Getenv("CEA_HEALTH_CHECK_THRESHOLD")

	// Restore after test
	defer func() {
		os.Setenv("CEA_HEALTH_CHECK_ENABLED", origEnabled)
		os.Setenv("CEA_HEALTH_CHECK_TIMEOUT", origTimeout)
		os.Setenv("CEA_HEALTH_CHECK_THRESHOLD", origThreshold)
	}()

	// Set test env vars
	os.Setenv("CEA_HEALTH_CHECK_ENABLED", "false")
	os.Setenv("CEA_HEALTH_CHECK_TIMEOUT", "5s")
	os.Setenv("CEA_HEALTH_CHECK_THRESHOLD", "5")

	cfg := DefaultConfig()
	cfg.loadFromEnv()

	if cfg.HealthCheckEnabled {
		t.Error("loadFromEnv() HealthCheckEnabled should be false")
	}

	if cfg.HealthCheckTimeout != 5*time.Second {
		t.Errorf("loadFromEnv() HealthCheckTimeout = %v, want 5s", cfg.HealthCheckTimeout)
	}

	if cfg.HealthCheckThreshold != 5 {
		t.Errorf("loadFromEnv() HealthCheckThreshold = %v, want 5", cfg.HealthCheckThreshold)
	}
}

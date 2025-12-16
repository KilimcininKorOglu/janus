package config

import (
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Mode != ModeICMP {
		t.Errorf("expected Mode to be ModeICMP, got %v", cfg.Mode)
	}
	if cfg.Interval != time.Second {
		t.Errorf("expected Interval to be 1s, got %v", cfg.Interval)
	}
	if cfg.Timeout != 5*time.Second {
		t.Errorf("expected Timeout to be 5s, got %v", cfg.Timeout)
	}
	if cfg.PayloadSize != 56 {
		t.Errorf("expected PayloadSize to be 56, got %d", cfg.PayloadSize)
	}
	if cfg.TTL != 64 {
		t.Errorf("expected TTL to be 64, got %d", cfg.TTL)
	}
	if cfg.Format != FormatText {
		t.Errorf("expected Format to be FormatText, got %v", cfg.Format)
	}
}

func TestDefaultPort(t *testing.T) {
	tests := []struct {
		mode     PingMode
		expected int
	}{
		{ModeICMP, 0},
		{ModeTCP, 80},
		{ModeUDP, 33434},
	}

	for _, tt := range tests {
		got := DefaultPort(tt.mode)
		if got != tt.expected {
			t.Errorf("DefaultPort(%v) = %d, want %d", tt.mode, got, tt.expected)
		}
	}
}

func TestPingModeString(t *testing.T) {
	tests := []struct {
		mode     PingMode
		expected string
	}{
		{ModeICMP, "icmp"},
		{ModeTCP, "tcp"},
		{ModeUDP, "udp"},
		{PingMode(99), "unknown"},
	}

	for _, tt := range tests {
		got := tt.mode.String()
		if got != tt.expected {
			t.Errorf("PingMode(%d).String() = %q, want %q", tt.mode, got, tt.expected)
		}
	}
}

func TestOutputFormatString(t *testing.T) {
	tests := []struct {
		format   OutputFormat
		expected string
	}{
		{FormatText, "text"},
		{FormatJSON, "json"},
		{FormatCSV, "csv"},
		{OutputFormat(99), "unknown"},
	}

	for _, tt := range tests {
		got := tt.format.String()
		if got != tt.expected {
			t.Errorf("OutputFormat(%d).String() = %q, want %q", tt.format, got, tt.expected)
		}
	}
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*Config)
		wantErr error
	}{
		{
			name:    "valid config",
			modify:  func(c *Config) { c.Targets = []string{"example.com"} },
			wantErr: nil,
		},
		{
			name:    "no targets",
			modify:  func(c *Config) {},
			wantErr: ErrNoTargets,
		},
		{
			name: "invalid interval",
			modify: func(c *Config) {
				c.Targets = []string{"example.com"}
				c.Interval = 0
			},
			wantErr: ErrInvalidInterval,
		},
		{
			name: "invalid timeout",
			modify: func(c *Config) {
				c.Targets = []string{"example.com"}
				c.Timeout = 0
			},
			wantErr: ErrInvalidTimeout,
		},
		{
			name: "invalid payload size negative",
			modify: func(c *Config) {
				c.Targets = []string{"example.com"}
				c.PayloadSize = -1
			},
			wantErr: ErrInvalidPayloadSize,
		},
		{
			name: "invalid payload size too large",
			modify: func(c *Config) {
				c.Targets = []string{"example.com"}
				c.PayloadSize = 70000
			},
			wantErr: ErrInvalidPayloadSize,
		},
		{
			name: "invalid TTL zero",
			modify: func(c *Config) {
				c.Targets = []string{"example.com"}
				c.TTL = 0
			},
			wantErr: ErrInvalidTTL,
		},
		{
			name: "invalid TTL too large",
			modify: func(c *Config) {
				c.Targets = []string{"example.com"}
				c.TTL = 256
			},
			wantErr: ErrInvalidTTL,
		},
		{
			name: "invalid port",
			modify: func(c *Config) {
				c.Targets = []string{"example.com"}
				c.Port = 70000
			},
			wantErr: ErrInvalidPort,
		},
		{
			name: "conflicting privilege flags",
			modify: func(c *Config) {
				c.Targets = []string{"example.com"}
				c.Privileged = true
				c.Unprivileged = true
			},
			wantErr: ErrConflictingPrivilegeFlags,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultConfig()
			tt.modify(cfg)
			err := cfg.Validate()
			if err != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

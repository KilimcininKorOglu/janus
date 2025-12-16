package cli

import (
	"os"
	"testing"
	"time"

	"github.com/keremgok/janus/internal/config"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		check   func(*config.Config) bool
		wantErr bool
	}{
		{
			name: "single target",
			args: []string{"example.com"},
			check: func(c *config.Config) bool {
				return len(c.Targets) == 1 && c.Targets[0] == "example.com"
			},
		},
		{
			name: "multiple targets",
			args: []string{"example.com", "google.com"},
			check: func(c *config.Config) bool {
				return len(c.Targets) == 2
			},
		},
		{
			name: "count flag short",
			args: []string{"-c", "10", "example.com"},
			check: func(c *config.Config) bool {
				return c.Count == 10
			},
		},
		{
			name: "count flag long",
			args: []string{"--count", "5", "example.com"},
			check: func(c *config.Config) bool {
				return c.Count == 5
			},
		},
		{
			name: "interval flag",
			args: []string{"-i", "0.5", "example.com"},
			check: func(c *config.Config) bool {
				return c.Interval == 500*time.Millisecond
			},
		},
		{
			name: "timeout flag",
			args: []string{"-W", "3", "example.com"},
			check: func(c *config.Config) bool {
				return c.Timeout == 3*time.Second
			},
		},
		{
			name: "tcp mode",
			args: []string{"--tcp", "example.com"},
			check: func(c *config.Config) bool {
				return c.Mode == config.ModeTCP
			},
		},
		{
			name: "tcp mode short",
			args: []string{"-T", "example.com"},
			check: func(c *config.Config) bool {
				return c.Mode == config.ModeTCP
			},
		},
		{
			name: "udp mode",
			args: []string{"--udp", "example.com"},
			check: func(c *config.Config) bool {
				return c.Mode == config.ModeUDP
			},
		},
		{
			name: "udp mode short",
			args: []string{"-U", "example.com"},
			check: func(c *config.Config) bool {
				return c.Mode == config.ModeUDP
			},
		},
		{
			name: "port flag",
			args: []string{"-p", "443", "example.com"},
			check: func(c *config.Config) bool {
				return c.Port == 443
			},
		},
		{
			name: "ipv4 flag",
			args: []string{"-4", "example.com"},
			check: func(c *config.Config) bool {
				return c.IPVersion == config.IPVersion4
			},
		},
		{
			name: "ipv6 flag",
			args: []string{"-6", "example.com"},
			check: func(c *config.Config) bool {
				return c.IPVersion == config.IPVersion6
			},
		},
		{
			name: "size flag",
			args: []string{"-s", "1024", "example.com"},
			check: func(c *config.Config) bool {
				return c.PayloadSize == 1024
			},
		},
		{
			name: "ttl flag",
			args: []string{"-t", "128", "example.com"},
			check: func(c *config.Config) bool {
				return c.TTL == 128
			},
		},
		{
			name: "dont fragment flag",
			args: []string{"-M", "example.com"},
			check: func(c *config.Config) bool {
				return c.DontFragment == true
			},
		},
		{
			name: "interface flag",
			args: []string{"-I", "eth0", "example.com"},
			check: func(c *config.Config) bool {
				return c.Interface == "eth0"
			},
		},
		{
			name: "format json",
			args: []string{"--format", "json", "example.com"},
			check: func(c *config.Config) bool {
				return c.Format == config.FormatJSON
			},
		},
		{
			name: "format csv",
			args: []string{"--format", "csv", "example.com"},
			check: func(c *config.Config) bool {
				return c.Format == config.FormatCSV
			},
		},
		{
			name: "output file",
			args: []string{"-o", "results.txt", "example.com"},
			check: func(c *config.Config) bool {
				return c.OutputFile == "results.txt"
			},
		},
		{
			name: "quiet mode",
			args: []string{"-q", "example.com"},
			check: func(c *config.Config) bool {
				return c.Quiet == true
			},
		},
		{
			name: "verbose mode",
			args: []string{"-v", "example.com"},
			check: func(c *config.Config) bool {
				return c.Verbose == true
			},
		},
		{
			name: "timestamp flag",
			args: []string{"-D", "example.com"},
			check: func(c *config.Config) bool {
				return c.Timestamp == true
			},
		},
		{
			name: "privileged flag",
			args: []string{"--privileged", "example.com"},
			check: func(c *config.Config) bool {
				return c.Privileged == true
			},
		},
		{
			name: "unprivileged flag",
			args: []string{"--unprivileged", "example.com"},
			check: func(c *config.Config) bool {
				return c.Unprivileged == true
			},
		},
		{
			name: "tcp with port default",
			args: []string{"--tcp", "example.com"},
			check: func(c *config.Config) bool {
				return c.Port == 80
			},
		},
		{
			name: "udp with port default",
			args: []string{"--udp", "example.com"},
			check: func(c *config.Config) bool {
				return c.Port == 33434
			},
		},
		{
			name:    "unknown flag",
			args:    []string{"--unknown", "example.com"},
			wantErr: true,
		},
		{
			name:    "missing port value",
			args:    []string{"-p"},
			wantErr: true,
		},
		{
			name:    "invalid port",
			args:    []string{"-p", "invalid", "example.com"},
			wantErr: true,
		},
		{
			name:    "invalid format",
			args:    []string{"--format", "xml", "example.com"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := ParseArgs(tt.args)
			if tt.wantErr {
				if err == nil {
					t.Errorf("ParseArgs() expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("ParseArgs() unexpected error: %v", err)
				return
			}
			if tt.check != nil && !tt.check(cfg) {
				t.Errorf("ParseArgs() check failed for args %v", tt.args)
			}
		})
	}
}

func TestParseDuration(t *testing.T) {
	tests := []struct {
		input    string
		expected time.Duration
		wantErr  bool
	}{
		{"1", time.Second, false},
		{"0.5", 500 * time.Millisecond, false},
		{"2.5", 2500 * time.Millisecond, false},
		{"1s", time.Second, false},
		{"500ms", 500 * time.Millisecond, false},
		{"1m", time.Minute, false},
		{"invalid", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := parseDuration(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("parseDuration(%q) expected error", tt.input)
				}
				return
			}
			if err != nil {
				t.Errorf("parseDuration(%q) unexpected error: %v", tt.input, err)
				return
			}
			if got != tt.expected {
				t.Errorf("parseDuration(%q) = %v, want %v", tt.input, got, tt.expected)
			}
		})
	}
}

func TestParseFormat(t *testing.T) {
	tests := []struct {
		input    string
		expected config.OutputFormat
		wantErr  bool
	}{
		{"text", config.FormatText, false},
		{"TEXT", config.FormatText, false},
		{"json", config.FormatJSON, false},
		{"JSON", config.FormatJSON, false},
		{"csv", config.FormatCSV, false},
		{"CSV", config.FormatCSV, false},
		{"xml", 0, true},
		{"invalid", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := parseFormat(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("parseFormat(%q) expected error", tt.input)
				}
				return
			}
			if err != nil {
				t.Errorf("parseFormat(%q) unexpected error: %v", tt.input, err)
				return
			}
			if got != tt.expected {
				t.Errorf("parseFormat(%q) = %v, want %v", tt.input, got, tt.expected)
			}
		})
	}
}

func TestLoadTargetsFromFile(t *testing.T) {
	// Create temp file
	content := "google.com\ncloudflare.com\n# comment\n\nexample.com\n"
	tmpfile, err := os.CreateTemp("", "targets*.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.WriteString(content); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	targets, err := loadTargetsFromFile(tmpfile.Name())
	if err != nil {
		t.Fatalf("loadTargetsFromFile() error: %v", err)
	}

	expected := []string{"google.com", "cloudflare.com", "example.com"}
	if len(targets) != len(expected) {
		t.Fatalf("expected %d targets, got %d", len(expected), len(targets))
	}

	for i, target := range targets {
		if target != expected[i] {
			t.Errorf("targets[%d] = %q, want %q", i, target, expected[i])
		}
	}
}

func TestLoadTargetsFromFileNotFound(t *testing.T) {
	_, err := loadTargetsFromFile("nonexistent_file_12345.txt")
	if err == nil {
		t.Error("expected error for non-existent file")
	}
}

func TestParseArgsWithTargetsFile(t *testing.T) {
	// Create temp file
	content := "target1.com\ntarget2.com\n"
	tmpfile, err := os.CreateTemp("", "targets*.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.WriteString(content); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	cfg, err := ParseArgs([]string{"--targets", tmpfile.Name()})
	if err != nil {
		t.Fatalf("ParseArgs() error: %v", err)
	}

	if len(cfg.Targets) != 2 {
		t.Errorf("expected 2 targets, got %d", len(cfg.Targets))
	}
}

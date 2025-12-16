// Package config provides configuration structures for Janus ping tool.
package config

import (
	"net"
	"time"
)

// PingMode represents the ping protocol mode.
type PingMode int

const (
	// ModeICMP uses ICMP Echo Request/Reply (requires privileges).
	ModeICMP PingMode = iota
	// ModeTCP uses TCP connection for latency measurement.
	ModeTCP
	// ModeUDP uses UDP packets for latency measurement.
	ModeUDP
)

// String returns the string representation of PingMode.
func (m PingMode) String() string {
	switch m {
	case ModeICMP:
		return "icmp"
	case ModeTCP:
		return "tcp"
	case ModeUDP:
		return "udp"
	default:
		return "unknown"
	}
}

// OutputFormat represents the output format type.
type OutputFormat int

const (
	// FormatText outputs human-readable text.
	FormatText OutputFormat = iota
	// FormatJSON outputs JSON format.
	FormatJSON
	// FormatCSV outputs CSV format.
	FormatCSV
)

// String returns the string representation of OutputFormat.
func (f OutputFormat) String() string {
	switch f {
	case FormatText:
		return "text"
	case FormatJSON:
		return "json"
	case FormatCSV:
		return "csv"
	default:
		return "unknown"
	}
}

// IPVersion represents the IP version preference.
type IPVersion int

const (
	// IPVersionAuto automatically selects IPv4 or IPv6.
	IPVersionAuto IPVersion = iota
	// IPVersion4 forces IPv4.
	IPVersion4
	// IPVersion6 forces IPv6.
	IPVersion6
)

// Config holds all configuration for a ping session.
type Config struct {
	// Target addresses to ping
	Targets []string

	// Protocol options
	Mode PingMode
	Port int // Port for TCP/UDP mode

	// Network options
	Interface   string      // Network interface name
	SourceIP    net.IP      // Source IP address
	IPVersion   IPVersion   // IP version preference
	
	// Timing options
	Count    int           // Number of pings (0 = continuous)
	Interval time.Duration // Interval between pings
	Timeout  time.Duration // Response timeout
	Deadline time.Duration // Total runtime limit (0 = no limit)

	// Packet options
	PayloadSize  int  // Payload size in bytes
	TTL          int  // Time To Live
	DontFragment bool // Set Don't Fragment flag

	// Output options
	Format          OutputFormat
	OutputFile      string // File to write output to
	Quiet           bool   // Only show summary
	Verbose         bool   // Detailed output
	Timestamp       bool   // Print timestamp before each line
	TimestampFormat string // Custom timestamp format
	NoColor         bool   // Disable colored output

	// Privilege options
	Privileged   bool // Require privileged mode
	Unprivileged bool // Force unprivileged mode
}

// DefaultConfig returns a Config with default values.
func DefaultConfig() *Config {
	return &Config{
		Mode:        ModeICMP,
		Port:        0, // Will be set based on mode
		IPVersion:   IPVersionAuto,
		Count:       0, // Continuous
		Interval:    time.Second,
		Timeout:     5 * time.Second,
		Deadline:    0,
		PayloadSize: 56,
		TTL:         64,
		Format:      FormatText,
	}
}

// DefaultPort returns the default port for the given mode.
func DefaultPort(mode PingMode) int {
	switch mode {
	case ModeTCP:
		return 80
	case ModeUDP:
		return 33434
	default:
		return 0
	}
}

// Validate checks if the configuration is valid.
func (c *Config) Validate() error {
	if len(c.Targets) == 0 {
		return ErrNoTargets
	}
	if c.Interval <= 0 {
		return ErrInvalidInterval
	}
	if c.Timeout <= 0 {
		return ErrInvalidTimeout
	}
	if c.PayloadSize < 0 || c.PayloadSize > 65507 {
		return ErrInvalidPayloadSize
	}
	if c.TTL < 1 || c.TTL > 255 {
		return ErrInvalidTTL
	}
	if c.Port < 0 || c.Port > 65535 {
		return ErrInvalidPort
	}
	if c.Privileged && c.Unprivileged {
		return ErrConflictingPrivilegeFlags
	}
	return nil
}

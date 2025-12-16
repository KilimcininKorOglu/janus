// Package cli provides command-line argument parsing for Janus.
package cli

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/keremgok/janus/internal/config"
)

// Version information (set via ldflags).
var (
	Version   = "dev"
	Commit    = "unknown"
	BuildTime = "unknown"
)

// ParseArgs parses command-line arguments and returns a Config.
func ParseArgs(args []string) (*config.Config, error) {
	cfg := config.DefaultConfig()
	
	var targets []string
	var targetsFile string
	i := 0
	
	for i < len(args) {
		arg := args[i]
		
		switch {
		// Help
		case arg == "-h" || arg == "--help":
			PrintHelp()
			os.Exit(0)
		
		// Version
		case arg == "-V" || arg == "--version":
			PrintVersion()
			os.Exit(0)
		
		// List interfaces
		case arg == "--list-interfaces":
			return nil, ErrListInterfaces
		
		// Protocol options
		case arg == "--icmp":
			cfg.Mode = config.ModeICMP
		case arg == "-T" || arg == "--tcp":
			cfg.Mode = config.ModeTCP
		case arg == "-U" || arg == "--udp":
			cfg.Mode = config.ModeUDP
		case arg == "-p" || arg == "--port":
			i++
			if i >= len(args) {
				return nil, fmt.Errorf("missing value for %s", arg)
			}
			port, err := strconv.Atoi(args[i])
			if err != nil {
				return nil, fmt.Errorf("invalid port: %s", args[i])
			}
			cfg.Port = port
		
		// Network options
		case arg == "-I" || arg == "--interface":
			i++
			if i >= len(args) {
				return nil, fmt.Errorf("missing value for %s", arg)
			}
			cfg.Interface = args[i]
		case arg == "--source-ip":
			i++
			if i >= len(args) {
				return nil, fmt.Errorf("missing value for %s", arg)
			}
			ip := net.ParseIP(args[i])
			if ip == nil {
				return nil, fmt.Errorf("invalid source IP: %s", args[i])
			}
			cfg.SourceIP = ip
		case arg == "-4" || arg == "--ipv4":
			cfg.IPVersion = config.IPVersion4
		case arg == "-6" || arg == "--ipv6":
			cfg.IPVersion = config.IPVersion6
		
		// Timing options
		case arg == "-c" || arg == "--count":
			i++
			if i >= len(args) {
				return nil, fmt.Errorf("missing value for %s", arg)
			}
			count, err := strconv.Atoi(args[i])
			if err != nil || count < 0 {
				return nil, fmt.Errorf("invalid count: %s", args[i])
			}
			cfg.Count = count
		case arg == "-i" || arg == "--interval":
			i++
			if i >= len(args) {
				return nil, fmt.Errorf("missing value for %s", arg)
			}
			interval, err := parseDuration(args[i])
			if err != nil {
				return nil, fmt.Errorf("invalid interval: %s", args[i])
			}
			cfg.Interval = interval
		case arg == "-W" || arg == "--timeout":
			i++
			if i >= len(args) {
				return nil, fmt.Errorf("missing value for %s", arg)
			}
			timeout, err := parseDuration(args[i])
			if err != nil {
				return nil, fmt.Errorf("invalid timeout: %s", args[i])
			}
			cfg.Timeout = timeout
		case arg == "-w" || arg == "--deadline":
			i++
			if i >= len(args) {
				return nil, fmt.Errorf("missing value for %s", arg)
			}
			deadline, err := parseDuration(args[i])
			if err != nil {
				return nil, fmt.Errorf("invalid deadline: %s", args[i])
			}
			cfg.Deadline = deadline
		
		// Packet options
		case arg == "-s" || arg == "--size":
			i++
			if i >= len(args) {
				return nil, fmt.Errorf("missing value for %s", arg)
			}
			size, err := strconv.Atoi(args[i])
			if err != nil {
				return nil, fmt.Errorf("invalid size: %s", args[i])
			}
			cfg.PayloadSize = size
		case arg == "-t" || arg == "--ttl":
			i++
			if i >= len(args) {
				return nil, fmt.Errorf("missing value for %s", arg)
			}
			ttl, err := strconv.Atoi(args[i])
			if err != nil {
				return nil, fmt.Errorf("invalid TTL: %s", args[i])
			}
			cfg.TTL = ttl
		case arg == "-M" || arg == "--dont-fragment":
			cfg.DontFragment = true
		
		// Output options
		case arg == "--format":
			i++
			if i >= len(args) {
				return nil, fmt.Errorf("missing value for %s", arg)
			}
			format, err := parseFormat(args[i])
			if err != nil {
				return nil, err
			}
			cfg.Format = format
		case arg == "-o" || arg == "--output":
			i++
			if i >= len(args) {
				return nil, fmt.Errorf("missing value for %s", arg)
			}
			cfg.OutputFile = args[i]
		case arg == "-q" || arg == "--quiet":
			cfg.Quiet = true
		case arg == "-v" || arg == "--verbose":
			cfg.Verbose = true
		case arg == "-D" || arg == "--timestamp":
			cfg.Timestamp = true
		case arg == "--timestamp-format":
			i++
			if i >= len(args) {
				return nil, fmt.Errorf("missing value for %s", arg)
			}
			cfg.TimestampFormat = args[i]
			cfg.Timestamp = true
		case arg == "--no-color":
			cfg.NoColor = true
		
		// Privilege options
		case arg == "--privileged":
			cfg.Privileged = true
		case arg == "--unprivileged":
			cfg.Unprivileged = true
		
		// Targets file
		case arg == "--targets":
			i++
			if i >= len(args) {
				return nil, fmt.Errorf("missing value for %s", arg)
			}
			targetsFile = args[i]
		
		// Unknown flag
		case strings.HasPrefix(arg, "-"):
			return nil, fmt.Errorf("unknown flag: %s", arg)
		
		// Target (positional argument)
		default:
			targets = append(targets, arg)
		}
		
		i++
	}
	
	// Load targets from file if specified
	if targetsFile != "" {
		fileTargets, err := loadTargetsFromFile(targetsFile)
		if err != nil {
			return nil, fmt.Errorf("failed to load targets from file: %w", err)
		}
		targets = append(targets, fileTargets...)
	}
	
	cfg.Targets = targets
	
	// Set default port if not specified
	if cfg.Port == 0 {
		cfg.Port = config.DefaultPort(cfg.Mode)
	}
	
	return cfg, nil
}

// loadTargetsFromFile reads targets from a file, one per line.
func loadTargetsFromFile(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	
	var targets []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		targets = append(targets, line)
	}
	
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	
	return targets, nil
}

// parseDuration parses a duration string that can be in seconds (float) or Go duration format.
func parseDuration(s string) (time.Duration, error) {
	// Try parsing as a number (seconds)
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return time.Duration(f * float64(time.Second)), nil
	}
	// Try parsing as Go duration
	return time.ParseDuration(s)
}

// parseFormat parses the output format string.
func parseFormat(s string) (config.OutputFormat, error) {
	switch strings.ToLower(s) {
	case "text":
		return config.FormatText, nil
	case "json":
		return config.FormatJSON, nil
	case "csv":
		return config.FormatCSV, nil
	default:
		return config.FormatText, fmt.Errorf("invalid format: %s (must be text, json, or csv)", s)
	}
}

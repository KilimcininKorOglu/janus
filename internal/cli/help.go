// Package cli provides command-line argument parsing for Janus.
package cli

import (
	"fmt"
	"os"
)

const helpText = `JANUS - Cross-Platform Network Ping Tool

USAGE:
    janus [OPTIONS] TARGET [TARGET...]

TARGET:
    Hostname, IPv4, or IPv6 address to ping

PROTOCOL OPTIONS:
    --icmp              Use ICMP ping (default, requires privileges)
    -T, --tcp           Use TCP ping
    -U, --udp           Use UDP ping
    -p, --port PORT     Port for TCP/UDP ping (default: 80 for TCP, 33434 for UDP)

NETWORK OPTIONS:
    -I, --interface IF  Network interface to use
    --source-ip IP      Source IP address
    -4, --ipv4          Force IPv4
    -6, --ipv6          Force IPv6
    --list-interfaces   List available network interfaces

TIMING OPTIONS:
    -c, --count N       Stop after N pings
    -i, --interval SEC  Seconds between pings (default: 1)
    -W, --timeout SEC   Response timeout (default: 5)
    -w, --deadline SEC  Total runtime limit

PACKET OPTIONS:
    -s, --size BYTES    Payload size (default: 56)
    -t, --ttl N         Time To Live (default: 64)
    -M, --dont-fragment Set Don't Fragment flag

OUTPUT OPTIONS:
    --format FORMAT     Output format: text, json, csv (default: text)
    -o, --output FILE   Write output to file
    -q, --quiet         Only show summary
    -v, --verbose       Verbose output
    -D, --timestamp     Print timestamp before each line
    --timestamp-format  Custom timestamp format (Go time format)
    --no-color          Disable colored output

PRIVILEGE OPTIONS:
    --privileged        Require privileged mode (fail if not available)
    --unprivileged      Force unprivileged mode

INPUT OPTIONS:
    --targets FILE      Read targets from file (one per line)

GENERAL OPTIONS:
    -h, --help          Show this help
    -V, --version       Show version

EXAMPLES:
    janus example.com
    janus -c 5 -I eth0 example.com
    janus --tcp -p 443 example.com
    janus --format json -o results.json example.com
    janus -4 -s 1024 -t 128 example.com
    janus --targets hosts.txt -c 3

EXIT CODES:
    0   Success - all packets received
    1   Error - general error
    2   Partial - some packets lost
    64  Usage error - invalid arguments
    65  No route to host
    68  Host unknown
    69  Permission denied
`

// PrintHelp prints the help message to stdout.
func PrintHelp() {
	fmt.Print(helpText)
}

// PrintUsageError prints a usage error message to stderr.
func PrintUsageError(msg string) {
	fmt.Fprintf(os.Stderr, "Error: %s\n", msg)
	fmt.Fprintf(os.Stderr, "Try 'janus --help' for more information.\n")
}

// PrintVersion prints version information to stdout.
func PrintVersion() {
	fmt.Printf("janus version %s\n", Version)
	if Commit != "unknown" {
		fmt.Printf("  commit: %s\n", Commit)
	}
	if BuildTime != "unknown" {
		fmt.Printf("  built:  %s\n", BuildTime)
	}
}

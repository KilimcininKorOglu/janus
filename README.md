# Janus

**Cross-Platform Network Ping Tool**

Janus is a network ping tool written in Go with zero external dependencies. It supports ICMP, TCP, and UDP protocols with IPv4/IPv6 compatibility and network interface selection.

Named after Janus, the Roman god of doors and transitions, this tool provides a gateway to understanding your network connectivity.

## Features

- 🔧 **Zero Dependencies** - Uses only Go standard library
- 🌐 **Cross-Platform** - Works on Windows, Linux, macOS, and BSD
- 📡 **Multiple Protocols** - ICMP, TCP, and UDP ping modes
- 🔄 **IPv4/IPv6 Support** - Dual-stack with auto-detection
- 🎯 **Interface Selection** - Choose specific network interface
- 📊 **Multiple Output Formats** - Text, JSON, and CSV
- ⚡ **Single Binary** - Easy deployment

## Installation

### Pre-built Binaries

Download from the [releases page](https://github.com/keremgok/janus/releases).

### From Source

```bash
go install github.com/keremgok/janus/cmd/janus@latest
```

### Build from Source

```bash
git clone https://github.com/keremgok/janus.git
cd janus
go build -o janus ./cmd/janus
```

## Quick Start

```bash
# Basic ICMP ping (requires admin/root for ICMP)
janus example.com

# TCP ping (no special privileges needed)
janus --tcp -p 443 example.com

# UDP ping
janus --udp -p 53 example.com

# Ping with count
janus -c 5 example.com

# List network interfaces
janus --list-interfaces
```

## Usage

```
USAGE:
    janus [OPTIONS] TARGET [TARGET...]

TARGET:
    Hostname, IPv4, or IPv6 address to ping

PROTOCOL OPTIONS:
    --icmp              Use ICMP ping (default, requires privileges)
    -T, --tcp           Use TCP ping
    -U, --udp           Use UDP ping
    -p, --port PORT     Port for TCP/UDP ping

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

EXAMPLES:
    janus example.com
    janus -c 5 -I eth0 example.com
    janus --tcp -p 443 example.com
    janus --format json -o results.json example.com
```

## Output Examples

### Text Output (Default)

```
JANUS ping example.com (93.184.216.34)
56 bytes of data, icmp mode

[2024-12-16 10:30:01.123] 64 bytes from 93.184.216.34: icmp_seq=1 ttl=56 time=12.3 ms
[2024-12-16 10:30:02.125] 64 bytes from 93.184.216.34: icmp_seq=2 ttl=56 time=11.8 ms
^C
--- example.com ping statistics ---
2 packets transmitted, 2 received, 0.0% packet loss, time 1002ms
rtt min/avg/max/stddev = 11.80/12.05/12.30/0.25 ms
```

### JSON Output

```bash
janus --format json -c 2 example.com
```

### CSV Output

```bash
janus --format csv -c 10 example.com
```

## Privileges

- **ICMP ping** requires administrator/root privileges on most systems
- **TCP/UDP ping** works without special privileges
- Janus will automatically fall back to TCP mode if ICMP is unavailable

## License

MIT License - see [LICENSE](LICENSE) for details.

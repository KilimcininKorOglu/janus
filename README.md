# Janus

Cross-Platform Network Ping Tool

Janus is a network ping tool written in Go with zero external dependencies. It supports ICMP, TCP, and UDP protocols with IPv4/IPv6 compatibility and network interface selection.

Named after Janus, the Roman god of doors and transitions, this tool provides a gateway to understanding your network connectivity.

## Features

- Zero Dependencies - Uses only Go standard library
- Cross-Platform - Works on Windows, Linux, macOS, and BSD
- Multiple Protocols - ICMP, TCP, and UDP ping modes
- IPv4/IPv6 Support - Dual-stack with auto-detection
- Interface Selection - Choose specific network interface
- Multiple Output Formats - Text, JSON, and CSV
- Multiple Targets - Ping multiple hosts sequentially
- Single Binary - Easy deployment

## Comparison with Standard Ping

| Feature             | ping | fping | goping | Janus |
|---------------------|:----:|:-----:|:------:|:-----:|
| ICMP ping           |  +   |   +   |   +    |   +   |
| TCP ping            |  -   |   -   |   +    |   +   |
| UDP ping            |  -   |   -   |   +    |   +   |
| Interface selection |  ~   |   +   |   -    |   +   |
| IPv6 support        |  +   |   +   |   +    |   +   |
| JSON output         |  -   |   -   |   -    |   +   |
| CSV output          |  -   |   -   |   -    |   +   |
| Multiple targets    |  -   |   +   |   +    |   +   |
| Targets from file   |  -   |   +   |   -    |   +   |
| Zero dependencies   |  -   |   -   |   -    |   +   |
| Single binary       |  -   |   -   |   +    |   +   |
| Unprivileged mode   |  -   |   -   |   +    |   +   |
| Cross-platform      |  ~   |   ~   |   +    |   +   |
| Custom timestamp    |  -   |   -   |   -    |   +   |
| Verbose config      |  -   |   -   |   -    |   +   |

`+` Supported | `-` Not supported | `~` Limited support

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
    -h, --help          Show help
    -V, --version       Show version
```

## Examples

### Basic ICMP Ping

```
$ janus -c 2 8.8.8.8
JANUS ping 8.8.8.8
56 bytes of data, icmp mode
64 bytes from 8.8.8.8: icmp_seq=1 ttl=116 time=19.5 ms
64 bytes from 8.8.8.8: icmp_seq=2 ttl=116 time=19.0 ms

--- 8.8.8.8 ping statistics ---
2 packets transmitted, 2 received, 0.0% packet loss, time 1039ms
rtt min/avg/max/stddev = 19.04/19.28/19.52/0.24 ms
```

### TCP Ping

```
$ janus -T -p 443 -c 2 google.com
JANUS ping google.com (216.58.212.46)
56 bytes of data, tcp mode
0 bytes from 216.58.212.46: icmp_seq=1 ttl=0 time=1.1 ms
0 bytes from 216.58.212.46: icmp_seq=2 ttl=0 time=0.9 ms

--- google.com ping statistics ---
2 packets transmitted, 2 received, 0.0% packet loss, time 1002ms
rtt min/avg/max/stddev = 0.90/1.00/1.10/0.10 ms
```

### UDP Ping

```
$ janus -U -p 53 -c 1 8.8.8.8
JANUS ping 8.8.8.8
56 bytes of data, udp mode
56 bytes from 8.8.8.8: icmp_seq=1 ttl=0 time=5001.3 ms

--- 8.8.8.8 ping statistics ---
1 packets transmitted, 1 received, 0.0% packet loss, time 5001ms
rtt min/avg/max/stddev = 5001.30/5001.30/5001.30/0.00 ms
```

### IPv6 Ping

```
$ janus -c 2 ::1
JANUS ping ::1
56 bytes of data, icmp mode
64 bytes from ::1: icmp_seq=1 ttl=0 time=0.5 ms
64 bytes from ::1: icmp_seq=2 ttl=0 time=0.0 ms

--- ::1 ping statistics ---
2 packets transmitted, 2 received, 0.0% packet loss, time 1000ms
rtt min/avg/max/stddev = 0.00/0.26/0.51/0.26 ms
```

### Custom Timing Options

```
$ janus -c 3 -i 0.5 -W 2 8.8.8.8
JANUS ping 8.8.8.8
56 bytes of data, icmp mode
64 bytes from 8.8.8.8: icmp_seq=1 ttl=116 time=19.1 ms
64 bytes from 8.8.8.8: icmp_seq=2 ttl=116 time=18.8 ms
64 bytes from 8.8.8.8: icmp_seq=3 ttl=116 time=19.0 ms

--- 8.8.8.8 ping statistics ---
3 packets transmitted, 3 received, 0.0% packet loss, time 1058ms
rtt min/avg/max/stddev = 18.84/18.96/19.08/0.10 ms
```

### Custom Payload Size and TTL

```
$ janus -s 100 -t 128 -c 1 8.8.8.8
JANUS ping 8.8.8.8
100 bytes of data, icmp mode
108 bytes from 8.8.8.8: icmp_seq=1 ttl=116 time=19.3 ms

--- 8.8.8.8 ping statistics ---
1 packets transmitted, 1 received, 0.0% packet loss, time 19ms
rtt min/avg/max/stddev = 19.30/19.30/19.30/0.00 ms
```

### JSON Output

```
$ janus --format json -c 2 8.8.8.8
{
  "target": {
    "host": "8.8.8.8",
    "ip": "8.8.8.8",
    "ip_version": 4
  },
  "config": {
    "mode": "icmp",
    "payload_size": 56,
    "ttl": 64,
    "timeout": "5s",
    "interval": "1s"
  },
  "results": [
    {
      "seq": 1,
      "timestamp": "2025-12-16T07:51:11.320Z",
      "bytes": 64,
      "ttl": 116,
      "time_ms": 19.415,
      "status": "success"
    },
    {
      "seq": 2,
      "timestamp": "2025-12-16T07:51:12.340Z",
      "bytes": 64,
      "ttl": 116,
      "time_ms": 19.188,
      "status": "success"
    }
  ],
  "statistics": {
    "packets_transmitted": 2,
    "packets_received": 2,
    "packet_loss_percent": 0,
    "time_ms": 1038,
    "rtt": {
      "min_ms": 19.188,
      "avg_ms": 19.301,
      "max_ms": 19.415,
      "stddev_ms": 0.113
    }
  }
}
```

### CSV Output

```
$ janus --format csv -c 2 8.8.8.8
seq,timestamp,target_ip,bytes,ttl,time_ms,status
1,2025-12-16T07:51:18.366Z,8.8.8.8,64,116,18.27,success
2,2025-12-16T07:51:19.385Z,8.8.8.8,64,116,18.89,success

# Statistics
# packets_transmitted,2
# packets_received,2
# packet_loss_percent,0.00
# total_time_ms,1038
# rtt_min_ms,18.27
# rtt_avg_ms,18.58
# rtt_max_ms,18.89
# rtt_stddev_ms,0.31
```

### Quiet Mode

```
$ janus -q -c 3 8.8.8.8

--- 8.8.8.8 ping statistics ---
3 packets transmitted, 3 received, 0.0% packet loss, time 2058ms
rtt min/avg/max/stddev = 18.50/18.86/19.06/0.26 ms
```

### Verbose Mode

```
$ janus -v -c 1 google.com
JANUS ping google.com (216.58.212.46)
56 bytes of data, icmp mode
--- Configuration ---
  Target:      google.com
  IP Address:  216.58.212.46
  Mode:        icmp
  Payload:     56 bytes
  TTL:         64
  Timeout:     5s
  Interval:    1s
  Count:       1
---------------------
64 bytes from 216.58.212.46: icmp_seq=1 ttl=116 time=17.2 ms

--- google.com ping statistics ---
1 packets transmitted, 1 received, 0.0% packet loss, time 18ms
rtt min/avg/max/stddev = 17.20/17.20/17.20/0.00 ms
```

### Timestamp Output

```
$ janus -D -c 2 8.8.8.8
JANUS ping 8.8.8.8
56 bytes of data, icmp mode
[2025-12-16 10:51:36.092] 64 bytes from 8.8.8.8: icmp_seq=1 ttl=116 time=18.8 ms
[2025-12-16 10:51:37.112] 64 bytes from 8.8.8.8: icmp_seq=2 ttl=116 time=19.1 ms

--- 8.8.8.8 ping statistics ---
2 packets transmitted, 2 received, 0.0% packet loss, time 1038ms
rtt min/avg/max/stddev = 18.79/18.93/19.06/0.13 ms
```

### Custom Timestamp Format

```
$ janus --timestamp-format "15:04:05" -c 2 8.8.8.8
JANUS ping 8.8.8.8
56 bytes of data, icmp mode
[10:51:41] 64 bytes from 8.8.8.8: icmp_seq=1 ttl=116 time=18.6 ms
[10:51:42] 64 bytes from 8.8.8.8: icmp_seq=2 ttl=116 time=18.9 ms

--- 8.8.8.8 ping statistics ---
2 packets transmitted, 2 received, 0.0% packet loss, time 1038ms
rtt min/avg/max/stddev = 18.58/18.76/18.94/0.18 ms
```

### Multiple Targets

```
$ janus -c 1 google.com cloudflare.com
JANUS ping google.com (216.58.212.46)
56 bytes of data, icmp mode
64 bytes from 216.58.212.46: icmp_seq=1 ttl=116 time=18.2 ms

--- google.com ping statistics ---
1 packets transmitted, 1 received, 0.0% packet loss, time 18ms
rtt min/avg/max/stddev = 18.24/18.24/18.24/0.00 ms

JANUS ping cloudflare.com (104.16.133.229)
56 bytes of data, icmp mode
64 bytes from 104.16.133.229: icmp_seq=1 ttl=57 time=8.5 ms

--- cloudflare.com ping statistics ---
1 packets transmitted, 1 received, 0.0% packet loss, time 8ms
rtt min/avg/max/stddev = 8.50/8.50/8.50/0.00 ms
```

### Targets from File

Create a file `hosts.txt`:
```
8.8.8.8
# Google DNS
1.1.1.1
```

Then run:
```
$ janus --targets hosts.txt -c 1
JANUS ping 8.8.8.8
56 bytes of data, icmp mode
64 bytes from 8.8.8.8: icmp_seq=1 ttl=116 time=18.7 ms

--- 8.8.8.8 ping statistics ---
1 packets transmitted, 1 received, 0.0% packet loss, time 18ms
rtt min/avg/max/stddev = 18.67/18.67/18.67/0.00 ms

JANUS ping 1.1.1.1
56 bytes of data, icmp mode
64 bytes from 1.1.1.1: icmp_seq=1 ttl=57 time=9.1 ms

--- 1.1.1.1 ping statistics ---
1 packets transmitted, 1 received, 0.0% packet loss, time 9ms
rtt min/avg/max/stddev = 9.12/9.12/9.12/0.00 ms
```

### Output to File

```
$ janus -o results.txt -c 2 8.8.8.8
$ cat results.txt
JANUS ping 8.8.8.8
56 bytes of data, icmp mode
64 bytes from 8.8.8.8: icmp_seq=1 ttl=116 time=19.2 ms
64 bytes from 8.8.8.8: icmp_seq=2 ttl=116 time=19.2 ms

--- 8.8.8.8 ping statistics ---
2 packets transmitted, 2 received, 0.0% packet loss, time 1039ms
rtt min/avg/max/stddev = 19.19/19.22/19.24/0.02 ms
```

### JSON Output to File

```
$ janus --format json -o results.json -c 1 8.8.8.8
```

### Deadline (Total Runtime Limit)

```
$ janus -w 3 8.8.8.8
JANUS ping 8.8.8.8
56 bytes of data, icmp mode
64 bytes from 8.8.8.8: icmp_seq=1 ttl=116 time=18.9 ms
64 bytes from 8.8.8.8: icmp_seq=2 ttl=116 time=18.5 ms
64 bytes from 8.8.8.8: icmp_seq=3 ttl=116 time=18.5 ms

--- 8.8.8.8 ping statistics ---
3 packets transmitted, 3 received, 0.0% packet loss, time 2999ms
rtt min/avg/max/stddev = 18.50/18.65/18.92/0.19 ms
```

### List Network Interfaces

```
$ janus --list-interfaces
INDEX  NAME            IPv4               IPv6                                    STATUS
------------------------------------------------------------------------------------------
1      lo              127.0.0.1          ::1                                     up
2      eth0            192.168.1.100      fe80::1                                 up
3      wlan0           192.168.1.101      fe80::2                                 up
```

## Exit Codes

| Code | Meaning                        |
|------|--------------------------------|
| 0    | Success - all packets received |
| 1    | Error - general error          |
| 2    | Partial - some packets lost    |
| 64   | Usage error - invalid arguments|
| 65   | No route to host               |
| 68   | Host unknown                   |
| 69   | Permission denied              |

## Privileges

- ICMP ping requires administrator/root privileges on most systems
- TCP/UDP ping works without special privileges
- Janus will automatically fall back to TCP mode if ICMP is unavailable

## Building

```bash
# Build for current platform
go build -o janus ./cmd/janus

# Build for Windows
GOOS=windows GOARCH=amd64 go build -o janus.exe ./cmd/janus

# Build for Linux
GOOS=linux GOARCH=amd64 go build -o janus ./cmd/janus

# Build for macOS
GOOS=darwin GOARCH=amd64 go build -o janus ./cmd/janus

# Run tests
go test -v ./...
```

## License

MIT License - see [LICENSE](LICENSE) for details.

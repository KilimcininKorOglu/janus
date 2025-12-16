package output

import (
	"net"
	"strings"
	"testing"
	"time"

	"github.com/keremgok/janus/internal/config"
	"github.com/keremgok/janus/internal/ping"
	"github.com/keremgok/janus/internal/stats"
)

func TestTextFormatterFormatHeader(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Targets = []string{"example.com"}

	formatter := NewTextFormatter(cfg)
	header := formatter.FormatHeader(cfg, "93.184.216.34")

	if !strings.Contains(header, "JANUS ping") {
		t.Error("header should contain 'JANUS ping'")
	}
	if !strings.Contains(header, "example.com") {
		t.Error("header should contain target hostname")
	}
	if !strings.Contains(header, "93.184.216.34") {
		t.Error("header should contain target IP")
	}
	if !strings.Contains(header, "icmp") {
		t.Error("header should contain mode")
	}
}

func TestTextFormatterFormatResult(t *testing.T) {
	cfg := config.DefaultConfig()
	formatter := NewTextFormatter(cfg)

	tests := []struct {
		name     string
		result   *ping.PingResult
		contains []string
	}{
		{
			name: "success",
			result: &ping.PingResult{
				Seq:       1,
				Timestamp: time.Now(),
				Target:    net.ParseIP("93.184.216.34"),
				Bytes:     64,
				TTL:       56,
				RTT:       12300 * time.Microsecond,
				Status:    ping.StatusSuccess,
			},
			contains: []string{"64 bytes", "93.184.216.34", "icmp_seq=1", "ttl=56", "12.3 ms"},
		},
		{
			name: "timeout",
			result: &ping.PingResult{
				Seq:    2,
				Status: ping.StatusTimeout,
			},
			contains: []string{"timeout", "icmp_seq 2"},
		},
		{
			name: "unreachable",
			result: &ping.PingResult{
				Seq:    3,
				Status: ping.StatusUnreachable,
			},
			contains: []string{"unreachable", "icmp_seq 3"},
		},
		{
			name: "ttl exceeded",
			result: &ping.PingResult{
				Seq:    4,
				Status: ping.StatusTTLExceeded,
			},
			contains: []string{"TTL exceeded", "icmp_seq 4"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output := formatter.FormatResult(tt.result)
			for _, s := range tt.contains {
				if !strings.Contains(output, s) {
					t.Errorf("output should contain %q, got %q", s, output)
				}
			}
		})
	}
}

func TestTextFormatterFormatResultWithTimestamp(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Timestamp = true

	formatter := NewTextFormatter(cfg)
	result := &ping.PingResult{
		Seq:       1,
		Timestamp: time.Date(2024, 12, 16, 10, 30, 0, 0, time.Local),
		Target:    net.ParseIP("93.184.216.34"),
		Bytes:     64,
		TTL:       56,
		RTT:       12 * time.Millisecond,
		Status:    ping.StatusSuccess,
	}

	output := formatter.FormatResult(result)
	if !strings.Contains(output, "[2024-12-16") {
		t.Error("output should contain timestamp")
	}
}

func TestTextFormatterFormatStats(t *testing.T) {
	cfg := config.DefaultConfig()
	formatter := NewTextFormatter(cfg)

	s := &stats.Statistics{
		PacketsSent:     10,
		PacketsReceived: 8,
		PacketLoss:      20.0,
		MinRTT:          10 * time.Millisecond,
		MaxRTT:          30 * time.Millisecond,
		AvgRTT:          20 * time.Millisecond,
		StdDevRTT:       5 * time.Millisecond,
		TotalTime:       10 * time.Second,
	}

	output := formatter.FormatStats(s, "example.com")

	expectedStrings := []string{
		"example.com ping statistics",
		"10 packets transmitted",
		"8 received",
		"20.0% packet loss",
		"rtt min/avg/max/stddev",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(output, expected) {
			t.Errorf("stats output should contain %q", expected)
		}
	}
}

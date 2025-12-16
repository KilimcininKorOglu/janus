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

func TestCSVFormatterFormatHeader(t *testing.T) {
	cfg := config.DefaultConfig()
	formatter := NewCSVFormatter(cfg)

	header := formatter.FormatHeader(cfg, "93.184.216.34")

	expectedFields := []string{"seq", "timestamp", "target_ip", "bytes", "ttl", "time_ms", "status"}
	for _, field := range expectedFields {
		if !strings.Contains(header, field) {
			t.Errorf("header should contain %q", field)
		}
	}

	// Second call should return empty (header already printed)
	header2 := formatter.FormatHeader(cfg, "93.184.216.34")
	if header2 != "" {
		t.Error("second header call should return empty string")
	}
}

func TestCSVFormatterFormatResult(t *testing.T) {
	cfg := config.DefaultConfig()
	formatter := NewCSVFormatter(cfg)

	result := &ping.PingResult{
		Seq:       1,
		Timestamp: time.Date(2024, 12, 16, 10, 30, 0, 123000000, time.UTC),
		Target:    net.ParseIP("93.184.216.34"),
		Bytes:     64,
		TTL:       56,
		RTT:       12300 * time.Microsecond,
		Status:    ping.StatusSuccess,
	}

	output := formatter.FormatResult(result)

	// Check CSV format
	parts := strings.Split(output, ",")
	if len(parts) != 7 {
		t.Errorf("expected 7 CSV fields, got %d", len(parts))
	}

	if parts[0] != "1" {
		t.Errorf("expected seq '1', got %q", parts[0])
	}
	if parts[2] != "93.184.216.34" {
		t.Errorf("expected target_ip '93.184.216.34', got %q", parts[2])
	}
	if parts[3] != "64" {
		t.Errorf("expected bytes '64', got %q", parts[3])
	}
	if parts[4] != "56" {
		t.Errorf("expected ttl '56', got %q", parts[4])
	}
	if parts[6] != "success" {
		t.Errorf("expected status 'success', got %q", parts[6])
	}
}

func TestCSVFormatterFormatStats(t *testing.T) {
	cfg := config.DefaultConfig()
	formatter := NewCSVFormatter(cfg)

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

	// Check that stats are included as comments
	expectedStrings := []string{
		"# Statistics",
		"# packets_transmitted,10",
		"# packets_received,8",
		"# packet_loss_percent,20.00",
		"# rtt_min_ms",
		"# rtt_avg_ms",
		"# rtt_max_ms",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(output, expected) {
			t.Errorf("stats output should contain %q", expected)
		}
	}
}

func TestCSVFormatterTimestampFormat(t *testing.T) {
	cfg := config.DefaultConfig()
	formatter := NewCSVFormatter(cfg)

	result := &ping.PingResult{
		Seq:       1,
		Timestamp: time.Date(2024, 12, 16, 10, 30, 1, 123000000, time.UTC),
		Target:    net.ParseIP("93.184.216.34"),
		Bytes:     64,
		TTL:       56,
		RTT:       12 * time.Millisecond,
		Status:    ping.StatusSuccess,
	}

	output := formatter.FormatResult(result)

	// Check ISO 8601 timestamp format
	if !strings.Contains(output, "2024-12-16T10:30:01.123Z") {
		t.Errorf("timestamp should be in ISO 8601 format, got %q", output)
	}
}

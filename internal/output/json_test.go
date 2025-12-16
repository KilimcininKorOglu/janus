package output

import (
	"encoding/json"
	"net"
	"testing"
	"time"

	"github.com/keremgok/janus/internal/config"
	"github.com/keremgok/janus/internal/ping"
	"github.com/keremgok/janus/internal/stats"
)

func TestJSONFormatterFormatHeader(t *testing.T) {
	cfg := config.DefaultConfig()
	formatter := NewJSONFormatter(cfg)

	// JSON formatter returns empty header (output at end)
	header := formatter.FormatHeader(cfg, "93.184.216.34")
	if header != "" {
		t.Errorf("JSON header should be empty, got %q", header)
	}
}

func TestJSONFormatterFormatResult(t *testing.T) {
	cfg := config.DefaultConfig()
	formatter := NewJSONFormatter(cfg)

	result := &ping.PingResult{
		Seq:       1,
		Timestamp: time.Date(2024, 12, 16, 10, 30, 0, 123000000, time.UTC),
		Target:    net.ParseIP("93.184.216.34"),
		Bytes:     64,
		TTL:       56,
		RTT:       12300 * time.Microsecond,
		Status:    ping.StatusSuccess,
	}

	// FormatResult returns empty string (stored internally)
	output := formatter.FormatResult(result)
	if output != "" {
		t.Errorf("JSON FormatResult should return empty string, got %q", output)
	}

	// Check that result was stored
	results := formatter.GetResults()
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].Seq != 1 {
		t.Errorf("expected seq 1, got %d", results[0].Seq)
	}
	if results[0].Status != "success" {
		t.Errorf("expected status 'success', got %q", results[0].Status)
	}
}

func TestJSONFormatterFormatStats(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Targets = []string{"example.com"}
	formatter := NewJSONFormatter(cfg)

	// Add a result
	formatter.FormatResult(&ping.PingResult{
		Seq:       1,
		Timestamp: time.Now(),
		Target:    net.ParseIP("93.184.216.34"),
		Bytes:     64,
		TTL:       56,
		RTT:       12 * time.Millisecond,
		Status:    ping.StatusSuccess,
	})

	s := &stats.Statistics{
		PacketsSent:     1,
		PacketsReceived: 1,
		PacketLoss:      0,
		MinRTT:          12 * time.Millisecond,
		MaxRTT:          12 * time.Millisecond,
		AvgRTT:          12 * time.Millisecond,
		StdDevRTT:       0,
		TotalTime:       time.Second,
	}

	output := formatter.FormatStats(s, "example.com")

	// Verify it's valid JSON
	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(output), &parsed); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}

	// Check structure
	if _, ok := parsed["target"]; !ok {
		t.Error("JSON should have 'target' field")
	}
	if _, ok := parsed["config"]; !ok {
		t.Error("JSON should have 'config' field")
	}
	if _, ok := parsed["results"]; !ok {
		t.Error("JSON should have 'results' field")
	}
	if _, ok := parsed["statistics"]; !ok {
		t.Error("JSON should have 'statistics' field")
	}
}

func TestJSONFormatterMultipleResults(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Targets = []string{"example.com"}
	formatter := NewJSONFormatter(cfg)

	// Add multiple results
	for i := 1; i <= 3; i++ {
		formatter.FormatResult(&ping.PingResult{
			Seq:       i,
			Timestamp: time.Now(),
			Target:    net.ParseIP("93.184.216.34"),
			Bytes:     64,
			TTL:       56,
			RTT:       time.Duration(10+i) * time.Millisecond,
			Status:    ping.StatusSuccess,
		})
	}

	results := formatter.GetResults()
	if len(results) != 3 {
		t.Errorf("expected 3 results, got %d", len(results))
	}
}

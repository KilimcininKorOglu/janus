// Package output provides output formatters for ping results.
package output

import (
	"encoding/json"
	"fmt"

	"github.com/keremgok/janus/internal/config"
	"github.com/keremgok/janus/internal/ping"
	"github.com/keremgok/janus/internal/stats"
)

// JSONFormatter formats output as JSON.
type JSONFormatter struct {
	cfg     *config.Config
	results []jsonResult
}

// jsonResult represents a single ping result in JSON format.
type jsonResult struct {
	Seq       int     `json:"seq"`
	Timestamp string  `json:"timestamp"`
	Bytes     int     `json:"bytes"`
	TTL       int     `json:"ttl"`
	TimeMs    float64 `json:"time_ms"`
	Status    string  `json:"status"`
}

// jsonOutput represents the full JSON output structure.
type jsonOutput struct {
	Target     jsonTarget     `json:"target"`
	Config     jsonConfig     `json:"config"`
	Results    []jsonResult   `json:"results"`
	Statistics jsonStatistics `json:"statistics"`
}

type jsonTarget struct {
	Host      string `json:"host"`
	IP        string `json:"ip"`
	IPVersion int    `json:"ip_version"`
}

type jsonConfig struct {
	Interface   string `json:"interface,omitempty"`
	Mode        string `json:"mode"`
	PayloadSize int    `json:"payload_size"`
	TTL         int    `json:"ttl"`
	Timeout     string `json:"timeout"`
	Interval    string `json:"interval"`
}

type jsonStatistics struct {
	PacketsTransmitted int      `json:"packets_transmitted"`
	PacketsReceived    int      `json:"packets_received"`
	PacketLossPercent  float64  `json:"packet_loss_percent"`
	TimeMs             int64    `json:"time_ms"`
	RTT                *jsonRTT `json:"rtt,omitempty"`
}

type jsonRTT struct {
	MinMs    float64 `json:"min_ms"`
	AvgMs    float64 `json:"avg_ms"`
	MaxMs    float64 `json:"max_ms"`
	StdDevMs float64 `json:"stddev_ms"`
}

// NewJSONFormatter creates a new JSON formatter.
func NewJSONFormatter(cfg *config.Config) *JSONFormatter {
	return &JSONFormatter{
		cfg:     cfg,
		results: make([]jsonResult, 0),
	}
}

// FormatHeader returns an empty string for JSON (header is part of final output).
func (f *JSONFormatter) FormatHeader(cfg *config.Config, targetIP string) string {
	return ""
}

// FormatResult stores the result and returns empty string (JSON outputs at the end).
func (f *JSONFormatter) FormatResult(result *ping.PingResult) string {
	jr := jsonResult{
		Seq:       result.Seq,
		Timestamp: result.Timestamp.UTC().Format("2006-01-02T15:04:05.000Z"),
		Bytes:     result.Bytes,
		TTL:       result.TTL,
		TimeMs:    float64(result.RTT.Microseconds()) / 1000.0,
		Status:    result.Status.String(),
	}
	f.results = append(f.results, jr)
	return ""
}

// FormatStats returns the complete JSON output.
func (f *JSONFormatter) FormatStats(s *stats.Statistics, target string) string {
	ipVersion := 4
	if f.cfg.IPVersion == config.IPVersion6 {
		ipVersion = 6
	}
	
	output := jsonOutput{
		Target: jsonTarget{
			Host:      target,
			IP:        target, // Will be replaced with actual IP
			IPVersion: ipVersion,
		},
		Config: jsonConfig{
			Interface:   f.cfg.Interface,
			Mode:        f.cfg.Mode.String(),
			PayloadSize: f.cfg.PayloadSize,
			TTL:         f.cfg.TTL,
			Timeout:     f.cfg.Timeout.String(),
			Interval:    f.cfg.Interval.String(),
		},
		Results: f.results,
		Statistics: jsonStatistics{
			PacketsTransmitted: s.PacketsSent,
			PacketsReceived:    s.PacketsReceived,
			PacketLossPercent:  s.PacketLoss,
			TimeMs:             s.TotalTime.Milliseconds(),
		},
	}
	
	if s.PacketsReceived > 0 {
		output.Statistics.RTT = &jsonRTT{
			MinMs:    float64(s.MinRTT.Microseconds()) / 1000.0,
			AvgMs:    float64(s.AvgRTT.Microseconds()) / 1000.0,
			MaxMs:    float64(s.MaxRTT.Microseconds()) / 1000.0,
			StdDevMs: float64(s.StdDevRTT.Microseconds()) / 1000.0,
		}
	}
	
	data, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return fmt.Sprintf(`{"error": "%s"}`, err.Error())
	}
	
	return string(data)
}

// GetResults returns the collected results.
func (f *JSONFormatter) GetResults() []jsonResult {
	return f.results
}

// Package output provides output formatters for ping results.
package output

import (
	"fmt"
	"strings"

	"github.com/keremgok/janus/internal/config"
	"github.com/keremgok/janus/internal/ping"
	"github.com/keremgok/janus/internal/stats"
)

// CSVFormatter formats output as CSV.
type CSVFormatter struct {
	cfg          *config.Config
	headerPrinted bool
}

// NewCSVFormatter creates a new CSV formatter.
func NewCSVFormatter(cfg *config.Config) *CSVFormatter {
	return &CSVFormatter{cfg: cfg}
}

// FormatHeader returns the CSV header row.
func (f *CSVFormatter) FormatHeader(cfg *config.Config, targetIP string) string {
	if f.headerPrinted {
		return ""
	}
	f.headerPrinted = true
	return "seq,timestamp,target_ip,bytes,ttl,time_ms,status\n"
}

// FormatResult returns a CSV row for the ping result.
func (f *CSVFormatter) FormatResult(result *ping.PingResult) string {
	timeMs := float64(result.RTT.Microseconds()) / 1000.0
	timestamp := result.Timestamp.UTC().Format("2006-01-02T15:04:05.000Z")
	
	return fmt.Sprintf("%d,%s,%s,%d,%d,%.2f,%s",
		result.Seq,
		timestamp,
		result.Target.String(),
		result.Bytes,
		result.TTL,
		timeMs,
		result.Status.String())
}

// FormatStats returns an empty string for CSV (stats are included as rows or omitted).
func (f *CSVFormatter) FormatStats(s *stats.Statistics, target string) string {
	var sb strings.Builder
	
	sb.WriteString("\n# Statistics\n")
	sb.WriteString(fmt.Sprintf("# packets_transmitted,%d\n", s.PacketsSent))
	sb.WriteString(fmt.Sprintf("# packets_received,%d\n", s.PacketsReceived))
	sb.WriteString(fmt.Sprintf("# packet_loss_percent,%.2f\n", s.PacketLoss))
	sb.WriteString(fmt.Sprintf("# total_time_ms,%d\n", s.TotalTime.Milliseconds()))
	
	if s.PacketsReceived > 0 {
		sb.WriteString(fmt.Sprintf("# rtt_min_ms,%.2f\n", float64(s.MinRTT.Microseconds())/1000.0))
		sb.WriteString(fmt.Sprintf("# rtt_avg_ms,%.2f\n", float64(s.AvgRTT.Microseconds())/1000.0))
		sb.WriteString(fmt.Sprintf("# rtt_max_ms,%.2f\n", float64(s.MaxRTT.Microseconds())/1000.0))
		sb.WriteString(fmt.Sprintf("# rtt_stddev_ms,%.2f\n", float64(s.StdDevRTT.Microseconds())/1000.0))
	}
	
	return sb.String()
}

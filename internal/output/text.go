// Package output provides output formatters for ping results.
package output

import (
	"fmt"
	"strings"
	"time"

	"github.com/keremgok/janus/internal/config"
	"github.com/keremgok/janus/internal/ping"
	"github.com/keremgok/janus/internal/stats"
)

// TextFormatter formats output as human-readable text.
type TextFormatter struct {
	cfg *config.Config
}

// NewTextFormatter creates a new text formatter.
func NewTextFormatter(cfg *config.Config) *TextFormatter {
	return &TextFormatter{cfg: cfg}
}

// FormatHeader returns the header string.
func (f *TextFormatter) FormatHeader(cfg *config.Config, targetIP string) string {
	var sb strings.Builder
	
	target := cfg.Targets[0]
	if target != targetIP {
		sb.WriteString(fmt.Sprintf("JANUS ping %s (%s)", target, targetIP))
	} else {
		sb.WriteString(fmt.Sprintf("JANUS ping %s", target))
	}
	
	if cfg.Interface != "" {
		sb.WriteString(fmt.Sprintf(" via %s", cfg.Interface))
	}
	
	sb.WriteString("\n")
	sb.WriteString(fmt.Sprintf("%d bytes of data, %s mode\n", cfg.PayloadSize, cfg.Mode.String()))
	
	// Verbose mode: show additional configuration details
	if cfg.Verbose {
		sb.WriteString(fmt.Sprintf("--- Configuration ---\n"))
		sb.WriteString(fmt.Sprintf("  Target:      %s\n", target))
		sb.WriteString(fmt.Sprintf("  IP Address:  %s\n", targetIP))
		sb.WriteString(fmt.Sprintf("  Mode:        %s\n", cfg.Mode.String()))
		if cfg.Mode != config.ModeICMP {
			sb.WriteString(fmt.Sprintf("  Port:        %d\n", cfg.Port))
		}
		sb.WriteString(fmt.Sprintf("  Payload:     %d bytes\n", cfg.PayloadSize))
		sb.WriteString(fmt.Sprintf("  TTL:         %d\n", cfg.TTL))
		sb.WriteString(fmt.Sprintf("  Timeout:     %s\n", cfg.Timeout.String()))
		sb.WriteString(fmt.Sprintf("  Interval:    %s\n", cfg.Interval.String()))
		if cfg.Count > 0 {
			sb.WriteString(fmt.Sprintf("  Count:       %d\n", cfg.Count))
		} else {
			sb.WriteString(fmt.Sprintf("  Count:       infinite\n"))
		}
		if cfg.Interface != "" {
			sb.WriteString(fmt.Sprintf("  Interface:   %s\n", cfg.Interface))
		}
		if cfg.SourceIP != nil {
			sb.WriteString(fmt.Sprintf("  Source IP:   %s\n", cfg.SourceIP.String()))
		}
		sb.WriteString(fmt.Sprintf("---------------------\n"))
	}
	
	return sb.String()
}

// FormatResult returns the formatted string for a single ping result.
func (f *TextFormatter) FormatResult(result *ping.PingResult) string {
	var sb strings.Builder
	
	// Timestamp
	if f.cfg.Timestamp {
		format := f.cfg.TimestampFormat
		if format == "" {
			format = "2006-01-02 15:04:05.000"
		}
		sb.WriteString(fmt.Sprintf("[%s] ", result.Timestamp.Format(format)))
	}
	
	switch result.Status {
	case ping.StatusSuccess:
		rttMs := float64(result.RTT.Microseconds()) / 1000.0
		sb.WriteString(fmt.Sprintf("%d bytes from %s: icmp_seq=%d ttl=%d time=%.1f ms",
			result.Bytes, result.Target.String(), result.Seq, result.TTL, rttMs))
	
	case ping.StatusTimeout:
		sb.WriteString(fmt.Sprintf("Request timeout for icmp_seq %d", result.Seq))
	
	case ping.StatusUnreachable:
		sb.WriteString(fmt.Sprintf("Destination unreachable for icmp_seq %d", result.Seq))
	
	case ping.StatusTTLExceeded:
		sb.WriteString(fmt.Sprintf("TTL exceeded in transit for icmp_seq %d", result.Seq))
	
	case ping.StatusError:
		if result.Error != nil {
			sb.WriteString(fmt.Sprintf("Error for icmp_seq %d: %v", result.Seq, result.Error))
		} else {
			sb.WriteString(fmt.Sprintf("Error for icmp_seq %d", result.Seq))
		}
	}
	
	return sb.String()
}

// FormatStats returns the formatted statistics summary.
func (f *TextFormatter) FormatStats(s *stats.Statistics, target string) string {
	var sb strings.Builder
	
	sb.WriteString(fmt.Sprintf("\n--- %s ping statistics ---\n", target))
	sb.WriteString(fmt.Sprintf("%d packets transmitted, %d received, %.1f%% packet loss, time %dms\n",
		s.PacketsSent, s.PacketsReceived, s.PacketLoss, s.TotalTime.Milliseconds()))
	
	if s.PacketsReceived > 0 {
		minMs := float64(s.MinRTT.Microseconds()) / 1000.0
		avgMs := float64(s.AvgRTT.Microseconds()) / 1000.0
		maxMs := float64(s.MaxRTT.Microseconds()) / 1000.0
		stddevMs := float64(s.StdDevRTT.Microseconds()) / 1000.0
		
		sb.WriteString(fmt.Sprintf("rtt min/avg/max/stddev = %.2f/%.2f/%.2f/%.2f ms\n",
			minMs, avgMs, maxMs, stddevMs))
	}
	
	return sb.String()
}

// FormatDuration formats a duration for display.
func FormatDuration(d time.Duration) string {
	if d < time.Millisecond {
		return fmt.Sprintf("%.3f ms", float64(d.Microseconds())/1000.0)
	}
	if d < time.Second {
		return fmt.Sprintf("%.1f ms", float64(d.Microseconds())/1000.0)
	}
	return fmt.Sprintf("%.2f s", d.Seconds())
}

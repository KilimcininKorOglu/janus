// Package output provides output formatters for ping results.
package output

import (
	"github.com/keremgok/janus/internal/config"
	"github.com/keremgok/janus/internal/ping"
	"github.com/keremgok/janus/internal/stats"
)

// Formatter defines the interface for output formatters.
type Formatter interface {
	// FormatHeader returns the header string to print before ping results.
	FormatHeader(cfg *config.Config, targetIP string) string
	// FormatResult returns the formatted string for a single ping result.
	FormatResult(result *ping.PingResult) string
	// FormatStats returns the formatted statistics summary.
	FormatStats(s *stats.Statistics, target string) string
}

// NewFormatter creates a formatter based on the output format.
func NewFormatter(format config.OutputFormat, cfg *config.Config) Formatter {
	switch format {
	case config.FormatJSON:
		return NewJSONFormatter(cfg)
	case config.FormatCSV:
		return NewCSVFormatter(cfg)
	default:
		return NewTextFormatter(cfg)
	}
}

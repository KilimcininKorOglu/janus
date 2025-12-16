// Package stats provides statistics calculation for ping results.
package stats

import (
	"math"
	"time"

	"github.com/keremgok/janus/internal/ping"
)

// Statistics holds aggregated statistics for a ping session.
type Statistics struct {
	// PacketsSent is the total number of packets sent.
	PacketsSent int
	// PacketsReceived is the total number of packets received.
	PacketsReceived int
	// PacketLoss is the percentage of packets lost (0-100).
	PacketLoss float64
	// MinRTT is the minimum round-trip time.
	MinRTT time.Duration
	// MaxRTT is the maximum round-trip time.
	MaxRTT time.Duration
	// AvgRTT is the average round-trip time.
	AvgRTT time.Duration
	// StdDevRTT is the standard deviation of round-trip times.
	StdDevRTT time.Duration
	// TotalTime is the total time elapsed.
	TotalTime time.Duration
}

// Collector collects ping results and calculates statistics.
type Collector struct {
	sent     int
	received int
	rtts     []time.Duration
	start    time.Time
}

// NewCollector creates a new statistics collector.
func NewCollector() *Collector {
	return &Collector{
		rtts:  make([]time.Duration, 0),
		start: time.Now(),
	}
}

// Add adds a ping result to the collector.
func (c *Collector) Add(result *ping.PingResult) {
	c.sent++
	
	if result.Status == ping.StatusSuccess {
		c.received++
		c.rtts = append(c.rtts, result.RTT)
	}
}

// AddSent increments the sent counter (for cases where result isn't available).
func (c *Collector) AddSent() {
	c.sent++
}

// Statistics calculates and returns the current statistics.
func (c *Collector) Statistics() *Statistics {
	stats := &Statistics{
		PacketsSent:     c.sent,
		PacketsReceived: c.received,
		TotalTime:       time.Since(c.start),
	}
	
	// Calculate packet loss percentage
	if c.sent > 0 {
		stats.PacketLoss = float64(c.sent-c.received) / float64(c.sent) * 100.0
	}
	
	// Calculate RTT statistics
	if len(c.rtts) > 0 {
		stats.MinRTT, stats.MaxRTT, stats.AvgRTT, stats.StdDevRTT = calculateRTTStats(c.rtts)
	}
	
	return stats
}

// calculateRTTStats calculates min, max, avg, and stddev for RTT values.
func calculateRTTStats(rtts []time.Duration) (min, max, avg, stddev time.Duration) {
	if len(rtts) == 0 {
		return
	}
	
	min = rtts[0]
	max = rtts[0]
	var sum int64
	
	for _, rtt := range rtts {
		if rtt < min {
			min = rtt
		}
		if rtt > max {
			max = rtt
		}
		sum += int64(rtt)
	}
	
	avg = time.Duration(sum / int64(len(rtts)))
	
	// Calculate standard deviation
	if len(rtts) > 1 {
		var sumSquares float64
		avgFloat := float64(avg)
		
		for _, rtt := range rtts {
			diff := float64(rtt) - avgFloat
			sumSquares += diff * diff
		}
		
		variance := sumSquares / float64(len(rtts))
		stddev = time.Duration(math.Sqrt(variance))
	}
	
	return
}

// Reset resets the collector to initial state.
func (c *Collector) Reset() {
	c.sent = 0
	c.received = 0
	c.rtts = c.rtts[:0]
	c.start = time.Now()
}

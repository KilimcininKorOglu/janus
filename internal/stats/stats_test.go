package stats

import (
	"testing"
	"time"

	"github.com/keremgok/janus/internal/ping"
)

func TestNewCollector(t *testing.T) {
	c := NewCollector()
	if c == nil {
		t.Fatal("NewCollector() returned nil")
	}
	if c.sent != 0 {
		t.Errorf("expected sent to be 0, got %d", c.sent)
	}
	if c.received != 0 {
		t.Errorf("expected received to be 0, got %d", c.received)
	}
	if len(c.rtts) != 0 {
		t.Errorf("expected rtts to be empty, got %d items", len(c.rtts))
	}
}

func TestCollectorAdd(t *testing.T) {
	c := NewCollector()

	// Add successful result
	c.Add(&ping.PingResult{
		Status: ping.StatusSuccess,
		RTT:    10 * time.Millisecond,
	})

	if c.sent != 1 {
		t.Errorf("expected sent to be 1, got %d", c.sent)
	}
	if c.received != 1 {
		t.Errorf("expected received to be 1, got %d", c.received)
	}
	if len(c.rtts) != 1 {
		t.Errorf("expected 1 RTT, got %d", len(c.rtts))
	}

	// Add timeout result
	c.Add(&ping.PingResult{
		Status: ping.StatusTimeout,
	})

	if c.sent != 2 {
		t.Errorf("expected sent to be 2, got %d", c.sent)
	}
	if c.received != 1 {
		t.Errorf("expected received to still be 1, got %d", c.received)
	}
}

func TestStatisticsCalculation(t *testing.T) {
	c := NewCollector()

	// Add multiple results
	rtts := []time.Duration{
		10 * time.Millisecond,
		20 * time.Millisecond,
		30 * time.Millisecond,
		40 * time.Millisecond,
	}

	for _, rtt := range rtts {
		c.Add(&ping.PingResult{
			Status: ping.StatusSuccess,
			RTT:    rtt,
		})
	}

	// Add one timeout
	c.Add(&ping.PingResult{
		Status: ping.StatusTimeout,
	})

	stats := c.Statistics()

	if stats.PacketsSent != 5 {
		t.Errorf("expected PacketsSent to be 5, got %d", stats.PacketsSent)
	}
	if stats.PacketsReceived != 4 {
		t.Errorf("expected PacketsReceived to be 4, got %d", stats.PacketsReceived)
	}
	if stats.PacketLoss != 20.0 {
		t.Errorf("expected PacketLoss to be 20.0, got %f", stats.PacketLoss)
	}
	if stats.MinRTT != 10*time.Millisecond {
		t.Errorf("expected MinRTT to be 10ms, got %v", stats.MinRTT)
	}
	if stats.MaxRTT != 40*time.Millisecond {
		t.Errorf("expected MaxRTT to be 40ms, got %v", stats.MaxRTT)
	}
	if stats.AvgRTT != 25*time.Millisecond {
		t.Errorf("expected AvgRTT to be 25ms, got %v", stats.AvgRTT)
	}
}

func TestStatisticsNoPackets(t *testing.T) {
	c := NewCollector()
	stats := c.Statistics()

	if stats.PacketsSent != 0 {
		t.Errorf("expected PacketsSent to be 0, got %d", stats.PacketsSent)
	}
	if stats.PacketsReceived != 0 {
		t.Errorf("expected PacketsReceived to be 0, got %d", stats.PacketsReceived)
	}
	if stats.PacketLoss != 0 {
		t.Errorf("expected PacketLoss to be 0, got %f", stats.PacketLoss)
	}
}

func TestStatisticsAllLost(t *testing.T) {
	c := NewCollector()

	// Add only timeout results
	for i := 0; i < 5; i++ {
		c.Add(&ping.PingResult{
			Status: ping.StatusTimeout,
		})
	}

	stats := c.Statistics()

	if stats.PacketsSent != 5 {
		t.Errorf("expected PacketsSent to be 5, got %d", stats.PacketsSent)
	}
	if stats.PacketsReceived != 0 {
		t.Errorf("expected PacketsReceived to be 0, got %d", stats.PacketsReceived)
	}
	if stats.PacketLoss != 100.0 {
		t.Errorf("expected PacketLoss to be 100.0, got %f", stats.PacketLoss)
	}
}

func TestCollectorReset(t *testing.T) {
	c := NewCollector()

	c.Add(&ping.PingResult{
		Status: ping.StatusSuccess,
		RTT:    10 * time.Millisecond,
	})

	c.Reset()

	if c.sent != 0 {
		t.Errorf("expected sent to be 0 after reset, got %d", c.sent)
	}
	if c.received != 0 {
		t.Errorf("expected received to be 0 after reset, got %d", c.received)
	}
	if len(c.rtts) != 0 {
		t.Errorf("expected rtts to be empty after reset, got %d items", len(c.rtts))
	}
}

func TestCalculateRTTStats(t *testing.T) {
	tests := []struct {
		name      string
		rtts      []time.Duration
		wantMin   time.Duration
		wantMax   time.Duration
		wantAvg   time.Duration
	}{
		{
			name:    "empty",
			rtts:    []time.Duration{},
			wantMin: 0,
			wantMax: 0,
			wantAvg: 0,
		},
		{
			name:    "single value",
			rtts:    []time.Duration{10 * time.Millisecond},
			wantMin: 10 * time.Millisecond,
			wantMax: 10 * time.Millisecond,
			wantAvg: 10 * time.Millisecond,
		},
		{
			name:    "multiple values",
			rtts:    []time.Duration{10 * time.Millisecond, 20 * time.Millisecond, 30 * time.Millisecond},
			wantMin: 10 * time.Millisecond,
			wantMax: 30 * time.Millisecond,
			wantAvg: 20 * time.Millisecond,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			min, max, avg, _ := calculateRTTStats(tt.rtts)
			if min != tt.wantMin {
				t.Errorf("min = %v, want %v", min, tt.wantMin)
			}
			if max != tt.wantMax {
				t.Errorf("max = %v, want %v", max, tt.wantMax)
			}
			if avg != tt.wantAvg {
				t.Errorf("avg = %v, want %v", avg, tt.wantAvg)
			}
		})
	}
}

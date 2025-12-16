package ping

import (
	"net"
	"testing"
	"time"
)

func TestPingStatusString(t *testing.T) {
	tests := []struct {
		status   PingStatus
		expected string
	}{
		{StatusSuccess, "success"},
		{StatusTimeout, "timeout"},
		{StatusUnreachable, "unreachable"},
		{StatusTTLExceeded, "ttl_exceeded"},
		{StatusError, "error"},
		{PingStatus(99), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			got := tt.status.String()
			if got != tt.expected {
				t.Errorf("PingStatus(%d).String() = %q, want %q", tt.status, got, tt.expected)
			}
		})
	}
}

func TestBasePingerSetInterface(t *testing.T) {
	bp := &BasePinger{}

	iface := &net.Interface{
		Index: 1,
		Name:  "eth0",
	}

	err := bp.SetInterface(iface)
	if err != nil {
		t.Errorf("SetInterface() error: %v", err)
	}
	if bp.Interface != iface {
		t.Error("Interface not set correctly")
	}
}

func TestBasePingerSetSourceIP(t *testing.T) {
	bp := &BasePinger{}

	ip := net.ParseIP("192.168.1.100")

	err := bp.SetSourceIP(ip)
	if err != nil {
		t.Errorf("SetSourceIP() error: %v", err)
	}
	if !bp.SourceIP.Equal(ip) {
		t.Error("SourceIP not set correctly")
	}
}

func TestBasePingerNextSeq(t *testing.T) {
	bp := &BasePinger{}

	seq1 := bp.NextSeq()
	if seq1 != 1 {
		t.Errorf("first NextSeq() = %d, want 1", seq1)
	}

	seq2 := bp.NextSeq()
	if seq2 != 2 {
		t.Errorf("second NextSeq() = %d, want 2", seq2)
	}

	seq3 := bp.NextSeq()
	if seq3 != 3 {
		t.Errorf("third NextSeq() = %d, want 3", seq3)
	}
}

func TestPingResult(t *testing.T) {
	result := &PingResult{
		Seq:       1,
		Timestamp: time.Now(),
		Target:    net.ParseIP("93.184.216.34"),
		Bytes:     64,
		TTL:       56,
		RTT:       12 * time.Millisecond,
		Status:    StatusSuccess,
	}

	if result.Seq != 1 {
		t.Errorf("expected Seq 1, got %d", result.Seq)
	}
	if result.Bytes != 64 {
		t.Errorf("expected Bytes 64, got %d", result.Bytes)
	}
	if result.TTL != 56 {
		t.Errorf("expected TTL 56, got %d", result.TTL)
	}
	if result.RTT != 12*time.Millisecond {
		t.Errorf("expected RTT 12ms, got %v", result.RTT)
	}
	if result.Status != StatusSuccess {
		t.Errorf("expected StatusSuccess, got %v", result.Status)
	}
}

func TestNewTCPPinger(t *testing.T) {
	target := net.ParseIP("127.0.0.1")
	pinger, err := NewTCPPinger(target, "localhost", 80, 5*time.Second)
	if err != nil {
		t.Fatalf("NewTCPPinger() error: %v", err)
	}
	defer pinger.Close()

	if pinger.Port != 80 {
		t.Errorf("expected port 80, got %d", pinger.Port)
	}
	if !pinger.Target.Equal(target) {
		t.Error("target not set correctly")
	}
}

func TestNewTCPPingerInvalidPort(t *testing.T) {
	target := net.ParseIP("127.0.0.1")

	_, err := NewTCPPinger(target, "localhost", 0, 5*time.Second)
	if err == nil {
		t.Error("expected error for port 0")
	}

	_, err = NewTCPPinger(target, "localhost", -1, 5*time.Second)
	if err == nil {
		t.Error("expected error for negative port")
	}

	_, err = NewTCPPinger(target, "localhost", 70000, 5*time.Second)
	if err == nil {
		t.Error("expected error for port > 65535")
	}
}

func TestNewUDPPinger(t *testing.T) {
	target := net.ParseIP("127.0.0.1")
	pinger, err := NewUDPPinger(target, "localhost", 53, 56, 5*time.Second)
	if err != nil {
		t.Fatalf("NewUDPPinger() error: %v", err)
	}
	defer pinger.Close()

	if pinger.Port != 53 {
		t.Errorf("expected port 53, got %d", pinger.Port)
	}
	if !pinger.Target.Equal(target) {
		t.Error("target not set correctly")
	}
}

func TestNewUDPPingerInvalidPort(t *testing.T) {
	target := net.ParseIP("127.0.0.1")

	_, err := NewUDPPinger(target, "localhost", 0, 56, 5*time.Second)
	if err == nil {
		t.Error("expected error for port 0")
	}

	_, err = NewUDPPinger(target, "localhost", 70000, 56, 5*time.Second)
	if err == nil {
		t.Error("expected error for port > 65535")
	}
}

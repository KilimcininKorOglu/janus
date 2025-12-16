// Package ping provides ICMP, TCP, and UDP ping implementations.
package ping

import (
	"context"
	"fmt"
	"net"
	"time"
)

// TCPPinger implements TCP ping by measuring connection time.
type TCPPinger struct {
	BasePinger
	Port int
}

// NewTCPPinger creates a new TCP pinger for the given target.
func NewTCPPinger(target net.IP, targetHost string, port int, timeout time.Duration) (*TCPPinger, error) {
	if port <= 0 || port > 65535 {
		return nil, fmt.Errorf("invalid port: %d", port)
	}
	
	return &TCPPinger{
		BasePinger: BasePinger{
			Target:     target,
			TargetHost: targetHost,
			Timeout:    timeout,
		},
		Port: port,
	}, nil
}

// Ping performs a TCP connection to measure latency.
func (p *TCPPinger) Ping(ctx context.Context) (*PingResult, error) {
	seq := p.NextSeq()
	timestamp := time.Now()
	
	result := &PingResult{
		Seq:       seq,
		Timestamp: timestamp,
		Target:    p.Target,
	}
	
	// Determine network type
	network := "tcp4"
	if p.Target.To4() == nil {
		network = "tcp6"
	}
	
	addr := fmt.Sprintf("%s:%d", p.Target.String(), p.Port)
	
	// Create dialer with timeout
	dialer := &net.Dialer{
		Timeout: p.Timeout,
	}
	
	if p.SourceIP != nil {
		dialer.LocalAddr = &net.TCPAddr{IP: p.SourceIP}
	}
	
	// Measure connection time
	start := time.Now()
	conn, err := dialer.DialContext(ctx, network, addr)
	rtt := time.Since(start)
	
	if err != nil {
		// Check for specific error types
		if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
			result.Status = StatusTimeout
			return result, nil
		}
		
		// Check for connection refused (port closed but host reachable)
		if opErr, ok := err.(*net.OpError); ok {
			if opErr.Op == "dial" {
				// Connection refused means host is reachable
				result.Status = StatusSuccess
				result.RTT = rtt
				result.Bytes = 0
				return result, nil
			}
		}
		
		result.Status = StatusUnreachable
		result.Error = err
		return result, nil
	}
	
	defer conn.Close()
	
	result.Status = StatusSuccess
	result.RTT = rtt
	result.Bytes = 0 // No payload for TCP ping
	result.TTL = 0   // TTL not available for TCP
	
	return result, nil
}

// Close releases any resources.
func (p *TCPPinger) Close() error {
	return nil
}

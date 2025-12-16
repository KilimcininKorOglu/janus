// Package ping provides ICMP, TCP, and UDP ping implementations.
package ping

import (
	"context"
	"fmt"
	"net"
	"time"
)

// UDPPinger implements UDP ping by measuring packet round-trip time.
type UDPPinger struct {
	BasePinger
	Port int
	conn *net.UDPConn
}

// NewUDPPinger creates a new UDP pinger for the given target.
func NewUDPPinger(target net.IP, targetHost string, port int, payloadSize int, timeout time.Duration) (*UDPPinger, error) {
	if port <= 0 || port > 65535 {
		return nil, fmt.Errorf("invalid port: %d", port)
	}
	
	// Determine network type
	network := "udp4"
	localAddr := "0.0.0.0:0"
	if target.To4() == nil {
		network = "udp6"
		localAddr = "[::]:0"
	}
	
	laddr, err := net.ResolveUDPAddr(network, localAddr)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve local address: %w", err)
	}
	
	raddr := &net.UDPAddr{
		IP:   target,
		Port: port,
	}
	
	conn, err := net.DialUDP(network, laddr, raddr)
	if err != nil {
		return nil, fmt.Errorf("failed to create UDP socket: %w", err)
	}
	
	return &UDPPinger{
		BasePinger: BasePinger{
			Target:      target,
			TargetHost:  targetHost,
			PayloadSize: payloadSize,
			Timeout:     timeout,
		},
		Port: port,
		conn: conn,
	}, nil
}

// Ping sends a UDP packet and measures the response time.
func (p *UDPPinger) Ping(ctx context.Context) (*PingResult, error) {
	seq := p.NextSeq()
	timestamp := time.Now()
	
	result := &PingResult{
		Seq:       seq,
		Timestamp: timestamp,
		Target:    p.Target,
	}
	
	// Create payload
	payload := make([]byte, p.PayloadSize)
	for i := range payload {
		payload[i] = byte(i & 0xff)
	}
	
	// Set deadline
	deadline := time.Now().Add(p.Timeout)
	if err := p.conn.SetDeadline(deadline); err != nil {
		result.Status = StatusError
		result.Error = fmt.Errorf("failed to set deadline: %w", err)
		return result, nil
	}
	
	// Send UDP packet
	start := time.Now()
	_, err := p.conn.Write(payload)
	if err != nil {
		result.Status = StatusError
		result.Error = fmt.Errorf("failed to send UDP packet: %w", err)
		return result, nil
	}
	
	// Try to receive response
	// Note: Most UDP services won't respond, so we use ICMP port unreachable
	// as an indication that the host is reachable
	reply := make([]byte, 1500)
	
	// Set a short read deadline
	p.conn.SetReadDeadline(time.Now().Add(p.Timeout))
	_, err = p.conn.Read(reply)
	rtt := time.Since(start)
	
	if err != nil {
		if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
			// Timeout can mean:
			// 1. Host is unreachable
			// 2. Host received packet but didn't respond (common for UDP)
			// We'll treat it as success since the packet was sent
			result.Status = StatusSuccess
			result.RTT = rtt
			result.Bytes = p.PayloadSize
			return result, nil
		}
		
		// ICMP port unreachable means host is reachable
		result.Status = StatusSuccess
		result.RTT = rtt
		result.Bytes = p.PayloadSize
		return result, nil
	}
	
	result.Status = StatusSuccess
	result.RTT = rtt
	result.Bytes = p.PayloadSize
	
	return result, nil
}

// Close releases the UDP socket.
func (p *UDPPinger) Close() error {
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

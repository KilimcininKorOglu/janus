// Package ping provides ICMP, TCP, and UDP ping implementations.
package ping

import (
	"context"
	"net"
	"time"
)

// PingStatus represents the status of a ping result.
type PingStatus int

const (
	// StatusSuccess indicates a successful ping.
	StatusSuccess PingStatus = iota
	// StatusTimeout indicates the ping timed out.
	StatusTimeout
	// StatusUnreachable indicates the host is unreachable.
	StatusUnreachable
	// StatusTTLExceeded indicates TTL exceeded in transit.
	StatusTTLExceeded
	// StatusError indicates an error occurred.
	StatusError
)

// String returns the string representation of PingStatus.
func (s PingStatus) String() string {
	switch s {
	case StatusSuccess:
		return "success"
	case StatusTimeout:
		return "timeout"
	case StatusUnreachable:
		return "unreachable"
	case StatusTTLExceeded:
		return "ttl_exceeded"
	case StatusError:
		return "error"
	default:
		return "unknown"
	}
}

// PingResult represents the result of a single ping operation.
type PingResult struct {
	// Seq is the sequence number of the ping.
	Seq int
	// Timestamp is when the ping was sent.
	Timestamp time.Time
	// Target is the IP address that was pinged.
	Target net.IP
	// Bytes is the size of the response.
	Bytes int
	// TTL is the Time To Live value from the response.
	TTL int
	// RTT is the round-trip time.
	RTT time.Duration
	// Status indicates the result status.
	Status PingStatus
	// Error contains any error that occurred.
	Error error
}

// Pinger defines the interface for all ping implementations.
type Pinger interface {
	// Ping sends a ping and waits for a response.
	Ping(ctx context.Context) (*PingResult, error)
	// SetInterface sets the network interface to use.
	SetInterface(iface *net.Interface) error
	// SetSourceIP sets the source IP address.
	SetSourceIP(ip net.IP) error
	// Close releases any resources.
	Close() error
}

// BasePinger provides common functionality for ping implementations.
type BasePinger struct {
	// Target is the IP address to ping.
	Target net.IP
	// TargetHost is the original hostname (for display).
	TargetHost string
	// Interface is the network interface to use.
	Interface *net.Interface
	// SourceIP is the source IP address to bind to.
	SourceIP net.IP
	// PayloadSize is the size of the payload in bytes.
	PayloadSize int
	// TTL is the Time To Live value.
	TTL int
	// Timeout is the maximum time to wait for a response.
	Timeout time.Duration
	// Seq is the current sequence number.
	Seq int
}

// SetInterface sets the network interface for the pinger.
func (b *BasePinger) SetInterface(iface *net.Interface) error {
	b.Interface = iface
	return nil
}

// SetSourceIP sets the source IP address for the pinger.
func (b *BasePinger) SetSourceIP(ip net.IP) error {
	b.SourceIP = ip
	return nil
}

// NextSeq returns the next sequence number.
func (b *BasePinger) NextSeq() int {
	b.Seq++
	return b.Seq
}

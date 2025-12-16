//go:build linux || darwin || freebsd || openbsd || netbsd

// Package ping provides ICMP, TCP, and UDP ping implementations.
package ping

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"time"
)

// ICMP message types
const (
	icmpv4EchoRequest = 8
	icmpv4EchoReply   = 0
	icmpv6EchoRequest = 128
	icmpv6EchoReply   = 129
)

// ICMPPinger implements ICMP ping using raw sockets.
type ICMPPinger struct {
	BasePinger
	conn   net.PacketConn
	isIPv6 bool
	id     int
}

// NewICMPPinger creates a new ICMP pinger for the given target.
func NewICMPPinger(target net.IP, targetHost string, payloadSize int, ttl int, timeout time.Duration) (*ICMPPinger, error) {
	isIPv6 := target.To4() == nil
	
	var network string
	var listenAddr string
	
	if isIPv6 {
		network = "ip6:ipv6-icmp"
		listenAddr = "::"
	} else {
		network = "ip4:icmp"
		listenAddr = "0.0.0.0"
	}
	
	conn, err := net.ListenPacket(network, listenAddr)
	if err != nil {
		// Try unprivileged ICMP (Linux 3.0+ with specific sysctl settings)
		if isIPv6 {
			network = "udp6"
		} else {
			network = "udp4"
		}
		conn, err = net.ListenPacket(network, listenAddr+":0")
		if err != nil {
			return nil, fmt.Errorf("failed to create ICMP socket: %w (try running as root)", err)
		}
	}
	
	p := &ICMPPinger{
		BasePinger: BasePinger{
			Target:      target,
			TargetHost:  targetHost,
			PayloadSize: payloadSize,
			TTL:         ttl,
			Timeout:     timeout,
		},
		conn:   conn,
		isIPv6: isIPv6,
		id:     os.Getpid() & 0xffff,
	}
	
	return p, nil
}

// Ping sends an ICMP echo request and waits for a reply.
func (p *ICMPPinger) Ping(ctx context.Context) (*PingResult, error) {
	seq := p.NextSeq()
	timestamp := time.Now()
	
	result := &PingResult{
		Seq:       seq,
		Timestamp: timestamp,
		Target:    p.Target,
	}
	
	// Build ICMP message
	var msgType byte
	if p.isIPv6 {
		msgType = icmpv6EchoRequest
	} else {
		msgType = icmpv4EchoRequest
	}
	
	msg := p.buildICMPMessage(msgType, seq)
	
	// Set deadline
	deadline := time.Now().Add(p.Timeout)
	if err := p.conn.SetDeadline(deadline); err != nil {
		result.Status = StatusError
		result.Error = fmt.Errorf("failed to set deadline: %w", err)
		return result, nil
	}
	
	// Send ICMP request
	var dst net.Addr
	if p.isIPv6 {
		dst = &net.IPAddr{IP: p.Target}
	} else {
		dst = &net.IPAddr{IP: p.Target}
	}
	
	start := time.Now()
	_, err := p.conn.WriteTo(msg, dst)
	if err != nil {
		result.Status = StatusError
		result.Error = fmt.Errorf("failed to send ICMP: %w", err)
		return result, nil
	}
	
	// Receive reply
	reply := make([]byte, 1500)
	for {
		select {
		case <-ctx.Done():
			result.Status = StatusTimeout
			return result, nil
		default:
		}
		
		n, _, err := p.conn.ReadFrom(reply)
		if err != nil {
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				result.Status = StatusTimeout
				return result, nil
			}
			result.Status = StatusError
			result.Error = fmt.Errorf("failed to receive ICMP: %w", err)
			return result, nil
		}
		
		rtt := time.Since(start)
		
		// Parse reply
		if p.isIPv6 {
			if n >= 8 && reply[0] == icmpv6EchoReply {
				replyID := int(binary.BigEndian.Uint16(reply[4:6]))
				replySeq := int(binary.BigEndian.Uint16(reply[6:8]))
				if replyID == p.id && replySeq == seq {
					result.Status = StatusSuccess
					result.RTT = rtt
					result.Bytes = n
					result.TTL = p.TTL // IPv6 hop limit not easily accessible
					return result, nil
				}
			}
		} else {
			// IPv4: skip IP header (usually 20 bytes)
			ipHeaderLen := int(reply[0]&0x0f) * 4
			if n > ipHeaderLen+8 {
				icmpData := reply[ipHeaderLen:]
				if icmpData[0] == icmpv4EchoReply {
					replyID := int(binary.BigEndian.Uint16(icmpData[4:6]))
					replySeq := int(binary.BigEndian.Uint16(icmpData[6:8]))
					if replyID == p.id && replySeq == seq {
						result.Status = StatusSuccess
						result.RTT = rtt
						result.Bytes = n - ipHeaderLen
						result.TTL = int(reply[8]) // TTL field in IP header
						return result, nil
					}
				} else if icmpData[0] == 3 { // Destination Unreachable
					result.Status = StatusUnreachable
					return result, nil
				} else if icmpData[0] == 11 { // Time Exceeded
					result.Status = StatusTTLExceeded
					return result, nil
				}
			}
		}
	}
}

// buildICMPMessage creates an ICMP echo request message.
func (p *ICMPPinger) buildICMPMessage(msgType byte, seq int) []byte {
	// ICMP header: type(1) + code(1) + checksum(2) + id(2) + seq(2) = 8 bytes
	msg := make([]byte, 8+p.PayloadSize)
	
	msg[0] = msgType // Type
	msg[1] = 0       // Code
	// Checksum at [2:4], computed later
	binary.BigEndian.PutUint16(msg[4:6], uint16(p.id))
	binary.BigEndian.PutUint16(msg[6:8], uint16(seq))
	
	// Payload
	for i := 0; i < p.PayloadSize; i++ {
		msg[8+i] = byte(i & 0xff)
	}
	
	// Compute checksum
	checksum := p.computeChecksum(msg)
	binary.BigEndian.PutUint16(msg[2:4], checksum)
	
	return msg
}

// computeChecksum computes the ICMP checksum.
func (p *ICMPPinger) computeChecksum(msg []byte) uint16 {
	var sum uint32
	
	for i := 0; i < len(msg)-1; i += 2 {
		sum += uint32(msg[i])<<8 | uint32(msg[i+1])
	}
	if len(msg)%2 == 1 {
		sum += uint32(msg[len(msg)-1]) << 8
	}
	
	for sum > 0xffff {
		sum = (sum >> 16) + (sum & 0xffff)
	}
	
	return ^uint16(sum)
}

// Close releases the socket.
func (p *ICMPPinger) Close() error {
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

// CheckPrivileges checks if the current process has privileges to send ICMP.
func CheckPrivileges() bool {
	return os.Geteuid() == 0
}

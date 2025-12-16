//go:build windows

// Package ping provides ICMP, TCP, and UDP ping implementations.
package ping

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"syscall"
	"time"
	"unsafe"
)

var (
	iphlpapi             = syscall.NewLazyDLL("iphlpapi.dll")
	procIcmpCreateFile   = iphlpapi.NewProc("IcmpCreateFile")
	procIcmpCloseHandle  = iphlpapi.NewProc("IcmpCloseHandle")
	procIcmpSendEcho     = iphlpapi.NewProc("IcmpSendEcho")
	procIcmp6CreateFile  = iphlpapi.NewProc("Icmp6CreateFile")
	procIcmp6SendEcho2   = iphlpapi.NewProc("Icmp6SendEcho2")
)

// ICMP_ECHO_REPLY structure
type icmpEchoReply struct {
	Address       uint32
	Status        uint32
	RoundTripTime uint32
	DataSize      uint16
	Reserved      uint16
	Data          uintptr
	Options       ipOptionInformation
}

type ipOptionInformation struct {
	TTL         uint8
	Tos         uint8
	Flags       uint8
	OptionsSize uint8
	OptionsData uintptr
}

// ICMP status codes
const (
	IP_SUCCESS               = 0
	IP_STATUS_BASE           = 11000
	IP_BUF_TOO_SMALL         = 11001
	IP_DEST_NET_UNREACHABLE  = 11002
	IP_DEST_HOST_UNREACHABLE = 11003
	IP_DEST_PROT_UNREACHABLE = 11004
	IP_DEST_PORT_UNREACHABLE = 11005
	IP_NO_RESOURCES          = 11006
	IP_BAD_OPTION            = 11007
	IP_HW_ERROR              = 11008
	IP_PACKET_TOO_BIG        = 11009
	IP_REQ_TIMED_OUT         = 11010
	IP_BAD_REQ               = 11011
	IP_BAD_ROUTE             = 11012
	IP_TTL_EXPIRED_TRANSIT   = 11013
	IP_TTL_EXPIRED_REASSEM   = 11014
	IP_PARAM_PROBLEM         = 11015
	IP_SOURCE_QUENCH         = 11016
	IP_OPTION_TOO_BIG        = 11017
	IP_BAD_DESTINATION       = 11018
	IP_GENERAL_FAILURE       = 11050
)

// ICMPPinger implements ICMP ping using Windows API.
type ICMPPinger struct {
	BasePinger
	handle syscall.Handle
	isIPv6 bool
}

// NewICMPPinger creates a new ICMP pinger for the given target.
func NewICMPPinger(target net.IP, targetHost string, payloadSize int, ttl int, timeout time.Duration) (*ICMPPinger, error) {
	p := &ICMPPinger{
		BasePinger: BasePinger{
			Target:      target,
			TargetHost:  targetHost,
			PayloadSize: payloadSize,
			TTL:         ttl,
			Timeout:     timeout,
		},
		isIPv6: target.To4() == nil,
	}
	
	var handle uintptr
	var err error
	
	if p.isIPv6 {
		handle, _, err = procIcmp6CreateFile.Call()
	} else {
		handle, _, err = procIcmpCreateFile.Call()
	}
	
	if handle == 0 || handle == uintptr(syscall.InvalidHandle) {
		return nil, fmt.Errorf("failed to create ICMP handle: %w", err)
	}
	
	p.handle = syscall.Handle(handle)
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
	
	if p.isIPv6 {
		return p.pingIPv6(ctx, result)
	}
	return p.pingIPv4(ctx, result)
}

func (p *ICMPPinger) pingIPv4(ctx context.Context, result *PingResult) (*PingResult, error) {
	// Prepare payload
	payload := make([]byte, p.PayloadSize)
	for i := range payload {
		payload[i] = byte(i & 0xff)
	}
	
	// Convert IP to uint32 (network byte order)
	ip4 := p.Target.To4()
	if ip4 == nil {
		result.Status = StatusError
		result.Error = fmt.Errorf("invalid IPv4 address")
		return result, nil
	}
	
	destAddr := binary.LittleEndian.Uint32(ip4)
	
	// Prepare reply buffer
	replySize := uint32(unsafe.Sizeof(icmpEchoReply{})) + uint32(p.PayloadSize) + 8
	replyBuffer := make([]byte, replySize)
	
	// Set timeout in milliseconds
	timeoutMs := uint32(p.Timeout.Milliseconds())
	
	// Call IcmpSendEcho
	start := time.Now()
	ret, _, err := procIcmpSendEcho.Call(
		uintptr(p.handle),
		uintptr(destAddr),
		uintptr(unsafe.Pointer(&payload[0])),
		uintptr(len(payload)),
		0, // Request options (NULL for default)
		uintptr(unsafe.Pointer(&replyBuffer[0])),
		uintptr(replySize),
		uintptr(timeoutMs),
	)
	rtt := time.Since(start)
	
	if ret == 0 {
		// Check for specific errors
		if err == syscall.Errno(IP_REQ_TIMED_OUT) {
			result.Status = StatusTimeout
			return result, nil
		}
		result.Status = StatusError
		result.Error = fmt.Errorf("IcmpSendEcho failed: %w", err)
		return result, nil
	}
	
	// Parse reply
	reply := (*icmpEchoReply)(unsafe.Pointer(&replyBuffer[0]))
	
	switch reply.Status {
	case IP_SUCCESS:
		result.Status = StatusSuccess
		result.RTT = rtt
		result.TTL = int(reply.Options.TTL)
		result.Bytes = int(reply.DataSize) + 8 // ICMP header size
	case IP_REQ_TIMED_OUT:
		result.Status = StatusTimeout
	case IP_DEST_NET_UNREACHABLE, IP_DEST_HOST_UNREACHABLE:
		result.Status = StatusUnreachable
	case IP_TTL_EXPIRED_TRANSIT, IP_TTL_EXPIRED_REASSEM:
		result.Status = StatusTTLExceeded
	default:
		result.Status = StatusError
		result.Error = fmt.Errorf("ICMP error status: %d", reply.Status)
	}
	
	return result, nil
}

func (p *ICMPPinger) pingIPv6(ctx context.Context, result *PingResult) (*PingResult, error) {
	// IPv6 ping implementation using Icmp6SendEcho2
	// This is more complex and requires proper sockaddr_in6 structures
	// For now, return an error indicating IPv6 is not fully implemented
	result.Status = StatusError
	result.Error = fmt.Errorf("IPv6 ICMP not yet implemented on Windows")
	return result, nil
}

// Close releases the ICMP handle.
func (p *ICMPPinger) Close() error {
	if p.handle != 0 && p.handle != syscall.InvalidHandle {
		ret, _, err := procIcmpCloseHandle.Call(uintptr(p.handle))
		if ret == 0 {
			return fmt.Errorf("failed to close ICMP handle: %w", err)
		}
		p.handle = syscall.InvalidHandle
	}
	return nil
}

// CheckPrivileges checks if the current process has privileges to send ICMP.
// On Windows, ICMP is available to all users through the Windows API.
func CheckPrivileges() bool {
	// Windows ICMP API doesn't require admin privileges
	return true
}

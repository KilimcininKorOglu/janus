package network

import (
	"net"
	"testing"

	"github.com/keremgok/janus/internal/config"
)

func TestResolveTargetIP(t *testing.T) {
	tests := []struct {
		name      string
		target    string
		ipVersion config.IPVersion
		wantIP    string
		wantErr   bool
	}{
		{
			name:      "IPv4 address",
			target:    "127.0.0.1",
			ipVersion: config.IPVersionAuto,
			wantIP:    "127.0.0.1",
		},
		{
			name:      "IPv6 address",
			target:    "::1",
			ipVersion: config.IPVersionAuto,
			wantIP:    "::1",
		},
		{
			name:      "IPv4 address with IPv4 version",
			target:    "127.0.0.1",
			ipVersion: config.IPVersion4,
			wantIP:    "127.0.0.1",
		},
		{
			name:      "IPv6 address with IPv6 version",
			target:    "::1",
			ipVersion: config.IPVersion6,
			wantIP:    "::1",
		},
		{
			name:      "IPv4 address with IPv6 version - error",
			target:    "127.0.0.1",
			ipVersion: config.IPVersion6,
			wantErr:   true,
		},
		{
			name:      "IPv6 address with IPv4 version - error",
			target:    "::1",
			ipVersion: config.IPVersion4,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ip, err := ResolveTarget(tt.target, tt.ipVersion)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			if ip.String() != tt.wantIP {
				t.Errorf("got IP %s, want %s", ip.String(), tt.wantIP)
			}
		})
	}
}

func TestResolveTargetHostname(t *testing.T) {
	// Test with localhost which should always resolve
	ip, err := ResolveTarget("localhost", config.IPVersionAuto)
	if err != nil {
		t.Skipf("localhost resolution failed: %v (might be expected in some environments)", err)
	}
	
	// Should resolve to 127.0.0.1 or ::1
	if ip == nil {
		t.Error("expected non-nil IP")
	}
}

func TestResolveTargetInvalidHostname(t *testing.T) {
	_, err := ResolveTarget("invalid.hostname.that.does.not.exist.example", config.IPVersionAuto)
	if err == nil {
		t.Error("expected error for invalid hostname")
	}
}

func TestIsIPv4(t *testing.T) {
	tests := []struct {
		ip     string
		expect bool
	}{
		{"127.0.0.1", true},
		{"192.168.1.1", true},
		{"8.8.8.8", true},
		{"::1", false},
		{"fe80::1", false},
		{"2001:db8::1", false},
	}

	for _, tt := range tests {
		t.Run(tt.ip, func(t *testing.T) {
			ip := net.ParseIP(tt.ip)
			if ip == nil {
				t.Fatalf("failed to parse IP: %s", tt.ip)
			}
			got := IsIPv4(ip)
			if got != tt.expect {
				t.Errorf("IsIPv4(%s) = %v, want %v", tt.ip, got, tt.expect)
			}
		})
	}
}

func TestIsIPv6(t *testing.T) {
	tests := []struct {
		ip     string
		expect bool
	}{
		{"127.0.0.1", false},
		{"192.168.1.1", false},
		{"::1", true},
		{"fe80::1", true},
		{"2001:db8::1", true},
	}

	for _, tt := range tests {
		t.Run(tt.ip, func(t *testing.T) {
			ip := net.ParseIP(tt.ip)
			if ip == nil {
				t.Fatalf("failed to parse IP: %s", tt.ip)
			}
			got := IsIPv6(ip)
			if got != tt.expect {
				t.Errorf("IsIPv6(%s) = %v, want %v", tt.ip, got, tt.expect)
			}
		})
	}
}

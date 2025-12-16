// Package network provides network interface discovery and DNS resolution.
package network

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/keremgok/janus/internal/config"
)

// ResolveTarget resolves a hostname or IP string to an IP address.
func ResolveTarget(target string, ipVersion config.IPVersion) (net.IP, error) {
	// First, try parsing as IP directly
	if ip := net.ParseIP(target); ip != nil {
		// Validate IP version if specified
		if ipVersion == config.IPVersion4 && ip.To4() == nil {
			return nil, fmt.Errorf("%s is not an IPv4 address", target)
		}
		if ipVersion == config.IPVersion6 && ip.To4() != nil {
			return nil, fmt.Errorf("%s is not an IPv6 address", target)
		}
		return ip, nil
	}
	
	// DNS resolution with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	var network string
	switch ipVersion {
	case config.IPVersion4:
		network = "ip4"
	case config.IPVersion6:
		network = "ip6"
	default:
		network = "ip" // Auto-select
	}
	
	ips, err := net.DefaultResolver.LookupIP(ctx, network, target)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve %s: %w", target, err)
	}
	
	if len(ips) == 0 {
		return nil, fmt.Errorf("no IP addresses found for %s", target)
	}
	
	// Return the first matching IP
	for _, ip := range ips {
		switch ipVersion {
		case config.IPVersion4:
			if ip.To4() != nil {
				return ip, nil
			}
		case config.IPVersion6:
			if ip.To4() == nil {
				return ip, nil
			}
		default:
			// Prefer IPv4 if auto
			if ip.To4() != nil {
				return ip, nil
			}
		}
	}
	
	// If no preferred version found, return first available
	return ips[0], nil
}

// IsIPv4 returns true if the IP is an IPv4 address.
func IsIPv4(ip net.IP) bool {
	return ip.To4() != nil
}

// IsIPv6 returns true if the IP is an IPv6 address.
func IsIPv6(ip net.IP) bool {
	return ip.To4() == nil && ip.To16() != nil
}

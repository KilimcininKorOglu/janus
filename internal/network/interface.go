// Package network provides network interface discovery and DNS resolution.
package network

import (
	"fmt"
	"net"
	"strings"
)

// InterfaceInfo holds information about a network interface.
type InterfaceInfo struct {
	Index     int
	Name      string
	IPv4Addrs []net.IP
	IPv6Addrs []net.IP
	IsUp      bool
	IsLoopback bool
}

// ListInterfaces returns a list of all network interfaces with their addresses.
func ListInterfaces() ([]InterfaceInfo, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("failed to list interfaces: %w", err)
	}
	
	var result []InterfaceInfo
	
	for _, iface := range ifaces {
		info := InterfaceInfo{
			Index:      iface.Index,
			Name:       iface.Name,
			IsUp:       iface.Flags&net.FlagUp != 0,
			IsLoopback: iface.Flags&net.FlagLoopback != 0,
		}
		
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			
			if ip == nil {
				continue
			}
			
			if ip.To4() != nil {
				info.IPv4Addrs = append(info.IPv4Addrs, ip)
			} else if ip.To16() != nil {
				info.IPv6Addrs = append(info.IPv6Addrs, ip)
			}
		}
		
		result = append(result, info)
	}
	
	return result, nil
}

// GetInterfaceByName returns the interface with the given name.
func GetInterfaceByName(name string) (*net.Interface, error) {
	return net.InterfaceByName(name)
}

// GetInterfaceByIP returns the interface that has the given IP address.
func GetInterfaceByIP(ip net.IP) (*net.Interface, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	
	for _, iface := range ifaces {
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		
		for _, addr := range addrs {
			var ifaceIP net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ifaceIP = v.IP
			case *net.IPAddr:
				ifaceIP = v.IP
			}
			
			if ifaceIP != nil && ifaceIP.Equal(ip) {
				return &iface, nil
			}
		}
	}
	
	return nil, fmt.Errorf("no interface found with IP %s", ip.String())
}

// FormatInterfaceList returns a formatted string of interfaces for display.
func FormatInterfaceList(interfaces []InterfaceInfo) string {
	var sb strings.Builder
	
	sb.WriteString(fmt.Sprintf("%-6s %-15s %-18s %-39s %s\n", "INDEX", "NAME", "IPv4", "IPv6", "STATUS"))
	sb.WriteString(strings.Repeat("-", 90) + "\n")
	
	for _, iface := range interfaces {
		status := "down"
		if iface.IsUp {
			status = "up"
		}
		
		ipv4 := "-"
		if len(iface.IPv4Addrs) > 0 {
			ipv4 = iface.IPv4Addrs[0].String()
		}
		
		ipv6 := "-"
		if len(iface.IPv6Addrs) > 0 {
			ipv6 = iface.IPv6Addrs[0].String()
		}
		
		sb.WriteString(fmt.Sprintf("%-6d %-15s %-18s %-39s %s\n",
			iface.Index, iface.Name, ipv4, ipv6, status))
	}
	
	return sb.String()
}

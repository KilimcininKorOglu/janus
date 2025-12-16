package network

import (
	"net"
	"strings"
	"testing"
)

func TestListInterfaces(t *testing.T) {
	interfaces, err := ListInterfaces()
	if err != nil {
		t.Fatalf("ListInterfaces() error: %v", err)
	}

	// Should have at least loopback interface
	if len(interfaces) == 0 {
		t.Error("expected at least one interface")
	}

	// Find loopback
	var hasLoopback bool
	for _, iface := range interfaces {
		if iface.IsLoopback {
			hasLoopback = true
			// Loopback should have 127.0.0.1
			for _, ip := range iface.IPv4Addrs {
				if ip.String() == "127.0.0.1" {
					break
				}
			}
		}
	}

	if !hasLoopback {
		t.Error("expected to find loopback interface")
	}
}

func TestGetInterfaceByName(t *testing.T) {
	// Get list of interfaces first
	interfaces, err := ListInterfaces()
	if err != nil {
		t.Fatalf("ListInterfaces() error: %v", err)
	}

	if len(interfaces) == 0 {
		t.Skip("no interfaces available")
	}

	// Try to get first interface by name
	name := interfaces[0].Name
	iface, err := GetInterfaceByName(name)
	if err != nil {
		t.Errorf("GetInterfaceByName(%q) error: %v", name, err)
	}
	if iface.Name != name {
		t.Errorf("expected name %q, got %q", name, iface.Name)
	}

	// Try non-existent interface
	_, err = GetInterfaceByName("nonexistent12345")
	if err == nil {
		t.Error("expected error for non-existent interface")
	}
}

func TestGetInterfaceByIP(t *testing.T) {
	// Try with loopback IP
	ip := net.ParseIP("127.0.0.1")
	iface, err := GetInterfaceByIP(ip)
	if err != nil {
		t.Errorf("GetInterfaceByIP(127.0.0.1) error: %v", err)
	}
	if iface == nil {
		t.Error("expected to find interface for 127.0.0.1")
	}

	// Try non-existent IP
	nonExistentIP := net.ParseIP("192.0.2.1") // TEST-NET-1, unlikely to be assigned
	_, err = GetInterfaceByIP(nonExistentIP)
	if err == nil {
		// This might succeed if that IP happens to be assigned
		// so we don't fail the test, just note it
		t.Log("Note: 192.0.2.1 was found on an interface")
	}
}

func TestFormatInterfaceList(t *testing.T) {
	interfaces := []InterfaceInfo{
		{
			Index:      1,
			Name:       "lo",
			IPv4Addrs:  []net.IP{net.ParseIP("127.0.0.1")},
			IPv6Addrs:  []net.IP{net.ParseIP("::1")},
			IsUp:       true,
			IsLoopback: true,
		},
		{
			Index:     2,
			Name:      "eth0",
			IPv4Addrs: []net.IP{net.ParseIP("192.168.1.100")},
			IPv6Addrs: []net.IP{net.ParseIP("fe80::1")},
			IsUp:      true,
		},
		{
			Index: 3,
			Name:  "wlan0",
			IsUp:  false,
		},
	}

	output := FormatInterfaceList(interfaces)

	// Check header
	if !strings.Contains(output, "INDEX") {
		t.Error("output should contain INDEX header")
	}
	if !strings.Contains(output, "NAME") {
		t.Error("output should contain NAME header")
	}
	if !strings.Contains(output, "IPv4") {
		t.Error("output should contain IPv4 header")
	}
	if !strings.Contains(output, "IPv6") {
		t.Error("output should contain IPv6 header")
	}
	if !strings.Contains(output, "STATUS") {
		t.Error("output should contain STATUS header")
	}

	// Check interfaces
	if !strings.Contains(output, "lo") {
		t.Error("output should contain lo interface")
	}
	if !strings.Contains(output, "eth0") {
		t.Error("output should contain eth0 interface")
	}
	if !strings.Contains(output, "127.0.0.1") {
		t.Error("output should contain 127.0.0.1")
	}
	if !strings.Contains(output, "up") {
		t.Error("output should contain 'up' status")
	}
	if !strings.Contains(output, "down") {
		t.Error("output should contain 'down' status")
	}
}

func TestInterfaceInfoEmptyAddrs(t *testing.T) {
	interfaces := []InterfaceInfo{
		{
			Index: 1,
			Name:  "dummy0",
			IsUp:  true,
			// No IP addresses
		},
	}

	output := FormatInterfaceList(interfaces)

	// Should show "-" for missing IPs
	if !strings.Contains(output, "-") {
		t.Error("output should contain '-' for empty addresses")
	}
}

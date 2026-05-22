package utils

import (
	"fmt"
	"strconv"
	"strings"
)

func IPv4StringToBytes(ip string) ([]byte, error) {

	parts := strings.Split(ip, ".")

	if len(parts) != 4 {
		return nil, fmt.Errorf("Invalid IPv4 format")
	}

	ipNew := make([]byte, 4)

	for i := 0; i < 4; i++ {

		// String -> Int
		num, err := strconv.Atoi(parts[i])

		if err != nil {
			return nil, err
		}

		// Check IPv4 octet
		if num < 0 || num > 255 {
			return nil, fmt.Errorf("IPv4 octet out of range")
		}

		ipNew[i] = byte(num)
	}

	return ipNew, nil
}

func IPv4BytesToString(ip []byte) string {
	return fmt.Sprintf("%d.%d.%d.%d", ip[0], ip[1], ip[2], ip[3])
}

func NormalizeIPv4Address(raw string) string {

	ipPart := raw

	if strings.Contains(raw, "/") {
		ipPart = strings.SplitN(raw, "/", 2)[0]
	}

	parts := strings.Split(ipPart, ".")

	if len(parts) != 4 {
		return ipPart
	}

	normalized := make([]string, 4)

	for i := 0; i < 4; i++ {

		n, err := strconv.Atoi(parts[i])

		if err != nil || n < 0 || n > 255 {
			return ipPart
		}

		normalized[i] = strconv.Itoa(n)
	}

	return strings.Join(normalized, ".")
}

func IPv4InSameSubnet(left string, right string) bool {
	if !strings.Contains(left, "/") {
		return NormalizeIPv4Address(left) == NormalizeIPv4Address(right)
	}

	cidrParts := strings.SplitN(left, "/", 2)

	if len(cidrParts) != 2 {
		fmt.Println("Format subnet salah.")
		return false
	}

	leftIP := NormalizeIPv4Address(cidrParts[0])
	rightIP := NormalizeIPv4Address(right)

	prefix, err := strconv.Atoi(cidrParts[1])

	if err != nil || prefix < 0 || prefix > 32 {
		return false
	}

	leftUint, ok := IPv4ToUint32(leftIP)

	if !ok {
		return false
	}

	rightUint, ok := IPv4ToUint32(rightIP)

	if !ok {
		return false
	}

	var mask uint32

	if prefix == 0 {
		mask = 0
	} else {
		mask = ^uint32(0) << (32 - prefix)
	}

	leftNetwork := leftUint & mask
	rightNetwork := rightUint & mask

	return leftNetwork == rightNetwork
}

func IPv4ToUint32(ip string) (uint32, bool) {

	parts := strings.Split(ip, ".")

	if len(parts) != 4 {
		return 0, false
	}

	var result uint32

	for i := 0; i < 4; i++ {

		n, err := strconv.Atoi(parts[i])

		if err != nil || n < 0 || n > 255 {
			return 0, false
		}

		result = (result << 8) | uint32(n)
	}

	return result, true
}

// IsValidCIDR validates if a string is a valid CIDR notation (e.g., "192.168.1.1/24")
func IsValidCIDR(cidr string) bool {
	if !strings.Contains(cidr, "/") {
		return false
	}

	parts := strings.SplitN(cidr, "/", 2)
	if len(parts) != 2 {
		return false
	}

	// Validate IP part
	ipBytes, err := IPv4StringToBytes(parts[0])
	if err != nil || len(ipBytes) != 4 {
		return false
	}

	// Validate prefix part
	prefix := 0
	for _, c := range parts[1] {
		if c < '0' || c > '9' {
			return false
		}
		prefix = prefix*10 + int(c-'0')
	}

	return prefix >= 0 && prefix <= 32
}

// ParseCIDR parses CIDR notation and returns the actual network address and prefix length
func ParseCIDR(cidr string) (network string, prefixLen int, valid bool) {
	if !strings.Contains(cidr, "/") {
		return "", 0, false
	}

	parts := strings.SplitN(cidr, "/", 2)
	if len(parts) != 2 {
		return "", 0, false
	}

	ipStr := NormalizeIPv4Address(parts[0])
	ipUint, ok := IPv4ToUint32(ipStr)
	if !ok {
		return "", 0, false
	}

	for _, c := range parts[1] {
		if c < '0' || c > '9' {
			return "", 0, false
		}
		prefixLen = prefixLen*10 + int(c-'0')
	}

	if prefixLen < 0 || prefixLen > 32 {
		return "", 0, false
	}

	// Apply mask to get network address
	var mask uint32
	if prefixLen == 0 {
		mask = 0
	} else {
		mask = ^uint32(0) << (32 - prefixLen)
	}
	networkUint := ipUint & mask

	// Convert back to string
	network = fmt.Sprintf("%d.%d.%d.%d",
		(networkUint>>24)&0xFF,
		(networkUint>>16)&0xFF,
		(networkUint>>8)&0xFF,
		networkUint&0xFF)

	return network, prefixLen, true
}

// IPInCIDR checks if an IP is within a CIDR network
func IPInCIDR(ip, cidr string) bool {
	network, prefixLen, valid := ParseCIDR(cidr)
	if !valid {
		return false
	}

	ipUint, ok := IPv4ToUint32(NormalizeIPv4Address(ip))
	if !ok {
		return false
	}

	netUint, ok := IPv4ToUint32(network)
	if !ok {
		return false
	}

	var mask uint32
	if prefixLen == 0 {
		mask = 0
	} else {
		mask = ^uint32(0) << (32 - prefixLen)
	}

	result := (ipUint & mask) == (netUint & mask)
	return result
}

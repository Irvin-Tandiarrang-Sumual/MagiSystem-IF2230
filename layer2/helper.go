package layer2

import (
	"fmt"
	"strconv"
	"strings"
)

// == Helper Mac ==
// It should be safe to use strings and strconv
func MacStringToBytes(mac string) ([]byte, error) {
	// Change into arrays
	parts := strings.Split(mac, ":")

	if len(parts) != 6 {
		return nil, fmt.Errorf("This is not MAC")
	}

	// Initialize array
	macR := make([]byte, 6)
	for i, p := range parts {

		value, err := strconv.ParseUint(p, 16, 8)

		if err != nil {
			return nil, err
		}

		macR[i] = byte(value)
	}

	return macR, nil
}

func MacBytesToString(mac []byte) string {
	parts := make([]string, 6)

	for i, b := range mac {
		parts[i] = fmt.Sprintf("%02X", b)
	}

	return strings.Join(parts, ":")
}

// == Helper IPv4 ==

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
	parts := make([]string, 6)

	return fmt.Sprintf("%d.%d.%d.%d", parts[0], parts[1], parts[2], parts[3])
}

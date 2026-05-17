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

package utils

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
)

var usedMacAddress = make(map[string]struct{})

func GenerateMacAddress() string {
	for {
		var s strings.Builder
		for i := 0; i < 6; i++ {
			n := rand.N(256)

			if i == 0 {
				s.WriteString(fmt.Sprintf("%02x", n))
			} else {
				s.WriteString(fmt.Sprintf(":%02x", n))
			}

		}
		mac := s.String()
		if _, exists := usedMacAddress[mac]; !exists {
			// belom dipake artinya gas make ini, kalo ga ulg lagi
			usedMacAddress[mac] = struct{}{}
			return mac
		}
	}
}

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

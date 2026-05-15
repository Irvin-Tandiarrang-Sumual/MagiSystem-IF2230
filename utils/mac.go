package utils

import (
	"fmt"
	"math/rand/v2"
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

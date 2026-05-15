package utils

import (
	"fmt"
	"strconv"
	"strings"
)

func FormatEndpoint(nodeName string, nodeType string, portNumber int) string {
	if nodeType == "host" {
		return nodeName
	}

	// Menggunakan %d karena port bertipe int
	return fmt.Sprintf("%s:%d", nodeName, portNumber)
}

// "SW1:24" -> "SW1", 24, false
// "H1" -> "H1", 0, true
func ParseEndpointString(endpoint string) (nodeName string, portNumber int) {
	parts := strings.Split(endpoint, ":")
	nodeName = parts[0]

	// host defaultnya 1
	if len(parts) == 1 {
		return nodeName, 1
	}

	portNumber, _ = strconv.Atoi(parts[1])
	return nodeName, portNumber
}

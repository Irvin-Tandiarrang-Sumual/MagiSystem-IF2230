package utils

import "encoding/binary"

// For header checksum validation
func Checksum16(data []byte) uint16 {
	var sum uint32
	for i := 0; i < len(data)-1; i += 2 {
		sum += uint32(binary.BigEndian.Uint16(data[i : i+2])) // Treat as big-endian 16-bit words
	}
	if len(data)%2 == 1 {
		sum += uint32(data[len(data)-1]) << 8 // Pad last byte if odd length
	}
	for sum>>16 != 0 { // Handle carry (extra bit)
		sum = (sum & 0xFFFF) + (sum >> 16)
	}
	return ^uint16(sum)
}

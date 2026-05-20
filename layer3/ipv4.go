package layer3

import (
	"encoding/binary"
	"fmt"
	"magi/utils"
)

type IPPacket struct {
	VersionIHL uint8
	TOS        uint8
	TotalLen   uint16
	TTL        uint8
	Protocol   uint8 // 1: ICMP, 6: TCP, 17: UDP
	Checksum   uint16
	SourceIP   string
	DestIP     string
	Payload    []byte //consider masukin raw packet (?)
}

func (p *IPPacket) HeaderLength() int {
	return 20
}

// BuildHeader builds the IP header. If includeChecksum is false, the Checksum field will be set to 0 (used for checksum calculation).
func (p *IPPacket) BuildHeader(includeChecksum bool) []byte {
	srcIP, _ := utils.IPv4StringToBytes(utils.NormalizeIPv4Address(p.SourceIP))
	dstIP, _ := utils.IPv4StringToBytes(utils.NormalizeIPv4Address(p.DestIP))

	header := make([]byte, p.HeaderLength())
	versionIHL := p.VersionIHL
	if versionIHL == 0 {
		versionIHL = 0x45
	}

	totalLen := uint16(p.HeaderLength() + len(p.Payload))
	if p.TotalLen != 0 {
		totalLen = p.TotalLen
	}

	header[0] = versionIHL
	header[1] = p.TOS
	binary.BigEndian.PutUint16(header[2:4], totalLen)

	binary.BigEndian.PutUint16(header[6:8], 0)
	header[8] = p.TTL
	header[9] = p.Protocol
	if includeChecksum {
		binary.BigEndian.PutUint16(header[10:12], p.Checksum)
	}
	copy(header[12:16], srcIP)
	copy(header[16:20], dstIP)
	return header
}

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

// RecomputeChecksum recalculates the TotalLen and Checksum fields based on the current header and payload.
func (p *IPPacket) RecomputeChecksum() {
	p.TotalLen = uint16(p.HeaderLength() + len(p.Payload))
	p.Checksum = 0
	p.Checksum = Checksum16(p.BuildHeader(false))
}

func (p *IPPacket) IsChecksumValid() bool {
	header := p.BuildHeader(true)
	return Checksum16(header) == 0 // Build again and if 0 then true
}

func (p *IPPacket) ToBytes() []byte { // Your basic turn to bytes ahh function
	if p.TTL == 0 {
		p.TTL = 64
	}
	if p.VersionIHL == 0 {
		p.VersionIHL = 0x45
	}
	p.RecomputeChecksum()
	header := p.BuildHeader(true)
	data := make([]byte, len(header)+len(p.Payload))
	copy(data[:len(header)], header)
	copy(data[len(header):], p.Payload)
	return data
}

func (p *IPPacket) FromBytes(data []byte) error {
	if len(data) < 20 {
		*p = IPPacket{}
		return nil
	}

	p.VersionIHL = data[0]
	p.TOS = data[1]
	p.TotalLen = binary.BigEndian.Uint16(data[2:4])
	p.TTL = data[8]
	p.Protocol = data[9]
	p.Checksum = binary.BigEndian.Uint16(data[10:12])
	p.SourceIP = fmt.Sprintf("%d.%d.%d.%d", data[12], data[13], data[14], data[15])
	p.DestIP = fmt.Sprintf("%d.%d.%d.%d", data[16], data[17], data[18], data[19])
	payloadStart := int((p.VersionIHL & 0x0F) * 4)
	if payloadStart < 20 || payloadStart > len(data) {
		payloadStart = 20
	}
	p.Payload = make([]byte, len(data[payloadStart:]))
	copy(p.Payload, data[payloadStart:])
	return nil
}

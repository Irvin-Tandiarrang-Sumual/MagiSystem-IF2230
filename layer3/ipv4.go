package layer3

import (
	"encoding/binary"
	"fmt"
	"net"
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

func (p *IPPacket) ToBytes() []byte {
	srcIP := net.ParseIP(p.SourceIP).To4()
	dstIP := net.ParseIP(p.DestIP).To4()
	if srcIP == nil {
		srcIP = net.IPv4zero
	}
	if dstIP == nil {
		dstIP = net.IPv4zero
	}

	totalLen := uint16(16 + len(p.Payload))
	if p.TotalLen != 0 {
		totalLen = p.TotalLen
	}

	data := make([]byte, 16+len(p.Payload))
	data[0] = p.VersionIHL
	data[1] = p.TOS
	binary.BigEndian.PutUint16(data[2:4], totalLen)
	data[4] = p.TTL
	data[5] = p.Protocol
	binary.BigEndian.PutUint16(data[6:8], p.Checksum)
	copy(data[8:12], srcIP)
	copy(data[12:16], dstIP)
	copy(data[16:], p.Payload)
	return data
}

func (p *IPPacket) FromBytes(data []byte) error {
	if len(data) < 16 {
		*p = IPPacket{}
		return nil
	}

	p.VersionIHL = data[0]
	p.TOS = data[1]
	p.TotalLen = binary.BigEndian.Uint16(data[2:4])
	p.TTL = data[4]
	p.Protocol = data[5]
	p.Checksum = binary.BigEndian.Uint16(data[6:8])
	p.SourceIP = fmt.Sprintf("%d.%d.%d.%d", data[8], data[9], data[10], data[11])
	p.DestIP = fmt.Sprintf("%d.%d.%d.%d", data[12], data[13], data[14], data[15])
	p.Payload = make([]byte, len(data[16:]))
	copy(p.Payload, data[16:])
	return nil
}

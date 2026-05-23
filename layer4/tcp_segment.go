package layer4

import (
	"encoding/binary"

	"magi/errs"
	"magi/utils"
)

// TCP Flags (Changed? I know there is extra flags but I (in my heart yea) believe in specification)
// Jangan salahin kami pls
const (
	TCP_FLAG_FIN = 0x01
	TCP_FLAG_SYN = 0x02
	TCP_FLAG_RST = 0x04
	TCP_FLAG_PSH = 0x08
	TCP_FLAG_ACK = 0x10
)

// TCPSegment (Like Fragmentation)
type TCPSegment struct { // [TCP Header (20 bytes) | Payload]
	SrcPort    uint16
	DestPort   uint16
	SeqNum     uint32
	AckNum     uint32
	Flags      uint8 // Bitmask: SYN, ACK, FIN, PSH, RST
	WindowSize uint16
	Checksum   uint16
	Payload    []uint8
}

func NewTCPSegment() *TCPSegment {
	return &TCPSegment{
		WindowSize: 65535,
		Flags:      0,
		Payload:    make([]uint8, 0),
	}
}

func (t *TCPSegment) HasFlag(flag uint8) bool {
	return (t.Flags & flag) != 0
}

// ToBytes serializes TCP segment
func (t *TCPSegment) ToBytes() []uint8 {
	// TCP header is 20 bytes (no options in simplified version)
	header := make([]uint8, 20)

	binary.BigEndian.PutUint16(header[0:2], t.SrcPort)
	binary.BigEndian.PutUint16(header[2:4], t.DestPort)
	binary.BigEndian.PutUint32(header[4:8], t.SeqNum)
	binary.BigEndian.PutUint32(header[8:12], t.AckNum)
	header[12] = 0x50 // Data offset = 5 (20 bytes) << 4
	header[13] = t.Flags
	binary.BigEndian.PutUint16(header[14:16], t.WindowSize)
	binary.BigEndian.PutUint16(header[16:18], t.Checksum)
	binary.BigEndian.PutUint16(header[18:20], 0) // Urgent pointer

	data := make([]uint8, 20+len(t.Payload))
	copy(data[:20], header)
	copy(data[20:], t.Payload)
	return data
}

// FromBytes deserializes TCP segment
func (t *TCPSegment) FromBytes(data []uint8) error {
	if len(data) < 20 {
		return errs.ErrTCPSegmentTooShort
	}

	t.SrcPort = binary.BigEndian.Uint16(data[0:2])
	t.DestPort = binary.BigEndian.Uint16(data[2:4])
	t.SeqNum = binary.BigEndian.Uint32(data[4:8])
	t.AckNum = binary.BigEndian.Uint32(data[8:12])
	t.Flags = data[13]
	t.WindowSize = binary.BigEndian.Uint16(data[14:16])
	t.Checksum = binary.BigEndian.Uint16(data[16:18])

	if len(data) > 20 {
		t.Payload = make([]uint8, len(data)-20)
		copy(t.Payload, data[20:])
	}

	return nil
}

// RecomputeChecksum calculates and sets checksum with pseudo-header
func (t *TCPSegment) RecomputeChecksum(srcIP, destIP string) {
	t.Checksum = 0
	t.Checksum = t.CalculateChecksum(srcIP, destIP)
}

// CalculateChecksum computes checksum over pseudo-header + segment
func (t *TCPSegment) CalculateChecksum(srcIP, destIP string) uint16 {
	header := t.BuildHeader(srcIP, destIP)
	segmentBytes := t.ToBytes()

	data := make([]uint8, 0, len(header)+len(segmentBytes))
	data = append(data, header...)
	data = append(data, segmentBytes...)

	return utils.Checksum16(data)
}

func (t *TCPSegment) BuildHeader(srcIP, destIP string) []uint8 {
	srcIPBytes, _ := utils.IPv4StringToBytes(utils.NormalizeIPv4Address(srcIP))
	dstIPBytes, _ := utils.IPv4StringToBytes(utils.NormalizeIPv4Address(destIP))

	tcpLen := uint16(20 + len(t.Payload))

	header := make([]uint8, 12)
	copy(header[0:4], srcIPBytes)
	copy(header[4:8], dstIPBytes)
	header[8] = 0
	header[9] = 6 // TCP protocol number
	binary.BigEndian.PutUint16(header[10:12], tcpLen)

	return header
}

// IsChecksumValid verifies TCP checksum
func (t *TCPSegment) IsChecksumValid(srcIP, destIP string) bool {
	return t.CalculateChecksum(srcIP, destIP) == 0
}

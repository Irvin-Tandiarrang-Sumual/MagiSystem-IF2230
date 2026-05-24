package layer4

import (
	"encoding/binary"
	"magi/errs"
	"magi/utils"
)

type UDPSegment struct {
	SrcPort  uint16
	DestPort uint16
	Length   uint16
	Checksum uint16
	Payload  []uint8
}

func (u *UDPSegment) ToBytes() []uint8 {
	u.Length = uint16(8 + len(u.Payload))
	header := u.BuildHeader()
	data := make([]uint8, len(header)+len(u.Payload))
	copy(data[:len(header)], header)
	copy(data[len(header):], u.Payload)
	return data
}

func (u *UDPSegment) FromBytes(data []uint8) error {
	if len(data) < 8 {
		return errs.ErrUDPSegmentTooShort
	}

	u.SrcPort = binary.BigEndian.Uint16(data[0:2])
	u.DestPort = binary.BigEndian.Uint16(data[2:4])
	u.Length = binary.BigEndian.Uint16(data[4:6])
	u.Checksum = binary.BigEndian.Uint16(data[6:8])

	// UDP length includes header (8 bytes) + payload
	if u.Length < 8 {
		return errs.ErrInvalidUDPLength
	}

	if int(u.Length) > len(data) {
		return errs.ErrInvalidUDPLength
	}

	payloadLength := int(u.Length) - 8
	u.Payload = make([]uint8, payloadLength)
	if payloadLength > 0 {
		copy(u.Payload, data[8:8+payloadLength])
	}

	return nil
}

func (u *UDPSegment) BuildHeader() []uint8 {
	header := make([]uint8, 8)
	binary.BigEndian.PutUint16(header[0:2], u.SrcPort)
	binary.BigEndian.PutUint16(header[2:4], u.DestPort)
	binary.BigEndian.PutUint16(header[4:6], u.Length)
	binary.BigEndian.PutUint16(header[6:8], u.Checksum)
	return header
}

// RecomputeChecksum calculates and sets the checksum using pseudo-header
func (u *UDPSegment) RecomputeChecksum(srcIP, destIP string) {
	u.Length = uint16(8 + len(u.Payload))
	u.Checksum = 0
	u.Checksum = u.CalculateChecksum(srcIP, destIP)
}

// CalculateChecksum computes checksum over pseudo-header + UDP header + payload
func (u *UDPSegment) CalculateChecksum(srcIP, destIP string) uint16 {
	pseudoHeader := u.buildPseudoHeader(srcIP, destIP)

	header := make([]uint8, 8)
	binary.BigEndian.PutUint16(header[0:2], u.SrcPort)
	binary.BigEndian.PutUint16(header[2:4], u.DestPort)
	binary.BigEndian.PutUint16(header[4:6], u.Length)
	// Checksum field = 0 during calculation

	data := make([]uint8, 0, len(pseudoHeader)+8+len(u.Payload))
	data = append(data, pseudoHeader...)
	data = append(data, header...)
	data = append(data, u.Payload...)

	return utils.Checksum16(data)
}

func (u *UDPSegment) buildPseudoHeader(srcIP, destIP string) []uint8 {
	srcIPBytes, _ := utils.IPv4StringToBytes(utils.NormalizeIPv4Address(srcIP))
	dstIPBytes, _ := utils.IPv4StringToBytes(utils.NormalizeIPv4Address(destIP))

	pseudoHeader := make([]uint8, 12)
	copy(pseudoHeader[0:4], srcIPBytes)
	copy(pseudoHeader[4:8], dstIPBytes)
	pseudoHeader[8] = 0
	pseudoHeader[9] = 17 // UDP protocol number
	binary.BigEndian.PutUint16(pseudoHeader[10:12], u.Length)

	return pseudoHeader
}

func (u *UDPSegment) IsChecksumValid(srcIP, destIP string) bool {
	calculated := u.CalculateChecksum(srcIP, destIP)
	return calculated == u.Checksum
}

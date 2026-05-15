package layer4

type UDPSegment struct {
	SrcPort  uint16
	DestPort uint16
	Length   uint16
	Checksum uint16
	Payload  []uint8 // core.RawPacket
}

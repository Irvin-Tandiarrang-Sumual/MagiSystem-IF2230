package layer3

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

package core

type PacketBaseClass struct {
	// header
	SourceIPAddress      string
	DestinationIPAddress string
	PortNumber           int
	SequenceNumber       int

	// payload
	Data []byte

	// trailer??
	// informs the dest. that it has reached  the end/ error checking
}

type Packet interface {
	ToBytes() []byte
	// Serialize objek menjadi byte mentah (header + payload)"""
	FromBytes(data []byte) error
	// Deserialize byte mentah menjadi instance objek paket
}

func (p *PacketBaseClass) ToBytes() []byte {
	// implement nnt
	return p.Data
}

func (p *PacketBaseClass) FromBytes(data []byte) error {
	// hm
	return nil
}
